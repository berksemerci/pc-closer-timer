package ui

import (
	"context"
	"image/color"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/internal/power"
	"github.com/berksemerci/pc-closer-timer/internal/update"
	"github.com/berksemerci/pc-closer-timer/packaging"
)

const settingsWidth = 470

// Settings are the user's saved preferences.
type Settings struct {
	Theme        string // themeDark or themeLight
	Language     string // languageEnglish or languageTurkish
	CheckUpdates bool   // check GitHub Releases when the app starts
	ForceClose   bool   // close apps that block shutdown or restart
}

const (
	preferenceTheme        = "theme"
	preferenceLanguage     = "language"
	preferenceCheckUpdates = "checkUpdates"
	preferenceForceClose   = "forceClose"
)

func loadSettings(preferences fyne.Preferences) Settings {
	settings := Settings{
		Theme:        preferences.StringWithFallback(preferenceTheme, themeDark),
		Language:     preferences.StringWithFallback(preferenceLanguage, languageEnglish),
		CheckUpdates: preferences.BoolWithFallback(preferenceCheckUpdates, false),
		ForceClose:   preferences.BoolWithFallback(preferenceForceClose, false),
	}
	if settings.Theme != themeLight {
		settings.Theme = themeDark
	}
	if settings.Language != languageTurkish {
		settings.Language = languageEnglish
	}
	return settings
}

func (s Settings) save(preferences fyne.Preferences) {
	preferences.SetString(preferenceTheme, s.Theme)
	preferences.SetString(preferenceLanguage, s.Language)
	preferences.SetBool(preferenceCheckUpdates, s.CheckUpdates)
	preferences.SetBool(preferenceForceClose, s.ForceClose)
}

// UpdateChecker finds the newest published release.
type UpdateChecker interface {
	Latest(context.Context) (update.Release, error)
}

// Services are the parts of the app the Settings window talks to.
type Services struct {
	Version    string
	Updates    UpdateChecker
	ForceClose func(bool)
}

func defaultServices() Services {
	return Services{Version: packaging.Version(), Updates: update.NewChecker()}
}

// SetForceCloseHandler connects the force-close setting to the power service
// and applies the saved value.
func (d *Desktop) SetForceCloseHandler(apply func(bool)) {
	d.services.ForceClose = apply
	if apply != nil {
		apply(d.settings.ForceClose && power.ForceCloseSupported)
	}
}

type updateStatus int

const (
	updateIdle updateStatus = iota
	updateChecking
	updateLatest
	updateAvailable
	updateFailed
)

type updateState struct {
	status  updateStatus
	release update.Release
}

// applyAppearance activates the saved language and palette.
func (d *Desktop) applyAppearance() {
	language = d.settings.Language
	applyPalette(d.settings.Theme)
	d.app.Settings().SetTheme(Theme())
}

// changeSettings saves new settings and redraws every open view when the
// language or theme changed.
func (d *Desktop) changeSettings(change func(*Settings)) {
	previous := d.settings
	change(&d.settings)
	d.settings.save(d.app.Preferences())
	if d.settings.ForceClose != previous.ForceClose && d.services.ForceClose != nil {
		d.services.ForceClose(d.settings.ForceClose && power.ForceCloseSupported)
	}
	if d.settings.Theme != previous.Theme || d.settings.Language != previous.Language {
		d.applyAppearance()
		d.rebuild()
	}
}

// rebuild recreates the views in the active language and theme while keeping
// the user's choices and the running timer.
func (d *Desktop) rebuild() {
	if d.hours != nil {
		d.duration = [3]int{d.hours.value, d.minutes.value, d.seconds.value}
	}
	d.build()
	d.configureTray()
	if d.compactWindow != nil {
		d.buildCompact()
	}
	if d.aboutWindow != nil {
		window := d.aboutWindow
		d.aboutWindow = nil
		window.Close()
		d.showAbout()
	}
	if d.settingsWindow != nil {
		d.setSettingsContent()
	}
	if d.engine != nil {
		d.refresh(d.engine.Snapshot())
	} else {
		d.refreshEstimate()
	}
}

func (d *Desktop) showSettings() {
	if d.settingsWindow != nil {
		showRoundedWindow(d.settingsWindow)
		d.settingsWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, "")
	d.settingsWindow = window
	window.SetPadded(false)
	window.SetFixedSize(true)
	window.SetOnClosed(func() {
		if d.settingsWindow == window {
			d.settingsWindow = nil
		}
	})
	d.setSettingsContent()
	window.CenterOnScreen()
	showRoundedWindow(window)
}

func (d *Desktop) setSettingsContent() {
	window := d.settingsWindow
	window.SetTitle(T("Settings"))
	close := newScheduleControl("×", T("Close Settings"), false, window.Close)
	header := inset(container.NewBorder(nil, nil, nil, close, newWindowTitle(window, T("Settings"))), 4, 14)
	content := container.NewStack(background(), container.NewBorder(header, nil, nil, nil,
		inset(d.settingsBody(), 4, 14)))
	setRoundedWindowContent(window, content)
	window.Resize(fyne.NewSize(settingsWidth, content.MinSize().Height+8))
}

