package db

import (
	"context"
)

func (db *DB) GetEvents(ctx context.Context) ([]utils.Event, error) {
	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
	`
	result, err := db.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	result
}
