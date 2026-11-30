package service

import (
	"context"
	"fmt"
	"practice/internal/core/domain"
	core_error "practice/internal/core/errors"
	core_auth "practice/internal/core/transport/auth"

	"github.com/OpenRouterTeam/go-sdk/models/components"
)

type AgentRunner interface {
	Run(ctx context.Context, messages []components.ChatMessages, sessionID string, onEvent func(domain.StreamEvent) error) ([]components.ChatMessages, error)
}

type SessionRepository interface {
	Get(ctx context.Context, sessionID string) ([]components.ChatMessages, error)
	Save(ctx context.Context, sessionID string, messages []components.ChatMessages) error
}
type ChatService struct {
	agent        AgentRunner
	sessions     SessionRepository
	systemPrompt string
}

func NewChatService(agent AgentRunner, sessions SessionRepository, systemPrompt string) *ChatService {
	return &ChatService{
		agent:        agent,
		sessions:     sessions,
		systemPrompt: systemPrompt,
	}
}

func (s *ChatService) Chat(ctx context.Context, sessionID, prompt string, onEvent func(event domain.StreamEvent) error) error {
	claims, err := core_auth.MustUserFromContext(ctx)
	if err != nil {
		return fmt.Errorf("user unauthenticated: %w", err)
	}
	if !claims.IsAdmin {
		return fmt.Errorf("access only for admins: %v", core_error.ErrPermissionDenied)
	}

	var messages []components.ChatMessages
	messages = append(messages, components.CreateChatMessagesUser(
		components.ChatUserMessage{
			Role:    components.ChatUserMessageRoleUser,
			Content: components.CreateChatUserMessageContentStr(prompt),
		},
	))
	updatedMessages, err := s.agent.Run(ctx, messages, sessionID, onEvent)
	if err != nil {
		return err
	}
	fmt.Println(updatedMessages)
	return nil
}
