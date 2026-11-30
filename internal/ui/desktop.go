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
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/assets"
	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

const (
	fullWidth     = 624
	fullHeight    = 276
	compactWidth  = 360
	compactHeight = 196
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
	mode        timer.Mode
	startButton *widget.Button
	hours       *widget.Entry
	minutes     *widget.Entry
	seconds     *widget.Entry
	clock       *widget.Entry
	durationBox *fyne.Container
	clockBox    *fyne.Container
	errorLabel  *widget.Label
	estimate    *widget.Label
	feedback    *fyne.Container

	idleView     *fyne.Container
	runningView  *fyne.Container
	statusLabel  *widget.Label
	runningTitle *canvas.Text
	timeLabel    *canvas.Text
	targetLabel  *widget.Label
	progress     *canvas.Arc
	widgetView   *compactWidget
	cancel       *widget.Button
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
	logo := brandLogo(22)
	brand := container.NewHBox(logo, container.NewCenter(textLine("PC Closer", sizeCardTitle, ink, true)))
	widgetToggle := widget.NewButtonWithIcon("Widget", theme.ViewRestoreIcon(), d.toggleCompact)
	about := widget.NewButtonWithIcon("About", theme.InfoIcon(), d.showAbout)
	widgetToggle.Importance = widget.LowImportance
	about.Importance = widget.LowImportance
	header := container.NewVBox(
		inset(container.NewBorder(nil, nil, brand, container.NewHBox(widgetToggle, about)), 1, 14),
		rule(),
	)
	d.action = timer.ActionShutdown
	d.startButton = widget.NewButtonWithIcon("Schedule shutdown", theme.NavigateNextIcon(), d.start)
	d.startButton.Importance = widget.HighImportance
	actions := d.actionCards()

	d.hours = numericEntry("01")
	d.minutes = numericEntry("30")
	d.seconds = numericEntry("00")
	d.durationBox = container.NewGridWithColumns(3,
		field("HOURS", d.hours, 99), field("MINUTES", d.minutes, 59), field("SECONDS", d.seconds, 59),
	)
	d.clock = numericEntry("23:30")
	d.clockBox = container.NewHBox(
		container.NewCenter(textLine("Local time (24h)", sizeBody, muted, true)),
		timeInput(d.clock, 90))
	d.clockBox.Hide()

	d.errorLabel = widget.NewLabel("")
	d.errorLabel.Wrapping = fyne.TextWrapWord
	d.errorLabel.Importance = widget.DangerImportance
	d.errorLabel.Hide()
	d.estimate = widget.NewLabel("")
	d.estimate.TextStyle.Bold = true
	d.estimate.Wrapping = fyne.TextWrapWord
	d.feedback = container.NewBorder(nil, nil,
		container.NewCenter(textLine("Runs around", sizeCaption, muted, true)), nil, d.estimate)
	for _, input := range []*widget.Entry{d.hours, d.minutes, d.seconds, d.clock} {
		input.OnChanged = func(string) { d.refreshEstimate() }
	}
	actionPane := container.NewVBox(
		textLine("Power action", sizeSection, ink, true),
		actions,
	)
	modeSelector := d.modeSelector()
	formSize := d.durationBox.MinSize().Max(d.clockBox.MinSize())
	formSpace := canvas.NewRectangle(color.Transparent)
	formSpace.SetMinSize(formSize)
	timing := container.New(layout.NewCustomPaddedVBoxLayout(3),
		modeSelector,
		container.NewStack(formSpace, container.NewVBox(d.durationBox, d.clockBox)),
		rule(),
		container.NewStack(d.feedback, d.errorLabel),
	)
	schedulePane := filledPanel(container.NewBorder(timing, d.startButton, nil, nil), surface, line, 6, 10)
	d.idleView = inset(container.NewBorder(nil, nil, inset(actionPane, 0, 4), nil, schedulePane), 7, 10)

	d.statusLabel = copyLine("Waiting for the scheduled time.")
	d.runningTitle = textLine("Timer scheduled", sizeSection, ink, true)
	d.timeLabel = textLine("00:00:00", sizeCountdown, ink, true)
	d.timeLabel.TextStyle.Monospace = true
	d.targetLabel = widget.NewLabel("")
	d.targetLabel.TextStyle.Bold = true
	ringSize := canvas.NewRectangle(color.Transparent)
	ringSize.SetMinSize(fyne.NewSquareSize(164))
	track := canvas.NewArc(0, 360, .92, line)
	d.progress = canvas.NewArc(0, 0, .92, accent)
	ring := container.NewCenter(container.NewStack(ringSize, track, d.progress, container.NewCenter(container.NewVBox(
		container.NewCenter(d.timeLabel), container.NewCenter(textLine("TIME REMAINING", sizeCaption, muted, true)),
	))))
	d.cancel = widget.NewButtonWithIcon("Cancel timer", theme.CancelIcon(), d.cancelTimer)
	summary := filledPanel(container.NewBorder(nil, d.cancel, nil, nil, container.NewVBox(
		d.runningTitle, d.statusLabel, rule(), textLine("Scheduled for", sizeCaption, muted, true), d.targetLabel,
	)), surface, line, 8, 12)
	d.runningView = inset(container.NewBorder(nil, nil, inset(ring, 0, 14), nil, summary), 7, 10)
	d.runningView.Hide()
	d.window.SetContent(container.NewStack(background(), container.NewBorder(header, nil, nil, nil,
		container.NewStack(d.idleView, d.runningView))))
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
	d.showError("")
	request, err := d.scheduleRequest()
	if err != nil {
		d.showError(err.Error())
		return
	}

	snapshot, err := d.engine.Start(context.Background(), request)
	if err != nil {
		d.showError(err.Error())
		return
	}
	d.refresh(snapshot)
}

