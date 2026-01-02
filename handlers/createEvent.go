package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/carmentreehill/events-taller/utils"
	"github.com/google/uuid"
)

func (h *Handler) CreateEventHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var event utils.Event

		err = json.Unmarshal(body, &event)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = validateEvent(event)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		event.CreatedAt = time.Now()
		event.Id = uuid.New()

		err = h.db.CreateEvent(r.Context(), &event)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		response, err := json.Marshal(event)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		w.Write(response)
	})
}

func validateEvent(event utils.Event) error {
	if event.Title == "" {
		return errors.New("title is required")
	}

	if len(event.Title) > 100 {
		return errors.New("title must be less or equal to 100 characters")
	}

	if event.StartTime.IsZero() {
		return errors.New("start time is required")
	}

	if event.EndTime.IsZero() {
		return errors.New("end time is required")
	}

	if event.StartTime.After(event.EndTime) {
		return errors.New("start time must be before end time")
	}

	return nil
}
