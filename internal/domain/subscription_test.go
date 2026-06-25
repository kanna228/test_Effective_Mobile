package domain

import (
	"encoding/json"
	"testing"
)

func TestParseMonthDate(t *testing.T) {
	t.Parallel()

	date, err := ParseMonthDate("07-2025")
	if err != nil {
		t.Fatalf("expected valid date: %v", err)
	}
	if got := date.Format(MonthLayout); got != "07-2025" {
		t.Fatalf("expected 07-2025, got %s", got)
	}
}

func TestParseMonthDateRejectsInvalidFormat(t *testing.T) {
	t.Parallel()

	if _, err := ParseMonthDate("2025-07"); err == nil {
		t.Fatal("expected invalid date format error")
	}
}

func TestMonthDateJSON(t *testing.T) {
	t.Parallel()

	var payload struct {
		StartDate MonthDate `json:"start_date"`
	}

	if err := json.Unmarshal([]byte(`{"start_date":"07-2025"}`), &payload); err != nil {
		t.Fatalf("unmarshal month date: %v", err)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal month date: %v", err)
	}
	if string(data) != `{"start_date":"07-2025"}` {
		t.Fatalf("unexpected json: %s", data)
	}
}
