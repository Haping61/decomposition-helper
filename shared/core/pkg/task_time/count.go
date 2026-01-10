package tasktime

import "shared/core/domain/model/task"

func SumLeafMinutes(tasks []task.Task) int64 {
	total := int64(0)
	for _, t := range tasks {
		if len(t.SubTasks) > 0 {
			total += SumLeafMinutes(t.SubTasks)
		} else {
			total += t.Duration
		}
	}
	return total
}
