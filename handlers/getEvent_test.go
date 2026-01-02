package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/carmentreehill/events-taller/utils"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetEventHandler(t *testing.T) {
	testID := uuid.New()
	testEvent := &utils.Event{
		Id:          testID,
		Title:       "Example Taller",
		Description: "Events Description",
		StartTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
		EndTime:     time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
		CreatedAt:   time.Date(2026, 1, 2, 15, 30, 0, 0, time.UTC),
	}

	tests := []struct {
		name           string
		id             string
		setupMock      func(*MockDB)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful retrieval",
			id:   testID.String(),
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvent", mock.Anything, testID.String()).Return(testEvent, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name:           "missing id",
			id:             "",
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "id is required",
		},
		{
			name:           "invalid UUID format",
			id:             "invalid-uuid",
			setupMock:      func(mockDB *MockDB) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid id format",
		},
		{
			name: "event not found",
			id:   testID.String(),
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvent", mock.Anything, testID.String()).Return(nil, errors.New("event not found"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "event not found",
		},
		{
			name: "database error",
			id:   testID.String(),
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvent", mock.Anything, testID.String()).Return(nil, errors.New("database error"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(MockDB)
			tt.setupMock(mockDB)

			handler := &Handler{db: mockDB}
			handlerFunc := handler.GetEventHandler()

			req := httptest.NewRequest(http.MethodGet, "/events/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handlerFunc.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				assert.Contains(t, w.Body.String(), tt.expectedError)
			}

			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, w.Body.String(), testEvent.Title)
				assert.Contains(t, w.Body.String(), testEvent.Description)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

