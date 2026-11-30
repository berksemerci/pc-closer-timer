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

func TestViewsFitShorterWindows(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	assertFits := func(name string, window fyne.Window, width, height float32) {
		t.Helper()
		minimum := window.Content().MinSize()
		if minimum.Width > width || minimum.Height > height {
			t.Errorf("%s requires %v, window is %v", name, minimum, fyne.NewSize(width, height))
		}
	}

	assertFits("delay mode", d.window, fullWidth, fullHeight)
	d.showError("Enter a delay greater than zero.")
	assertFits("delay mode with validation error", d.window, fullWidth, fullHeight)
	d.showError("")
	d.mode = timer.ModeClock
	d.durationBox.Hide()
	d.clockBox.Show()
	d.refreshEstimate()
	assertFits("clock-time mode", d.window, fullWidth, fullHeight)
	d.showError("Enter a local time in HH:MM format.")
	assertFits("clock-time mode with validation error", d.window, fullWidth, fullHeight)

	snapshot := timer.Snapshot{
		Action: timer.ActionShutdown, Phase: timer.PhaseWarning,
		Remaining: 9 * time.Second, Initial: time.Minute, Target: time.Now().Add(9 * time.Second),
	}
	d.buildCompact()
	d.refresh(snapshot)
	assertFits("final warning", d.window, fullWidth, fullHeight)
	assertFits("compact warning", d.compactWindow, compactWidth, compactHeight)

	d.refresh(timer.Snapshot{Phase: timer.PhaseIdle, Error: "Native power actions are disabled."})
	assertFits("compact error", d.compactWindow, compactWidth, compactHeight)
}
