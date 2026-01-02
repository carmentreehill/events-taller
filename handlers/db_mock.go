package handlers

import (
	"context"

	"github.com/carmentreehill/events-taller/utils"
	"github.com/stretchr/testify/mock"
)

// MockDB is a mock implementation of the database interface
type MockDB struct {
	mock.Mock
}

func (m *MockDB) CreateEvent(ctx context.Context, event *utils.Event) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockDB) GetEvent(ctx context.Context, id string) (*utils.Event, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*utils.Event), args.Error(1)
}

func (m *MockDB) GetEvents(ctx context.Context) ([]utils.Event, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]utils.Event), args.Error(1)
}
