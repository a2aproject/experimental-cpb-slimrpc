// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

/**
 * Combined view of the `@agntcy/slim-bindings` 3.x API.
 *
 * The bindings span two UniFFI namespaces: the core `slim_bindings` one
 * (`Name`, `Service`, `App`, ...) and `slim_rpc` (`Channel`, `Server`,
 * `RpcError`, the handler interfaces, ...). Since bindings 3.5.0 the package
 * root exports both, values and types, so under `Bundler` resolution (this
 * repo's) `export * from '@agntcy/slim-bindings'` alone is the whole surface.
 *
 * The rest of this module is for consumers of the emitted declarations on
 * `node16`/`nodenext` resolution. The package's root declaration file
 * re-exports its namespaces through extensionless relative paths, which that
 * resolution rejects, so nothing it re-exports is visible there. The
 * `export type *` lines reach both namespaces' types through their declaration
 * files directly, and the slimrpc values are restated below so that
 * `slim.Server`, `slim.Channel`, ... stay usable as values. Once the bindings'
 * root declaration file uses `.js` specifiers, this module can collapse to a
 * plain `export * from '@agntcy/slim-bindings'`.
 */
import * as slim from '@agntcy/slim-bindings';
import type * as slimRpc from '@agntcy/slim-bindings/types/slim_rpc.js';

/** Both namespaces, values and types, from the package root. */
export * from '@agntcy/slim-bindings';
/**
 * The core namespace, types only, from its own declaration file (for
 * `node16`/`nodenext` consumers; see above). It resolves to the same
 * declarations as the root re-export, so this adds no ambiguity.
 */
export type * from '@agntcy/slim-bindings/types/slim_bindings.js';
/** The `slim_rpc` namespace, types only, likewise. */
export type * from '@agntcy/slim-bindings/types/slim_rpc.js';

// The slimrpc values, restated for `node16`/`nodenext` consumers. Each name
// carries both a value and a type meaning, and a local value export shadows
// the `export type *` above for that name, so both sides are re-stated. The
// value annotations are `typeof` queries against the `slim_rpc` declaration
// file rather than inferred types, so that declaration emit names them through
// a path those consumers can resolve (and never through the runtime's internal
// `@ubjs/core` symbols). The values come from the root's named exports, so a
// drift between the root and the declaration file fails to typecheck here.
export const BidiStreamHandler: typeof slimRpc.BidiStreamHandler =
  slim.BidiStreamHandler;
export type BidiStreamHandler = slimRpc.BidiStreamHandler;

export const Channel: typeof slimRpc.Channel = slim.Channel;
export type Channel = slimRpc.Channel;

export const Context: typeof slimRpc.Context = slim.Context;
export type Context = slimRpc.Context;

export const MulticastBidiStreamHandler: typeof slimRpc.MulticastBidiStreamHandler =
  slim.MulticastBidiStreamHandler;
export type MulticastBidiStreamHandler = slimRpc.MulticastBidiStreamHandler;

export const MulticastResponseReader: typeof slimRpc.MulticastResponseReader =
  slim.MulticastResponseReader;
export type MulticastResponseReader = slimRpc.MulticastResponseReader;

export const MulticastStreamMessage: typeof slimRpc.MulticastStreamMessage =
  slim.MulticastStreamMessage;
export type MulticastStreamMessage = slimRpc.MulticastStreamMessage;

export const MulticastStreamMessage_Tags: typeof slimRpc.MulticastStreamMessage_Tags =
  slim.MulticastStreamMessage_Tags;
export type MulticastStreamMessage_Tags = slimRpc.MulticastStreamMessage_Tags;

export const RequestStream: typeof slimRpc.RequestStream = slim.RequestStream;
export type RequestStream = slimRpc.RequestStream;

export const RequestStreamWriter: typeof slimRpc.RequestStreamWriter =
  slim.RequestStreamWriter;
export type RequestStreamWriter = slimRpc.RequestStreamWriter;

export const ResponseSink: typeof slimRpc.ResponseSink = slim.ResponseSink;
export type ResponseSink = slimRpc.ResponseSink;

export const ResponseStreamReader: typeof slimRpc.ResponseStreamReader =
  slim.ResponseStreamReader;
export type ResponseStreamReader = slimRpc.ResponseStreamReader;

export const RpcCode: typeof slimRpc.RpcCode = slim.RpcCode;
export type RpcCode = slimRpc.RpcCode;

export const RpcError: typeof slimRpc.RpcError = slim.RpcError;
export type RpcError = slimRpc.RpcError;

export const RpcError_Tags: typeof slimRpc.RpcError_Tags = slim.RpcError_Tags;
export type RpcError_Tags = slimRpc.RpcError_Tags;

export const RpcMessageContext: typeof slimRpc.RpcMessageContext =
  slim.RpcMessageContext;
export type RpcMessageContext = slimRpc.RpcMessageContext;

export const RpcMulticastItem: typeof slimRpc.RpcMulticastItem = slim.RpcMulticastItem;
export type RpcMulticastItem = slimRpc.RpcMulticastItem;

export const Server: typeof slimRpc.Server = slim.Server;
export type Server = slimRpc.Server;

export const StreamMessage: typeof slimRpc.StreamMessage = slim.StreamMessage;
export type StreamMessage = slimRpc.StreamMessage;

export const StreamMessage_Tags: typeof slimRpc.StreamMessage_Tags =
  slim.StreamMessage_Tags;
export type StreamMessage_Tags = slimRpc.StreamMessage_Tags;

export const StreamStreamHandlerImpl: typeof slimRpc.StreamStreamHandlerImpl =
  slim.StreamStreamHandlerImpl;
export type StreamStreamHandlerImpl = slimRpc.StreamStreamHandlerImpl;

export const StreamUnaryHandlerImpl: typeof slimRpc.StreamUnaryHandlerImpl =
  slim.StreamUnaryHandlerImpl;
export type StreamUnaryHandlerImpl = slimRpc.StreamUnaryHandlerImpl;

export const UnaryStreamHandlerImpl: typeof slimRpc.UnaryStreamHandlerImpl =
  slim.UnaryStreamHandlerImpl;
export type UnaryStreamHandlerImpl = slimRpc.UnaryStreamHandlerImpl;

export const UnaryUnaryHandlerImpl: typeof slimRpc.UnaryUnaryHandlerImpl =
  slim.UnaryUnaryHandlerImpl;
export type UnaryUnaryHandlerImpl = slimRpc.UnaryUnaryHandlerImpl;
