package handlers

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
