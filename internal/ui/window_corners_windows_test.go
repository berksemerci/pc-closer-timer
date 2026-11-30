//go:build windows

package ui

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestRoundedWindowRegionClipsCorners(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	getWindowRegion := user32.NewProc("GetWindowRgn")
	createRectRegion := gdi32.NewProc("CreateRectRgn")
	pointInRegion := gdi32.NewProc("PtInRegion")
	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}

	// A hidden, undecorated test window avoids opening or moving any app window.
	const popupStyle = 0x80000000
	const width, height = 100, 60
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, popupStyle,
		0, 0, width, height, 0, 0, 0, 0)
	if window == 0 {
		t.Fatalf("create hidden test window: %v", err)
	}
	defer destroyWindow.Call(window)

	shape := windowRegion{handle: window, width: width, height: height, diameter: 2 * windowCornerRadius}
	corners := &windowCornerLayout{}
	corners.applyRegion(shape)
	region, _, err := createRectRegion.Call(0, 0, 0, 0)
	if region == 0 {
		t.Fatalf("create region to inspect: %v", err)
	}
	defer deleteRegion.Call(region)
	if kind, _, err := getWindowRegion.Call(window, region); kind == 0 {
		t.Fatalf("read rounded window region: %v", err)
	}
	for _, point := range []struct {
		x, y   uintptr
		inside bool
	}{
		{0, 0, false}, {width - 1, 0, false},
		{0, height - 1, false}, {width - 1, height - 1, false},
		{width / 2, 0, true}, {0, height / 2, true}, {width / 2, height / 2, true},
	} {
		result, _, _ := pointInRegion.Call(region, point.x, point.y)
		if (result != 0) != point.inside {
			t.Errorf("unexpected clipping at (%d, %d), want inside=%t", point.x, point.y, point.inside)
		}
	}
}
