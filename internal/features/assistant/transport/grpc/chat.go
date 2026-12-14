package assistant_transport_grpc

import (
	"practice/internal/core/domain"
	core_transport_grpc "practice/internal/core/transport/grpc"
	v1 "practice/pkg/pb/v1"

	"google.golang.org/grpc"
)

func (g *AssistantGRPC) Chat(req *v1.ChatRequest, stream grpc.ServerStreamingServer[v1.ChatEvent]) error {
	ctx := stream.Context()

	err := g.assistantService.Chat(ctx, req.GetSessionId(), req.GetPrompt(), func(event domain.StreamEvent) error {
		return stream.Send(&v1.ChatEvent{
			Type: string(event.Type),
			Text: event.Text,
			Tool: event.Tool,
			Args: event.Args,
		})
	})
	if err != nil {
		return core_transport_grpc.ErrorResponse(err, "failed to chat")
	}
	return nil
}
