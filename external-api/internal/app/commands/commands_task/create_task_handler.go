package commands_task

import (
	"context"
	"shared/core/domain/model/task"
	tasktime "shared/core/pkg/task_time"

	"github.com/google/uuid"
)

type CreateTaskCommandHandler struct{}

func NewCreateTaskCommandHandler() *CreateTaskCommandHandler {
	return &CreateTaskCommandHandler{}
}

func (c *CreateTaskCommandHandler) Handle(ctx context.Context, cmd task.CreateTaskCommand) (*task.CreateTaskResult, error) {
	id := uuid.New()
	finished := false
	totalTime := tasktime.SumLeafMinutes(cmd.SubTasks)
	var oversizedLeafs []string
	if totalTime <= cmd.Duration {
		finished = true
	}
	oversizedLeafs = tasktime.FindOversizedLeafs(cmd.SubTasks)
	return &task.CreateTaskResult{
		ID:       id.String(),
		Finished: finished,
		Summary: task.TaskSummary{
			TotalMinutes:    totalTime,
			ExpectedMinutes: cmd.Duration,
			OversizedLeafs:  oversizedLeafs,
		},
	}, nil
}
