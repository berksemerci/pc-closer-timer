package ui

import (
	"fmt"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type numberStepper struct {
	value   int
	limit   int
	digits  *canvas.Text
	readout *fyne.Container
	content *fyne.Container
}

func newNumberStepper(label string, value, limit int, changed func()) *numberStepper {
	field := &numberStepper{value: value, limit: limit}
	field.digits = textLine(fmt.Sprintf("%02d", value), sizeNumeric, ink, true)
	field.digits.TextStyle.Monospace = true
	box := canvas.NewRectangle(backgroundColor())
	box.CornerRadius, box.StrokeWidth, box.StrokeColor = 9, 1, line
	box.SetMinSize(fyne.NewSize(48, 34))
	field.readout = container.NewStack(box, container.NewCenter(field.digits))
	step := func(delta int) {
		if field.setValue(field.value+delta) && changed != nil {
			changed()
		}
	}
	name, heading := strings.ToLower(T(label)), strings.ToUpper(T(label))
	if language == languageTurkish {
		name, heading = strings.ToLowerSpecial(unicode.TurkishCase, T(label)), strings.ToUpperSpecial(unicode.TurkishCase, T(label))
	}
	down := newScheduleControl("−", Tf("Decrease %s", name), false, func() { step(-1) })
	up := newScheduleControl("+", Tf("Increase %s", name), false, func() { step(1) })
	field.content = container.NewVBox(
		container.NewCenter(textLine(heading, 9, muted, true)),
		container.NewCenter(container.NewHBox(down, field.readout, up)),
	)
	return field
}

func (s *numberStepper) setValue(value int) bool {
	value = max(0, min(s.limit, value))
	if s.value == value {
		return false
	}
	s.value = value
	s.digits.Text = fmt.Sprintf("%02d", value)
	s.digits.Refresh()
	return true
}

func (d *Desktop) openClockPicker() {
	picker := d.newClockPicker()
	picker.Show()
}

func (d *Desktop) newClockPicker() *widget.PopUp {
	hour := newNumberStepper("Hours", d.clockHour, 23, nil)
	minute := newNumberStepper("Minutes", d.clockMinute, 59, nil)
	separator := container.NewCenter(textLine(":", sizeNumeric, muted, true))
	counters := container.NewHBox(hour.content, separator, minute.content)
	var popup *widget.PopUp
	cancel := widget.NewButton(T("Cancel"), func() { popup.Hide() })
	apply := widget.NewButton(T("Use time"), func() {
		d.clockHour, d.clockMinute = hour.value, minute.value
		label := fmt.Sprintf("%02d:%02d", hour.value, minute.value)
		d.clock.setCaption(label, Tf("Choose local time, %s", label))
		d.showError("")
		d.refreshEstimate()
		popup.Hide()
	})
	apply.Importance = widget.HighImportance
	body := container.New(layout.NewCustomPaddedVBoxLayout(10),
		textLine(T("Choose a time"), sizeSection, ink, true),
		container.NewCenter(counters),
		container.NewGridWithColumns(2, cancel, apply),
	)
	popup = widget.NewModalPopUp(filledPanel(body, surface, line, 12, 16), d.window.Canvas())
	return popup
}
