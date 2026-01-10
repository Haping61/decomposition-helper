package tasktime

import "shared/core/domain/model/task"

const maxSize = 60

func FindOversizedLeafs(task []task.Task) []string {
	names := make([]string, 0)
	for _, t := range task {
		if len(t.SubTasks) > 0 {
			names = append(names, FindOversizedLeafs(t.SubTasks)...)
			continue
		}
		if t.Duration > maxSize {
			names = append(names, t.Name)
		}
	}
	return names
}
