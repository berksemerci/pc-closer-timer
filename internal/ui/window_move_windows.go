//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	getCursorPos   = user32.NewProc("GetCursorPos")
	releaseCapture = user32.NewProc("ReleaseCapture")
	postMessage    = user32.NewProc("PostMessageW")
)

func beginWindowMove(window fyne.Window) {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		win, ok := context.(driver.WindowsWindowContext)
		if !ok || win.HWND == 0 {
			return
		}
		var pointer struct{ x, y int32 }
		if success, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&pointer))); success == 0 {
			return
		}
		const wmNCLButtonDown, htCaption = 0x00A1, 2
		point := uintptr(uint16(pointer.x)) | uintptr(uint16(pointer.y))<<16
		releaseCapture.Call()
		postMessage.Call(win.HWND, wmNCLButtonDown, htCaption, point)
	})
}
