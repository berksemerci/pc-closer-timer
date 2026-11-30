package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/assets"
)

func (d *Desktop) showAbout() {
	if d.aboutWindow != nil {
		d.aboutWindow.Show()
		d.aboutWindow.RequestFocus()
		return
	}
	window := d.app.NewWindow("About PC Closer")
	d.aboutWindow = window
	window.SetOnClosed(func() { d.aboutWindow = nil })
	logo := canvas.NewImageFromResource(assets.AppIcon)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(64, 64))
	heading := container.NewHBox(logo, container.NewVBox(
		textLine("PC Closer", 26, ink, true),
		textLine("Desktop power scheduler", 13, muted, false),
	))
	content := inset(container.NewVBox(
		heading,
		aboutParagraph("Schedule a shutdown, restart, or sleep with a countdown or a local time. Keep the timer in view using the compact widget."),
		aboutLink("Support Berk Semerci on Buy Me a Coffee", "https://buymeacoffee.com/berksemerci"),
		panel(container.NewVBox(
			textLine("Languages & technology", 15, ink, true),
			aboutParagraph("The desktop app is written in Go with Fyne. The legacy app in this repository uses Rust, TypeScript, HTML, and CSS."),
			aboutParagraph("Built with Codnect components: Procyon for the application lifecycle, Chrono for scheduling, and Logy for logging."),
			aboutLink("Codnect on GitHub", "https://github.com/codnect"),
		)),
		panel(container.NewVBox(
			textLine("Licenses", 15, ink, true),
			aboutParagraph("PC Closer has no published project license. Key dependencies: Fyne (BSD 3-Clause), Procyon (Apache 2.0), Chrono and Logy (MIT)."),
		)),
	), 12, 14)
	window.SetContent(container.NewBorder(nil, widget.NewButton("Close", window.Close), nil, nil, container.NewVScroll(content)))
	window.Resize(fyne.NewSize(440, 540))
	window.CenterOnScreen()
	window.Show()
}

func aboutParagraph(message string) *widget.Label {
	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func aboutLink(label, link string) *widget.Hyperlink {
	target, err := url.Parse(link)
	if err != nil {
		panic(err)
	}
	return widget.NewHyperlink(label, target)
}
