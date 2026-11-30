package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

type compactWidget struct {
	status   *widget.Label
	digits   *canvas.Text
	detail   *widget.Label
	cancel   *widget.Button
	footer   *fyne.Container
	progress *fyne.Container
	fill     *canvas.Rectangle
	meter    *meterLayout
}

func (d *Desktop) buildCompact() {
	window := d.app.NewWindow("PC Closer · Widget")
	window.SetFixedSize(true)
	window.SetPadded(false)
	if native, ok := window.(desktop.Window); ok {
		native.RequestAlwaysOnTop()
	}

	view := &compactWidget{
		status: widget.NewLabel("No timer scheduled"),
		digits: textLine("00:00:00", sizeWidgetClock, ink, true),
		detail: copyLine("Open full view to schedule a timer."),
		cancel: widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), d.cancelTimer),
		fill:   canvas.NewRectangle(accent),
		meter:  &meterLayout{},
	}
	view.status.Alignment = fyne.TextAlignTrailing
	view.status.TextStyle.Bold = true
	view.detail.Wrapping = fyne.TextWrapOff
	view.detail.Truncation = fyne.TextTruncateEllipsis
	view.digits.TextStyle.Monospace = true
	view.cancel.Hide()
	track := canvas.NewRectangle(line)
	view.fill.CornerRadius, track.CornerRadius = 2, 2
	view.progress = container.New(view.meter, track, view.fill)

	brand := container.NewHBox(brandLogo(22), container.NewCenter(textLine("PC Closer", sizeCardTitle, ink, true)))
	full := widget.NewButtonWithIcon("Full view", theme.ViewFullScreenIcon(), d.toggleCompact)
	full.Importance = widget.LowImportance
	header := container.NewBorder(nil, nil, brand, full)
	readout := container.New(layout.NewCustomPaddedVBoxLayout(2),
		textLine("TIME REMAINING", sizeCaption, muted, true), view.digits)
	body := filledPanel(container.NewVBox(
		container.NewBorder(nil, nil, readout, nil, view.status),
		view.progress,
	), surface, line, 7, 12)
	view.footer = container.NewBorder(nil, nil, nil, view.cancel, view.detail)
	content := container.NewBorder(header, view.footer, nil, nil, body)
	window.SetContent(container.NewStack(background(), inset(content, 8, 12)))
	window.Resize(fyne.NewSize(compactWidth, compactHeight))
	window.CenterOnScreen()
	d.compactWindow, d.widgetView = window, view
}

func (c *compactWidget) refresh(snapshot timer.Snapshot, status, digits string, fraction float32) {
	if c.digits.Text != digits {
		c.digits.Text = digits
		c.digits.Refresh()
	}
	detail := "Open full view to schedule a timer."
	hadCancel := c.cancel.Visible()
	c.status.Importance, c.detail.Importance = widget.MediumImportance, widget.LowImportance
	shade := color.Color(accent)
	if snapshot.Phase == timer.PhaseWarning {
		c.status.Importance, shade = widget.WarningImportance, amber
		status = actionHeading(snapshot.Action) + "\nStarts soon"
	}
	if snapshot.Active() || snapshot.Phase == timer.PhaseComplete {
		detail = snapshot.Target.Format("Scheduled for 15:04")
		label := "Cancel"
		if snapshot.Phase == timer.PhaseComplete {
			label = "Done"
		}
		c.cancel.SetText(label)
		c.cancel.Show()
	} else {
		c.cancel.Hide()
	}
	if snapshot.Error != "" {
		status, detail = "Action unavailable", snapshot.Error
		c.detail.Importance = widget.DangerImportance
	}
	c.status.SetText(status)
	c.detail.SetText(detail)
	if hadCancel != c.cancel.Visible() {
		c.footer.Refresh()
	}
	if c.meter.fraction != fraction || c.fill.FillColor != shade {
		c.meter.fraction = fraction
		c.fill.FillColor = shade
		c.progress.Refresh()
	}
}

type meterLayout struct{ fraction float32 }

func (*meterLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(1, 4)
}

func (m *meterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
	objects[1].Resize(fyne.NewSize(size.Width*m.fraction, size.Height))
}
