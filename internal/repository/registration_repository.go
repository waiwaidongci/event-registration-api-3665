package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/example/event-registration-api/internal/model"
)

func (r *Repository) CreateRegistration(ctx context.Context, tx DBTX, eventID, userID int64, answers map[string]any) (*model.Registration, error) {
	const query = `
		INSERT INTO registrations (event_id, user_id, answers, status)
		VALUES ($1, $2, $3::jsonb, 'registered')
		RETURNING id, event_id, user_id, answers::text, status, registered_at, cancelled_at`

	answersJSON, err := json.Marshal(model.NormalizeAnswers(answers))
	if err != nil {
		return nil, err
	}
	return scanRegistration(tx.QueryRowContext(ctx, query, eventID, userID, string(answersJSON)))
}

func (r *Repository) ReactivateRegistration(ctx context.Context, tx DBTX, registrationID int64, answers map[string]any) (*model.Registration, error) {
	const query = `
		UPDATE registrations
		SET answers = $2::jsonb, status = 'registered', registered_at = now(), cancelled_at = NULL
		WHERE id = $1
		RETURNING id, event_id, user_id, answers::text, status, registered_at, cancelled_at`

	answersJSON, err := json.Marshal(model.NormalizeAnswers(answers))
	if err != nil {
		return nil, err
	}
	return scanRegistration(tx.QueryRowContext(ctx, query, registrationID, string(answersJSON)))
}

func (r *Repository) FindRegistrationByID(ctx context.Context, tx DBTX, registrationID int64) (*model.Registration, error) {
	const query = `
		SELECT id, event_id, user_id, answers::text, status, registered_at, cancelled_at
		FROM registrations
		WHERE id = $1`
	return scanRegistration(tx.QueryRowContext(ctx, query, registrationID))
}

func (r *Repository) FindRegistrationByIDForUpdate(ctx context.Context, tx DBTX, registrationID int64) (*model.Registration, error) {
	const query = `
		SELECT id, event_id, user_id, answers::text, status, registered_at, cancelled_at
		FROM registrations
		WHERE id = $1
		FOR UPDATE`
	return scanRegistration(tx.QueryRowContext(ctx, query, registrationID))
}

func (r *Repository) FindRegistrationByEventAndUser(ctx context.Context, tx DBTX, eventID, userID int64) (*model.Registration, error) {
	const query = `
		SELECT id, event_id, user_id, answers::text, status, registered_at, cancelled_at
		FROM registrations
		WHERE event_id = $1 AND user_id = $2`
	return scanRegistration(tx.QueryRowContext(ctx, query, eventID, userID))
}

func (r *Repository) CancelRegistration(ctx context.Context, tx DBTX, registrationID int64) (*model.Registration, error) {
	const query = `
		UPDATE registrations
		SET status = 'cancelled', cancelled_at = now()
		WHERE id = $1
		RETURNING id, event_id, user_id, answers::text, status, registered_at, cancelled_at`
	return scanRegistration(tx.QueryRowContext(ctx, query, registrationID))
}

func (r *Repository) ListRegistrationsByUser(ctx context.Context, userID int64) ([]model.RegistrationDetail, error) {
	const query = `
		SELECT
			r.id, r.event_id, r.user_id, u.username, r.answers::text, r.status, r.registered_at, r.cancelled_at,
			e.id, e.title, e.description, e.location, e.start_time, e.capacity, e.deadline,
			e.is_open, e.registered_count, e.questions::text, e.created_by, e.created_at, e.updated_at
		FROM registrations r
		JOIN users u ON u.id = r.user_id
		JOIN events e ON e.id = r.event_id
		WHERE r.user_id = $1
		ORDER BY r.registered_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRegistrationDetails(rows)
}

func (r *Repository) ListRegistrationsByEvent(ctx context.Context, eventID int64) ([]model.RegistrationDetail, error) {
	const query = `
		SELECT
			r.id, r.event_id, r.user_id, u.username, r.answers::text, r.status, r.registered_at, r.cancelled_at,
			e.id, e.title, e.description, e.location, e.start_time, e.capacity, e.deadline,
			e.is_open, e.registered_count, e.questions::text, e.created_by, e.created_at, e.updated_at
		FROM registrations r
		JOIN users u ON u.id = r.user_id
		JOIN events e ON e.id = r.event_id
		WHERE r.event_id = $1
		ORDER BY r.registered_at ASC`

	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRegistrationDetails(rows)
}

func scanRegistration(row *sql.Row) (*model.Registration, error) {
	var registration model.Registration
	var answers []byte
	err := row.Scan(
		&registration.ID,
		&registration.EventID,
		&registration.UserID,
		&answers,
		&registration.Status,
		&registration.RegisteredAt,
		&registration.CancelledAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := registration.UnmarshalAnswers(answers); err != nil {
		return nil, err
	}
	return &registration, nil
}

func scanRegistrationDetails(rows *sql.Rows) ([]model.RegistrationDetail, error) {
	var details []model.RegistrationDetail
	for rows.Next() {
		var detail model.RegistrationDetail
		var answers []byte
		var event model.Event
		var questions []byte
		err := rows.Scan(
			&detail.ID,
			&detail.EventID,
			&detail.UserID,
			&detail.Username,
			&answers,
			&detail.Status,
			&detail.RegisteredAt,
			&detail.CancelledAt,
			&event.ID,
			&event.Title,
			&event.Description,
			&event.Location,
			&event.StartTime,
			&event.Capacity,
			&event.Deadline,
			&event.IsOpen,
			&event.RegisteredCount,
			&questions,
			&event.CreatedBy,
			&event.CreatedAt,
			&event.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if err := detail.UnmarshalAnswers(answers); err != nil {
			return nil, err
		}
		if err := event.UnmarshalQuestions(questions); err != nil {
			return nil, err
		}
		detail.Event = &event
		details = append(details, detail)
	}
	return details, rows.Err()
}

func NewNullableTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
