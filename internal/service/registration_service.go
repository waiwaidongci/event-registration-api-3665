package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/example/event-registration-api/internal/model"
	"github.com/example/event-registration-api/internal/repository"
)

type RegistrationRepository interface {
	CreateRegistration(ctx context.Context, tx repository.DBTX, eventID, userID int64, answers map[string]any) (*model.Registration, error)
	ReactivateRegistration(ctx context.Context, tx repository.DBTX, registrationID int64, answers map[string]any) (*model.Registration, error)
	FindRegistrationByID(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error)
	FindRegistrationByIDForUpdate(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error)
	FindRegistrationByEventAndUser(ctx context.Context, tx repository.DBTX, eventID, userID int64) (*model.Registration, error)
	CancelRegistration(ctx context.Context, tx repository.DBTX, registrationID int64) (*model.Registration, error)
	ListRegistrationsByUser(ctx context.Context, userID int64) ([]model.RegistrationDetail, error)
	ListRegistrationsByEvent(ctx context.Context, eventID int64) ([]model.RegistrationDetail, error)
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(tx *sql.Tx) error) error
}

type RegistrationService struct {
	events        EventRepository
	registrations RegistrationRepository
	tx            TxManager
}

func NewRegistrationService(events EventRepository, registrations RegistrationRepository, tx TxManager) *RegistrationService {
	return &RegistrationService{events: events, registrations: registrations, tx: tx}
}

func (s *RegistrationService) Register(ctx context.Context, eventID, userID int64, answers map[string]any) (*model.Registration, error) {
	var registration *model.Registration
	err := s.tx.WithinTx(ctx, func(tx *sql.Tx) error {
		event, err := s.events.FindEventByIDForUpdate(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if event == nil {
			return ErrEventNotFound
		}
		if !event.IsOpen || !event.Deadline.After(time.Now()) {
			return ErrRegistrationClosed
		}
		if event.RegisteredCount >= event.Capacity {
			return ErrEventFull
		}
		if err := validateAnswers(event.Questions, answers); err != nil {
			return err
		}

		existing, err := s.registrations.FindRegistrationByEventAndUser(ctx, tx, eventID, userID)
		if err != nil {
			return err
		}
		if existing != nil && existing.Status == "registered" {
			return ErrAlreadyRegistered
		}

		if existing == nil {
			registration, err = s.registrations.CreateRegistration(ctx, tx, eventID, userID, answers)
		} else {
			registration, err = s.registrations.ReactivateRegistration(ctx, tx, existing.ID, answers)
		}
		if err != nil {
			return err
		}

		if err := s.events.IncrementRegisteredCount(ctx, tx, eventID, 1); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return registration, nil
}

func (s *RegistrationService) Cancel(ctx context.Context, registrationID, userID int64, role string) (*model.Registration, error) {
	var registration *model.Registration
	err := s.tx.WithinTx(ctx, func(tx *sql.Tx) error {
		initial, err := s.registrations.FindRegistrationByID(ctx, tx, registrationID)
		if err != nil {
			return err
		}
		if initial == nil {
			return ErrRegistrationNotFound
		}
		if role != "admin" && initial.UserID != userID {
			return ErrForbidden
		}

		if _, err := s.events.FindEventByIDForUpdate(ctx, tx, initial.EventID); err != nil {
			return err
		}

		locked, err := s.registrations.FindRegistrationByIDForUpdate(ctx, tx, registrationID)
		if err != nil {
			return err
		}
		if locked == nil {
			return ErrRegistrationNotFound
		}
		if locked.Status == "cancelled" {
			registration = locked
			return ErrAlreadyCancelled
		}

		registration, err = s.registrations.CancelRegistration(ctx, tx, registrationID)
		if err != nil {
			return err
		}
		return s.events.IncrementRegisteredCount(ctx, tx, initial.EventID, -1)
	})
	if err != nil {
		return nil, err
	}
	return registration, nil
}

func (s *RegistrationService) ListByUser(ctx context.Context, userID int64) ([]model.RegistrationDetail, error) {
	return s.registrations.ListRegistrationsByUser(ctx, userID)
}

func (s *RegistrationService) ListByEvent(ctx context.Context, eventID int64) ([]model.RegistrationDetail, error) {
	event, err := s.events.FindEventByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}
	return s.registrations.ListRegistrationsByEvent(ctx, eventID)
}

func validateAnswers(questions []model.Question, answers map[string]any) error {
	if answers == nil {
		answers = map[string]any{}
	}

	for _, question := range questions {
		value, exists := answers[question.Key]
		if question.Required && (!exists || isEmptyAnswer(value)) {
			return fmt.Errorf("%w: %s is required", ErrInvalidAnswers, question.Key)
		}
		if !exists {
			continue
		}

		switch question.Type {
		case "text", "textarea", "select":
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%w: %s must be a string", ErrInvalidAnswers, question.Key)
			}
		case "checkbox":
			if !isCheckboxArray(value) {
				return fmt.Errorf("%w: %s must be an array", ErrInvalidAnswers, question.Key)
			}
		}
	}
	return nil
}

func isEmptyAnswer(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	default:
		return false
	}
}

func isCheckboxArray(value any) bool {
	switch value.(type) {
	case []any, []string:
		return true
	default:
		return false
	}
}

func answersToJSON(answers map[string]any) ([]byte, error) {
	if answers == nil {
		answers = map[string]any{}
	}
	return json.Marshal(answers)
}

func IsKnownServiceError(err error) bool {
	return errors.Is(err, ErrInvalidCredentials) ||
		errors.Is(err, ErrUsernameTaken) ||
		errors.Is(err, ErrEventNotFound) ||
		errors.Is(err, ErrEventFull) ||
		errors.Is(err, ErrRegistrationClosed) ||
		errors.Is(err, ErrAlreadyRegistered) ||
		errors.Is(err, ErrRegistrationNotFound) ||
		errors.Is(err, ErrAlreadyCancelled) ||
		errors.Is(err, ErrForbidden) ||
		errors.Is(err, ErrInvalidAnswers)
}
