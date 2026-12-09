// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package a2aslimrpc

import (
	"context"
	"fmt"
	"iter"

	a2a "github.com/a2aproject/a2a-go/v2/a2a"
	a2agoClient "github.com/a2aproject/a2a-go/v2/a2aclient"
	slim_bindings "github.com/agntcy/slim-bindings-go/v3"
	slim_rpc "github.com/agntcy/slim-bindings-go/v3/slim_rpc"

	ourpb "github.com/a2aproject/experimental-cpb-slimrpc/libs/go/a2apb/v1"
)

// SLIMProtocol is the transport protocol identifier for SLIM RPC.
const SLIMProtocol a2a.TransportProtocol = "slimrpc"

// Transport implements a2aclient.Transport over SLIM RPC.
type Transport struct {
	client  ourpb.A2AServiceClient
	channel *slim_rpc.Channel
	conv    converter
}

// Verify Transport implements a2aclient.Transport at compile time.
var _ a2agoClient.Transport = (*Transport)(nil)

// NewTransport creates a new SLIM transport wrapping the provided channel.
func NewTransport(channel *slim_rpc.Channel, opts ...TransportOption) *Transport {
	t := &Transport{
		client:  ourpb.NewA2AServiceClient(channel),
		channel: channel,
		conv:    defaultConverter{},
	}
	for _, o := range opts {
		o(t)
	}
	return t
}

// WithSLIMRPCTransport returns an [a2aclient.FactoryOption] that registers the
// SLIM RPC transport with the client factory for A2A protocol v1.0.
//
// app and connID are the pre-established SLIM app and connection — set these
// up with slim_bindings before calling [a2aclient.NewFactory]. The url
// supplied by the factory (iface.URL) is parsed into a [slim_bindings.Name]
// via [slim_bindings.NameFromString], so callers should use the SLIM agent
// name (e.g. "agntcy/demo/echo_agent") as the interface URL.
func WithSLIMRPCTransport(app *slim_bindings.App, connID *uint64) a2agoClient.FactoryOption {
	return a2agoClient.WithTransport(
		SLIMProtocol,
		a2agoClient.TransportFactoryFn(func(ctx context.Context, card *a2a.AgentCard, iface *a2a.AgentInterface) (a2agoClient.Transport, error) {
			remoteName, err := slim_bindings.NameFromString(iface.URL)
			if err != nil {
				return nil, fmt.Errorf("invalid SLIM agent name %q: %w", iface.URL, err)
			}
			channel := slim_rpc.ChannelNewWithConnection(app, remoteName, connID)
			return NewTransport(channel), nil
		}),
	)
}

// SendMessage implements [a2agoClient.Transport] — sends a message and returns a non-streaming response.
func (t *Transport) SendMessage(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.SendMessageRequest,
) (a2a.SendMessageResult, error) {
	pbReq, err := t.conv.ToProtoSendMessageRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.SendMessage(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoSendMessageResponse(resp)
}

// SendStreamingMessage implements [a2agoClient.Transport] — sends a message and returns a streaming event iterator.
func (t *Transport) SendStreamingMessage(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.SendMessageRequest,
) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		pbReq, err := t.conv.ToProtoSendMessageRequest(req)
		if err != nil {
			yield(nil, err)
			return
		}
		// The stream is tied to ctx: cancelling it on return ends the call when
		// the consumer stops early, instead of leaving it open until the
		// caller's ctx is done.
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stream, err := t.client.SendStreamingMessage(ctx, pbReq)
		if err != nil {
			yield(nil, err)
			return
		}
		for {
			resp, err := stream.Recv()
			if err != nil {
				yield(nil, err)
				return
			}
			if resp == nil {
				return
			}
			event, err := t.conv.FromProtoStreamResponse(resp)
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(event, nil) {
				return
			}
		}
	}
}

