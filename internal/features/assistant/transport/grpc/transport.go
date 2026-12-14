package assistant_transport_grpc

import (
	"context"
	"practice/internal/core/domain"
	v1 "practice/pkg/pb/v1"
)

type AssistantService interface {
	Chat(ctx context.Context, sessionID, prompt string, onEvent func(event domain.StreamEvent) error) error
}

type AssistantGRPC struct {
	assistantService AssistantService
	v1.UnimplementedAssistantServiceV1Server
}

func NewAssistantGRPC(service AssistantService) *AssistantGRPC {
	return &AssistantGRPC{assistantService: service}
}
