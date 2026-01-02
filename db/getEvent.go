package db

import (
	"context"

	"github.com/google/uuid"

	"github.com/carmentreehill/events-taller/utils"
)

func (d *DB) GetEvent(ctx context.Context, id string) (*utils.Event, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
		WHERE id = $1
	`

	event := &utils.Event{}
	err = d.db.QueryRowContext(ctx, query, uuidID).Scan(
		&event.Id,
		&event.Title,
		&event.Description,
		&event.StartTime,
		&event.EndTime,
		&event.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return event, nil
}
