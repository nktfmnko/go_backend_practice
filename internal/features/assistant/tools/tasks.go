package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"practice/internal/core/domain"
	core_http_types "practice/internal/core/transport/http/types"
)

type TasksProvider interface {
	GetTasks(
		ctx context.Context,
		userID, limit, offset *int,
	) ([]domain.Task, error)
	GetTask(
		ctx context.Context,
		id int,
	) (domain.Task, error)
	PatchTask(
		ctx context.Context,
		id int,
		patch domain.TaskPatch,
	) (domain.Task, error)
}

func newGetTasksTool(tasks TasksProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			UserID *int `json:"user_id"`
			Limit  *int `json:"limit"`
			Offset *int `json:"offset"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		list, err := tasks.GetTasks(ctx, args.UserID, args.Limit, args.Offset)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(list)
		return string(data), err
	}

	return domain.Tool{
		Name:        "get_tasks",
		Description: "Return a list of tasks with optional filtering by user ID and pagination",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"user_id": map[string]any{
					"type":        "integer",
					"description": "Filter tasks by user ID (optional; omit to return tasks for all users)",
					"minimum":     1,
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of tasks to return (optional, default 20)",
					"minimum":     1,
				},
				"offset": map[string]any{
					"type":        "integer",
					"description": "Number of tasks to skip (optional, default 0)",
					"minimum":     0,
				},
			},
			"required":             []string{},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func newGetTaskTool(tasks TasksProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			ID int `json:"id"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		list, err := tasks.GetTask(ctx, args.ID)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(list)
		return string(data), err
	}

	return domain.Tool{
		Name:        "get_task",
		Description: "Return a task by the specified ID",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "ID of the task to retrieve",
					"minimum":     1,
				},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func newPatchTaskTool(tasks TasksProvider) domain.Tool {
	handler := func(ctx context.Context, argsJSON string) (string, error) {
		var args struct {
			ID          int                              `json:"id"`
			Title       core_http_types.Nullable[string] `json:"title"`
			Description core_http_types.Nullable[string] `json:"description"`
			Completed   core_http_types.Nullable[bool]   `json:"completed"`
		}

		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("invalid args: %w", err)
		}

		patch := domain.NewTaskPatch(args.Title.ToDomain(), args.Description.ToDomain(), args.Completed.ToDomain())
		newPatch, err := tasks.PatchTask(ctx, args.ID, patch)
		if err != nil {
			return "", err
		}

		data, err := json.Marshal(newPatch)
		return string(data), err
	}

	return domain.Tool{
		Name:        "patch_task",
		Description: "Partially update a task by ID. Omit fields that should not be changed.",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "ID of the task to update",
					"minimum":     1,
				},
				"title": map[string]any{
					"type":        "string",
					"description": "New title of the task (optional; omit to leave unchanged)",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "New description of the task (optional; omit to leave unchanged)",
				},
				"completed": map[string]any{
					"type":        "boolean",
					"description": "Mark task as completed or incomplete (optional; omit to leave unchanged)",
				},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
		Handler: handler,
	}
}

func TasksTools(tasks TasksProvider) []domain.Tool {
	return []domain.Tool{
		newGetTasksTool(tasks),
		newGetTaskTool(tasks),
		newPatchTaskTool(tasks),
	}
}
