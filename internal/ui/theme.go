package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

var (
	ink     = color.NRGBA{R: 241, G: 246, B: 252, A: 255}
	muted   = color.NRGBA{R: 156, G: 170, B: 191, A: 255}
	surface = color.NRGBA{R: 20, G: 27, B: 39, A: 255}
	line    = color.NRGBA{R: 44, G: 56, B: 73, A: 255}
	amber   = color.NRGBA{R: 255, G: 189, B: 102, A: 255}
	violet  = color.NRGBA{R: 169, G: 145, B: 255, A: 255}
)

type desktopTheme struct{ fyne.Theme }

func Theme() fyne.Theme { return desktopTheme{theme.DefaultTheme()} }

func (t desktopTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return darkBackground()
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNameInputBackground, theme.ColorNameButton:
		return surface
	case theme.ColorNameInputBorder:
		return line
	case theme.ColorNameForegroundOnPrimary:
		return darkBackground()
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return cyan()
	default:
		return t.Theme.Color(name, theme.VariantDark)
	}
}

func inset(content fyne.CanvasObject, vertical, horizontal float32) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(vertical, vertical, horizontal, horizontal), content)
}

func textLine(value string, size float32, shade color.Color, bold bool) *canvas.Text {
	text := canvas.NewText(value, shade)
	text.TextSize = size
	text.TextStyle.Bold = bold
	return text
}

func panel(content fyne.CanvasObject) fyne.CanvasObject {
	background := canvas.NewRectangle(surface)
	background.CornerRadius = 14
	background.StrokeColor = line
	background.StrokeWidth = 1
	return container.NewStack(background, inset(content, 6, 8))
}
