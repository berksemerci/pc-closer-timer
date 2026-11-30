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

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

const (
	fullWidth     = 480
	fullHeight    = 760
	compactWidth  = 360
	compactHeight = 220
)

var actionByLabel = map[string]timer.Action{
	"Bilgisayarı kapat": timer.ActionShutdown,
	"Yeniden başlat":    timer.ActionRestart,
	"Uykuya geçir":      timer.ActionSleep,
}

type Desktop struct {
	app    fyne.App
	window fyne.Window
	engine *timer.Engine

	cancelUpdates context.CancelFunc
	compact       bool

	action      *widget.RadioGroup
	mode        *widget.RadioGroup
	hours       *widget.Entry
	minutes     *widget.Entry
	seconds     *widget.Entry
	clock       *widget.Entry
	durationBox *fyne.Container
	clockBox    *fyne.Container
	errorLabel  *widget.Label

	idleView     *fyne.Container
	runningView  *fyne.Container
	compactView  *fyne.Container
	statusLabel  *widget.Label
	timeLabel    *widget.Label
	targetLabel  *widget.Label
	progress     *widget.ProgressBar
	compactState *widget.Label
	compactTime  *widget.Label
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
	brand := canvas.NewText("PC CLOSER  02", cyan())
	brand.TextStyle = fyne.TextStyle{Bold: true}
	brand.TextSize = 15
	widgetToggle := widget.NewButtonWithIcon("Widget", theme.ViewRestoreIcon(), d.toggleCompact)
	header := container.NewBorder(nil, nil, brand, widgetToggle)

	d.action = widget.NewRadioGroup([]string{"Bilgisayarı kapat", "Yeniden başlat", "Uykuya geçir"}, nil)
	d.action.Required = true
	d.action.SetSelected("Bilgisayarı kapat")

	d.hours = numericEntry("01")
	d.minutes = numericEntry("30")
	d.seconds = numericEntry("00")
	d.durationBox = container.NewGridWithColumns(3,
		field("SAAT", d.hours), field("DAKİKA", d.minutes), field("SANİYE", d.seconds),
	)
	d.clock = numericEntry("23:30")
	d.clockBox = container.NewVBox(widget.NewLabel("ÇALIŞTIRILACAK SAAT (SS:DD)"), d.clock,
		widget.NewLabel("Saat geçmişse işlem yarın uygulanır."))
	d.clockBox.Hide()

	d.mode = widget.NewRadioGroup([]string{"Geri sayım", "Belirli saat"}, func(value string) {
		if value == "Belirli saat" {
			d.durationBox.Hide()
			d.clockBox.Show()
			return
		}
		d.clockBox.Hide()
		d.durationBox.Show()
	})
	d.mode.Horizontal = true
	d.mode.Required = true
	d.mode.SetSelected("Geri sayım")

	d.errorLabel = widget.NewLabel("")
	d.errorLabel.Wrapping = fyne.TextWrapWord
	start := widget.NewButtonWithIcon("ZAMANLAYICIYI BAŞLAT", theme.MediaPlayIcon(), d.start)
	start.Importance = widget.HighImportance
	idleBody := container.NewVBox(
		widget.NewLabelWithStyle("Ne yapmak istiyorsunuz?", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewCard("Güç işlemi", "Yalnızca sabit, izin verilen işlemler", d.action),
		widget.NewCard("Zamanlama", "", container.NewVBox(d.mode, d.durationBox, d.clockBox)),
		d.errorLabel,
		start,
		widget.NewLabel("İşlem son 10 saniyeye kadar iptal edilebilir."),
	)
	d.idleView = container.NewBorder(header, nil, nil, nil, container.NewVScroll(idleBody))

	d.statusLabel = widget.NewLabelWithStyle("ZAMANLAYICI AKTİF", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	d.timeLabel = widget.NewLabelWithStyle("00:00:00", fyne.TextAlignCenter, fyne.TextStyle{Monospace: true, Bold: true})
	d.targetLabel = widget.NewLabel("")
	d.targetLabel.Alignment = fyne.TextAlignCenter
	d.progress = widget.NewProgressBar()
	cancel := widget.NewButtonWithIcon("Zamanlayıcıyı iptal et", theme.CancelIcon(), func() {
		d.engine.Cancel()
		d.refresh(d.engine.Snapshot())
	})
	d.runningView = container.NewBorder(header, nil, nil, nil, container.NewCenter(container.NewVBox(
		d.statusLabel, d.timeLabel, d.progress, d.targetLabel, cancel,
	)))
	d.runningView.Hide()

	d.compactState = widget.NewLabelWithStyle("ZAMANLAYICI HAZIR", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	d.compactTime = widget.NewLabelWithStyle("00:00:00", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true, Bold: true})
	full := widget.NewButtonWithIcon("Tam görünüm", theme.ViewFullScreenIcon(), d.toggleCompact)
	d.compactView = container.NewBorder(header, nil, nil, full, container.NewVBox(d.compactState, d.compactTime))
	d.compactView.Hide()

	d.window.SetContent(container.NewStack(background(), d.idleView, d.runningView, d.compactView))
}

func (d *Desktop) configureTray() {
	desktopApp, ok := d.app.(desktop.App)
	if !ok {
		return
	}
	desktopApp.SetSystemTrayIcon(theme.MediaStopIcon())
	desktopApp.SetSystemTrayWindow(d.window)
	desktopApp.SetSystemTrayMenu(fyne.NewMenu("PC Closer",
		fyne.NewMenuItem("PC Closer'ı göster", func() {
			d.window.Show()
			d.window.RequestFocus()
		}),
		fyne.NewMenuItem("Çıkış", d.app.Quit),
	))
}

func (d *Desktop) start() {
	d.errorLabel.SetText("")
	action := actionByLabel[d.action.Selected]
	request := timer.Request{Action: action}
	if d.mode.Selected == "Belirli saat" {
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
			snapshot := d.engine.Snapshot()
			fyne.Do(func() { d.refresh(snapshot) })
		}
	}
}

func (d *Desktop) refresh(snapshot timer.Snapshot) {
	d.errorLabel.SetText(snapshot.Error)
	d.compactTime.SetText(formatDuration(snapshot.Remaining))
	if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
		d.idleView.Hide()
		if !d.compact {
			d.runningView.Show()
		}
		d.timeLabel.SetText(formatDuration(snapshot.Remaining))
		d.targetLabel.SetText(snapshot.Target.Format("Mon 15:04 tarihinde uygulanacak"))
		if snapshot.Initial > 0 {
			d.progress.SetValue(1 - float64(snapshot.Remaining)/float64(snapshot.Initial))
		}
		if snapshot.Phase == timer.PhaseWarning {
			d.statusLabel.SetText("SON KONTROL — İŞLEM HAZIRLANIYOR")
		} else if snapshot.Phase == timer.PhaseComplete {
			d.statusLabel.SetText("İŞLEM BAŞLATILDI")
		} else {
			d.statusLabel.SetText("ZAMANLAYICI AKTİF")
		}
		d.compactState.SetText("ZAMANLAYICI AKTİF")
		return
	}

	d.runningView.Hide()
	if !d.compact {
		d.idleView.Show()
	}
	d.compactState.SetText("ZAMANLAYICI HAZIR")
	d.compactTime.SetText("00:00:00")
}

