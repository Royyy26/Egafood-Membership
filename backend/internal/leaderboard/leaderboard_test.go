package leaderboard

import (
	"testing"
	"time"
)

func TestYearRangeUsesLocalCalendarBoundaries(t *testing.T) {
	start, end := yearRange(2024)
	if start.Year() != 2024 || start.Month() != time.January || start.Day() != 1 {
		t.Fatalf("unexpected start: %s", start)
	}
	if end.Year() != 2025 || end.Month() != time.January || end.Day() != 1 {
		t.Fatalf("unexpected end: %s", end)
	}
	if start.Location() != time.Local || end.Location() != time.Local {
		t.Fatalf("calendar boundaries must use local time: %s, %s", start.Location(), end.Location())
	}
}
