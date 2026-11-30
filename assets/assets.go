package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed app-icon.svg
var appIcon []byte

var AppIcon = fyne.NewStaticResource("app-icon.svg", appIcon)
