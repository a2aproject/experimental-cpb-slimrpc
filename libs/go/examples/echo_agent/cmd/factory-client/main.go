// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

// Command factory-client sends a text message to the echo agent over SLIM RPC
// using the a2a-go client factory and [slima2aclient.WithSLIMRPCTransport].
//
// Usage:
//
//	go run ./examples/echo_agent/cmd/factory-client --text "hello world"
//	go run ./examples/echo_agent/cmd/factory-client --a2a-version v0   # v0.3.x only
//	go run ./examples/echo_agent/cmd/factory-client --a2a-version v1   # v1.0 only (default)
//
// The default identity is a shared secret over plain-text gRPC, which is for
// a local node only. See examples/echo_agent/README.md for JWT and SPIRE
// identities and for TLS node connections with bearer or JWT auth.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/a2aproject/a2a-go/v2/a2a"
	a2aclient "github.com/a2aproject/a2a-go/v2/a2aclient"
	a2aslimrpcv0 "github.com/a2aproject/experimental-cpb-slimrpc/libs/go/a2aslimrpc/v0"
	a2aslimrpcv1 "github.com/a2aproject/experimental-cpb-slimrpc/libs/go/a2aslimrpc/v1"
	"github.com/a2aproject/experimental-cpb-slimrpc/libs/go/examples/echo_agent/internal/slimconfig"
	slim_bindings "github.com/agntcy/slim-bindings-go/v3"
)

func main() {
	slimOpts := slimconfig.RegisterFlags(flag.CommandLine)
	agentName := flag.String("agent-name", "agntcy/demo/echo_agent", "SLIM name of the target agent")
	text := flag.String("text", "hello", "Text message to send to the echo agent")
	version := flag.String("a2a-version", "v1", "A2A protocol version to use: v0 or v1")
	flag.Parse()

	if *version != "v0" && *version != "v1" {
		slog.Error("invalid --a2a-version; must be v0 or v1", "value", *version)
		os.Exit(1)
	}

	slog.Info("starting factory-client", "endpoint", slimOpts.Endpoint, "identity", slimOpts.Identity, "a2a-version", *version)

	if err := run(slimOpts, *agentName, *text, *version); err != nil {
		slog.Error("client error", "err", err)
		os.Exit(1)
	}
}

func run(opts *slimconfig.Options, agentName, text, version string) error {
	// Initialise the SLIM runtime.
	slim_bindings.InitializeWithDefaults()
	svc := slim_bindings.GetGlobalService()

	// Create the client's own SLIM identity.
	localName := slim_bindings.NewName("agntcy", "demo", "factory_client")
	// The identity type (shared secret, JWT or SPIRE) comes from --identity;
	// every member of a session needs a compatible one.
	app, err := opts.CreateApp(svc, localName)
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}

	// Connect to the SLIM node (TLS and node auth come from --tls / --node-auth).
	connID, err := opts.Connect(svc)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	// Subscribe so this app can receive replies.
	if err := app.Subscribe(localName, &connID); err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}

	// Build the a2a-go client factory with SLIM RPC as the sole transport.
	// WithDefaultsDisabled suppresses the built-in JSON-RPC and REST transports.
	// Select the v0 or v1 transport depending on the target agent's protocol version.
	var (
		factoryOpt a2aclient.FactoryOption
		agentIface *a2a.AgentInterface
	)
	if version == "v0" {
		factoryOpt = a2aslimrpcv0.WithSLIMRPCTransport(app, &connID)
		agentIface = &a2a.AgentInterface{
			URL:             agentName,
			ProtocolBinding: a2aslimrpcv0.SLIMProtocol,
			ProtocolVersion: "0.3",
		}
	} else {
		factoryOpt = a2aslimrpcv1.WithSLIMRPCTransport(app, &connID)
		agentIface = a2a.NewAgentInterface(agentName, a2aslimrpcv1.SLIMProtocol)
	}

	factory := a2aclient.NewFactory(
		a2aclient.WithDefaultsDisabled(),
		factoryOpt,
	)

	// Construct an agent card with a SLIM RPC interface pointing to the agent.
	// WithSLIMRPCTransport calls slim_bindings.NameFromString on iface.URL to
	// derive the remote slim_bindings.Name when the channel is created.
	card := &a2a.AgentCard{
		SupportedInterfaces: []*a2a.AgentInterface{agentIface},
	}

	// Create the A2A client from the card.
	client, err := factory.CreateFromCard(context.Background(), card)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	defer client.Destroy() //nolint:errcheck

	req := &a2a.SendMessageRequest{
		Message: &a2a.Message{
			ID:   a2a.NewMessageID(),
			Role: a2a.MessageRoleUser,
			Parts: a2a.ContentParts{
				a2a.NewTextPart(text),
			},
		},
	}

	slog.Info("sending message", "text", text)
	result, err := client.SendMessage(context.Background(), req)
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	fmt.Printf("> %s\n", text)
	fmt.Println(extractResult(result))
	return nil
}

// extractResult returns a human-readable string from a SendMessageResult.
func extractResult(result a2a.SendMessageResult) string {
	switch r := result.(type) {
	case *a2a.Message:
		return extractText(r)
	case *a2a.Task:
		for _, artifact := range r.Artifacts {
			for _, part := range artifact.Parts {
				if text, ok := part.Content.(a2a.Text); ok {
					return string(text)
				}
			}
		}
		return fmt.Sprintf("(task %s in state %s)", r.ID, r.Status.State)
	default:
		return fmt.Sprintf("(unexpected result type %T)", result)
	}
}

// extractText returns the concatenated text of all text parts in msg.
func extractText(msg *a2a.Message) string {
	if msg == nil {
		return ""
	}
	out := ""
	for _, part := range msg.Parts {
		if text, ok := part.Content.(a2a.Text); ok {
			out += string(text)
		}
	}
	return out
}
