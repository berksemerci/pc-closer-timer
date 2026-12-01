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

	cancelUpdates  context.CancelFunc
	closing        bool
	compact        bool
	compactWindow  fyne.Window
	aboutWindow    fyne.Window
	settingsWindow fyne.Window

	settings Settings
	services Services
	updates  updateState

	action      timer.Action
	mode        timer.Mode
	startButton *widget.Button
	hours       *numberStepper
	minutes     *numberStepper
	seconds     *numberStepper
	clockHour   int
	clockMinute int
	duration    [3]int // hours, minutes, seconds kept across rebuilds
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

	d := &Desktop{app: app, window: window, engine: engine, services: defaultServices()}
	d.settings = loadSettings(app.Preferences())
	d.applyAppearance()
	d.action, d.mode = timer.ActionShutdown, timer.ModeDuration
	d.duration = [3]int{1, 30, 0}
	d.clockHour, d.clockMinute = 23, 30
	d.build()
	d.configureTray()
	window.SetCloseIntercept(d.quit)
	return d
}

func (d *Desktop) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	d.cancelUpdates = cancel
	go d.updateLoop(ctx)
	if d.settings.CheckUpdates {
		d.checkForUpdates(true)
	}
	showRoundedWindow(d.window)
	d.app.Run()
}

func (d *Desktop) Close() {
	if d.cancelUpdates != nil {
		d.cancelUpdates()
	}
}

func (d *Desktop) build() {
	widgetToggle := newToolbarControl(T("Widget"), theme.ViewRestoreIcon(), d.toggleCompact)
	settings := newToolbarControl(T("Settings"), theme.SettingsIcon(), d.showSettings)
	about := newToolbarControl(T("About"), theme.InfoIcon(), d.showAbout)
	header := container.New(layout.NewCustomPaddedVBoxLayout(4),
		inset(d.titleBar(d.window, "PC Closer", widgetToggle, settings, about), 0, 14),
		rule(),
	)
	d.startButton = widget.NewButtonWithIcon("", theme.NavigateNextIcon(), d.start)
	d.startButton.Importance = widget.HighImportance
	actions := d.actionCards()

	d.hours = newNumberStepper("Hours", d.duration[0], 99, d.refreshEstimate)
	d.minutes = newNumberStepper("Minutes", d.duration[1], 59, d.refreshEstimate)
	d.seconds = newNumberStepper("Seconds", d.duration[2], 59, d.refreshEstimate)
	d.durationBox = container.NewGridWithColumns(3,
		d.hours.content, d.minutes.content, d.seconds.content,
	)
	clockLabel := fmt.Sprintf("%02d:%02d", d.clockHour, d.clockMinute)
	d.clock = newScheduleControl(clockLabel, Tf("Choose local time, %s", clockLabel), false, d.openClockPicker)
	d.clock.timeDisplay = true
	d.clockBox = container.NewBorder(nil, nil, container.NewCenter(container.NewHBox(
		container.NewCenter(textLine(T("Local time (24h)"), sizeBody, muted, true)),
		d.clock,
	)), nil)

	d.errorLabel = widget.NewLabel("")
	d.errorLabel.Wrapping = fyne.TextWrapWord
	d.errorLabel.Importance = widget.DangerImportance
	d.errorLabel.Hide()
	d.estimate = widget.NewLabel("")
	d.estimate.TextStyle.Bold = true
	d.estimate.Wrapping = fyne.TextWrapWord
	d.feedback = container.NewBorder(nil, nil,
		container.NewCenter(textLine(T("Runs around"), sizeCaption, muted, true)), nil, d.estimate)
	actionPane := container.NewVBox(
		container.NewCenter(textLine(T("Power action"), 18, ink, true)),
		actions,
	)
	modeSelector := d.modeSelector()
	if d.mode == timer.ModeClock {
		d.durationBox.Hide()
	} else {
		d.clockBox.Hide()
	}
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

	d.statusLabel = copyLine(T("Waiting for the scheduled time."))
	d.runningTitle = textLine(T("Timer scheduled"), sizeSection, ink, true)
	d.timeLabel = textLine("00:00:00", sizeCountdown, ink, true)
	d.timeLabel.TextStyle.Monospace = true
	d.targetLabel = widget.NewLabel("")
	d.targetLabel.TextStyle.Bold = true
	ringSize := canvas.NewRectangle(color.Transparent)
	ringSize.SetMinSize(fyne.NewSquareSize(164))
	track := canvas.NewArc(0, 360, .92, line)
	d.progress = canvas.NewArc(0, 0, .92, accent)
	ring := container.NewCenter(container.NewStack(ringSize, track, d.progress, container.NewCenter(container.NewVBox(
		container.NewCenter(d.timeLabel), container.NewCenter(textLine(T("TIME REMAINING"), sizeCaption, muted, true)),
	))))
	d.cancel = widget.NewButtonWithIcon(T("Cancel timer"), theme.CancelIcon(), d.cancelTimer)
	summary := filledPanel(container.NewBorder(nil, d.cancel, nil, nil, container.NewVBox(
		d.runningTitle, d.statusLabel, rule(), textLine(T("Scheduled for"), sizeCaption, muted, true), d.targetLabel,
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
	desktopApp.SetSystemTrayMenu(fyne.NewMenu("PC Closer",
		fyne.NewMenuItem(T("Show PC Closer"), func() {
			window := d.window
			if d.compact {
				window = d.compactWindow
			}
			showRoundedWindow(window)
			window.RequestFocus()
		}),
		fyne.NewMenuItem(T("Quit"), d.quit),
	))
	window := d.window
	if d.compact && d.compactWindow != nil {
		window = d.compactWindow
	}
	desktopApp.SetSystemTrayWindow(window)
}

func (d *Desktop) start() {
	d.showError("")
	snapshot, err := d.engine.Start(context.Background(), d.scheduleRequest())
	if err != nil {
		d.showError(translateError(err.Error()))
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
	value := T("Choose a delay greater than zero.")
	if target, err := d.scheduleRequest().TargetAt(time.Now()); err == nil {
		value = formatTarget(target)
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
		d.showError(translateError(snapshot.Error))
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
		d.targetLabel.SetText(formatTarget(snapshot.Target))
		d.progress.EndAngle = 360 * fraction
		d.progress.FillColor = accent
		action := actionName(snapshot.Action)
		title := T(action + " scheduled")
		description := T("The action will start when the timer reaches zero.")
		button := T("Cancel timer")
		d.statusLabel.Importance = widget.LowImportance
		if snapshot.Phase == timer.PhaseWarning {
			title = T(action + " starts soon")
			description = T("Less than 10 seconds left. You can still cancel.")
			d.statusLabel.Importance = widget.WarningImportance
			d.progress.FillColor = amber
		} else if snapshot.Phase == timer.PhaseComplete {
			title = T("Action started")
			description = T("The scheduled action was sent to your system.")
			button = T("Done")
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
	countdown := newScheduleControl(T("After a delay"), T("After a delay"), true, nil)
	clock := newScheduleControl(T("At a clock time"), T("At a clock time"), true, nil)
	countdown.setSelected(d.mode == timer.ModeDuration, false)
	clock.setSelected(d.mode == timer.ModeClock, false)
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
	track := canvas.NewRectangle(backgroundColor())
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
	return canvas.NewRectangle(backgroundColor())
}

func formatDuration(value time.Duration) string {
	value = max(0, value)
	seconds := int64(value / time.Second)
	if value%time.Second != 0 {
		seconds++
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds%3600)/60, seconds%60)
}

func backgroundColor() color.Color { return current.background }
