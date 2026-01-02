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

func TestGetEvents(t *testing.T) {
	testID1 := uuid.New()
	testID2 := uuid.New()
	testTime1 := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	testTime2 := time.Date(2026, 1, 2, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedEvents []utils.Event
		expectedError  error
	}{
		{
			name: "successful retrieval with multiple events",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
					AddRow(testID1, "Event 1", "Description 1", testTime1, testTime1.Add(8*time.Hour), testTime1).
					AddRow(testID2, "Event 2", "Description 2", testTime2, testTime2.Add(4*time.Hour), testTime2)
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WillReturnRows(rows)
			},
			expectedEvents: []utils.Event{
				{
					Id:          testID1,
					Title:       "Event 1",
					Description: "Description 1",
					StartTime:   testTime1,
					EndTime:     testTime1.Add(8 * time.Hour),
					CreatedAt:   testTime1,
				},
				{
					Id:          testID2,
					Title:       "Event 2",
					Description: "Description 2",
					StartTime:   testTime2,
					EndTime:     testTime2.Add(4 * time.Hour),
					CreatedAt:   testTime2,
				},
			},
			expectedError: nil,
		},
		{
			name: "successful retrieval with no events",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"})
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WillReturnRows(rows)
			},
			expectedEvents: []utils.Event{},
			expectedError:  nil,
		},
		{
			name: "database error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WillReturnError(sql.ErrConnDone)
			},
			expectedEvents: nil,
			expectedError:  sql.ErrConnDone,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
					AddRow("invalid-uuid", "Event 1", "Description 1", testTime1, testTime1.Add(8*time.Hour), testTime1)
				mock.ExpectQuery(`SELECT id, title, description, start_time, end_time, created_at`).
					WillReturnRows(rows)
			},
			expectedEvents: nil,
			expectedError:  nil, // Will have an error during scan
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
			events, err := d.GetEvents(context.Background())

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Nil(t, events)
			} else if tt.name == "scan error" {
				assert.Error(t, err)
				assert.Nil(t, events)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedEvents), len(events))
				if len(tt.expectedEvents) > 0 {
					assert.Equal(t, tt.expectedEvents[0].Id, events[0].Id)
					assert.Equal(t, tt.expectedEvents[0].Title, events[0].Title)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}
