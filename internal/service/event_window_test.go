package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEventServiceCreateRejectsStartedEvent(t *testing.T) {
	events := &fakeEventRepository{}
	service := NewEventService(events)

	_, err := service.Create(context.Background(), 1, CreateEventInput{
		Title:     "Past Event",
		StartTime: time.Now().Add(-time.Hour),
		Deadline:  time.Now().Add(time.Hour),
		Capacity:  10,
	})
	if !errors.Is(err, ErrEventAlreadyStarted) {
		t.Fatalf("expected ErrEventAlreadyStarted, got %v", err)
	}
}
