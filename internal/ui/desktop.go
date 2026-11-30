package ui

import (
	"context"
	"fmt"
	"image/color"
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
	fullHeight    = 256
	compactWidth  = 320
	compactHeight = 52
)

type Desktop struct {
	app    fyne.App
	window fyne.Window
	engine *timer.Engine

	cancelUpdates context.CancelFunc
	closing       bool
	compact       bool
	compactWindow fyne.Window
	aboutWindow   fyne.Window

	action      timer.Action
	mode        timer.Mode
	startButton *widget.Button
	hours       *numberStepper
	minutes     *numberStepper
	seconds     *numberStepper
	clockHour   int
	clockMinute int
	clock       *scheduleControl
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
	window := createWindow(app, "PC Closer")
	window.Resize(fyne.NewSize(fullWidth, fullHeight))
	window.SetFixedSize(true)
	window.CenterOnScreen()
	window.SetPadded(false)

	d := &Desktop{app: app, window: window, engine: engine}
	d.build()
	d.configureTray()
	window.SetCloseIntercept(d.quit)
	return d
}

func (d *Desktop) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	d.cancelUpdates = cancel
	go d.updateLoop(ctx)
	showRoundedWindow(d.window)
	d.app.Run()
}

func (d *Desktop) Close() {
	if d.cancelUpdates != nil {
		d.cancelUpdates()
	}
}

func (d *Desktop) build() {
	widgetToggle := newToolbarControl("Widget", theme.ViewRestoreIcon(), d.toggleCompact)
	about := newToolbarControl("About", theme.InfoIcon(), d.showAbout)
	header := container.New(layout.NewCustomPaddedVBoxLayout(4),
		inset(d.titleBar(d.window, "PC Closer", widgetToggle, about), 0, 14),
		rule(),
	)
	d.action = timer.ActionShutdown
	d.startButton = widget.NewButtonWithIcon("Schedule shutdown", theme.NavigateNextIcon(), d.start)
	d.startButton.Importance = widget.HighImportance
	actions := d.actionCards()

	d.hours = newNumberStepper("Hours", 1, 99, d.refreshEstimate)
	d.minutes = newNumberStepper("Minutes", 30, 59, d.refreshEstimate)
	d.seconds = newNumberStepper("Seconds", 0, 59, d.refreshEstimate)
	d.durationBox = container.NewGridWithColumns(3,
		d.hours.content, d.minutes.content, d.seconds.content,
	)
	d.clockHour, d.clockMinute = 23, 30
	d.clock = newScheduleControl("23:30", "Choose local time, 23:30", false, d.openClockPicker)
	d.clock.timeDisplay = true
	d.clockBox = container.NewBorder(nil, nil, container.NewCenter(container.NewHBox(
		container.NewCenter(textLine("Local time (24h)", sizeBody, muted, true)),
		d.clock,
	)), nil)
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
	actionPane := container.NewVBox(
		container.NewCenter(textLine("Power action", 18, ink, true)),
		actions,
	)
	modeSelector := d.modeSelector()
	formSize := d.durationBox.MinSize().Max(d.clockBox.MinSize())
	formSpace := canvas.NewRectangle(color.Transparent)
	formSpace.SetMinSize(formSize)
	timing := container.New(layout.NewCustomPaddedVBoxLayout(2),
		modeSelector,
		container.NewStack(formSpace, d.durationBox, d.clockBox),
		rule(),
		container.NewStack(d.feedback, d.errorLabel),
	)
	const scheduleInset, scheduleTopInset = 10, 5
	footer := container.New(layout.NewCustomPaddedLayout(0, scheduleInset-scheduleTopInset, 0, 0), d.startButton)
	schedulePane := filledPanel(container.NewBorder(timing, footer, nil, nil), surface, line, scheduleTopInset, scheduleInset)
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
	setRoundedWindowContent(d.window, container.NewStack(background(), container.NewBorder(header, nil, nil, nil,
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
			showRoundedWindow(window)
			window.RequestFocus()
		}),
		fyne.NewMenuItem("Quit", d.quit),
	))
}

func (d *Desktop) start() {
	d.showError("")
	snapshot, err := d.engine.Start(context.Background(), d.scheduleRequest())
	if err != nil {
		d.showError(err.Error())
		return
	}
	d.refresh(snapshot)
}

func (d *Desktop) scheduleRequest() timer.Request {
	request := timer.Request{Action: d.action, Mode: d.mode}
	if d.mode == timer.ModeClock {
		request.Hour, request.Minute = d.clockHour, d.clockMinute
	} else {
		request.Duration = time.Duration(d.hours.value)*time.Hour + time.Duration(d.minutes.value)*time.Minute +
			time.Duration(d.seconds.value)*time.Second
	}
	return request
}

func (d *Desktop) refreshEstimate() {
	value := "Choose a delay greater than zero."
	if target, err := d.scheduleRequest().TargetAt(time.Now()); err == nil {
		value = target.Format("Mon, Jan 2 · 15:04")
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
		action := actionHeading(snapshot.Action)
		title := action + " scheduled"
		description := "The action will start when the timer reaches zero."
		button := "Cancel timer"
		d.statusLabel.Importance = widget.LowImportance
		if snapshot.Phase == timer.PhaseWarning {
			title = action + " starts soon"
			description = "Less than 10 seconds left. You can still cancel."
			d.statusLabel.Importance = widget.WarningImportance
			d.progress.FillColor = amber
		} else if snapshot.Phase == timer.PhaseComplete {
			title = "Action started"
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
		d.widgetView.refresh(snapshot, result, fraction)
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
		d.showError("")
		d.refreshEstimate()
		d.window.Content().Refresh()
	}
	countdown.OnTapped = func() { selectMode(timer.ModeDuration) }
	clock.OnTapped = func() { selectMode(timer.ModeClock) }
	track := canvas.NewRectangle(darkBackground())
	track.CornerRadius, track.StrokeColor, track.StrokeWidth = modeTrackRadius, line, 1
	return container.NewStack(track, inset(container.NewGridWithColumns(2, countdown, clock), modeTrackInset, modeTrackInset))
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
	current.SetCloseIntercept(d.quit)
	showRoundedWindow(current)
	current.RequestFocus()
	previous.Hide()
}

func background() fyne.CanvasObject {
	return canvas.NewRectangle(darkBackground())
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
