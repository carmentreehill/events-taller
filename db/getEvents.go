package db

import (
	"context"

	"github.com/carmentreehill/events-taller/utils"
)

func (db *DB) GetEvents(ctx context.Context) ([]utils.Event, error) {
	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
		ORDER BY start_time ASC
	`
	rows, err := db.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []utils.Event
	for rows.Next() {
		var event utils.Event
		err := rows.Scan(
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
		events = append(events, event)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
