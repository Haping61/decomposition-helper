package tasktime

import "shared/core/domain/model/task"

const maxSize = 60

func FindOversizedLeafs(task []task.Task) []string {
	names := make([]string, 0)
	for _, t := range task {
		if t.Duration > maxSize {
			names = append(names, t.Name)
		}
	}
	return names
}
