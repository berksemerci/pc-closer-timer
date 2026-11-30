package ui

import (
	"context"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/assets"
	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

const (
	fullWidth     = 480
	fullHeight    = 760
	compactWidth  = 360
	compactHeight = 220
)

type Desktop struct {
	app    fyne.App
	window fyne.Window
	engine *timer.Engine

	cancelUpdates context.CancelFunc
	compact       bool
	compactWindow fyne.Window
	aboutWindow   fyne.Window

	action      timer.Action
	mode        *widget.RadioGroup
	hours       *widget.Entry
	minutes     *widget.Entry
	seconds     *widget.Entry
	clock       *widget.Entry
	durationBox *fyne.Container
	clockBox    *fyne.Container
	errorLabel  *widget.Label

	idleView      *fyne.Container
	runningView   *fyne.Container
	statusLabel   *widget.Label
	timeLabel     *canvas.Text
	targetLabel   *widget.Label
	progress      *canvas.Arc
	compactState  *widget.Label
	compactTime   *widget.Label
	compactError  *widget.Label
	compactCancel *widget.Button
	cancel        *widget.Button
}

func New(app fyne.App, engine *timer.Engine) *Desktop {
	window := app.NewWindow("PC Closer")
	window.Resize(fyne.NewSize(fullWidth, fullHeight))
	window.SetFixedSize(true)
	window.CenterOnScreen()
	window.SetPadded(false)

	d := &Desktop{app: app, window: window, engine: engine}
	d.build()
	d.configureTray()
	window.SetCloseIntercept(window.Hide)
	return d
}

func (d *Desktop) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	d.cancelUpdates = cancel
	go d.updateLoop(ctx)
	d.window.ShowAndRun()
}

func (d *Desktop) Close() {
	if d.cancelUpdates != nil {
		d.cancelUpdates()
	}
}

func (d *Desktop) build() {
	brand := textLine("PC CLOSER", 14, cyan(), true)
	widgetToggle := widget.NewButtonWithIcon("Widget", theme.ViewRestoreIcon(), d.toggleCompact)
	about := widget.NewButtonWithIcon("About", theme.InfoIcon(), d.showAbout)
	header := inset(container.NewBorder(nil, nil, brand, container.NewHBox(widgetToggle, about)), 10, 18)
	actions := d.actionCards()

	d.hours = numericEntry("01")
	d.minutes = numericEntry("30")
	d.seconds = numericEntry("00")
	d.durationBox = container.NewGridWithColumns(3,
		field("HOURS", d.hours, 99), field("MINUTES", d.minutes, 59), field("SECONDS", d.seconds, 59),
	)
	d.clock = numericEntry("23:30")
	d.clockBox = container.NewVBox(widget.NewLabel("LOCAL TIME (HH:MM)"), d.clock,
		widget.NewLabel("If the time has passed, the action runs tomorrow."))
	d.clockBox.Hide()

	d.mode = widget.NewRadioGroup([]string{"Countdown", "At a time"}, func(value string) {
		if value == "At a time" {
			d.durationBox.Hide()
			d.clockBox.Show()
			return
		}
		d.clockBox.Hide()
		d.durationBox.Show()
	})
	d.mode.Horizontal = true
	d.mode.Required = true
	d.mode.SetSelected("Countdown")

	d.errorLabel = widget.NewLabel("")
	d.errorLabel.Wrapping = fyne.TextWrapWord
	start := widget.NewButtonWithIcon("Start timer", theme.MediaPlayIcon(), d.start)
	start.Importance = widget.HighImportance
	idleBody := container.NewVBox(
		textLine("POWER TIMER", 11, muted, true),
		inset(textLine("Schedule a power action", 28, ink, true), 5, 0),
		actions,
		panel(container.NewVBox(d.mode, d.durationBox, d.clockBox)),
		d.errorLabel,
		start,
		textLine("You can cancel until the action starts.", 12, muted, false),
	)
	d.idleView = inset(container.NewVScroll(idleBody), 8, 18)

	d.statusLabel = widget.NewLabelWithStyle("TIMER ACTIVE", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	d.timeLabel = textLine("00:00:00", 32, ink, true)
	d.timeLabel.TextStyle.Monospace = true
	d.targetLabel = widget.NewLabel("")
	d.targetLabel.Alignment = fyne.TextAlignCenter
	ringSize := canvas.NewRectangle(color.Transparent)
	ringSize.SetMinSize(fyne.NewSize(220, 220))
	track := canvas.NewArc(0, 360, .95, line)
	d.progress = canvas.NewArc(0, 0, .95, cyan())
	ring := container.NewCenter(container.NewStack(ringSize, track, d.progress, container.NewCenter(d.timeLabel)))
	d.cancel = widget.NewButtonWithIcon("Cancel timer", theme.CancelIcon(), d.cancelTimer)
	d.runningView = container.NewCenter(container.NewVBox(d.statusLabel, ring, d.targetLabel, d.cancel))
	d.runningView.Hide()
	d.window.SetContent(container.NewStack(background(), container.NewBorder(header, nil, nil, nil,
		container.NewStack(d.idleView, d.runningView))))
}

func (d *Desktop) buildCompact() {
	d.compactWindow = d.app.NewWindow("PC Closer · Widget")
	d.compactWindow.SetFixedSize(true)
	if window, ok := d.compactWindow.(desktop.Window); ok {
		window.RequestAlwaysOnTop()
	}
	d.compactState = widget.NewLabelWithStyle("TIMER READY", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	d.compactTime = widget.NewLabelWithStyle("00:00:00", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true, Bold: true})
	d.compactError = widget.NewLabel("")
	d.compactError.Wrapping = fyne.TextWrapWord
	d.compactCancel = widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), d.cancelTimer)
	full := widget.NewButtonWithIcon("Full view", theme.ViewFullScreenIcon(), d.toggleCompact)
	d.compactWindow.SetContent(container.NewStack(background(), container.NewPadded(container.NewVBox(
		textLine("PC CLOSER", 13, cyan(), true), d.compactState, d.compactTime, d.compactError,
		container.NewHBox(full, d.compactCancel),
	))))
	d.compactWindow.Resize(fyne.NewSize(compactWidth, compactHeight))
	d.compactWindow.CenterOnScreen()
}

