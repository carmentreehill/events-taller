package db

import (
	"context"
	"errors"

	"github.com/carmentreehill/events-taller/utils"
)

func (db *DB) CreateEvent(ctx context.Context, event *utils.Event) error {
	query := `
		INSERT INTO events (id, title, description, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	result, err := db.db.ExecContext(ctx, query, event.Id, event.Title, event.Description, event.StartTime, event.EndTime, event.CreatedAt)
	if err != nil {
		return err
	}

	if r, _ := result.RowsAffected(); r == 0 {
		return errors.New("failed to create event")
	}

	return nil
}
