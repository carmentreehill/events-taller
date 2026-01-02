package db

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/carmentreehill/events-taller/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateEvent(t *testing.T) {
	tests := []struct {
		name          string
		event         *utils.Event
		setupMock     func(mock sqlmock.Sqlmock)
		expectedError error
	}{
		{
			name: "successful creation",
			event: &utils.Event{
				Id:          uuid.New(),
				Title:       "Test Event",
				Description: "Test Description",
				StartTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:     time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
				CreatedAt:   time.Now(),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO events`).
					WithArgs(sqlmock.AnyArg(), "Test Event", "Test Description", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectedError: nil,
		},
		{
			name: "database error",
			event: &utils.Event{
				Id:          uuid.New(),
				Title:       "Test Event",
				Description: "Test Description",
				StartTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:     time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
				CreatedAt:   time.Now(),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO events`).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: sql.ErrConnDone,
		},
		{
			name: "no rows affected",
			event: &utils.Event{
				Id:          uuid.New(),
				Title:       "Test Event",
				Description: "Test Description",
				StartTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:     time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
				CreatedAt:   time.Now(),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO events`).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedError: nil, // The function should return an error for 0 rows affected
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer db.Close()

			tt.setupMock(mock)

			d := &DB{db: db}
			err = d.CreateEvent(context.Background(), tt.event)

			if tt.expectedError != nil {
				assert.Error(t, err)
			} else if tt.name == "no rows affected" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "failed to create event")
			} else {
				assert.NoError(t, err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}
