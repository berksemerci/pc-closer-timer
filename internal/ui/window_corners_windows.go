//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
)

// Windows 11 draws anti-aliased rounded corners and a soft shadow for any
// top-level window that asks for them. A clipping region would leave jagged
// edges, because it cannot blend pixels. Windows 10 ignores the request and
// keeps square corners.
const (
	dwmWindowCornerPreference = 33 // DWMWA_WINDOW_CORNER_PREFERENCE
	dwmCornerRound            = 2  // DWMWCP_ROUND
)

var (
	dwmapi                = syscall.NewLazyDLL("dwmapi.dll")
	dwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

func setRoundedWindowContent(window fyne.Window, content fyne.CanvasObject) {
	if native, ok := window.(driver.NativeWindow); ok {
		content = container.New(&windowCornerLayout{native: native}, content)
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

// windowCornerLayout fills the window with its content and asks Windows to
// round the window's corners once the native window exists.
type windowCornerLayout struct {
	native  driver.NativeWindow
	applied uintptr // the window handle that already has round corners
}

func (*windowCornerLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

func (l *windowCornerLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
}

func (l *windowCornerLayout) apply() {
	l.native.RunNative(func(context any) {
		win, ok := context.(driver.WindowsWindowContext)
		if !ok || win.HWND == 0 || win.HWND == l.applied {
			return
		}
		if roundWindowCorners(win.HWND) {
			l.applied = win.HWND
		}
	})
}

// roundWindowCorners asks the desktop window manager for rounded corners and
// reports whether it accepted.
func roundWindowCorners(hwnd uintptr) bool {
	if dwmSetWindowAttribute.Find() != nil {
		return false
	}
	preference := uint32(dwmCornerRound)
	result, _, _ := dwmSetWindowAttribute.Call(hwnd, dwmWindowCornerPreference,
		uintptr(unsafe.Pointer(&preference)), unsafe.Sizeof(preference))
	return result == 0 // S_OK
}
