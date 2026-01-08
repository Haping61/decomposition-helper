package commands_task

import (
	"context"
	"shared/core/domain/model/task"
)

type DivideTaskCommandHandler struct{}

func NewDivideTaskCommandHandler() *DivideTaskCommandHandler {
	return &DivideTaskCommandHandler{}
}

func (c *DivideTaskCommandHandler) Handle(ctx context.Context, cmd task.DivideTaskCommand) (*task.DivideTaskResult, error) {
	return &task.DivideTaskResult{
		ID:       "",
		Finished: false,
	}, nil
}
