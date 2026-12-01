package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

const modeTrackRadius, modeTrackInset = 13, 3

// scheduleControl keeps feedback inside a fixed shape instead of using
// Fyne's expanding button ripple.
type scheduleControl struct {
	widget.Button
	accessibleName string
	isMode         bool
	timeDisplay    bool
	toolbarIcon    fyne.Resource
	selected       bool
	hovered        bool
	focused        bool
	emphasis       float32
	animation      *fyne.Animation
}

func newScheduleControl(label, accessibleName string, isMode bool, action func()) *scheduleControl {
	control := &scheduleControl{accessibleName: accessibleName, isMode: isMode}
	control.Text, control.OnTapped = label, action
	control.ExtendBaseWidget(control)
	return control
}

func newToolbarControl(label string, icon fyne.Resource, action func()) *scheduleControl {
	control := newScheduleControl(label, label, false, action)
	control.toolbarIcon = icon
	return control
}

func (c *scheduleControl) Cursor() desktop.Cursor { return desktop.PointerCursor }
func (c *scheduleControl) MouseIn(*desktop.MouseEvent) {
	c.hovered = true
	c.Refresh()
}
func (c *scheduleControl) MouseOut() {
	c.hovered = false
	c.Refresh()
}
func (c *scheduleControl) FocusGained() {
	c.focused = true
	c.Refresh()
}
func (c *scheduleControl) FocusLost() {
	c.focused = false
	c.Refresh()
}

func (c *scheduleControl) AccessibilityLabel() string {
	if c.selected {
		return Tf("%s, selected", c.accessibleName)
	}
	return c.accessibleName
}

func (c *scheduleControl) setCaption(label, accessibleName string) {
	if c.Text != label || c.accessibleName != accessibleName {
		c.Text, c.accessibleName = label, accessibleName
		c.Refresh()
	}
}

func (c *scheduleControl) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeyReturn || event.Name == fyne.KeySpace {
		c.Tapped(nil)
	}
}

func (c *scheduleControl) Tapped(*fyne.PointEvent) {
	if c.Disabled() || c.OnTapped == nil {
		return
	}
	if !c.isMode && fyne.CurrentApp().Settings().ShowAnimations() {
		c.emphasis = 1
		c.Refresh()
		c.animateTo(0)
	}
	c.OnTapped()
}

func (c *scheduleControl) setSelected(selected, animate bool) {
	if c.selected == selected {
		return
	}
	c.selected = selected
	target := float32(0)
	if selected {
		target = 1
	}
	if animate {
		c.animateTo(target)
	} else {
		c.emphasis = target
	}
	c.Refresh()
}

func (c *scheduleControl) animateTo(target float32) {
	if c.animation != nil {
		c.animation.Stop()
		c.animation = nil
	}
	start := c.emphasis
	if start == target || !fyne.CurrentApp().Settings().ShowAnimations() {
		c.emphasis = target
		c.Refresh()
		return
	}
	var animation *fyne.Animation
	animation = fyne.NewAnimation(120*time.Millisecond, func(progress float32) {
		if c.animation != animation {
			return
		}
		c.emphasis = start + (target-start)*progress
		c.Refresh()
		if progress == 1 {
			c.animation = nil
		}
	})
	animation.Curve = fyne.AnimationEaseOut
	c.animation = animation
	animation.Start()
}

func (c *scheduleControl) CreateRenderer() fyne.WidgetRenderer {
	back := canvas.NewRectangle(color.Transparent)
	back.CornerRadius = 8
	back.StrokeWidth = 1
	back.SetMinSize(fyne.NewSize(25, 30))
	size := float32(16)
	if c.isMode {
		back.CornerRadius = modeTrackRadius - modeTrackInset
		back.SetMinSize(fyne.NewSize(118, 30))
		size = sizeBody
	}
	if c.timeDisplay {
		back.SetMinSize(fyne.NewSize(90, 34))
		size = sizeNumeric
	}
	if c.toolbarIcon != nil {
		size = sizeBody
	}
	label := textLine(c.Text, size, ink, true)
	label.TextStyle.Monospace = c.timeDisplay
	var face fyne.CanvasObject = label
	if c.toolbarIcon != nil {
		icon := canvas.NewImageFromResource(c.toolbarIcon)
		icon.FillMode = canvas.ImageFillContain
		icon.SetMinSize(fyne.NewSquareSize(14))
		face = inset(container.NewHBox(icon, container.NewCenter(label)), 0, 8)
	}
	content := container.NewStack(back, container.NewCenter(face))
	renderer := &scheduleControlRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(content), control: c, back: back, label: label,
	}
	renderer.Refresh()
	return renderer
}

type scheduleControlRenderer struct {
	fyne.WidgetRenderer
	control *scheduleControl
	back    *canvas.Rectangle
	label   *canvas.Text
}

func (r *scheduleControlRenderer) Refresh() {
	c := r.control
	r.back.FillColor = color.Transparent
	r.back.StrokeColor = color.Transparent
	r.label.Text = c.Text
	r.label.Color = muted
	if c.timeDisplay {
		r.back.FillColor, r.back.StrokeColor, r.label.Color = backgroundColor(), line, ink
	}
	if c.hovered {
		r.back.FillColor = surface
		r.label.Color = ink
		if c.timeDisplay {
			r.back.StrokeColor = accent
		}
	}
	if c.emphasis > 0 {
		strength := uint16(76 * c.emphasis)
		r.back.FillColor = tinted(accent, strength)
	}
	if c.selected {
		r.back.StrokeColor = accent
		r.label.Color = accent
	}
	if c.focused {
		r.back.StrokeColor = ink
		if !c.selected {
			r.label.Color = ink
		}
	}
	r.back.Refresh()
	r.label.Refresh()
}