func (d *Desktop) scheduleRequest() (timer.Request, error) {
	request := timer.Request{Action: d.action, Mode: d.mode}
	if d.mode == timer.ModeClock {
		hour, minute, err := parseClock(d.clock.Text)
		request.Hour, request.Minute = hour, minute
		return request, err
	}
	fields := []struct {
		entry *widget.Entry
		limit int
		name  string
		unit  time.Duration
	}{
		{d.hours, 99, "Hours", time.Hour},
		{d.minutes, 59, "Minutes", time.Minute},
		{d.seconds, 59, "Seconds", time.Second},
	}
	for _, field := range fields {
		value, err := boundedNumber(field.entry.Text, field.limit, field.name)
		if err != nil {
			return request, err
		}
		request.Duration += time.Duration(value) * field.unit
	}
	return request, nil
}

func (d *Desktop) refreshEstimate() {
	request, err := d.scheduleRequest()
	value := "Enter a valid time to preview."
	if err == nil {
		if target, err := request.TargetAt(time.Now()); err == nil {
			value = target.Format("Mon, Jan 2 · 15:04")
		}
	}
	if d.estimate.Text != value {
		d.estimate.SetText(value)
	}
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
		d.showError(snapshot.Error)
	}
	status := "No timer scheduled"
	result := formatDuration(snapshot.Remaining)
	fraction := progressFraction(snapshot)
	if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
		d.idleView.Hide()
		d.runningView.Show()
		if d.timeLabel.Text != result {
			d.timeLabel.Text = result
			d.timeLabel.Refresh()
		}
		d.targetLabel.SetText(snapshot.Target.Format("Mon, Jan 2 · 15:04"))
		d.progress.EndAngle = 360 * fraction
		d.progress.FillColor = accent
		status = actionHeading(snapshot.Action)
		title := status + " scheduled"
		description := "The action will start when the timer reaches zero."
		button := "Cancel timer"
		d.statusLabel.Importance = widget.LowImportance
		if snapshot.Phase == timer.PhaseWarning {
			status += " starts soon"
			title = status
			description = "Less than 10 seconds left. You can still cancel."
			d.statusLabel.Importance = widget.WarningImportance
			d.progress.FillColor = amber
		} else if snapshot.Phase == timer.PhaseComplete {
			status = "Action started"
			title = status
			description = "The scheduled action was sent to your system."
			button = "Done"
		}
		if d.runningTitle.Text != title {
			d.runningTitle.Text = title
			d.runningTitle.Refresh()
		}
		d.progress.Refresh()
		d.statusLabel.SetText(description)
		d.cancel.SetText(button)
	} else {
		d.runningView.Hide()
		d.idleView.Show()
		d.refreshEstimate()
	}
	if d.widgetView != nil {
		d.widgetView.refresh(snapshot, status, result, fraction)
	}
}

