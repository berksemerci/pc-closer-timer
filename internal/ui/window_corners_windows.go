//go:build windows

package ui

import (
	"math"
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
)

const windowCornerRadius = 12

var (
	gdi32              = syscall.NewLazyDLL("gdi32.dll")
	createRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
	deleteRegion       = gdi32.NewProc("DeleteObject")
	getWindowRect      = user32.NewProc("GetWindowRect")
	setWindowRgn       = user32.NewProc("SetWindowRgn")
)

func setRoundedWindowContent(window fyne.Window, content fyne.CanvasObject) {
	if native, ok := window.(driver.NativeWindow); ok {
		content = container.New(&windowCornerLayout{window: window, native: native}, content)
	}
	window.SetContent(content)
}

func showRoundedWindow(window fyne.Window) {
	window.Show()
	if content, ok := window.Content().(*fyne.Container); ok {
		if corners, ok := content.Layout.(*windowCornerLayout); ok {
			corners.apply()
		}
	}
}

type windowRegion struct {
	handle                  uintptr
	width, height, diameter int32
}

type windowCornerLayout struct {
	window  fyne.Window
	native  driver.NativeWindow
	size    fyne.Size
	scale   float32
	queued  bool
	applied windowRegion
}

func (*windowCornerLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

func (l *windowCornerLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
	scale := l.window.Canvas().Scale()
	if size == l.size && scale == l.scale {
		return
	}
	l.size, l.scale = size, scale
	if !l.queued {
		l.queued = true
		// Let the window manager finish applying resize and display-scale changes.
		fyne.Do(func() {
			l.queued = false
			l.apply()
		})
	}
}

func (l *windowCornerLayout) apply() {
	diameter := int32(math.Round(2 * windowCornerRadius * float64(l.window.Canvas().Scale())))
	l.native.RunNative(func(context any) {
		win, ok := context.(driver.WindowsWindowContext)
		if !ok || win.HWND == 0 || diameter <= 0 {
			return
		}
		var rect struct{ left, top, right, bottom int32 }
		if success, _, _ := getWindowRect.Call(win.HWND, uintptr(unsafe.Pointer(&rect))); success == 0 {
			return
		}
		region := windowRegion{win.HWND, rect.right - rect.left, rect.bottom - rect.top, diameter}
		if region.width <= 0 || region.height <= 0 || region == l.applied {
			return
		}
		l.applyRegion(region)
	})
}

func (l *windowCornerLayout) applyRegion(region windowRegion) {
	diameter := uintptr(region.diameter)
	handle, _, _ := createRoundRectRgn.Call(0, 0, uintptr(region.width), uintptr(region.height), diameter, diameter)
	if handle == 0 {
		return
	}
	previous := l.applied
	l.applied = region
	if success, _, _ := setWindowRgn.Call(region.handle, handle, 1); success == 0 {
		l.applied = previous
		deleteRegion.Call(handle)
	}
	// On success Windows owns the region and releases it when replaced or closed.
}
