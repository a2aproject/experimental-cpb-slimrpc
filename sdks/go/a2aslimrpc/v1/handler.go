// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package a2aslimrpc

import (
	"context"

	a2a "github.com/a2aproject/a2a-go/v2/a2a"
	a2agopb "github.com/a2aproject/a2a-go/v2/a2apb/v1"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
	slim_rpc "github.com/agntcy/slim-bindings-go/v3/slim_rpc"
	"google.golang.org/protobuf/types/known/emptypb"

	ourpb "github.com/a2aproject/experimental-cpb-slimrpc/sdks/go/a2apb/v1"
	"github.com/a2aproject/experimental-cpb-slimrpc/sdks/go/internal/caller"
)

// Handler implements ourpb.A2AServiceServer by delegating to an a2asrv.RequestHandler.
type Handler struct {
	ourpb.UnimplementedA2AServiceServer
	handler a2asrv.RequestHandler
	conv    converter
}

// NewHandler creates a new SLIM server handler wrapping the given RequestHandler.
func NewHandler(handler a2asrv.RequestHandler, opts ...HandlerOption) *Handler {
	h := &Handler{handler: handler, conv: defaultConverter{}}
	for _, o := range opts {
		o(h)
	}
	return h
}

// RegisterWith registers the A2A service with a SLIM server.
//
// Every request is handled with a context that carries the verified identity
// of the caller, which the A2A executor reads with [CallerFromContext].
func (h *Handler) RegisterWith(s slim_rpc.ServerInterface) {
	ourpb.RegisterA2AServiceServer(caller.Server{
		ServerInterface: s,
		Unary: map[string]slim_rpc.UnaryUnaryHandler{
			"SendMessage":                      caller.Unary(h.SendMessage),
			"GetTask":                          caller.Unary(h.GetTask),
			"ListTasks":                        caller.Unary(h.ListTasks),
			"CancelTask":                       caller.Unary(h.CancelTask),
			"CreateTaskPushNotificationConfig": caller.Unary(h.CreateTaskPushNotificationConfig),
			"GetTaskPushNotificationConfig":    caller.Unary(h.GetTaskPushNotificationConfig),
			"ListTaskPushNotificationConfigs":  caller.Unary(h.ListTaskPushNotificationConfigs),
			"GetExtendedAgentCard":             caller.Unary(h.GetExtendedAgentCard),
			"DeleteTaskPushNotificationConfig": caller.Unary(h.DeleteTaskPushNotificationConfig),
		},
		Stream: map[string]slim_rpc.UnaryStreamHandler{
			"SendStreamingMessage": caller.UnaryStream(h.SendStreamingMessage),
			"SubscribeToTask":      caller.UnaryStream(h.SubscribeToTask),
		},
	}, h)
}