func progressFraction(snapshot timer.Snapshot) float32 {
	if snapshot.Initial <= 0 {
		return 0
	}
	return float32(max(0, min(1, 1-float64(snapshot.Remaining)/float64(snapshot.Initial))))
}

func (d *Desktop) cancelTimer() {
	d.showError("")
	d.refresh(d.engine.Cancel())
}

func (d *Desktop) showError(message string) {
	if d.errorLabel.Text == message {
		return
	}
	d.errorLabel.SetText(message)
	if message == "" {
		d.errorLabel.Hide()
		d.feedback.Show()
	} else {
		d.feedback.Hide()
		d.errorLabel.Show()
	}
	d.window.Content().Refresh()
}

func (d *Desktop) modeSelector() fyne.CanvasObject {
	countdown := newScheduleControl("After a delay", "After a delay", true, nil)
	clock := newScheduleControl("At a clock time", "At a clock time", true, nil)
	countdown.setSelected(true, false)
	d.mode = timer.ModeDuration
	d.refreshEstimate()
	selectMode := func(mode timer.Mode) {
		if d.mode == mode {
			return
		}
		d.mode = mode
		countdown.setSelected(mode == timer.ModeDuration, true)
		clock.setSelected(mode == timer.ModeClock, true)
		if mode == timer.ModeClock {
			d.durationBox.Hide()
			d.clockBox.Show()
		} else {
			d.clockBox.Hide()
			d.durationBox.Show()
		}
		d.clock.Refresh()
		d.refreshEstimate()
		d.window.Content().Refresh()
	}
	countdown.OnTapped = func() { selectMode(timer.ModeDuration) }
	clock.OnTapped = func() { selectMode(timer.ModeClock) }
	return filledPanel(container.NewGridWithColumns(2, countdown, clock), darkBackground(), line, 1, 3)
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
	entry.TextStyle.Monospace = true
	entry.SetText(value)
	return entry
}

func timeInput(entry *widget.Entry, width float32) fyne.CanvasObject {
	bounds := canvas.NewRectangle(color.Transparent)
	bounds.SetMinSize(fyne.NewSize(width, 0))
	return container.NewStack(bounds, container.NewThemeOverride(entry, numericTheme{Theme()}))
}

func field(label string, entry *widget.Entry, limit int) fyne.CanvasObject {
	step := func(delta int) {
		value, _ := strconv.Atoi(strings.TrimSpace(entry.Text))
		entry.SetText(fmt.Sprintf("%02d", max(0, min(limit, value+delta))))
	}
	up := newScheduleControl("+", "Increase "+strings.ToLower(label), false, func() { step(1) })
	down := newScheduleControl("−", "Decrease "+strings.ToLower(label), false, func() { step(-1) })
	return container.NewVBox(
		container.NewCenter(textLine(label, sizeCaption, muted, true)),
		container.NewCenter(container.NewHBox(down, timeInput(entry, 48), up)),
	)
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

func darkBackground() color.Color { return color.NRGBA{R: 13, G: 21, B: 25, A: 255} }
