package task_handler

import (
	"context"
	"shared/core/domain/model/task"
)

type TaskService struct {
	createTaskHandler CreateTaskHandler
	divideTaskHandler DivideTaskHandler
}

func NewTaskService(createTaskHandler CreateTaskHandler, divideTaskHandler DivideTaskHandler) *TaskService {
	return &TaskService{
		createTaskHandler: createTaskHandler,
		divideTaskHandler: divideTaskHandler,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, cmd task.CreateTaskCommand) (task.CreateTaskResult, error) {
	return s.createTaskHandler.CreateTask(ctx, cmd)
}

func (s *TaskService) DivideTask(ctx context.Context, cmd task.DivideTaskCommand) (task.DivideTaskResult, error) {
	return s.divideTaskHandler.DivideTask(ctx, cmd)
}
