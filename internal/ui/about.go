package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (d *Desktop) showAbout() {
	if d.aboutWindow != nil {
		d.aboutWindow.Show()
		d.aboutWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, "About PC Closer")
	d.aboutWindow = window
	window.SetOnClosed(func() { d.aboutWindow = nil })
	heading := filledPanel(container.NewBorder(nil, nil, nil, container.NewCenter(brandLogo(60)), container.NewVBox(
		textLine("About PC Closer", sizeHeading, ink, true),
		textLine("A desktop utility by Berk Semerci", sizeBody, muted, false),
	)), tinted(accent, 22), line, 15, 16)
	content := inset(container.NewVBox(
		heading,
		copyLine("Schedule a shutdown, restart, or sleep using a countdown or a local clock time. The compact widget keeps your timer visible while you work."),
		panel(container.NewVBox(
			textLine("Built with Go, Fyne, and Codnect", sizeCardTitle, ink, true),
			copyLine("Procyon manages the application lifecycle, Chrono schedules actions, and Logy handles logging."),
			aboutLink("Codnect on GitHub", "https://github.com/codnect"),
			copyLine("The legacy app in this repository uses Rust, TypeScript, HTML, and CSS."),
		)),
		panel(container.NewVBox(
			textLine("Licenses", sizeCardTitle, ink, true),
			copyLine("Project license: none published. Fyne: BSD 3-Clause. Procyon: Apache 2.0. Chrono and Logy: MIT. Inter and JetBrains Mono: SIL Open Font License 1.1."),
		)),
	), 16, 20)
	closeButton := widget.NewButton("Close", window.Close)
	closeButton.Importance = widget.LowImportance
	footer := inset(container.NewBorder(nil, nil, nil, closeButton,
		aboutLink("Support on Buy Me a Coffee", "https://buymeacoffee.com/berksemerci")), 10, 20)
	header := inset(newWindowTitle(window, "About"), 4, 20)
	window.SetContent(container.NewBorder(header, footer, nil, nil, container.NewVScroll(content)))
	window.Resize(fyne.NewSize(510, 550))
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
