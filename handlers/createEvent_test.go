package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/carmentreehill/events-taller/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateEventHandler(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		setupMock      func(*MockDB)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful creation",
			requestBody: map[string]interface{}{
				"title":       "Example Taller",
				"description": "Events Description",
				"start_time":  "2026-01-02T09:00:00Z",
				"end_time":    "2026-01-02T17:00:00Z",
			},
			setupMock: func(mockDB *MockDB) {
				mockDB.On("CreateEvent", mock.Anything, mock.AnythingOfType("*utils.Event")).Return(nil)
			},
			expectedStatus: http.StatusCreated,
			expectedError:  "",
		},
		{
			name: "missing title",
			requestBody: map[string]interface{}{
				"description": "Events Description",
				"start_time":  "2026-01-02T09:00:00Z",
				"end_time":    "2026-01-02T17:00:00Z",
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "title is required",
		},
		{
			name: "title too long",
			requestBody: map[string]interface{}{
				"title":       "This is a very long title that exceeds one hundred characters and should fail validation because it is too long for the database",
				"description": "Events Description",
				"start_time":  "2026-01-02T09:00:00Z",
				"end_time":    "2026-01-02T17:00:00Z",
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "title must be less or equal to 100 characters",
		},
		{
			name: "invalid time range",
			requestBody: map[string]interface{}{
				"title":       "Example Taller",
				"description": "Events Description",
				"start_time":  "2026-01-02T17:00:00Z",
				"end_time":    "2026-01-02T09:00:00Z",
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "start time must be before end time",
		},
		{
			name: "missing start_time",
			requestBody: map[string]interface{}{
				"title":       "Example Taller",
				"description": "Events Description",
				"end_time":    "2026-01-02T17:00:00Z",
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "start time is required",
		},
		{
			name: "missing end_time",
			requestBody: map[string]interface{}{
				"title":       "Example Taller",
				"description": "Events Description",
				"start_time":  "2026-01-02T09:00:00Z",
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "end time is required",
		},
		{
			name: "invalid JSON",
			requestBody: map[string]interface{}{
				"title": 123, // Invalid type
			},
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "",
		},
		{
			name: "database error",
			requestBody: map[string]interface{}{
				"title":       "Example Taller",
				"description": "Events Description",
				"start_time":  "2026-01-02T09:00:00Z",
				"end_time":    "2026-01-02T17:00:00Z",
			},
			setupMock: func(mockDB *MockDB) {
				mockDB.On("CreateEvent", mock.Anything, mock.AnythingOfType("*utils.Event")).Return(errors.New("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(MockDB)
			tt.setupMock(mockDB)

			handler := &Handler{db: mockDB}
			handlerFunc := handler.CreateEventHandler()

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handlerFunc.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				assert.Contains(t, w.Body.String(), tt.expectedError)
			}

			if tt.expectedStatus == http.StatusCreated {
				var event utils.Event
				err := json.Unmarshal(w.Body.Bytes(), &event)
				assert.NoError(t, err)
				assert.NotEqual(t, uuid.Nil, event.Id)
				assert.False(t, event.CreatedAt.IsZero())
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestValidateEvent(t *testing.T) {
	tests := []struct {
		name          string
		event         utils.Event
		expectedError string
	}{
		{
			name: "valid event",
			event: utils.Event{
				Title:     "Example Taller",
				StartTime: time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
			},
			expectedError: "",
		},
		{
			name: "missing title",
			event: utils.Event{
				StartTime: time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
			},
			expectedError: "title is required",
		},
		{
			name: "title too long",
			event: utils.Event{
				Title:     "This is a very long title that exceeds one hundred characters and should fail validation because it is too long for the database...",
				StartTime: time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
			},
			expectedError: "title must be less or equal to 100 characters",
		},
		{
			name: "start time after end time",
			event: utils.Event{
				Title:     "Example Taller",
				StartTime: time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
			},
			expectedError: "start time must be before end time",
		},
		{
			name: "missing start time",
			event: utils.Event{
				Title:   "Example Taller",
				EndTime: time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
			},
			expectedError: "start time is required",
		},
		{
			name: "missing end time",
			event: utils.Event{
				Title:     "Example Taller",
				StartTime: time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
			},
			expectedError: "end time is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEvent(tt.event)
			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
