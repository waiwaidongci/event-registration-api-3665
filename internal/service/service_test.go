package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/example/event-registration-api/internal/model"
	"github.com/example/event-registration-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type fakeTxManager struct {
	calls int
}

func (f *fakeTxManager) WithinTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	f.calls++
	return fn(nil)
}

type fakeEventRepository struct {
	event            *model.Event
	openEvents       []model.Event
	adminEvents      []model.Event
	createdEvent     *model.Event
	incrementDeltas  []int
	err              error
	findErr          error
	findForUpdateErr error
}

func (f *fakeEventRepository) CreateEvent(ctx context.Context, event *model.Event) (*model.Event, error) {
	f.createdEvent = event
	if f.err != nil {
		return nil, f.err
	}
	if event.ID == 0 {
		event.ID = 1
	}
	return event, nil
}

func (f *fakeEventRepository) FindEventByID(ctx context.Context, id int64) (*model.Event, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.event, nil
}

func (f *fakeEventRepository) FindEventByIDForUpdate(ctx context.Context, tx repository.DBTX, id int64) (*model.Event, error) {
	if f.findForUpdateErr != nil {
		return nil, f.findForUpdateErr
	}
	return f.event, nil
}

func (f *fakeEventRepository) ListOpenEvents(ctx context.Context, limit, offset int) ([]model.Event, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.openEvents, nil
}

func (f *fakeEventRepository) ListEventsByAdmin(ctx context.Context, adminID int64, limit, offset int) ([]model.Event, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.adminEvents, nil
}

func (f *fakeEventRepository) IncrementRegisteredCount(ctx context.Context, tx repository.DBTX, eventID int64, delta int) error {
	f.incrementDeltas = append(f.incrementDeltas, delta)
	return f.err
}

type fakeRegistrationRepository struct {
	existing         *model.Registration
	detailsByUser    []model.RegistrationDetail
	detailsByEvent   []model.RegistrationDetail
	created          *model.Registration
	reactivated      *model.Registration
	cancelled        *model.Registration
	findErr          error
	findForUpdateErr error
	cancelErr        error
	listUserErr      error
	listEventErr     error
}

func (f *fakeRegistrationRepository) CreateRegistration(ctx context.Context, tx repository.DBTX, eventID, userID int64, answers map[string]any) (*model.Registration, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	registration := &model.Registration{ID: 10, EventID: eventID, UserID: userID, Answers: answers, Status: "registered"}
	f.created = registration
	return registration, nil
}

func (f *fakeRegistrationRepository) ReactivateRegistration(ctx context.Context, tx repository.DBTX, registrationID int64, answers map[string]any) (*model.Registration, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	registration := &model.Registration{ID: registrationID, Answers: answers, Status: "registered"}
	f.reactivated = registration
	return registration, nil
}

func (f *fakeRegistrationRepository) FindRegistrationByID(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.existing, nil
}

func (f *fakeRegistrationRepository) FindRegistrationByIDForUpdate(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error) {
	if f.findForUpdateErr != nil {
		return nil, f.findForUpdateErr
	}
	return f.existing, nil
}

func (f *fakeRegistrationRepository) FindRegistrationByEventAndUser(ctx context.Context, tx repository.DBTX, eventID, userID int64) (*model.Registration, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.existing, nil
}

func (f *fakeRegistrationRepository) CancelRegistration(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error) {
	if f.cancelErr != nil {
		return nil, f.cancelErr
	}
	registration := &model.Registration{ID: registrationID, Status: "cancelled"}
	f.cancelled = registration
	return registration, nil
}

func (f *fakeRegistrationRepository) ListRegistrationsByUser(ctx context.Context, userID int64) ([]model.RegistrationDetail, error) {
	if f.listUserErr != nil {
		return nil, f.listUserErr
	}
	return f.detailsByUser, nil
}

func (f *fakeRegistrationRepository) ListRegistrationsByEvent(ctx context.Context, eventID int64) ([]model.RegistrationDetail, error) {
	if f.listEventErr != nil {
		return nil, f.listEventErr
	}
	return f.detailsByEvent, nil
}

func TestRegistrationServiceRejectsFullEvent(t *testing.T) {
	now := time.Now()
	events := &fakeEventRepository{event: &model.Event{
		ID: 1, IsOpen: true, Capacity: 1, RegisteredCount: 1, Deadline: now.Add(time.Hour),
		Questions: []model.Question{},
	}}
	registrations := &fakeRegistrationRepository{}
	service := NewRegistrationService(events, registrations, &fakeTxManager{})

	_, err := service.Register(context.Background(), 1, 2, map[string]any{})
	if !errors.Is(err, ErrEventFull) {
		t.Fatalf("expected ErrEventFull, got %v", err)
	}
	if len(events.incrementDeltas) != 0 {
		t.Fatalf("capacity should not change when event is full")
	}
}

