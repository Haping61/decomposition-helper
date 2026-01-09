package tasktime

import "shared/core/domain/model/task"

func SumLeafMinutes(tasks []task.Task) int64 {
	total := int64(0)
	for _, t := range tasks {
		total += t.Duration
		if len(t.SubTasks) > 0 {
			total += SumLeafMinutes(t.SubTasks)
		}
	}
	return total
}
