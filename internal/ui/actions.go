package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

type actionOption struct {
	action timer.Action
	title  string
	detail string
	start  string
	tone   color.Color
}

// actionOptions returns the actions in the active language and palette.
// Titles stay in English; translate them with T when displaying.
func actionOptions() []actionOption {
	return []actionOption{
		{timer.ActionShutdown, "Shut down", "Power off this computer", "Schedule shutdown", accent},
		{timer.ActionRestart, "Restart", "Reboot this computer", "Schedule restart", violet},
		{timer.ActionSleep, "Sleep", "Keep your session open", "Schedule sleep", amber},
	}
}

// actionName returns the untranslated title of an action, such as "Shut down".
func actionName(action timer.Action) string {
	for _, option := range actionOptions() {
		if option.action == action {
			return option.title
		}
	}
	return ""
}

func actionHeading(action timer.Action) string {
	if name := actionName(action); name != "" {
		return T(name)
	}
	return T("TIMER ACTIVE")
}

func (d *Desktop) actionCards() *fyne.Container {
	options := actionOptions()
	cards := container.NewVBox()
	buttons := make([]*actionTile, len(options))
	selectAction := func(index int) {
		d.action = options[index].action
		d.startButton.SetText(T(options[index].start))
		for i, button := range buttons {
			button.selected = i == index
			button.Refresh()
		}
	}
	initial := 0
	for i, option := range options {
		if option.action == d.action {
			initial = i
		}
		button := &actionTile{option: option}
		button.Text = T(option.title)
		button.OnTapped = func() { selectAction(i) }
		button.ExtendBaseWidget(button)
		buttons[i] = button
		cards.Add(button)
	}
	selectAction(initial)
	return cards
}

// Use Button's activation and keyboard semantics with a card-sized hit area.
type actionTile struct {
	widget.Button
	option   actionOption
	selected bool
	hovered  bool
	focused  bool
}

func (t *actionTile) MouseIn(*desktop.MouseEvent) { t.hovered = true; t.Refresh() }
func (t *actionTile) MouseOut()                   { t.hovered = false; t.Refresh() }
func (t *actionTile) FocusGained()                { t.focused = true; t.Refresh() }
func (t *actionTile) FocusLost()                  { t.focused = false; t.Refresh() }
func (t *actionTile) Cursor() desktop.Cursor      { return desktop.PointerCursor }

func (t *actionTile) TypedKey(event *fyne.KeyEvent) {
	if !t.Disabled() && t.OnTapped != nil && (event.Name == fyne.KeyReturn || event.Name == fyne.KeySpace) {
		t.OnTapped()
	}
}

func (t *actionTile) AccessibilityLabel() string {
	if t.selected {
		return Tf("%s, selected", T(t.option.title))
	}
	return T(t.option.title)
}

func (t *actionTile) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(surface)
	background.CornerRadius = 16
	background.StrokeWidth = 1
	background.SetMinSize(fyne.NewSize(188, 46))
	chipColor := tinted(t.option.tone, 30)
	chip := canvas.NewRectangle(chipColor)
	chip.CornerRadius = 9
	chip.SetMinSize(fyne.NewSquareSize(28))
	icon := actionGlyph(t.option, chipColor)
	badge := container.NewStack(chip, container.NewCenter(icon))
	marker := canvas.NewRectangle(color.Transparent)
	marker.CornerRadius = 4
	marker.StrokeWidth = 1
	marker.SetMinSize(fyne.NewSquareSize(8))
	labels := container.New(layout.NewCustomPaddedVBoxLayout(2),
		textLine(T(t.option.title), sizeCardTitle, ink, true), textLine(T(t.option.detail), sizeCaption, muted, false))
	content := container.NewBorder(nil, nil, container.NewCenter(badge), container.NewCenter(marker),
		labels)
	stack := container.NewStack(background, inset(content, 5, 8))
	renderer := &actionTileRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(stack),
		tile:           t, background: background, marker: marker,
	}
	renderer.Refresh()
	return renderer
}

func actionGlyph(option actionOption, background color.Color) fyne.CanvasObject {
	const size = 22
	bounds := canvas.NewRectangle(color.Transparent)
	bounds.SetMinSize(fyne.NewSquareSize(size))
	arc := func(start, end float32) *canvas.Arc {
		shape := canvas.NewArc(start, end, .78, option.tone)
		shape.Move(fyne.NewPos(2, 2))
		shape.Resize(fyne.NewSquareSize(18))
		return shape
	}
	stroke := func(x1, y1, x2, y2 float32) *canvas.Line {
		shape := canvas.NewLine(option.tone)
		shape.Position1 = fyne.NewPos(x1, y1)
		shape.Position2 = fyne.NewPos(x2, y2)
		shape.StrokeWidth = 2
		return shape
	}
	var glyph fyne.CanvasObject
	switch option.action {
	case timer.ActionShutdown:
		glyph = container.NewWithoutLayout(arc(38, 322), stroke(11, 2, 11, 11))
	case timer.ActionRestart:
		glyph = container.NewWithoutLayout(arc(65, 370), stroke(12, 4, 15, 4), stroke(15, 4, 15, 1))
	case timer.ActionSleep:
		moon := canvas.NewCircle(option.tone)
		moon.Move(fyne.NewPos(3, 3))
		moon.Resize(fyne.NewSquareSize(16))
		cutout := canvas.NewCircle(background)
		cutout.Move(fyne.NewPos(8, 1))
		cutout.Resize(fyne.NewSquareSize(14))
		glyph = container.NewWithoutLayout(moon, cutout)
	}
	return container.NewStack(bounds, glyph)
}

type actionTileRenderer struct {
	fyne.WidgetRenderer
	tile       *actionTile
	background *canvas.Rectangle
	marker     *canvas.Rectangle
}

func (r *actionTileRenderer) Refresh() {
	r.background.FillColor = surface
	r.background.StrokeColor = line
	r.marker.FillColor = color.Transparent
	r.marker.StrokeColor = muted
	if r.tile.selected {
		r.background.FillColor = tinted(r.tile.option.tone, 22)
		r.background.StrokeColor = r.tile.option.tone
		r.marker.FillColor = r.tile.option.tone
		r.marker.StrokeColor = r.tile.option.tone
	}
	if r.tile.focused || r.tile.hovered {
		r.background.StrokeColor = ink
	}
	r.background.Refresh()
	r.marker.Refresh()
	r.WidgetRenderer.Refresh()
}
