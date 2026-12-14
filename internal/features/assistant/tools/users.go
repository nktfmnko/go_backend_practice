package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"practice/internal/core/domain"
	core_http_types "practice/internal/core/transport/http/types"
)

type UsersProvider interface {
	GetUsers(ctx context.Context, limit, offset *int) ([]domain.User, error)
	GetUser(ctx context.Context, id int) (domain.User, error)
	PatchUser(ctx context.Context, targetID int, patch domain.UserPatch) (domain.User, error)
}

func newGetUsersTool(users UsersProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			Limit  *int `json:"limit"`
			Offset *int `json:"offset"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		list, err := users.GetUsers(ctx, args.Limit, args.Offset)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(list)
		return string(data), err
	}

	return domain.Tool{
		Name:        "get_users",
		Description: "Return a list of users with optional pagination",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of users to return (optional, default 20)",
					"minimum":     1,
				},
				"offset": map[string]any{
					"type":        "integer",
					"description": "Number of users to skip (optional, default 0)",
					"minimum":     0,
				},
			},
			"required":             []string{},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func newGetUserTool(users UsersProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			ID int `json:"id"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		list, err := users.GetUser(ctx, args.ID)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(list)
		return string(data), err
	}

	return domain.Tool{
		Name:        "get_user",
		Description: "Return a user by the specified ID",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "ID of the user to retrieve",
					"minimum":     1,
				},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func newPatchUserTool(users UsersProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			ID          int                              `json:"id"`
			FullName    core_http_types.Nullable[string] `json:"full_name"`
			PhoneNumber core_http_types.Nullable[string] `json:"phone_number"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		patch := domain.NewUserPatch(args.FullName.ToDomain(), args.PhoneNumber.ToDomain())
		list, err := users.PatchUser(ctx, args.ID, patch)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(list)
		return string(data), err
	}

	return domain.Tool{
		Name:        "patch_user",
		Description: "Partially update a user by ID. Omit fields that should not be changed.",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "ID of the user to update",
					"minimum":     1,
				},
				"full_name": map[string]any{
					"type":        "string",
					"description": "New full name of the user (optional; omit to leave unchanged)",
				},
				"phone_number": map[string]any{
					"type":        []string{"string", "null"},
					"description": "New phone number of the user (optional; omit to leave unchanged, pass null to clear)",
				},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func UsersTools(users UsersProvider) []domain.Tool {
	return []domain.Tool{
		newGetUsersTool(users),
		newGetUserTool(users),
		newPatchUserTool(users),
	}
}
