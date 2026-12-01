package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"github.com/berksemerci/pc-closer-timer/assets"
)

const (
	sizeCaption     float32 = 11
	sizeBody        float32 = 13
	sizeCardTitle   float32 = 14
	sizeSection     float32 = 21
	sizeHeading     float32 = 28
	sizeNumeric     float32 = 20
	sizeCountdown   float32 = 28
	sizeWidgetClock float32 = 21
)

const (
	themeDark  = "dark"
	themeLight = "light"
)

type palette struct {
	variant                                          fyne.ThemeVariant
	ink, muted, surface, line, accent, amber, violet color.NRGBA
	background, onPrimary                            color.NRGBA
}

var (
	darkPalette = palette{
		variant:    theme.VariantDark,
		ink:        color.NRGBA{R: 240, G: 245, B: 243, A: 255},
		muted:      color.NRGBA{R: 165, G: 182, B: 184, A: 255},
		surface:    color.NRGBA{R: 21, G: 31, B: 35, A: 255},
		line:       color.NRGBA{R: 48, G: 65, B: 69, A: 255},
		accent:     color.NRGBA{R: 127, G: 235, B: 201, A: 255},
		amber:      color.NRGBA{R: 255, G: 189, B: 102, A: 255},
		violet:     color.NRGBA{R: 169, G: 145, B: 255, A: 255},
		background: color.NRGBA{R: 13, G: 21, B: 25, A: 255},
		onPrimary:  color.NRGBA{R: 13, G: 21, B: 25, A: 255},
	}
	lightPalette = palette{
		variant:    theme.VariantLight,
		ink:        color.NRGBA{R: 23, G: 36, B: 42, A: 255},
		muted:      color.NRGBA{R: 88, G: 105, B: 110, A: 255},
		surface:    color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		line:       color.NRGBA{R: 208, G: 219, B: 218, A: 255},
		accent:     color.NRGBA{R: 11, G: 138, B: 107, A: 255},
		amber:      color.NRGBA{R: 184, G: 108, B: 0, A: 255},
		violet:     color.NRGBA{R: 109, G: 81, B: 217, A: 255},
		background: color.NRGBA{R: 237, G: 243, B: 242, A: 255},
		onPrimary:  color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	}
)

// The active colors. They only change on the Fyne main thread, together with
// a rebuild of every open view.
var (
	current                                          palette
	ink, muted, surface, line, accent, amber, violet color.NRGBA
)

func init() { applyPalette(themeDark) }

// applyPalette switches the active colors to the dark or light palette.
func applyPalette(name string) {
	current = darkPalette
	if name == themeLight {
		current = lightPalette
	}
	ink, muted, surface, line = current.ink, current.muted, current.surface, current.line
	accent, amber, violet = current.accent, current.amber, current.violet
}

type desktopTheme struct{ fyne.Theme }

func Theme() fyne.Theme { return desktopTheme{theme.DefaultTheme()} }

func (t desktopTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return backgroundColor()
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNameDisabled:
		return muted
	case theme.ColorNameButton:
		return surface
	case theme.ColorNameInputBackground:
		return backgroundColor()
	case theme.ColorNameInputBorder:
		return line
	case theme.ColorNameForegroundOnPrimary:
		return current.onPrimary
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return accent
	case theme.ColorNameWarning:
		return amber
	default:
		return t.Theme.Color(name, current.variant)
	}
}

func (t desktopTheme) Font(style fyne.TextStyle) fyne.Resource {
	switch {
	case style.Monospace:
		return assets.JetBrainsMono
	case style.Italic || style.Symbol:
		return t.Theme.Font(style)
	case style.Bold:
		return assets.InterSemibold
	default:
		return assets.InterRegular
	}
}

func (t desktopTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return sizeBody
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius:
		return 10
	case theme.SizeNamePadding:
		return 6
	default:
		return t.Theme.Size(name)
	}
}

func tinted(accent color.Color, strength uint16) color.Color {
	shade := color.NRGBAModel.Convert(accent).(color.NRGBA)
	mix := func(base, highlight uint8) uint8 {
		return uint8((uint16(base)*(255-strength) + uint16(highlight)*strength) / 255)
	}
	return color.NRGBA{R: mix(surface.R, shade.R), G: mix(surface.G, shade.G), B: mix(surface.B, shade.B), A: 255}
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

func brandLogo(size float32) *canvas.Image {
	logo := canvas.NewImageFromResource(assets.AppIcon)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSquareSize(size))
	return logo
}

func rule() fyne.CanvasObject {
	divider := canvas.NewRectangle(line)
	divider.SetMinSize(fyne.NewSize(1, 1))
	return divider
}

func filledPanel(content fyne.CanvasObject, fill, border color.Color, vertical, horizontal float32) fyne.CanvasObject {
	background := canvas.NewRectangle(fill)
	background.CornerRadius = 18
	background.StrokeColor = border
	background.StrokeWidth = 1
	return container.NewStack(background, inset(content, vertical, horizontal))
}
