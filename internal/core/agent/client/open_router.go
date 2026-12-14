package client

import (
	"context"
	"os"

	openrouter "github.com/OpenRouterTeam/go-sdk"
)

type ModelClient struct {
	Client *openrouter.OpenRouter
}

func New(ctx context.Context) *ModelClient {
	client := openrouter.New(openrouter.WithSecurity(os.Getenv("OPENROUTER_API_KEY")))
	return &ModelClient{
		Client: client,
	}
}
