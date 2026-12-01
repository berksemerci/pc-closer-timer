package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

type compactWidget struct {
	status   *canvas.Text
	digits   *canvas.Text
	cancel   *scheduleControl
	full     *scheduleControl
	progress *fyne.Container
	fill     *canvas.Rectangle
	meter    *meterLayout
}

// buildCompact creates the widget window, or rebuilds its content in the
// active language and theme when it already exists.
func (d *Desktop) buildCompact() {
	window := d.compactWindow
	if window == nil {
		window = createWindow(d.app, "")
		window.SetFixedSize(true)
		window.SetPadded(false)
		if native, ok := window.(desktop.Window); ok {
			native.RequestAlwaysOnTop()
		}
		window.Resize(fyne.NewSize(compactWidth, compactHeight))
		window.CenterOnScreen()
		window.SetCloseIntercept(d.quit)
	}
	window.SetTitle(T("PC Closer · Widget"))

	view := &compactWidget{
		status: textLine(T("Ready"), 12, muted, false),
		digits: textLine("00:00:00", sizeWidgetClock, ink, true),
		cancel: newScheduleControl("■", T("Cancel timer"), false, d.cancelTimer),
		full:   newScheduleControl("↗", T("Open full view"), false, d.toggleCompact),
		fill:   canvas.NewRectangle(accent),
		meter:  &meterLayout{},
	}
	view.digits.TextStyle.Monospace = true
	view.cancel.Hide()
	track := canvas.NewRectangle(line)
	view.fill.CornerRadius, track.CornerRadius = 2, 2
	view.progress = container.New(view.meter, track, view.fill)

	// Keep the expand button at the same position when Cancel is hidden.
	cancelSpace := canvas.NewRectangle(color.Transparent)
	cancelSpace.SetMinSize(view.cancel.MinSize())
	statusSpace := canvas.NewRectangle(color.Transparent)
	statusSpace.SetMinSize(fyne.NewSize(76, 0))
	minimize, close := d.windowButtons(window)
	row := container.NewBorder(nil, nil, newWindowDragArea(window, container.NewCenter(view.digits)),
		container.New(layout.NewCustomPaddedHBoxLayout(4), container.NewStack(cancelSpace, view.cancel), view.full, minimize, close),
		container.NewCenter(container.NewStack(statusSpace, view.status)))
	content := container.NewBorder(nil, view.progress, nil, nil, row)
	window.SetContent(container.NewStack(background(), inset(content, 3, 8)))
	d.compactWindow, d.widgetView = window, view
}

func (c *compactWidget) refresh(snapshot timer.Snapshot, digits string, fraction float32) {
	if c.digits.Text != digits {
		c.digits.Text = digits
		c.digits.Refresh()
	}
	status := T("Ready")
	statusColor, shade := color.Color(muted), color.Color(accent)
	switch snapshot.Phase {
	case timer.PhaseRunning:
		status = actionHeading(snapshot.Action)
		statusColor = ink
	case timer.PhaseWarning:
		status = T("Soon")
		statusColor, shade = amber, amber
	case timer.PhaseComplete:
		status = T("Started")
		statusColor = ink
	}
	if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
		if snapshot.Phase == timer.PhaseComplete {
			c.cancel.setCaption("✓", T("Dismiss timer"))
		} else {
			c.cancel.setCaption("■", T("Cancel timer"))
		}
		c.cancel.Show()
	} else {
		c.cancel.Hide()
	}
	if snapshot.Error != "" {
		status = T("Unavailable")
		statusColor = theme.ErrorColor()
	}
	if c.status.Text != status || c.status.Color != statusColor {
		c.status.Text, c.status.Color = status, statusColor
		c.status.Refresh()
	}
	if c.meter.fraction != fraction || c.fill.FillColor != shade {
		c.meter.fraction = fraction
		c.fill.FillColor = shade
		c.progress.Refresh()
	}
}

type meterLayout struct{ fraction float32 }

func (*meterLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(1, 2)
}

func (m *meterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
	objects[1].Resize(fyne.NewSize(size.Width*m.fraction, size.Height))
}
