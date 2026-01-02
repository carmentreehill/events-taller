package handlers

import (
	"github.com/carmentreehill/events-taller/db"
)

const (
	EventPath   = "/events"
	EventIdPath = "/events/{id}"
)

type Handler struct {
	db *db.DB
}

func NewHandler(db *db.DB) *Handler {
	return &Handler{db: db}
}
