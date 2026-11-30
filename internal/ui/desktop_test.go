package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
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

func TestActionTilesActivateByPointerAndKeyboard(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	d := &Desktop{startButton: widget.NewButton("", nil)}
	cards := d.actionCards()
	restart := cards.Objects[1].(*actionTile)
	test.Tap(restart)
	if d.action != timer.ActionRestart || !restart.selected || d.startButton.Text != "Schedule restart" {
		t.Fatal("click did not select restart")
	}
	sleep := cards.Objects[2].(*actionTile)
	sleep.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if d.action != timer.ActionSleep || restart.selected || !sleep.selected {
		t.Fatal("Enter did not move selection to sleep")
	}
}

func TestFormatDuration(t *testing.T) {
	if got := formatDuration(90*time.Minute + 3*time.Second); got != "01:30:03" {
		t.Fatalf("formatDuration = %q", got)
	}
}
