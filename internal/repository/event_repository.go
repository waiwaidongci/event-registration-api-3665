package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/example/event-registration-api/internal/model"
)

const eventColumns = `
	id, title, description, location, start_time, capacity, deadline,
	is_open, registered_count, questions::text, created_by, created_at, updated_at`

func (r *Repository) CreateEvent(ctx context.Context, event *model.Event) (*model.Event, error) {
	const query = `
		INSERT INTO events (
			title, description, location, start_time, capacity, deadline,
			is_open, registered_count, questions, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10)
		RETURNING ` + eventColumns

	questions, err := json.Marshal(event.Questions)
	if err != nil {
		return nil, err
	}

	var created model.Event
	var createdQuestions []byte
	err = r.db.QueryRowContext(ctx, query,
		event.Title,
		event.Description,
		event.Location,
		event.StartTime,
		event.Capacity,
		event.Deadline,
		event.IsOpen,
		event.RegisteredCount,
		string(questions),
		event.CreatedBy,
	).Scan(
		&created.ID,
		&created.Title,
		&created.Description,
		&created.Location,
		&created.StartTime,
		&created.Capacity,
		&created.Deadline,
		&created.IsOpen,
		&created.RegisteredCount,
		&createdQuestions,
		&created.CreatedBy,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := created.UnmarshalQuestions(createdQuestions); err != nil {
		return nil, err
	}
	return &created, nil
}

func (r *Repository) FindEventByID(ctx context.Context, id int64) (*model.Event, error) {
	return r.findEvent(ctx, r.db, `SELECT `+eventColumns+` FROM events WHERE id = $1`, id)
}

func (r *Repository) FindEventByIDForUpdate(ctx context.Context, tx DBTX, id int64) (*model.Event, error) {
	return r.findEvent(ctx, tx, `SELECT `+eventColumns+` FROM events WHERE id = $1 FOR UPDATE`, id)
}

func (r *Repository) ListOpenEvents(ctx context.Context, limit, offset int) ([]model.Event, error) {
	const query = `
		SELECT ` + eventColumns + `
		FROM events
		WHERE is_open = true AND deadline > now() AND start_time > now()
		ORDER BY deadline ASC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.Event
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *event)
	}
	return events, rows.Err()
}

func (r *Repository) ListEventsByAdmin(ctx context.Context, adminID int64, limit, offset int) ([]model.Event, error) {
	const query = `
		SELECT ` + eventColumns + `
		FROM events
		WHERE created_by = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, adminID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.Event
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *event)
	}
	return events, rows.Err()
}

func (r *Repository) IncrementRegisteredCount(ctx context.Context, tx DBTX, eventID int64, delta int) error {
	const query = `
		UPDATE events
		SET registered_count = registered_count + $2, updated_at = now()
		WHERE id = $1`

	_, err := tx.ExecContext(ctx, query, eventID, delta)
	return err
}

func (r *Repository) findEvent(ctx context.Context, tx DBTX, query string, args ...any) (*model.Event, error) {
	row := tx.QueryRowContext(ctx, query, args...)
	return scanEvent(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEvent(row scanner) (*model.Event, error) {
	var event model.Event
	var questions []byte
	err := row.Scan(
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
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := event.UnmarshalQuestions(questions); err != nil {
		return nil, err
	}
	if event.Questions == nil {
		event.Questions = []model.Question{}
	}
	return &event, nil
}

func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint")
}
