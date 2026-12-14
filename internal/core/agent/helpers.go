package agent

import (
	"strings"

	"github.com/OpenRouterTeam/go-sdk/models/components"
	"github.com/OpenRouterTeam/go-sdk/optionalnullable"
)

type toolCall struct {
	id   string
	name string
	args string
}
type toolCallBuilder struct {
	id   strings.Builder
	name strings.Builder
	args strings.Builder
}

func (b *toolCallBuilder) build() toolCall {
	return toolCall{
		id:   b.id.String(),
		name: b.name.String(),
		args: b.args.String(),
	}
}

func newAssistantMessage(text string, toolCalls []components.ChatToolCall) components.ChatMessages {
	msg := components.ChatAssistantMessage{
		Role:      components.ChatAssistantMessageRoleAssistant,
		ToolCalls: toolCalls,
	}
	if text != "" || len(toolCalls) == 0 {
		msg.Content = optionalnullable.From(new(components.CreateChatAssistantMessageContentStr(text)))
	}
	return components.CreateChatMessagesAssistant(msg)
}

func newToolMessage(callID, output string) components.ChatMessages {
	return components.CreateChatMessagesTool(
		components.ChatToolMessage{
			Role:       components.ChatToolMessageRoleTool,
			ToolCallID: callID,
			Content:    components.CreateChatToolMessageContentStr(output),
		},
	)
}
