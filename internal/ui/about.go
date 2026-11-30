package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const aboutWidth, aboutHeight = 490, 360

func (d *Desktop) showAbout() {
	if d.aboutWindow != nil {
		d.aboutWindow.Show()
		d.aboutWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, "About PC Closer")
	d.aboutWindow = window
	window.SetPadded(false)
	window.SetFixedSize(true)
	window.SetOnClosed(func() { d.aboutWindow = nil })
	heading := filledPanel(container.NewBorder(nil, nil, nil, container.NewCenter(brandLogo(42)),
		container.New(layout.NewCustomPaddedVBoxLayout(2),
			textLine("PC Closer", sizeSection, ink, true),
			textLine("A desktop utility by Berk Semerci", 12, muted, false),
		)), tinted(accent, 22), line, 8, 12)
	content := inset(container.New(layout.NewCustomPaddedVBoxLayout(8),
		heading,
		textLine("Schedule a shutdown, restart, or sleep. Follow it in the compact widget.", 12, muted, false),
		filledPanel(container.New(layout.NewCustomPaddedVBoxLayout(3),
			container.NewBorder(nil, nil, container.NewCenter(textLine("Built with Go, Fyne, and Codnect", sizeCardTitle, ink, true)),
				aboutLink("Codnect on GitHub", "https://github.com/codnect")),
			textLine("Procyon runs the app, Chrono schedules actions, and Logy handles logging.", 12, muted, false),
			textLine("Legacy app languages: Rust, TypeScript, HTML, and CSS.", 12, muted, false),
		), surface, line, 7, 12),
		filledPanel(container.New(layout.NewCustomPaddedVBoxLayout(3),
			textLine("Licenses", sizeCardTitle, ink, true),
			textLine("Project license: none published. Fyne: BSD 3-Clause.", 12, muted, false),
			textLine("Procyon: Apache 2.0. Chrono and Logy: MIT.", 12, muted, false),
			textLine("Inter and JetBrains Mono: SIL Open Font License 1.1.", 12, muted, false),
		), surface, line, 7, 12),
		aboutLink("Support on Buy Me a Coffee", "https://buymeacoffee.com/berksemerci"),
	), 4, 14)
	close := newScheduleControl("×", "Close About", false, window.Close)
	header := inset(container.NewBorder(nil, nil, nil, close, newWindowTitle(window, "About")), 4, 14)
	window.SetContent(container.NewBorder(header, nil, nil, nil, content))
	window.Resize(fyne.NewSize(aboutWidth, aboutHeight))
	window.CenterOnScreen()
	window.Show()
}

func copyLine(message string) *widget.Label {
	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord
	label.Importance = widget.LowImportance
	return label
}

func aboutLink(label, link string) *widget.Hyperlink {
	target, err := url.Parse(link)
	if err != nil {
		panic(err)
	}
	return widget.NewHyperlink(label, target)
}
