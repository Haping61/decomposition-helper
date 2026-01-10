module external-api

require (
	github.com/google/uuid v1.6.0
	github.com/gorilla/mux v1.8.1
	shared v0.0.0
)

go 1.25.1

replace shared => ../shared