func (d *Desktop) toggleCompact() {
	d.compact = !d.compact
	if d.compact {
		d.idleView.Hide()
		d.runningView.Hide()
		d.compactView.Show()
		d.window.Resize(fyne.NewSize(compactWidth, compactHeight))
	} else {
		d.compactView.Hide()
		d.window.Resize(fyne.NewSize(fullWidth, fullHeight))
		d.refresh(d.engine.Snapshot())
	}
	d.window.CenterOnScreen()
}

func numericEntry(value string) *widget.Entry {
	entry := widget.NewEntry()
	entry.SetText(value)
	return entry
}

func field(label string, entry *widget.Entry) fyne.CanvasObject {
	return container.NewVBox(entry, widget.NewLabelWithStyle(label, fyne.TextAlignCenter, fyne.TextStyle{}))
}

func background() fyne.CanvasObject {
	return canvas.NewRectangle(darkBackground())
}

func boundedNumber(value string, maximum int, label string) (int, error) {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || number < 0 || number > maximum {
		return 0, fmt.Errorf("%s 0-%d aralığında olmalıdır", label, maximum)
	}
	return number, nil
}

func parseClock(value string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("saat SS:DD biçiminde olmalıdır")
	}
	hour, err := boundedNumber(parts[0], 23, "saat")
	if err != nil {
		return 0, 0, err
	}
	minute, err := boundedNumber(parts[1], 59, "dakika")
	if err != nil {
		return 0, 0, err
	}
	return hour, minute, nil
}

func formatDuration(value time.Duration) string {
	seconds := int64(value.Round(time.Second) / time.Second)
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds%3600)/60, seconds%60)
}

func cyan() color.Color { return color.NRGBA{R: 77, G: 216, B: 255, A: 255} }

func darkBackground() color.Color { return color.NRGBA{R: 9, G: 11, B: 16, A: 255} }