func (d *Desktop) configureTray() {
	desktopApp, ok := d.app.(desktop.App)
	if !ok {
		return
	}
	desktopApp.SetSystemTrayIcon(assets.AppIcon)
	desktopApp.SetSystemTrayWindow(d.window)
	desktopApp.SetSystemTrayMenu(fyne.NewMenu("PC Closer",
		fyne.NewMenuItem("Show PC Closer", func() {
			window := d.window
			if d.compact {
				window = d.compactWindow
			}
			window.Show()
			window.RequestFocus()
		}),
		fyne.NewMenuItem("Quit", d.app.Quit),
	))
}

func (d *Desktop) start() {
	d.errorLabel.SetText("")
	request := timer.Request{Action: d.action}
	if d.mode.Selected == "At a time" {
		hour, minute, err := parseClock(d.clock.Text)
		if err != nil {
			d.errorLabel.SetText(err.Error())
			return
		}
		request.Mode = timer.ModeClock
		request.Hour = hour
		request.Minute = minute
	} else {
		hours, err := boundedNumber(d.hours.Text, 99, "saat")
		if err != nil {
			d.errorLabel.SetText(err.Error())
			return
		}
		minutes, err := boundedNumber(d.minutes.Text, 59, "dakika")
		if err != nil {
			d.errorLabel.SetText(err.Error())
			return
		}
		seconds, err := boundedNumber(d.seconds.Text, 59, "saniye")
		if err != nil {
			d.errorLabel.SetText(err.Error())
			return
		}
		request.Mode = timer.ModeDuration
		request.Duration = time.Duration(hours*3600+minutes*60+seconds) * time.Second
	}

	snapshot, err := d.engine.Start(context.Background(), request)
	if err != nil {
		d.errorLabel.SetText(err.Error())
		return
	}
	d.refresh(snapshot)
}

