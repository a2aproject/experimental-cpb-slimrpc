// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

/**
 * End-to-end proof: an A2A message round-trips over SLIM. Stands up an
 * in-process SLIM node, an echo agent served through {@link SRPCHandler}, and a
 * client built with {@link createSlimClient}, then asserts the echoed reply.
 * A second "ticker" agent streams for a long time, to check that a client
 * leaving a stream early cancels the call on the server.
 *
 * The server and client apps share a single broker connection here because
 * everything runs in one process on the global SLIM service; separate processes
 * (as in the example) each connect independently via `setupSlimClient`.
 */
import { randomUUID } from 'node:crypto';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import {
  Name,
  newInsecureClientConfig,
  Server,
  type AppLike,
  type ServerLike,
} from '../src/slimBindings.js';
import {
  AgentCard,
  SendMessageRequest,
  StreamResponse,
  type Message,
} from '@a2a-js/sdk';
import {
  DefaultRequestHandler,
  InMemoryTaskStore,
  type A2ARequestHandler,
} from '@a2a-js/sdk/server';
import {
  createSlimClient,
  initializeSlim,
  registerSlimA2AHandler,
  SRPCHandler,
  startSlimBroker,
} from '../src/index.js';
import { EchoAgentExecutor } from '../examples/echo-agent/echoAgentExecutor.js';

const PORT = 46411;
const SLIM_URL = `http://127.0.0.1:${PORT}`;
const AGENT = 'echo_agent';
const REMOTE = `agntcy/demo/${AGENT}`;
const SECRET = 'e2e-test-secret-e2e-test-secret-0123456';

const sleep = (ms: number): Promise<void> =>
  new Promise((resolve) => setTimeout(resolve, ms));

const agentCard = AgentCard.fromJSON({
  name: 'Echo Agent',
  description: 'Echoes back the received message over SLIM.',
  version: '1.0.0',
  capabilities: { streaming: true },
  supportedInterfaces: [
    { url: REMOTE, protocolBinding: 'slimrpc', protocolVersion: '1.0' },
  ],
  defaultInputModes: ['text/plain'],
  defaultOutputModes: ['text/plain'],
  skills: [{ id: 'echo', name: 'Echo', description: 'Echoes text.', tags: ['echo'] }],
});

const TICKER = 'ticker_agent';
const TICKS = 200;
const TICK_MS = 50;

const tickerCard = AgentCard.fromJSON({
  ...(AgentCard.toJSON(agentCard) as object),
  name: 'Ticker Agent',
  supportedInterfaces: [
    {
      url: `agntcy/demo/${TICKER}`,
      protocolBinding: 'slimrpc',
      protocolVersion: '1.0',
    },
  ],
});

/** Server-side state of the ticker's stream, read by the cancellation test. */
const ticker = {
  sent: 0,
  closed: undefined as Promise<void> | undefined,
};

/**
 * A request handler whose `sendMessageStream` yields {@link TICKS} messages,
 * one every {@link TICK_MS} ms, and records in {@link ticker} how many it sent
 * and when the generator was torn down. Everything else is a real handler.
 */
function tickerHandler(): A2ARequestHandler {
  const inner = new DefaultRequestHandler(
    tickerCard,
    new InMemoryTaskStore(),
    new EchoAgentExecutor(),
  );
  let markClosed!: () => void;
  ticker.closed = new Promise((resolve) => (markClosed = resolve));
  return new Proxy(inner, {
    get(target, prop, receiver) {
      if (prop !== 'sendMessageStream') return Reflect.get(target, prop, receiver);
      return async function* (): AsyncGenerator<StreamResponse, void, undefined> {
        try {
          for (let i = 0; i < TICKS; i++) {
            yield StreamResponse.fromJSON({
              message: {
                messageId: randomUUID(),
                role: 'ROLE_AGENT',
                parts: [{ text: `tick ${i}` }],
              },
            });
            ticker.sent++;
            await sleep(TICK_MS);
          }
        } finally {
          markClosed();
        }
      };
    },
  });
}

let server: ServerLike;
let tickerServer: ServerLike;
let clientApp: AppLike;
let clientConnId: bigint;

