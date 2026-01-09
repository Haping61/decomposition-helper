package task

type Task struct {
	Name     string
	Duration int64
	SubTasks []Task
}

type TaskSummary struct {
	TotalMinutes    int64    `json:"total_minutes"`
	ExpectedMinutes int64    `json:"expected_minutes"`
	OversizedLeafs  []string `json:"oversized_leafs,omitempty"`
}
