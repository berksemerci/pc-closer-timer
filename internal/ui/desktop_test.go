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

func TestTimingControlsKeepSelectionAndGeometry(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	content := d.window.Content()
	content.Resize(fyne.NewSize(fullWidth, fullHeight))
	controls := map[string]*scheduleControl{}
	var findControls func(fyne.CanvasObject)
	findControls = func(obj fyne.CanvasObject) {
		switch item := obj.(type) {
		case *scheduleControl:
			controls[item.accessibleName] = item
		case *fyne.Container:
			for _, child := range item.Objects {
				findControls(child)
			}
		}
	}
	findControls(content)
	minus, plus := controls["Decrease minutes"], controls["Increase minutes"]
	delay, clock := controls["After a delay"], controls["At a clock time"]
	if minus == nil || plus == nil || delay == nil || clock == nil {
		t.Fatal("expected delay, clock, and minute controls")
	}

	size := plus.Size()
	if d.minutes.Size().Width > 55 {
		t.Fatalf("minute input is wider than the compact design: %v", d.minutes.Size())
	}
	test.Tap(plus)
	test.Tap(plus)
	minus.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if d.minutes.Text != "31" || plus.Size() != size || plus.emphasis != 0 || plus.animation != nil {
		t.Fatalf("step feedback changed geometry or failed to settle (minutes %s, size %v)", d.minutes.Text, plus.Size())
	}
	d.minutes.SetText("59")
	test.Tap(plus)
	if d.minutes.Text != "59" {
		t.Fatalf("minutes exceeded their upper bound: %s", d.minutes.Text)
	}

	feedbackPosition := app.Driver().AbsolutePositionForObject(d.feedback)
	test.Tap(clock)
	if d.mode != timer.ModeClock || delay.selected || !clock.selected || !d.clockBox.Visible() || d.durationBox.Visible() {
		t.Fatal("clock selection did not match the visible form")
	}
	if clock.emphasis != 1 || delay.emphasis != 0 || clock.AccessibilityLabel() != "At a clock time, selected" {
		t.Fatal("clock selection did not settle or announce its selected state")
	}
	if d.clock.Size().Width > 100 {
		t.Fatalf("clock input is wider than the compact design: %v", d.clock.Size())
	}
	if got := app.Driver().AbsolutePositionForObject(d.feedback); got != feedbackPosition {
		t.Fatalf("switching modes moved the feedback from %v to %v", feedbackPosition, got)
	}
	delay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if d.mode != timer.ModeDuration || !delay.selected || clock.selected || !d.durationBox.Visible() || d.clockBox.Visible() {
		t.Fatal("keyboard activation did not restore the delay form")
	}
}

func TestCompactWidgetShowsProgressAndActionState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	d.buildCompact()
	d.compactWindow.Content().Resize(fyne.NewSize(compactWidth, compactHeight))
	view := d.widgetView
	fullPosition := app.Driver().AbsolutePositionForObject(view.full)
	target := time.Date(2026, time.November, 30, 23, 30, 0, 0, time.Local)
	d.refresh(timer.Snapshot{
		Action: timer.ActionSleep, Phase: timer.PhaseWarning,
		Initial: 40 * time.Second, Remaining: 8 * time.Second, Target: target,
	})
	d.compactWindow.Content().Resize(fyne.NewSize(compactWidth, compactHeight))
	if view.digits.Text != "00:00:08" || view.status.Text != "Soon" || !view.cancel.Visible() ||
		view.meter.fraction != .8 || view.fill.FillColor != amber || view.fill.Size().Width <= 0 ||
		view.progress.Position().Y >= compactHeight || app.Driver().AbsolutePositionForObject(view.cancel).X <= 0 {
		t.Fatalf("widget warning or controls missing: status=%q progress=%v cancel at %v",
			view.status.Text, view.fill.Size(), app.Driver().AbsolutePositionForObject(view.cancel))
	}

	d.refresh(timer.Snapshot{Phase: timer.PhaseIdle})
	if view.cancel.Visible() || view.meter.fraction != 0 || view.fill.Size().Width != 0 ||
		view.digits.Text != "00:00:00" || view.status.Text != "Ready" {
		t.Fatal("widget did not reset after returning to idle")
	}
	if !view.full.Visible() || app.Driver().AbsolutePositionForObject(view.full) != fullPosition {
		t.Fatal("full-view control moved or disappeared after cancelling")
	}
}
