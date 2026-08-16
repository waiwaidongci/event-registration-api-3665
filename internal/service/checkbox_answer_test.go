package service

import (
	"testing"

	"github.com/example/event-registration-api/internal/model"
)

func TestRegistrationServiceAcceptsJSONCheckboxList(t *testing.T) {
	questions := []model.Question{
		{Key: "diet", Label: "Diet", Type: "checkbox"},
	}

	err := validateAnswers(questions, map[string]any{"diet": []any{"vegan", "gluten-free"}})
	if err != nil {
		t.Fatalf("expected JSON checkbox list to be accepted, got %v", err)
	}
}
