package task

import "time"

type Task struct {
	Name     string
	Duration time.Time
	SubTasks []Task
}
