package model

import (
	"encoding/json"
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Question struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}

type Event struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Location        string     `json:"location"`
	StartTime       time.Time  `json:"start_time"`
	Capacity        int        `json:"capacity"`
	Deadline        time.Time  `json:"deadline"`
	IsOpen          bool       `json:"is_open"`
	RegisteredCount int        `json:"registered_count"`
	Questions       []Question `json:"questions"`
	CreatedBy       int64      `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Registration struct {
	ID           int64          `json:"id"`
	EventID      int64          `json:"event_id"`
	UserID       int64          `json:"user_id"`
	Username     string         `json:"username,omitempty"`
	Answers      map[string]any `json:"answers"`
	Status       string         `json:"status"`
	RegisteredAt *time.Time     `json:"registered_at"`
	CancelledAt  *time.Time     `json:"cancelled_at"`
}

type RegistrationDetail struct {
	Registration
	Event *Event `json:"event"`
}

func (r *Registration) UnmarshalAnswers(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		r.Answers = NormalizeAnswers(nil)
		return nil
	}
	if err := json.Unmarshal(data, &r.Answers); err != nil {
		return err
	}
	r.Answers = NormalizeAnswers(r.Answers)
	return nil
}

func (e *Event) UnmarshalQuestions(data []byte) error {
	if len(data) == 0 {
		e.Questions = []Question{}
		return nil
	}
	return json.Unmarshal(data, &e.Questions)
}