// GetTask implements [a2agoClient.Transport] — retrieves a task by ID.
func (t *Transport) GetTask(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.GetTaskRequest,
) (*a2a.Task, error) {
	pbReq, err := t.conv.ToProtoGetTaskRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.GetTask(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoTask(resp)
}

// ListTasks implements [a2agoClient.Transport] — lists tasks matching the request filters.
func (t *Transport) ListTasks(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.ListTasksRequest,
) (*a2a.ListTasksResponse, error) {
	pbReq, err := t.conv.ToProtoListTasksRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.ListTasks(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoListTasksResponse(resp)
}

// CancelTask implements [a2agoClient.Transport] — requests cancellation of a task.
func (t *Transport) CancelTask(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.CancelTaskRequest,
) (*a2a.Task, error) {
	pbReq, err := t.conv.ToProtoCancelTaskRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.CancelTask(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoTask(resp)
}

// SubscribeToTask implements [a2agoClient.Transport] — (re)subscribes to a task's event stream.
func (t *Transport) SubscribeToTask(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.SubscribeToTaskRequest,
) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		pbReq, err := t.conv.ToProtoSubscribeToTaskRequest(req)
		if err != nil {
			yield(nil, err)
			return
		}
		// The stream is tied to ctx: cancelling it on return ends the call when
		// the consumer stops early, instead of leaving it open until the
		// caller's ctx is done.
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stream, err := t.client.SubscribeToTask(ctx, pbReq)
		if err != nil {
			yield(nil, err)
			return
		}
		for {
			resp, err := stream.Recv()
			if err != nil {
				yield(nil, err)
				return
			}
			if resp == nil {
				return
			}
			event, err := t.conv.FromProtoStreamResponse(resp)
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(event, nil) {
				return
			}
		}
	}
}

// GetTaskPushConfig implements [a2agoClient.Transport] — retrieves a push notification config.
func (t *Transport) GetTaskPushConfig(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.GetTaskPushConfigRequest,
) (*a2a.TaskPushConfig, error) {
	pbReq, err := t.conv.ToProtoGetTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.GetTaskPushNotificationConfig(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoTaskPushConfig(resp)
}

// ListTaskPushConfigs implements [a2agoClient.Transport] — lists push notification configs for a task.
func (t *Transport) ListTaskPushConfigs(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.ListTaskPushConfigRequest,
) ([]*a2a.TaskPushConfig, error) {
	pbReq, err := t.conv.ToProtoListTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.ListTaskPushNotificationConfigs(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	domainResp, err := t.conv.FromProtoListTaskPushConfigResponse(resp)
	if err != nil {
		return nil, err
	}
	return domainResp.Configs, nil
}

// CreateTaskPushConfig implements [a2agoClient.Transport] — creates a push notification config.
func (t *Transport) CreateTaskPushConfig(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.CreateTaskPushConfigRequest,
) (*a2a.TaskPushConfig, error) {
	pbReq, err := t.conv.ToProtoCreateTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.CreateTaskPushNotificationConfig(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoTaskPushConfig(resp)
}

// DeleteTaskPushConfig implements [a2agoClient.Transport] — deletes a push notification config.
func (t *Transport) DeleteTaskPushConfig(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.DeleteTaskPushConfigRequest,
) error {
	pbReq, err := t.conv.ToProtoDeleteTaskPushConfigRequest(req)
	if err != nil {
		return err
	}
	_, err = t.client.DeleteTaskPushNotificationConfig(ctx, pbReq)
	return err
}

// GetExtendedAgentCard implements [a2agoClient.Transport] — retrieves the agent's extended card.
func (t *Transport) GetExtendedAgentCard(
	ctx context.Context, _ a2agoClient.ServiceParams, req *a2a.GetExtendedAgentCardRequest,
) (*a2a.AgentCard, error) {
	pbReq, err := t.conv.ToProtoGetExtendedAgentCardRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.client.GetExtendedAgentCard(ctx, pbReq)
	if err != nil {
		return nil, err
	}
	return t.conv.FromProtoAgentCard(resp)
}

// Destroy releases the underlying SLIM channel.
func (t *Transport) Destroy() error {
	t.channel.Destroy()
	return nil
}
