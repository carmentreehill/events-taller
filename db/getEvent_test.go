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

func TestGetEvent(t *testing.T) {
	testID := uuid.New()
	testTime := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		id            string
		setupMock     func(mock sqlmock.Sqlmock)
		expectedEvent *utils.Event
		expectedError string
	}{
		{
			name: "successful retrieval",
			id:   testID.String(),
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
					AddRow(testID, "Test Event", "Test Description", testTime, testTime.Add(8*time.Hour), testTime)
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WithArgs(testID).
					WillReturnRows(rows)
			},
			expectedEvent: &utils.Event{
				Id:          testID,
				Title:       "Test Event",
				Description: "Test Description",
				StartTime:   testTime,
				EndTime:     testTime.Add(8 * time.Hour),
				CreatedAt:   testTime,
			},
			expectedError: "",
		},
		{
			name: "event not found",
			id:   testID.String(),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WithArgs(testID).
					WillReturnError(sql.ErrNoRows)
			},
			expectedEvent: nil,
			expectedError: "event not found",
		},
		{
			name: "invalid UUID",
			id:   "invalid-uuid",
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database call should be made
			},
			expectedEvent: nil,
			expectedError: "invalid UUID",
		},
		{
			name: "database error",
			id:   testID.String(),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WithArgs(testID).
					WillReturnError(sql.ErrConnDone)
			},
			expectedEvent: nil,
			expectedError: "",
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
			event, err := d.GetEvent(context.Background(), tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, event)
			} else if tt.name == "database error" {
				assert.Error(t, err)
				assert.Nil(t, event)
			} else {
				assert.NoError(t, err)
				if tt.expectedEvent != nil {
					assert.Equal(t, tt.expectedEvent.Id, event.Id)
					assert.Equal(t, tt.expectedEvent.Title, event.Title)
					assert.Equal(t, tt.expectedEvent.Description, event.Description)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}