function makeRequest(text: string): SendMessageRequest {
  return SendMessageRequest.fromJSON({
    message: { messageId: randomUUID(), role: 'ROLE_USER', parts: [{ text }] },
  });
}

beforeAll(async () => {
  startSlimBroker(`127.0.0.1:${PORT}`);
  await sleep(300);

  const service = initializeSlim();
  // A single connection shared by both in-process apps.
  clientConnId = BigInt(await service.connectAsync(newInsecureClientConfig(SLIM_URL)));

  // Server app + slimrpc service.
  const serverName = new Name('agntcy', 'demo', AGENT);
  const serverApp = service.createAppWithSecret(serverName, SECRET);
  await serverApp.subscribeAsync(serverName, clientConnId);
  const requestHandler = new DefaultRequestHandler(
    agentCard,
    new InMemoryTaskStore(),
    new EchoAgentExecutor(),
  );
  server = Server.newWithConnection(serverApp, serverName, clientConnId);
  registerSlimA2AHandler(server, new SRPCHandler(agentCard, requestHandler));
  server.serveAsync().catch((err) => console.error('serve error', err));

  // Ticker app + slimrpc service.
  const tickerName = new Name('agntcy', 'demo', TICKER);
  const tickerApp = service.createAppWithSecret(tickerName, SECRET);
  await tickerApp.subscribeAsync(tickerName, clientConnId);
  tickerServer = Server.newWithConnection(tickerApp, tickerName, clientConnId);
  registerSlimA2AHandler(tickerServer, new SRPCHandler(tickerCard, tickerHandler()));
  tickerServer.serveAsync().catch((err) => console.error('serve error', err));

  // Client app on the same connection.
  const clientName = new Name('agntcy', 'demo', 'client');
  clientApp = service.createAppWithSecret(clientName, SECRET);
  await clientApp.subscribeAsync(clientName, clientConnId);

  await sleep(300);
}, 30_000);

afterAll(async () => {
  for (const s of [server, tickerServer]) {
    try {
      await s?.shutdownAsync();
    } catch {
      // ignore shutdown races
    }
  }
});

describe('echo agent over SLIM', () => {
  it('round-trips a non-streaming sendMessage', async () => {
    const client = await createSlimClient(clientApp, clientConnId, agentCard);

    const result = await client.sendMessage(makeRequest('hello over slim'));

    expect('parts' in result).toBe(true);
    const part = (result as Message).parts[0];
    expect(part?.content?.$case).toBe('text');
    expect(part?.content?.$case === 'text' ? part.content.value : null).toBe(
      'hello over slim',
    );
  }, 30_000);

  it('round-trips a streaming sendMessageStream', async () => {
    const client = await createSlimClient(clientApp, clientConnId, agentCard);

    const events: StreamResponse[] = [];
    for await (const event of client.sendMessageStream(makeRequest('streamed hi'))) {
      events.push(event);
    }

    expect(events.length).toBeGreaterThan(0);
    const texts = events
      .map((e) => (e.payload?.$case === 'message' ? e.payload.value : undefined))
      .filter((m): m is Message => m !== undefined)
      .flatMap((m) => m.parts)
      .map((p) => (p.content?.$case === 'text' ? p.content.value : ''));
    expect(texts).toContain('streamed hi');
  }, 30_000);

  it('cancels the call on the server when the client leaves a stream early', async () => {
    const client = await createSlimClient(clientApp, clientConnId, tickerCard);

    let received = 0;
    for await (const _event of client.sendMessageStream(makeRequest('tick'))) {
      received++;
      break;
    }
    expect(received).toBe(1);

    // Left running, the server would take TICKS * TICK_MS (10 s) to finish.
    // Cancelled, it stops within a tick or two; before slimrpc stream
    // cancellation it kept sending until something else closed the call.
    const closed = await Promise.race([
      ticker.closed!.then(() => true),
      sleep(3_000).then(() => false),
    ]);
    expect(closed).toBe(true);
    expect(ticker.sent).toBeLessThanOrEqual(10);
  }, 30_000);
});
