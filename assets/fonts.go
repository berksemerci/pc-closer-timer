package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

// Allo (https://github.com/joshpuckett/allo) is instanced from the variable
// font at roundness 40 and optical size 14. Geist Mono keeps countdown digits
// at a fixed width.

//go:embed fonts/Allo-Regular.ttf
var alloRegular []byte

//go:embed fonts/Allo-SemiBold.ttf
var alloSemibold []byte

//go:embed fonts/GeistMono-Medium.ttf
var geistMono []byte

var (
	AlloRegular  = fyne.NewStaticResource("Allo-Regular.ttf", alloRegular)
	AlloSemibold = fyne.NewStaticResource("Allo-SemiBold.ttf", alloSemibold)
	GeistMono    = fyne.NewStaticResource("GeistMono-Medium.ttf", geistMono)
)