func (d *Desktop) settingsBody() fyne.CanvasObject {
	appearance := segmented([]string{T("Dark"), T("Light")}, boolIndex(d.settings.Theme == themeLight), func(index int) {
		d.changeSettings(func(s *Settings) {
			s.Theme = themeDark
			if index == 1 {
				s.Theme = themeLight
			}
		})
	})
	languages := segmented([]string{"English", "Türkçe"}, boolIndex(d.settings.Language == languageTurkish), func(index int) {
		d.changeSettings(func(s *Settings) {
			s.Language = languageEnglish
			if index == 1 {
				s.Language = languageTurkish
			}
		})
	})

	check := widget.NewButton(T("Check now"), func() { d.checkForUpdates(false) })
	if d.updates.status == updateChecking || d.services.Updates == nil {
		check.Disable()
	}
	updates := container.NewBorder(nil, nil, nil, container.NewCenter(check), container.New(layout.NewCustomPaddedVBoxLayout(2),
		textLine(T("Updates"), sizeCardTitle, ink, true),
		textLine(Tf("Version %s", d.services.Version), 12, muted, false),
	))
	automatic := widget.NewCheck(T("Check for updates when the app starts"), func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.CheckUpdates = enabled })
	})
	automatic.Checked = d.settings.CheckUpdates

	force := widget.NewCheck(T("Force close open apps"), func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.ForceClose = enabled })
	})
	force.Checked = d.settings.ForceClose && power.ForceCloseSupported
	forceNote := T("On shutdown or restart, apps that are still running are closed without waiting. Unsaved work in them will be lost.")
	if !power.ForceCloseSupported {
		force.Disable()
		forceNote = T("Not available on this system.")
	}

	return container.New(layout.NewCustomPaddedVBoxLayout(8),
		settingRow(T("Appearance"), appearance),
		settingRow(T("Language"), languages),
		rule(),
		updates,
		d.updateMessage(),
		automatic,
		rule(),
		textLine(T("Power"), sizeCardTitle, ink, true),
		force,
		inset(wrappedNote(forceNote), 0, 4),
	)
}

func (d *Desktop) updateMessage() fyne.CanvasObject {
	switch d.updates.status {
	case updateChecking:
		return textLine(T("Checking…"), 12, muted, false)
	case updateLatest:
		return textLine(T("You have the latest version."), 12, muted, false)
	case updateFailed:
		return textLine(T("Could not check for updates."), 12, amber, false)
	case updateAvailable:
		link := update.ReleasesPage
		if d.updates.release.URL != "" {
			link = d.updates.release.URL
		}
		target, _ := url.Parse(link)
		return container.NewHBox(
			container.NewCenter(textLine(Tf("Version %s is available.", d.updates.release.Version), 12, accent, true)),
			widget.NewHyperlink(T("Download"), target),
		)
	default:
		// Reserve the line so the window keeps its size after a check.
		spacer := canvas.NewRectangle(color.Transparent)
		spacer.SetMinSize(fyne.NewSize(0, 16))
		return spacer
	}
}

// checkForUpdates asks GitHub for the newest release. A quiet check runs at
// startup and only notifies the user when an update exists.
func (d *Desktop) checkForUpdates(quiet bool) {
	checker := d.services.Updates
	if checker == nil || d.updates.status == updateChecking {
		return
	}
	d.updates.status = updateChecking
	d.refreshSettings()
	current := d.services.Version
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		release, err := checker.Latest(ctx)
		fyne.Do(func() {
			switch {
			case err != nil:
				d.updates = updateState{status: updateFailed}
			case update.Newer(release.Version, current):
				d.updates = updateState{status: updateAvailable, release: release}
				if quiet {
					d.app.SendNotification(fyne.NewNotification(T("Update available"),
						Tf("PC Closer %s is available. Open Settings to download it.", release.Version)))
				}
			default:
				d.updates = updateState{status: updateLatest}
			}
			d.refreshSettings()
		})
	}()
}

func (d *Desktop) refreshSettings() {
	if d.settingsWindow != nil {
		d.setSettingsContent()
	}
}

func settingRow(label string, control fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(nil, nil, container.NewCenter(textLine(label, sizeCardTitle, ink, true)), control)
}

func wrappedNote(text string) fyne.CanvasObject {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	label.Importance = widget.LowImportance
	label.SizeName = theme.SizeNameCaptionText
	return label
}

// segmented draws a row of mutually exclusive choices in the same style as
// the delay/clock selector.
func segmented(options []string, selected int, choose func(int)) fyne.CanvasObject {
	controls := make([]*scheduleControl, len(options))
	row := container.NewGridWithColumns(len(options))
	for i, option := range options {
		control := newScheduleControl(option, option, true, nil)
		control.setSelected(i == selected, false)
		control.OnTapped = func() {
			if controls[i].selected {
				return
			}
			for j, other := range controls {
				other.setSelected(j == i, true)
			}
			choose(i)
		}
		controls[i] = control
		row.Add(control)
	}
	track := canvas.NewRectangle(surface)
	track.CornerRadius, track.StrokeColor, track.StrokeWidth = modeTrackRadius, line, 1
	return container.NewStack(track, inset(row, modeTrackInset, modeTrackInset))
}

func boolIndex(value bool) int {
	if value {
		return 1
	}
	return 0
}
