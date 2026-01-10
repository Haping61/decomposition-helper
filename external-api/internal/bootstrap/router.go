package bootstrap

import (
	taskhandler "external-api/internal/adapters/in/http/task_handler"
	commandstask "external-api/internal/app/commands/commands_task"

	"github.com/gorilla/mux"
)

func CreateRouter() *mux.Router {
	r := mux.NewRouter()

	createTaskCommandHandler := commandstask.NewCreateTaskCommandHandler()
	createTaskHandler := taskhandler.NewCreateTaskHandler(createTaskCommandHandler)

	r.HandleFunc("/create", createTaskHandler.CreateTask).Methods("POST")

	return r
}
