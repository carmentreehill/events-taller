package handlers

import (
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

func TestGetEventsHandler(t *testing.T) {
	testID1 := uuid.New()
	testID2 := uuid.New()
	testEvents := []utils.Event{
		{
			Id:          testID1,
			Title:       "Example Taller",
			Description: "Events Description",
			StartTime:   time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC),
			EndTime:     time.Date(2026, 1, 2, 17, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(2026, 1, 2, 15, 30, 0, 0, time.UTC),
		},
		{
			Id:          testID2,
			Title:       "Example Taller",
			Description: "Events Description",
			StartTime:   time.Date(2026, 1, 2, 14, 0, 0, 0, time.UTC),
			EndTime:     time.Date(2026, 1, 2, 18, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(2026, 1, 2, 15, 31, 0, 0, time.UTC),
		},
	}

	tests := []struct {
		name           string
		setupMock      func(*MockDB)
		expectedStatus int
		expectedError  string
		expectedCount  int
	}{
		{
			name: "successful retrieval with events",
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvents", mock.Anything).Return(testEvents, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
			expectedCount:  2,
		},
		{
			name: "successful retrieval with no events",
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvents", mock.Anything).Return([]utils.Event{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
			expectedCount:  0,
		},
		{
			name: "database error",
			setupMock: func(mockDB *MockDB) {
				mockDB.On("GetEvents", mock.Anything).Return(nil, errors.New("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "database error",
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(MockDB)
			tt.setupMock(mockDB)

			handler := &Handler{db: mockDB}
			handlerFunc := handler.GetEventsHandler()

			req := httptest.NewRequest(http.MethodGet, "/events", nil)
			w := httptest.NewRecorder()

			handlerFunc.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				assert.Contains(t, w.Body.String(), tt.expectedError)
			}

			if tt.expectedStatus == http.StatusOK {
				if tt.expectedCount > 0 {
					assert.Contains(t, w.Body.String(), "Example Taller")
				} else {
					assert.Equal(t, "[]", w.Body.String())
				}
			}

			mockDB.AssertExpectations(t)
		})
	}
}
