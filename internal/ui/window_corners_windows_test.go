//go:build windows

package ui

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestWindowsRoundsCornersWithoutAClippingRegion(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	getWindowRegion := user32.NewProc("GetWindowRgn")
	gdi32 := syscall.NewLazyDLL("gdi32.dll")
	createRectRegion := gdi32.NewProc("CreateRectRgn")
	deleteObject := gdi32.NewProc("DeleteObject")
	getAttribute := dwmapi.NewProc("DwmGetWindowAttribute")
	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}

	// A hidden, undecorated test window avoids opening or moving any app window.
	const popupStyle = 0x80000000
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, popupStyle, 0, 0, 100, 60, 0, 0, 0, 0)
	if window == 0 {
		t.Fatalf("create hidden test window: %v", err)
	}
	defer destroyWindow.Call(window)

	if !roundWindowCorners(window) {
		t.Skip("this Windows version does not support rounded window corners")
	}
	var preference uint32
	if result, _, _ := getAttribute.Call(window, dwmWindowCornerPreference,
		uintptr(unsafe.Pointer(&preference)), unsafe.Sizeof(preference)); result == 0 && preference != dwmCornerRound {
		t.Fatalf("corner preference = %d, want %d", preference, dwmCornerRound)
	}

	// No clipping region: those leave jagged, unblended corners.
	region, _, _ := createRectRegion.Call(0, 0, 0, 0)
	defer deleteObject.Call(region)
	if kind, _, _ := getWindowRegion.Call(window, region); kind != 0 {
		t.Fatal("the window has a clipping region")
	}
}
