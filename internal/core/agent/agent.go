package agent

import (
	"context"
	"fmt"
	"practice/internal/core/agent/client"
	"practice/internal/core/domain"
	"slices"
	"strings"

	"github.com/OpenRouterTeam/go-sdk/models/components"
	"github.com/OpenRouterTeam/go-sdk/optionalnullable"
)

type Agent struct {
	client   *client.ModelClient
	model    string
	tools    []components.ChatFunctionTool
	handlers map[string]domain.ToolHandler
	maxSteps int
}

func New(client *client.ModelClient, model string, maxSteps int) *Agent {
	return &Agent{
		client:   client,
		model:    model,
		handlers: make(map[string]domain.ToolHandler),
		maxSteps: maxSteps,
	}
}

func (a *Agent) RegisterTool(tools ...domain.Tool) error {
	for _, tool := range tools {
		if _, exists := a.handlers[tool.Name]; exists {
			return fmt.Errorf("tool %q already registered", tool.Name)
		}
		newTool := components.CreateChatFunctionToolChatFunctionToolFunction(
			components.ChatFunctionToolFunction{
				Type: "function",
				Function: components.ChatFunctionToolFunctionFunction{
					Name:        tool.Name,
					Description: new(tool.Description),
					Parameters:  tool.Params,
				},
			},
		)

		a.tools = append(a.tools, newTool)
		a.handlers[tool.Name] = tool.Handler
	}
	return nil
}

func (a *Agent) streamCompletion(ctx context.Context, messages []components.ChatMessages, sessionID string, onEvent func(event domain.StreamEvent) error) (string, []toolCall, error) {
	req := components.ChatRequest{
		Model:       new(a.model),
		Stream:      new(true),
		Tools:       a.tools,
		Messages:    messages,
		SessionID:   new(sessionID),
		Temperature: optionalnullable.From(new(0.3)),
	}

	res, err := a.client.Client.Chat.Send(ctx, req, nil)
	if err != nil {
		return "", nil, fmt.Errorf("request failed: %w", err)
	}
	if res == nil || res.EventStream == nil {
		return "", nil, fmt.Errorf("expected streaming response")
	}

	stream := res.EventStream
	defer stream.Close()

	var assistantText strings.Builder
	callsMap := make(map[int64]*toolCallBuilder)

	for stream.Next() {
		chunk := stream.Value()
		if chunk == nil {
			continue
		}
		for _, choice := range chunk.Data.Choices {
			if text, ok := choice.Delta.Content.Get(); ok && text != nil && *text != "" {
				assistantText.WriteString(*text)
				if err := onEvent(domain.StreamEvent{
					Type: domain.EventToken,
					Text: *text,
				}); err != nil {
					return "", nil, err
				}
			}
			for _, tc := range choice.Delta.ToolCalls {
				b, exists := callsMap[tc.Index]
				if !exists {
					b = &toolCallBuilder{}
					callsMap[tc.Index] = b
				}
				if tc.ID != nil {
					b.id.WriteString(*tc.ID)
				}
				if tc.Function != nil {
					if tc.Function.Name != nil {
						b.name.WriteString(*tc.Function.Name)
					}
					if tc.Function.Arguments != nil {
						b.args.WriteString(*tc.Function.Arguments)
					}
				}
			}
		}
	}

	if err := stream.Err(); err != nil {
		return "", nil, fmt.Errorf("stream error: %w", err)
	}

	return assistantText.String(), collectSortedCalls(callsMap), nil
}

func (a *Agent) processToolCalls(ctx context.Context, calls []toolCall, onEvent func(event domain.StreamEvent) error) ([]components.ChatToolCall, []components.ChatMessages, error) {
	assistantToolCalls := make([]components.ChatToolCall, 0, len(calls))
	toolResultMessages := make([]components.ChatMessages, 0, len(calls))

	for _, c := range calls {
		assistantToolCalls = append(assistantToolCalls, components.ChatToolCall{
			ID:   c.id,
			Type: components.ChatToolCallTypeFunction,
			Function: components.ChatToolCallFunction{
				Name:      c.name,
				Arguments: c.args,
			},
		})

		output, err := a.executeTool(ctx, c, onEvent)
		if err != nil {
			return nil, nil, err
		}
		toolResultMessages = append(toolResultMessages, newToolMessage(c.id, output))
	}

	return assistantToolCalls, toolResultMessages, nil
}

func (a *Agent) executeTool(ctx context.Context, call toolCall, onEvent func(event domain.StreamEvent) error) (string, error) {
	if err := onEvent(domain.StreamEvent{
		Type: domain.EventToolStart,
		Tool: call.name,
		Args: call.args,
	}); err != nil {
		return "", err
	}

	var output string
	handler, ok := a.handlers[call.name]
	if !ok {
		output = fmt.Sprintf(`{"error": "unknown tool %q"}`, call.name)
	} else {
		resStr, err := handler(ctx, call.args)
		if err != nil {
			output = fmt.Sprintf(`{"error": %q}`, err.Error())
		} else {
			output = resStr
		}
	}

	if err := onEvent(domain.StreamEvent{
		Type: domain.EventToolEnd,
		Tool: call.name,
	}); err != nil {
		return "", err
	}

	return output, nil
}

func collectSortedCalls(callsMap map[int64]*toolCallBuilder) []toolCall {
	if len(callsMap) == 0 {
		return nil
	}

	indices := make([]int64, 0, len(callsMap))
	for idx := range callsMap {
		indices = append(indices, idx)
	}
	slices.Sort(indices)

	calls := make([]toolCall, 0, len(indices))
	for _, idx := range indices {
		calls = append(calls, callsMap[idx].build())
	}
	return calls
}

func (a *Agent) Run(ctx context.Context, messages []components.ChatMessages, sessionID string, onEvent func(event domain.StreamEvent) error) ([]components.ChatMessages, error) {
	if onEvent == nil {
		onEvent = func(domain.StreamEvent) error { return nil }
	}

	for step := 1; step <= a.maxSteps; step++ {
		text, calls, err := a.streamCompletion(ctx, messages, sessionID, onEvent)
		if err != nil {
			return messages, fmt.Errorf("step %d: %w", step, err)
		}

		if len(calls) == 0 {
			messages = append(messages, newAssistantMessage(text, nil))
			if err := onEvent(domain.StreamEvent{Type: domain.EventDone}); err != nil {
				return messages, err
			}
			return messages, nil
		}

		assistantCalls, toolResults, err := a.processToolCalls(ctx, calls, onEvent)
		if err != nil {
			return messages, fmt.Errorf("step %d: %w", step, err)
		}
		messages = append(messages, newAssistantMessage(text, assistantCalls))
		messages = append(messages, toolResults...)
	}

	return messages, fmt.Errorf("agent exceeded max steps (%d)", a.maxSteps)
}
