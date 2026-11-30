package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed fonts/Inter-Regular.ttf
var interRegular []byte

//go:embed fonts/Inter-SemiBold.ttf
var interSemibold []byte

//go:embed fonts/JetBrainsMono-Medium.ttf
var jetBrainsMono []byte

var (
	InterRegular  = fyne.NewStaticResource("Inter-Regular.ttf", interRegular)
	InterSemibold = fyne.NewStaticResource("Inter-SemiBold.ttf", interSemibold)
	JetBrainsMono = fyne.NewStaticResource("JetBrainsMono-Medium.ttf", jetBrainsMono)
)
