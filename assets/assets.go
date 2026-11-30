package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed app-icon.png
var appIcon []byte

var AppIcon = fyne.NewStaticResource("app-icon.png", appIcon)
