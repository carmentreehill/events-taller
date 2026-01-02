package db

import (
	"context"

	"github.com/google/uuid"
)

func (db *DB) GetEvent(ctx context.Context, id uuid.UUID) (event *utils.Event, err error) {
	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
		WHERE id = $1
	`

	result, err := db.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}

	defer result.Close()

	_ = result.Scan(event)

	return event, err
}
