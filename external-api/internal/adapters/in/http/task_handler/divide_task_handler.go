package task_handler

import (
	"context"
	"external-api/internal/app/commands/commands_task"
	"shared/core/domain/model/task"
)

type DivideTaskHandler struct {
	cmd *commands_task.DivideTaskCommandHandler
}

func DivideCreateTaskHandler(
	cmd *commands_task.DivideTaskCommandHandler,
) *DivideTaskHandler {
	return &DivideTaskHandler{
		cmd: cmd,
	}
}

func (h *DivideTaskHandler) DivideTask(ctx context.Context, cmd task.DivideTaskCommand) (task.DivideTaskResult, error) {
	res, err := h.cmd.Handle(ctx, cmd)
	if err != nil {
		return task.DivideTaskResult{}, err
	}
	return *res, nil
}