// SendMessage implements [ourpb.A2AServiceServer] — receives a message and returns a non-streaming response.
func (h *Handler) SendMessage(
	ctx context.Context, req *a2agopb.SendMessageRequest,
) (*a2agopb.SendMessageResponse, error) {
	params, err := h.conv.FromProtoSendMessageRequest(req)
	if err != nil {
		return nil, err
	}
	result, err := h.handler.SendMessage(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoSendMessageResponse(result)
}

// SendStreamingMessage implements [ourpb.A2AServiceServer] — sends a message and streams events back to the caller.
func (h *Handler) SendStreamingMessage(
	ctx context.Context,
	req *a2agopb.SendMessageRequest,
	stream slim_rpc.ServerStream[*a2agopb.StreamResponse],
) error {
	params, err := h.conv.FromProtoSendMessageRequest(req)
	if err != nil {
		return err
	}
	for event, err := range h.handler.SendStreamingMessage(ctx, params) {
		if err != nil {
			return err
		}
		pbEvt, err := h.conv.ToProtoStreamResponse(event)
		if err != nil {
			return err
		}
		if err := stream.Send(pbEvt); err != nil {
			return err
		}
	}
	return nil
}

// GetTask implements [ourpb.A2AServiceServer] — retrieves a task by ID.
func (h *Handler) GetTask(ctx context.Context, req *a2agopb.GetTaskRequest) (*a2agopb.Task, error) {
	params, err := h.conv.FromProtoGetTaskRequest(req)
	if err != nil {
		return nil, err
	}
	task, err := h.handler.GetTask(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoTask(task)
}

// ListTasks implements [ourpb.A2AServiceServer] — lists tasks matching the request filters.
func (h *Handler) ListTasks(
	ctx context.Context, req *a2agopb.ListTasksRequest,
) (*a2agopb.ListTasksResponse, error) {
	params, err := h.conv.FromProtoListTasksRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := h.handler.ListTasks(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoListTasksResponse(resp)
}

// CancelTask implements [ourpb.A2AServiceServer] — requests cancellation of a task.
func (h *Handler) CancelTask(
	ctx context.Context, req *a2agopb.CancelTaskRequest,
) (*a2agopb.Task, error) {
	params, err := h.conv.FromProtoCancelTaskRequest(req)
	if err != nil {
		return nil, err
	}
	task, err := h.handler.CancelTask(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoTask(task)
}

// SubscribeToTask implements [ourpb.A2AServiceServer] — (re)subscribes to a task's event stream.
func (h *Handler) SubscribeToTask(
	ctx context.Context,
	req *a2agopb.SubscribeToTaskRequest,
	stream slim_rpc.ServerStream[*a2agopb.StreamResponse],
) error {
	params, err := h.conv.FromProtoSubscribeToTaskRequest(req)
	if err != nil {
		return err
	}
	for event, err := range h.handler.SubscribeToTask(ctx, params) {
		if err != nil {
			return err
		}
		pbEvt, err := h.conv.ToProtoStreamResponse(event)
		if err != nil {
			return err
		}
		if err := stream.Send(pbEvt); err != nil {
			return err
		}
	}
	return nil
}

// CreateTaskPushNotificationConfig implements [ourpb.A2AServiceServer] — creates a push notification config.
func (h *Handler) CreateTaskPushNotificationConfig(
	ctx context.Context,
	req *a2agopb.TaskPushNotificationConfig,
) (*a2agopb.TaskPushNotificationConfig, error) {
	params, err := h.conv.FromProtoCreateTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	result, err := h.handler.CreateTaskPushConfig(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoTaskPushConfig(result)
}

// GetTaskPushNotificationConfig implements [ourpb.A2AServiceServer] — retrieves a push notification config.
func (h *Handler) GetTaskPushNotificationConfig(
	ctx context.Context,
	req *a2agopb.GetTaskPushNotificationConfigRequest,
) (*a2agopb.TaskPushNotificationConfig, error) {
	params, err := h.conv.FromProtoGetTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	result, err := h.handler.GetTaskPushConfig(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoTaskPushConfig(result)
}

// ListTaskPushNotificationConfigs implements [ourpb.A2AServiceServer] — lists push notification configs for a task.
func (h *Handler) ListTaskPushNotificationConfigs(
	ctx context.Context,
	req *a2agopb.ListTaskPushNotificationConfigsRequest,
) (*a2agopb.ListTaskPushNotificationConfigsResponse, error) {
	params, err := h.conv.FromProtoListTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	configs, err := h.handler.ListTaskPushConfigs(ctx, params)
	if err != nil {
		return nil, err
	}
	resp := &a2a.ListTaskPushConfigResponse{Configs: configs}
	return h.conv.ToProtoListTaskPushConfigResponse(resp)
}

// GetExtendedAgentCard implements [ourpb.A2AServiceServer] — retrieves the agent's extended card.
func (h *Handler) GetExtendedAgentCard(
	ctx context.Context, req *a2agopb.GetExtendedAgentCardRequest,
) (*a2agopb.AgentCard, error) {
	params, err := h.conv.FromProtoGetExtendedAgentCardRequest(req)
	if err != nil {
		return nil, err
	}
	card, err := h.handler.GetExtendedAgentCard(ctx, params)
	if err != nil {
		return nil, err
	}
	return h.conv.ToProtoAgentCard(card)
}

// DeleteTaskPushNotificationConfig implements [ourpb.A2AServiceServer] — deletes a push notification config.
func (h *Handler) DeleteTaskPushNotificationConfig(
	ctx context.Context,
	req *a2agopb.DeleteTaskPushNotificationConfigRequest,
) (*emptypb.Empty, error) {
	params, err := h.conv.FromProtoDeleteTaskPushConfigRequest(req)
	if err != nil {
		return nil, err
	}
	if err := h.handler.DeleteTaskPushConfig(ctx, params); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