func (d *Desktop) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.engine.Reconcile(ctx)
			fyne.Do(func() {
				if ctx.Err() == nil {
					d.refresh(d.engine.Snapshot())
				}
			})
		}
	}
}

func (d *Desktop) refresh(snapshot timer.Snapshot) {
	if snapshot.Error != "" {
		d.errorLabel.SetText(snapshot.Error)
	}
	status := "TIMER READY"
	result := formatDuration(snapshot.Remaining)
	if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
		d.idleView.Hide()
		d.runningView.Show()
		if d.timeLabel.Text != result {
			d.timeLabel.Text = result
			d.timeLabel.Refresh()
		}
		d.targetLabel.SetText(snapshot.Target.Format("Scheduled for Mon, 15:04"))
		if snapshot.Initial > 0 {
			d.progress.EndAngle = float32(360 * max(0, min(1, 1-float64(snapshot.Remaining)/float64(snapshot.Initial))))
		}
		d.progress.FillColor = cyan()
		status = actionHeading(snapshot.Action)
		if snapshot.Phase == timer.PhaseWarning {
			status += " · STARTING SOON"
			d.progress.FillColor = amber
		} else if snapshot.Phase == timer.PhaseComplete {
			status = "ACTION STARTED"
		}
		d.progress.Refresh()
		d.statusLabel.SetText(status)
	} else {
		d.runningView.Hide()
		d.idleView.Show()
	}
	if d.compactWindow != nil {
		d.compactState.SetText(status)
		d.compactTime.SetText(result)
		d.compactError.SetText(snapshot.Error)
		if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
			d.compactCancel.Show()
		} else {
			d.compactCancel.Hide()
		}
	}
}

func (d *Desktop) cancelTimer() {
	d.errorLabel.SetText("")
	d.refresh(d.engine.Cancel())
}

func (d *Desktop) toggleCompact() {
	d.compact = !d.compact
	current, previous := d.window, d.compactWindow
	if d.compact {
		if d.compactWindow == nil {
			d.buildCompact()
		}
		current, previous = d.compactWindow, d.window
	}
	d.refresh(d.engine.Snapshot())
	if desktopApp, ok := d.app.(desktop.App); ok {
		desktopApp.SetSystemTrayWindow(current)
	}
	current.SetCloseIntercept(current.Hide)
	current.Show()
	current.RequestFocus()
	previous.Hide()
}

func numericEntry(value string) *widget.Entry {
	entry := widget.NewEntry()
	entry.SetText(value)
	return entry
}

func field(label string, entry *widget.Entry, limit int) fyne.CanvasObject {
	step := func(delta int) {
		value, _ := strconv.Atoi(strings.TrimSpace(entry.Text))
		entry.SetText(fmt.Sprintf("%02d", max(0, min(limit, value+delta))))
	}
	up := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() { step(1) })
	down := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() { step(-1) })
	return container.NewVBox(widget.NewLabelWithStyle(label, fyne.TextAlignCenter, fyne.TextStyle{}),
		container.NewBorder(nil, nil, nil, container.NewVBox(up, down), entry))
}

func background() fyne.CanvasObject {
	return canvas.NewRectangle(darkBackground())
}

func boundedNumber(value string, maximum int, label string) (int, error) {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || number < 0 || number > maximum {
		return 0, fmt.Errorf("%s must be between 0 and %d", label, maximum)
	}
	return number, nil
}

func parseClock(value string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("enter a local time in HH:MM format")
	}
	hour, err := boundedNumber(parts[0], 23, "Hours")
	if err != nil {
		return 0, 0, err
	}
	minute, err := boundedNumber(parts[1], 59, "Minutes")
	if err != nil {
		return 0, 0, err
	}
	return hour, minute, nil
}

func formatDuration(value time.Duration) string {
	value = max(0, value)
	seconds := int64(value / time.Second)
	if value%time.Second != 0 {
		seconds++
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds%3600)/60, seconds%60)
}

func cyan() color.Color { return color.NRGBA{R: 77, G: 216, B: 255, A: 255} }

func darkBackground() color.Color { return color.NRGBA{R: 9, G: 11, B: 16, A: 255} }
