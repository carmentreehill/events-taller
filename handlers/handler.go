package handlers

import (
	"context"

	"github.com/carmentreehill/events-taller/db"
	"github.com/carmentreehill/events-taller/utils"
)

const (
	EventPath   = "/events"
	EventIdPath = "/events/{id}"
)

// EventDB defines the database operations needed by handlers
type EventDB interface {
	CreateEvent(ctx context.Context, event *utils.Event) error
	GetEvent(ctx context.Context, id string) (*utils.Event, error)
	GetEvents(ctx context.Context) ([]utils.Event, error)
}

type Handler struct {
	db EventDB
}

func NewHandler(db *db.DB) *Handler {
	return &Handler{db: db}
}