func TestRegistrationServiceRejectsClosedDeadline(t *testing.T) {
	events := &fakeEventRepository{event: &model.Event{
		ID: 1, IsOpen: true, Capacity: 5, RegisteredCount: 0, Deadline: time.Now().Add(-time.Hour),
	}}
	service := NewRegistrationService(events, &fakeRegistrationRepository{}, &fakeTxManager{})

	_, err := service.Register(context.Background(), 1, 2, map[string]any{})
	if !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("expected ErrRegistrationClosed, got %v", err)
	}
}

func TestRegistrationServiceRejectsDuplicateActiveRegistration(t *testing.T) {
	events := &fakeEventRepository{event: &model.Event{
		ID: 1, IsOpen: true, Capacity: 5, RegisteredCount: 0, Deadline: time.Now().Add(time.Hour),
	}}
	registrations := &fakeRegistrationRepository{existing: &model.Registration{ID: 8, Status: "registered"}}
	service := NewRegistrationService(events, registrations, &fakeTxManager{})

	_, err := service.Register(context.Background(), 1, 2, map[string]any{})
	if !errors.Is(err, ErrAlreadyRegistered) {
		t.Fatalf("expected ErrAlreadyRegistered, got %v", err)
	}
}

func TestRegistrationServiceReactivatesCancelledRegistration(t *testing.T) {
	events := &fakeEventRepository{event: &model.Event{
		ID: 1, IsOpen: true, Capacity: 5, RegisteredCount: 0, Deadline: time.Now().Add(time.Hour),
	}}
	registrations := &fakeRegistrationRepository{existing: &model.Registration{ID: 8, Status: "cancelled"}}
	service := NewRegistrationService(events, registrations, &fakeTxManager{})

	registration, err := service.Register(context.Background(), 1, 2, map[string]any{"name": "Ada"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if registration.ID != 8 || registrations.reactivated == nil {
		t.Fatalf("expected cancelled registration to be reactivated")
	}
	if len(events.incrementDeltas) != 1 || events.incrementDeltas[0] != 1 {
		t.Fatalf("expected registered_count to increment by 1")
	}
}

func TestRegistrationServiceCancelForbidden(t *testing.T) {
	events := &fakeEventRepository{}
	registrations := &fakeRegistrationRepository{existing: &model.Registration{ID: 8, UserID: 99, Status: "registered"}}
	service := NewRegistrationService(events, registrations, &fakeTxManager{})

	_, err := service.Cancel(context.Background(), 8, 2, "user")
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestCSVServiceGeneratesQuestionColumns(t *testing.T) {
	now := time.Now()
	events := &fakeEventRepository{event: &model.Event{
		ID: 1,
		Questions: []model.Question{
			{Key: "company", Label: "Company", Type: "text"},
			{Key: "diet", Label: "Diet", Type: "checkbox"},
		},
	}}
	registrations := &fakeRegistrationRepository{detailsByEvent: []model.RegistrationDetail{
		{
			Registration: model.Registration{
				ID: 12, EventID: 1, UserID: 2, Username: "alice", Status: "registered",
				RegisteredAt: &now,
				Answers:      map[string]any{"company": "ACME", "diet": []any{"vegan", "gluten-free"}},
			},
		},
	}}
	service := NewCSVService(events, registrations)

	data, err := service.EventRegistrations(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	csv := string(data)
	if !strings.Contains(csv, "company") || !strings.Contains(csv, "diet") {
		t.Fatalf("expected question columns in CSV, got %s", csv)
	}
	if !strings.Contains(csv, "gluten-free;vegan") {
		t.Fatalf("expected checkbox answer to be semicolon joined, got %s", csv)
	}
}

func TestValidateAnswers(t *testing.T) {
	questions := []model.Question{
		{Key: "name", Label: "Name", Type: "text", Required: true},
		{Key: "topics", Label: "Topics", Type: "checkbox"},
	}

	if err := validateAnswers(questions, map[string]any{}); !errors.Is(err, ErrInvalidAnswers) {
		t.Fatalf("expected required answer error, got %v", err)
	}
	if err := validateAnswers(questions, map[string]any{"name": "Ada", "topics": []any{"go"}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type fakeUserRepository struct {
	user       *model.User
	createUser *model.User
	err        error
}

func (f *fakeUserRepository) CreateUser(ctx context.Context, username, passwordHash, role string) (*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	user := &model.User{ID: 1, Username: username, PasswordHash: passwordHash, Role: role}
	f.createUser = user
	return user, nil
}

func (f *fakeUserRepository) FindUserByUsername(ctx context.Context, username string) (*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.user, nil
}

func TestAuthServiceLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUserRepository{user: &model.User{
		ID: 7, Username: "alice", PasswordHash: string(hash), Role: "user",
	}}
	service := NewAuthService(users, "secret", time.Hour)

	result, err := service.Login(context.Background(), "alice", "secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Token == "" {
		t.Fatalf("expected token")
	}
	if result.User.ID != 7 {
		t.Fatalf("expected user id 7")
	}
}
