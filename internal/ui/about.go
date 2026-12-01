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
		showRoundedWindow(d.aboutWindow)
		d.aboutWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, T("About PC Closer"))
	d.aboutWindow = window
	window.SetPadded(false)
	window.SetFixedSize(true)
	window.SetOnClosed(func() {
		if d.aboutWindow == window {
			d.aboutWindow = nil
		}
	})
	heading := container.NewBorder(nil, nil, nil, container.NewCenter(brandLogo(42)),
		container.New(layout.NewCustomPaddedVBoxLayout(2),
			textLine("PC Closer", sizeSection, ink, true),
			textLine(T("A desktop utility by Berk Semerci"), 12, muted, false),
		))
	content := inset(container.New(layout.NewCustomPaddedVBoxLayout(10),
		heading,
		textLine(T("Schedule a shutdown, restart, or sleep. Follow it in the compact widget."), 12, muted, false),
		rule(),
		container.New(layout.NewCustomPaddedVBoxLayout(3),
			container.NewBorder(nil, nil, container.NewCenter(textLine(T("Built with Go, Fyne, and Codnect"), sizeCardTitle, ink, true)),
				aboutLink(T("Codnect on GitHub"), "https://github.com/codnect")),
			textLine(T("Procyon runs the app, Chrono schedules actions, and Logy handles logging."), 12, muted, false),
			textLine(T("Legacy app languages: Rust, TypeScript, HTML, and CSS."), 12, muted, false),
		),
		rule(),
		container.New(layout.NewCustomPaddedVBoxLayout(3),
			textLine(T("Licenses"), sizeCardTitle, ink, true),
			textLine(T("Project license: none published. Fyne: BSD 3-Clause."), 12, muted, false),
			textLine(T("Procyon: Apache 2.0. Chrono and Logy: MIT."), 12, muted, false),
			textLine(T("Inter and JetBrains Mono: SIL Open Font License 1.1."), 12, muted, false),
		),
		rule(),
		aboutLink(T("Support on Buy Me a Coffee"), "https://buymeacoffee.com/berksemerci"),
	), 4, 14)
	close := newScheduleControl("×", T("Close About"), false, window.Close)
	header := inset(container.NewBorder(nil, nil, nil, close, newWindowTitle(window, T("About"))), 4, 14)
	setRoundedWindowContent(window, container.NewBorder(header, nil, nil, nil, content))
	window.Resize(fyne.NewSize(aboutWidth, aboutHeight))
	window.CenterOnScreen()
	showRoundedWindow(window)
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
