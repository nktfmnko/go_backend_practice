package assistant_transport_http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"practice/internal/core/domain"
	core_logger "practice/internal/core/logger"
	core_http_request "practice/internal/core/transport/http/request"
	core_http_response "practice/internal/core/transport/http/response"
)

type ChatRequest struct {
	Prompt    string `json:"prompt" validate:"required"`
	SessionID string `json:"session_id"`
}

func (h *AssistantHTTPHandler) Chat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHttpResponseHandler(logger, w)

	var request ChatRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	rc := http.NewResponseController(w)

	var streamStarted bool
	writeSSE := func(eventType domain.EventType, payload any) error {
		if !streamStarted {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")
			w.Header().Set("X-Accel-Buffering", "no")
			w.WriteHeader(http.StatusOK)
			streamStarted = true
		}

		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data); err != nil {
			return err
		}
		return rc.Flush()
	}

	err := h.assistantService.Chat(ctx, request.SessionID, request.Prompt, func(event domain.StreamEvent) error {
		return writeSSE(event.Type, event)
	})
	if err != nil {
		if !streamStarted {
			responseHandler.ErrorResponse(err, "failed to chat")
			return
		}
		if ctx.Err() != nil {
			return
		}
		_ = writeSSE(domain.EventError, map[string]string{"error": err.Error()})
	}
}
