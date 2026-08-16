package service

import (
	"strings"
	"testing"
)

func TestAnswersToJSONNeverEmitsNull(t *testing.T) {
	data, err := answersToJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) == "null" {
		t.Fatalf("expected JSON object, got %s", data)
	}
}
