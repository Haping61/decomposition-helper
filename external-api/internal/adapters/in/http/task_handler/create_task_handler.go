package taskhandler

import (
	"encoding/json"
	commandstask "external-api/internal/app/commands/commands_task"
	"net/http"
	"shared/core/domain/model/task"
)

type CreateTaskHandler struct {
	cmd *commandstask.CreateTaskCommandHandler
}

func NewCreateTaskHandler(
	cmd *commandstask.CreateTaskCommandHandler,
) *CreateTaskHandler {
	return &CreateTaskHandler{
		cmd: cmd,
	}
}

func (h *CreateTaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var cmd task.CreateTaskCommand
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})
		return
	}
	res, err := h.cmd.Handle(r.Context(), cmd)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"task": res,
	})
}
