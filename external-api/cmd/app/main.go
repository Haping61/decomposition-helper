package main

import (
	"external-api/internal/bootstrap"
	"net/http"
)

func main() {
	router := bootstrap.CreateRouter()

	http.ListenAndServe(":8080", router)
}
