package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"time"
)

type CSVService struct {
	events        EventRepository
	registrations RegistrationRepository
}

func NewCSVService(events EventRepository, registrations RegistrationRepository) *CSVService {
	return &CSVService{events: events, registrations: registrations}
}

func (s *CSVService) EventRegistrations(ctx context.Context, eventID int64) ([]byte, error) {
	event, err := s.events.FindEventByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}

	registrations, err := s.registrations.ListRegistrationsByEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	headers := []string{"registration_id", "username", "status", "registered_at", "cancelled_at"}
	for _, question := range event.Questions {
		headers = append(headers, question.Key)
	}
	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	for _, registration := range registrations {
		row := []string{
			strconv.FormatInt(registration.ID, 10),
			registration.Username,
			registration.Status,
			formatTime(registration.RegisteredAt),
			formatTime(registration.CancelledAt),
		}
		for _, question := range event.Questions {
			row = append(row, formatAnswer(registration.Answers[question.Key]))
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func formatTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.RFC3339)
}

func formatAnswer(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, fmt.Sprintf("%v", item))
		}
		sort.Strings(parts)
		return joinNonEmpty(parts, ";")
	case []string:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, fmt.Sprintf("%v", item))
		}
		sort.Strings(parts)
		return joinNonEmpty(parts, ";")
	default:
		return fmt.Sprintf("%v", v)
	}
}

func joinNonEmpty(parts []string, separator string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += separator
		}
		result += part
	}
	return result
}
