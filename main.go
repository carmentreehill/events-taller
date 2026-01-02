package main

import (
	"context"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	database := db.NewDB(context.Background(), "postgres://postgres:postgres@localhost:5432/events")

	defer database.Close()

	handlers := handlers.NewHandler(database)

	r := mux.NewRouter()

	r.Handle(handlers.EventPath, CreateEventHandler()).Methods(http.MethodPost)
	r.Handle(handlers.EventPath, GetEventsHandler()).Methods(http.MethodGet)
	r.Handle(handlers.EventIdPath, GetEventHandler()).Methods(http.MethodGet)
}
