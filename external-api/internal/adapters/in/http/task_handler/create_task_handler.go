package task_handler

import (
	"context"
	"external-api/internal/app/commands/commands_task"
	"shared/core/domain/model/task"
)

type CreateTaskHandler struct {
	cmd *commands_task.CreateTaskCommandHandler
}

func NewCreateTaskHandler(
	cmd *commands_task.CreateTaskCommandHandler,
) *CreateTaskHandler {
	return &CreateTaskHandler{
		cmd: cmd,
	}
}

func (h *CreateTaskHandler) CreateTask(ctx context.Context, cmd task.CreateTaskCommand) (task.CreateTaskResult, error) {
	res, err := h.cmd.Handle(ctx, cmd)
	if err != nil {
		return task.CreateTaskResult{}, err
	}
	return *res, nil
}
