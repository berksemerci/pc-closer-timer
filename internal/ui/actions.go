package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

type actionOption struct {
	action timer.Action
	title  string
	detail string
	icon   func() fyne.Resource
	tone   color.Color
}

var actionOptions = []actionOption{
	{timer.ActionShutdown, "Shut down", "Turn off the computer", theme.MediaStopIcon, cyan()},
	{timer.ActionRestart, "Restart", "Start a fresh session", theme.ViewRefreshIcon, violet},
	{timer.ActionSleep, "Sleep", "Keep your session and save power", theme.MediaPauseIcon, amber},
}

func actionHeading(action timer.Action) string {
	for _, option := range actionOptions {
		if option.action == action {
			return option.title
		}
	}
	return "TIMER ACTIVE"
}

func (d *Desktop) actionCards() *fyne.Container {
	cards := container.NewVBox()
	buttons := make([]*widget.Button, len(actionOptions))
	selectAction := func(index int) {
		d.action = actionOptions[index].action
		for i, button := range buttons {
			button.Importance = widget.LowImportance
			button.SetIcon(actionOptions[i].icon())
			if i == index {
				button.Importance = widget.HighImportance
				button.SetIcon(theme.ConfirmIcon())
			}
			button.Refresh()
		}
	}
	for i, option := range actionOptions {
		button := widget.NewButtonWithIcon(option.title, option.icon(), func() { selectAction(i) })
		button.Alignment = widget.ButtonAlignLeading
		buttons[i] = button
		detail := textLine(option.detail, 12, option.tone, false)
		cards.Add(panel(container.NewVBox(button, container.NewPadded(detail))))
	}
	selectAction(0)
	return cards
}
