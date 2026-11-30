//go:build !windows

package ui

import "fyne.io/fyne/v2"

func setRoundedWindowContent(window fyne.Window, content fyne.CanvasObject) {
	window.SetContent(content)
}

func showRoundedWindow(window fyne.Window) {
	window.Show()
}
