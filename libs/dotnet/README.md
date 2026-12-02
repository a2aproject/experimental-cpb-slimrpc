# slim-a2a-dotnet

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/agntcy/slim-a2a-dotnet/badge)](https://scorecard.dev/viewer/?uri=github.com/agntcy/slim-a2a-dotnet)

.NET library that maps the [A2A](https://github.com/a2aproject/A2A) gRPC contract to [a2a-dotnet](https://github.com/a2aproject/a2a-dotnet) (`IA2AClient` / `IA2ARequestHandler`) over **SLIMRPC**, similar to slim-a2a-go / slim-a2a-python.

## Installation

```bash
dotnet add package Agntcy.SlimA2A --version 0.5.0
```

or in your `.csproj`:

```xml
<PackageReference Include="Agntcy.SlimA2A" Version="0.5.0" />
```

[Agntcy.SlimA2A on NuGet](https://www.nuget.org/packages/Agntcy.SlimA2A). The package brings in **Agntcy.Slim.SlimRpc** 3.5.0.

## Dependencies

**Agntcy.Slim** / **Agntcy.Slim.SlimRpc** are consumed from NuGet ([Agntcy.Slim.SlimRpc](https://www.nuget.org/packages/Agntcy.Slim.SlimRpc)), pinned to **3.5.0** (2.1.0 or later is required: earlier releases lose RPC responses that encode to zero bytes, such as `google.protobuf.Empty` or an empty list). In 2.0 the SLIMRPC FFI types (`Channel`, `Server`, `Context`, `RpcException`, …) moved out of `uniffi.slim_bindings` into their own `uniffi.slim_rpc` namespace, so the generated stubs and the SLIMRPC plugin must be on 2.x together.

**A2A** is consumed from NuGet (`A2A` 1.0.0-preview3) so the solution builds with the stock .NET 8 SDK. You can instead use a `ProjectReference` to a local `a2a-dotnet` clone if you need unreleased API changes.

## Usage

One `SlimA2AConnection` per SLIM node serves agents and calls them. Servers and clients created from it share the connection, so one process can both serve an agent and call others.

```csharp
await using var slim = await SlimA2AConnection.ConnectAsync(new SlimA2AConnectionOptions
{
    Endpoint = "https://slim.example.com:46357",
});

// Serve an agent: any IA2ARequestHandler, typically an A2AServer.
var a2a = new A2AServer(agent, new InMemoryTaskStore(), new ChannelEventNotifier(), logger);
await using var server = await slim.StartServerAsync(
    new SlimA2AServerOptions { Identity = "agntcy/a2a/echo", SharedSecret = secret },
    a2a);

// Call an agent: an IA2AClient.
await using var client = slim.CreateClient(new SlimA2AClientOptions
{
    Identity = "agntcy/a2a/client",
    SharedSecret = secret,
    Remote = "agntcy/a2a/echo",            // or the slim:// URL from the agent's card
    DefaultTimeout = TimeSpan.FromSeconds(30),
});
var response = await client.SendMessageAsync(request);
```

- **Transport security** follows the endpoint by default: `http` connects without TLS, `https` with TLS against the system's root CAs. Set `Tls` to choose explicitly: `SlimA2ATls.Insecure`, `SystemRoots`, `TrustedCa(caFile)`, or `InsecureSkipVerify` (development only), and add mutual TLS with `.WithClientCertificate(certFile, keyFile)`. For settings not covered here, such as OIDC authentication to the node, use `ConfigureClient`.
- **Connect timeout**: `ConnectAsync` fails with `TimeoutException` after `ConnectTimeout` (default 30 s) instead of retrying forever.
- **Deadlines**: `DefaultTimeout` is each call's deadline. When it passes, the call fails with `TimeoutException` and the server cancels the agent's work (the request handler's `CancellationToken`). Without it SLIM's deadline is 10 hours, so set one; a `SubscribeToTask` stream also ends at the deadline.
- **Cancellation**: cancelling the token passed to a client call stops waiting immediately. A streaming call (`SendStreamingMessageAsync`, `SubscribeToTaskAsync`) is also cancelled in SLIM when its token is cancelled or the caller leaves the `await foreach` early. SLIM can't cancel a unary RPC that is already in flight, so the server keeps going until the deadline. Stopping or disposing a server cancels the requests it is handling.
- **One connection per node endpoint**: the SLIM runtime allows only one per process, so share it. Disposing the connection also stops its servers and disposes its clients.
- **Identities** are SLIM names (`org/namespace/app`); give each server and client its own. Each one authenticates with either a `SharedSecret` (at least 32 characters, the same for every identity that talks to an agent) or an `IdentityProvider` and `IdentityVerifier`, such as per-agent JWTs or SPIRE; see [Identity](#identity).
- **Tenant**: the `Tenant` of every A2A request reaches the server. To serve a card per tenant, set `SlimA2AServerOptions.ResolveExtendedAgentCard`.
- **Metadata**: `SlimA2AClientOptions.Metadata` is sent with every call. On the server, agent and request-handler code reads it from `SlimA2ACallContext.Current` while it handles the request. The A2A extensions a client requests go under `SlimA2AMetadata.Extensions` (`A2A-Extensions`, the key the other A2A SLIMRPC SDKs use) as a comma-separated list, and the server parses them into `RequestedExtensions`:

  ```csharp
  // client
  Metadata = { [SlimA2AMetadata.Extensions] = "https://example.com/ext/v1" },

  // server, inside IAgentHandler.ExecuteAsync
  var extensions = SlimA2ACallContext.Current?.RequestedExtensions ?? [];
  ```

  Keys SLIMRPC uses for routing (`service`, `method`, `rpc-id`, `slimrpc-*`) are not available to send, and are left out on the server.

### Identity

Anyone holding a shared secret can claim any SLIM name. To give each agent its own identity, set `IdentityProvider` and `IdentityVerifier` (the `uniffi.slim_bindings` `IdentityProviderConfig` / `IdentityVerifierConfig` of Agntcy.Slim) instead of `SharedSecret`, on servers and clients alike. Exactly one of the two must be set. For example, each agent signs JWTs with its own key, and every agent verifies them against a JWKS listing the trusted keys, its own included, with each key's `kid` equal to its agent's subject:

```csharp
using uniffi.slim_bindings;

var provider = new IdentityProviderConfig.Jwt(new ClientJwtAuth(
    new JwtKeyType.Encoding(new JwtKeyConfig(JwtAlgorithm.EdDsa, JwtKeyFormat.Pem, new JwtKeyData.File("/etc/agent/key.pem"))),
    Audience: ["agntcy-mesh"], Issuer: "agntcy", Subject: "did:key:z6Mk...", Duration: TimeSpan.FromHours(1)));
var verifier = new IdentityVerifierConfig.Jwt(new JwtAuth(
    new JwtKeyType.Decoding(new JwtKeyConfig(JwtAlgorithm.EdDsa, JwtKeyFormat.Jwks, new JwtKeyData.File("/etc/agent/trusted.jwks.json"))),
    Audience: ["agntcy-mesh"], Issuer: "agntcy", Subject: null, Duration: TimeSpan.FromHours(1)));

await using var server = await slim.StartServerAsync(
    new SlimA2AServerOptions { Identity = "agntcy/a2a/echo", IdentityProvider = provider, IdentityVerifier = verifier },
    a2a);
```

On the server, request-handling code reads the caller's verified identity from `SlimA2ACallContext.Current`: `PeerSubject` (the JWT `sub`, here the caller's DID) and `PeerIssuer` (its `iss`). With a shared secret, `PeerSubject` is the caller's SLIM name plus a random suffix, and only proves that the caller holds the secret.

Authenticating to the node itself is separate, and set on the connection: TLS with `Tls`, and anything else with `ConfigureClient`, which can return a configuration of its own built with `Slim.NewClientConfigFromJson`. For example, TLS plus a bearer token read from a file:

```csharp
await using var slim = await SlimA2AConnection.ConnectAsync(new SlimA2AConnectionOptions
{
    Endpoint = "https://slim.example.com:443",
    // Replaces the generated configuration, including its bounded connect retries.
    ConfigureClient = _ => Slim.NewClientConfigFromJson("""
        {
          "endpoint": "https://slim.example.com:443",
          "tls": { "include_system_ca_certs_pool": true },
          "auth": { "type": "static_jwt", "file": "/run/secrets/slim-node-token.jwt" }
        }
        """),
});
```

## Codegen

1. Install the SlimRPC `protoc` plugin so `protoc-gen-slimrpc-csharp` is on your `PATH` (published as [agntcy-protoc-slimrpc-plugin](https://crates.io/crates/agntcy-protoc-slimrpc-plugin) on crates.io):

   ```bash
   cargo install agntcy-protoc-slimrpc-plugin --version 3.1.0
   ```

2. From `src/SlimA2A.Protos`:

   ```bash
   buf generate
   ```

The A2A proto git ref is pinned in `buf.gen.yaml`; re-verify when bumping **a2a-dotnet** / spec versions. When you upgrade the plugin, align the `cargo install` version (and CI) with the release you want.

## Build & test

```bash
dotnet build SlimA2A.sln
dotnet test SlimA2A.sln
```

### Integration tests

`tests/SlimA2A.IntegrationTests` drives every A2A RPC, including error paths, between a server and a client sharing one `SlimA2AConnection` to a real SLIM node. Without a reachable node these tests are skipped, so `dotnet test` stays green offline. CI runs them against the node pinned in `.github/workflows/ci.yml`. To run them locally, start a node with [`slimctl`](https://github.com/agntcy/slim) (no container needed) and run the tests in another terminal:

```bash
slimctl slim start --config tests/SlimA2A.IntegrationTests/slim-node-config.yaml
dotnet test tests/SlimA2A.IntegrationTests
```

`SLIM_SERVER` overrides the node endpoint (default `http://127.0.0.1:46357`). Set `SLIM_A2A_INTEGRATION=required` to fail instead of skipping when the node is unreachable.

Cross-language interop with the Go, Python, Java and Node SDKs is covered separately by the [csit A2A SLIMRPC matrix](https://agntcy.github.io/csit/a2a-slimrpc/).

## Echo sample

`examples/EchoAgent` serves an **A2AServer** + **InMemoryTaskStore** + **ChannelEventNotifier** with `SlimA2AConnection.StartServerAsync`, and calls it with a `SlimA2AClient` (same stack idea as the HTTP JSON-RPC samples, but transport is SLIMRPC).

Requires a running SLIM server and compatible shared secret (see slim .NET examples). Demo default secret matches slim samples; override with **`SLIM_SHARED_SECRET`** (min 32 characters). **`SLIM_SERVER`** defaults to `http://localhost:46357`.

```bash
# terminal 1 — SLIM server (use your usual slim server setup)
# terminal 2
dotnet run --project examples/EchoAgent/EchoAgent.csproj -- server
# terminal 3
dotnet run --project examples/EchoAgent/EchoAgent.csproj -- client
```

Optional env: **`SLIM_A2A_SERVER_NAME`**, **`SLIM_A2A_CLIENT_NAME`** (SLIM identities, defaults `agntcy/a2a/echo` and `agntcy/a2a/client`).

CLI overrides env for endpoint and secret: `--server`, `--shared-secret` (server and client must use the same secret as the SLIM server).

## Migrating from 0.2

0.3 replaces the low-level setup with `SlimA2AConnection`, and no public API exposes SLIM FFI (`uniffi.*`) or generated (`Lf.A2a.V1`) types any more.

| 0.2 | 0.3 |
|---|---|
| `SlimHelper.ConnectAndSubscribeAsync(identity, secret, endpoint)` | `SlimA2AConnection.ConnectAsync(new() { Endpoint = endpoint })`; identities move to the server and client options |
| `SlimRpcServerFactory.CreateServer` + `SlimA2AServerRegistration.RegisterA2AService(server, new SlimA2AHandler(a2a, resolveCard))` + `ServeAsync()` | `await connection.StartServerAsync(new() { Identity, SharedSecret, ResolveExtendedAgentCard }, a2a)`; await `server.Completion`, stop with `StopAsync()` or dispose |
| `SlimRpcChannelFactory.CreateChannel` + `new SlimA2AClient(channel, timeout)` | `connection.CreateClient(new() { Identity, SharedSecret, Remote, DefaultTimeout })` |
| resolve-card callback `Func<CancellationToken, Task<AgentCard>>` | `ResolveExtendedAgentCard`: `Func<GetExtendedAgentCardRequest, CancellationToken, Task<AgentCard>>`, which sees the tenant |
| `SlimA2AHandler`, `ProtoConverter`, `A2ARpcErrorMapping` | internal; no replacement needed |

Also in 0.3:

- **A2A 1.0.0-preview2**: `SendMessageConfiguration.Blocking` became `ReturnImmediately`, with the **opposite meaning**: replace `Blocking = false` with `ReturnImmediately = true`.
- **A2A 1.0.0-preview3**: `TaskPushNotificationConfig` is flat (`Url`, `Token`, `Authentication` live on it; `PushNotificationConfig` and `CreateTaskPushNotificationConfigRequest` are gone, `CreateTaskPushNotificationConfigAsync` takes the config directly), and `ListTaskPushNotificationConfig*` became `ListTaskPushNotificationConfigs*`. `TaskUpdater` and `MessageResponder` calls take an optional `metadata` before `cancellationToken`, so pass the token by name.
- **Agntcy.Slim 3.5.0**; projects that reference the SLIM packages themselves need the same version.
- **Timeouts** surface as `TimeoutException`, no longer as `A2AException` with `InternalError`; cancelling a call's token now takes effect.
- Projects no longer need a reference to the generated `Lf.A2a.V1` types.

## Security note

The sample's plaintext connection (`http://` endpoint) and demo shared secret are for local development only. In production, connect over `https://` (or set `Tls`), and use a strong secret from configuration.
