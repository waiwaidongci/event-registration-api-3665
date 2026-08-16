package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/example/event-registration-api/internal/model"
	"github.com/example/event-registration-api/internal/repository"
)

type EventRepository interface {
	CreateEvent(ctx context.Context, event *model.Event) (*model.Event, error)
	FindEventByID(ctx context.Context, id int64) (*model.Event, error)
	FindEventByIDForUpdate(ctx context.Context, tx repository.DBTX, id int64) (*model.Event, error)
	ListOpenEvents(ctx context.Context, limit, offset int) ([]model.Event, error)
	ListEventsByAdmin(ctx context.Context, adminID int64, limit, offset int) ([]model.Event, error)
	IncrementRegisteredCount(ctx context.Context, tx repository.DBTX, eventID int64, delta int) error
}

type EventService struct {
	events EventRepository
}

type CreateEventInput struct {
	Title       string           `json:"title" binding:"required"`
	Description string           `json:"description"`
	Location    string           `json:"location"`
	StartTime   time.Time        `json:"start_time" binding:"required"`
	Capacity    int              `json:"capacity" binding:"required,gt=0"`
	Deadline    time.Time        `json:"deadline" binding:"required"`
	Questions   []model.Question `json:"questions"`
}

func NewEventService(events EventRepository) *EventService {
	return &EventService{events: events}
}

func (s *EventService) Create(ctx context.Context, adminID int64, input CreateEventInput) (*model.Event, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, errors.New("title is required")
	}
	if input.Capacity <= 0 {
		return nil, errors.New("capacity must be greater than zero")
	}
	if !input.Deadline.After(time.Now()) {
		return nil, errors.New("deadline must be in the future")
	}
	if !input.StartTime.After(time.Now()) {
		return nil, ErrEventAlreadyStarted
	}
	if !input.StartTime.Before(input.Deadline) {
		return nil, ErrInvalidEventWindow
	}
	if err := validateQuestions(input.Questions); err != nil {
		return nil, err
	}
	if input.Questions == nil {
		input.Questions = []model.Question{}
	}

	event := &model.Event{
		Title:           strings.TrimSpace(input.Title),
		Description:     input.Description,
		Location:        input.Location,
		StartTime:       input.StartTime,
		Capacity:        input.Capacity,
		Deadline:        input.Deadline,
		IsOpen:          true,
		RegisteredCount: 0,
		Questions:       input.Questions,
		CreatedBy:       adminID,
	}
	return s.events.CreateEvent(ctx, event)
}

func (s *EventService) Get(ctx context.Context, eventID int64) (*model.Event, error) {
	event, err := s.events.FindEventByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}
	return event, nil
}

func (s *EventService) ListOpen(ctx context.Context, page, pageSize int) ([]model.Event, error) {
	limit, offset := normalizePagination(page, pageSize)
	return s.events.ListOpenEvents(ctx, limit, offset)
}

func (s *EventService) ListAdmin(ctx context.Context, adminID int64, page, pageSize int) ([]model.Event, error) {
	limit, offset := normalizePagination(page, pageSize)
	return s.events.ListEventsByAdmin(ctx, adminID, limit, offset)
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return pageSize, (page - 1) * pageSize
}

func validateQuestions(questions []model.Question) error {
	allowedTypes := map[string]bool{"text": true, "textarea": true, "select": true, "checkbox": true}
	for _, question := range questions {
		if strings.TrimSpace(question.Key) == "" || strings.TrimSpace(question.Label) == "" {
			return errors.New("question key and label are required")
		}
		if !allowedTypes[question.Type] {
			return errors.New("question type is invalid")
		}
	}
	return nil
}
