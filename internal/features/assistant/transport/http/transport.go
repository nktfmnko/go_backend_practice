package assistant_transport_http

import (
	"context"
	"net/http"
	"practice/internal/core/domain"
	core_http_server "practice/internal/core/transport/http/server"
)

type AssistantHTTPHandler struct {
	assistantService AssistantService
}

func NewAssistantHTTPHandler(assistantService AssistantService) *AssistantHTTPHandler {
	return &AssistantHTTPHandler{assistantService: assistantService}
}

type AssistantService interface {
	Chat(ctx context.Context, sessionID, prompt string, onEvent func(event domain.StreamEvent) error) error
}

func (h *AssistantHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/chat",
			Handler: h.Chat,
		},
	}
}
