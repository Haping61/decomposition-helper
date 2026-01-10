package taskhandler

import (
	"context"
	commandstask "external-api/internal/app/commands/commands_task"
	"shared/core/domain/model/task"
)

type DivideTaskHandler struct {
	cmd *commandstask.DivideTaskCommandHandler
}

func DivideCreateTaskHandler(
	cmd *commandstask.DivideTaskCommandHandler,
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
