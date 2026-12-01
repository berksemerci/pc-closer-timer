package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func createWindow(app fyne.App, title string) fyne.Window {
	if driver, ok := app.Driver().(desktop.Driver); ok {
		window := driver.CreateSplashWindow()
		window.SetTitle(title)
		window.SetIcon(app.Icon())
		return window
	}
	return app.NewWindow(title)
}

func (d *Desktop) quit() {
	if d.closing {
		return
	}
	d.closing = true
	d.Close()
	if d.engine != nil {
		d.engine.Close()
	}
	d.app.Quit()
}

func (d *Desktop) windowButtons(window fyne.Window) (*scheduleControl, *scheduleControl) {
	minimize := newScheduleControl("−", T("Minimize to system tray"), false, window.Hide)
	close := newScheduleControl("×", T("Quit and cancel any scheduled action"), false, d.quit)
	return minimize, close
}

func (d *Desktop) titleBar(window fyne.Window, title string, extras ...fyne.CanvasObject) fyne.CanvasObject {
	minimize, close := d.windowButtons(window)
	controls := container.NewHBox(append(extras, minimize, close)...)
	positionedControls := container.New(layout.NewCustomPaddedLayout(6, 2, 0, 0), controls)
	return container.NewBorder(nil, nil, nil, positionedControls, newWindowTitle(window, title))
}

type windowDragArea struct {
	widget.BaseWidget
	window  fyne.Window
	content fyne.CanvasObject
}

func newWindowTitle(window fyne.Window, title string) *windowDragArea {
	return newWindowDragArea(window, container.NewHBox(brandLogo(22),
		container.NewCenter(textLine(title, sizeCardTitle, ink, true))))
}

func newWindowDragArea(window fyne.Window, content fyne.CanvasObject) *windowDragArea {
	area := &windowDragArea{window: window, content: content}
	area.ExtendBaseWidget(area)
	return area
}

func (h *windowDragArea) MouseDown(event *desktop.MouseEvent) {
	if event.Button == desktop.MouseButtonPrimary {
		beginWindowMove(h.window)
	}
}

func (h *windowDragArea) MouseUp(*desktop.MouseEvent) {}

func (h *windowDragArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(h.content)
}
