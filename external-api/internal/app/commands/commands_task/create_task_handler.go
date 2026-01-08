package commands_task

import (
	"context"
	"shared/core/domain/model/task"
)

type CreateTaskCommandHandler struct{}

func NewCreateTaskCommandHandler() *CreateTaskCommandHandler {
	return &CreateTaskCommandHandler{}
}

func (c *CreateTaskCommandHandler) Handle(ctx context.Context, cmd task.CreateTaskCommand) (*task.CreateTaskResult, error) {
	return &task.CreateTaskResult{
		ID:       "",
		Finished: false,
	}, nil
}
