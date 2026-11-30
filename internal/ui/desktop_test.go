package ui

import (
	"testing"
	"time"
)

func TestParseClock(t *testing.T) {
	hour, minute, err := parseClock("23:30")
	if err != nil || hour != 23 || minute != 30 {
		t.Fatalf("parseClock = %d:%d, %v", hour, minute, err)
	}
	for _, input := range []string{"24:00", "12:60", "noon", "1:2:3"} {
		if _, _, err := parseClock(input); err == nil {
			t.Fatalf("parseClock(%q) succeeded", input)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	if got := formatDuration(90*time.Minute + 3*time.Second); got != "01:30:03" {
		t.Fatalf("formatDuration = %q", got)
	}
}
