package domain

import "context"

type ToolHandler func(ctx context.Context, argsJSON string) (string, error)

type Tool struct {
	Name        string
	Description string
	Params      map[string]any
	Handler     ToolHandler
}
