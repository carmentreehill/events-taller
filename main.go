package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/carmentreehill/events-taller/db"
	"github.com/carmentreehill/events-taller/handlers"
	"github.com/gorilla/mux"
)

func main() {
	database := db.NewDB(context.Background(), "postgres://postgres:postgres@localhost/events?sslmode=disable")

	defer database.Close()

	h := handlers.NewHandler(database)

	r := mux.NewRouter()

	r.Handle(handlers.EventPath, h.CreateEventHandler()).Methods(http.MethodPost)
	r.Handle(handlers.EventPath, h.GetEventsHandler()).Methods(http.MethodGet)
	r.Handle(handlers.EventIdPath, h.GetEventHandler()).Methods(http.MethodGet)

	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, r))
}
