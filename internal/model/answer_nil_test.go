package model

import "testing"

func TestUnmarshalAnswersNullProducesEmptyMap(t *testing.T) {
	var registration Registration
	if err := registration.UnmarshalAnswers([]byte("null")); err != nil {
		t.Fatal(err)
	}
	if registration.Answers == nil || len(registration.Answers) != 0 {
		t.Fatalf("expected non-nil empty answers map, got %#v", registration.Answers)
	}
}
