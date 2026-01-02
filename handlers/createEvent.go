package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (h *Handler) CreateEventHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var event Event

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

		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		w.Write(event.MarshalJSON())
	})
}

func validateEvent(event Event) error {
	if event.Title == "" {
		return errors.New("title is required")
	}

	if event.Title.Len() > 100 {
		return errors.New("description must be less than 1000 characters")
	}

	if event.StartTime.After(event.EndTime) {
		return errors.New("start time must be before end time")
	}

	if event.StartTime.IsZero() {
		return errors.New("start time is required")
	}

	if event.EndTime.IsZero() {
		return errors.New("end time is required")
	}
	return nil
}
