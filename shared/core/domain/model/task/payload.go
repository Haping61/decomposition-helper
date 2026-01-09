package task

type CreateTaskCommand struct {
	Task `json:"task"`
}

type CreateTaskResult struct {
	ID       string      `json:"id"`
	Finished bool        `json:"finished"`
	Summary  TaskSummary `json:"summary"`
}

type DivideTaskCommand struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Tasks []Task `json:"tasks"`
}

type DivideTaskResult struct {
	ID       string `json:"id"`
	Finished bool   `json:"finished"`
}
