package ui

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"world-kit/internal/screenshot"
)

// lookControls are the choices of how a chat image looks, shared by the Extract dialog and
// the Log Generator: a saved preset, the background, chat font and scale, max width and,
// on a transparent background, a stroke around the text, and how sharp the text is.
type lookControls struct {
	settings    SettingsStore // where extract presets are kept
	backdrop    *segmentedControl
	chatFont    *segmentedControl // screenshot.ChatFonts, in order
	chatScale   *numberStepper
	widthLimit  *numberStepper
	textMode    *segmentedControl // screenshot.TextModes, in order
	hasStroke   toggleSwitch
	strokeWidth *numberStepper
	strokeColor color.NRGBA
	swatches    []widget.Clickable // one per strokeSwatches color
	presetMenu  dropdownMenu
	presetName  string // the preset the choices came from; "" once changed
	naming      *presetNaming
	widthHint   string // the Max width row's hint
}

// The stroke a look starts with when the Stroke switch is turned on.
const defaultStrokeWidth = 2

func newLookControls(settings SettingsStore) lookControls {
	return lookControls{
		settings: settings,
		naming:   newPresetNaming(),
		backdrop: newSegmentedControl(backdropLabels...),
		chatFont: newSegmentedControl(chatFontLabels()...),
		textMode: newSegmentedControl(textModeLabels()...),
		chatScale: &numberStepper{
			value: screenshot.DefaultChatScale,
			min:   screenshot.MinChatScale, max: screenshot.MaxChatScale, increment: screenshot.ChatScaleStep, unit: "%",
		},
		widthLimit: &numberStepper{
			value: screenshot.DefaultWidthLimit(),
			min:   screenshot.MinWidthLimit, max: screenshot.MaxWidthLimit, increment: widthLimitStep, unit: "px",
		},
		strokeWidth: newNumberStepper(defaultStrokeWidth, screenshot.MinStrokeWidth, screenshot.MaxStrokeWidth, "px"),
		strokeColor: strokeSwatches[0],
		swatches:    make([]widget.Clickable, len(strokeSwatches)),
		widthHint:   "Longer lines wrap to fit.",
	}
}

// widthLimitStep is how far one click moves Max width, in image pixels.
const widthLimitStep = 50

// chatFontLabels names the chat fonts for the Font control, in screenshot.ChatFonts order.
func chatFontLabels() []string {
	labels := make([]string, len(screenshot.ChatFonts))
	for i, chatFont := range screenshot.ChatFonts {
		labels[i] = chatFont.String()
	}
	return labels
}

// textModeLabels names the text modes for the Text control, in screenshot.TextModes order.
func textModeLabels() []string {
	labels := make([]string, len(screenshot.TextModes))
	for i, mode := range screenshot.TextModes {
		labels[i] = mode.String()
	}
	return labels
}

// Update handles the controls' input and reports whether the look changed; err is set
// when saving a preset failed.
func (c *lookControls) Update(gtx layout.Context) (isChanged bool, err error) {
	isChanged, err = c.updatePresets(gtx)
	isLookChanged := c.backdrop.Update(gtx)
	isLookChanged = c.chatFont.Update(gtx) || isLookChanged
	isLookChanged = c.chatScale.Update(gtx) || isLookChanged
	isLookChanged = c.widthLimit.Update(gtx) || isLookChanged
	isLookChanged = c.textMode.Update(gtx) || isLookChanged
	isLookChanged = c.updateStroke(gtx) || isLookChanged
	if isLookChanged {
		c.presetName = "" // the look no longer matches the preset
		isChanged = true
	}
	return isChanged, err
}

func (c *lookControls) updateStroke(gtx layout.Context) bool {
	isChanged := c.hasStroke.Update(gtx)
	isChanged = c.strokeWidth.Update(gtx) || isChanged
	for i := range c.swatches {
		if c.swatches[i].Clicked(gtx) && c.strokeColor != strokeSwatches[i] {
			c.strokeColor = strokeSwatches[i]
			isChanged = true
		}
	}
	return isChanged
}

// Style returns the chosen look: backdrop, chat font and scale, max width, stroke and
// text mode.
func (c *lookControls) Style() screenshot.Style {
	return screenshot.Style{
		Look:       c.look(),
		Backdrop:   backdropColor(c.backdrop.selected),
		WidthLimit: c.widthLimit.value,
		Stroke:     c.stroke(),
		Text:       screenshot.TextModes[c.textMode.selected],
	}
}

// look is the chosen chat font and scale.
func (c *lookControls) look() screenshot.Look {
	return screenshot.Look{Font: screenshot.ChatFonts[c.chatFont.selected], ChatScale: c.chatScale.value}
}

// stroke is the chosen stroke: only on a transparent background, where nothing else keeps
// the text readable over a picture.
func (c *lookControls) stroke() screenshot.Stroke {
	if !c.canStroke() || !c.hasStroke.value.Value {
		return screenshot.Stroke{}
	}
	return screenshot.Stroke{Width: c.strokeWidth.value, Color: c.strokeColor}
}

// canStroke reports whether the Stroke option applies: the background is transparent.
func (c *lookControls) canStroke() bool {
	return c.backdrop.selected == backdropTransparent
}

// The look's option rows, in order.
const (
	lookRowPreset = iota
	lookRowBackdrop
	lookRowChatFont
	lookRowChatScale
	lookRowWidthLimit
	lookRowStroke
	lookRowTextMode
	lookRowPresetNaming
	lookRowCount
)

// layoutRow draws the look's option row index (lookRowPreset…lookRowPresetNaming).
func (c *lookControls) layoutRow(gtx layout.Context, theme *material.Theme, index int) layout.Dimensions {
	top := spacingSmall
	if index == lookRowBackdrop || index == lookRowPresetNaming {
		top = spacingMedium
	}
	switch index {
	case lookRowPreset:
		return c.layoutPresetMenuRow(gtx, theme)
	case lookRowStroke:
		if !c.canStroke() {
			return layout.Dimensions{}
		}
	}
	return layout.Inset{Top: top}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		switch index {
		case lookRowBackdrop:
			return layoutOptionRow(gtx, theme, "Background", c.backdrop.Layout, "Dark and Light put a box behind each line.")
		case lookRowChatFont:
			return layoutOptionRow(gtx, theme, "Font", c.chatFont.Layout, "Your chat font in game, or SA-MP's outlined look.")
		case lookRowChatScale:
			return layoutOptionRow(gtx, theme, "Chat scale", c.chatScale.Layout, "Your in-game Chat scale. Bigger text makes a bigger image.")
		case lookRowWidthLimit:
			return layoutOptionRow(gtx, theme, "Max width", c.widthLimit.Layout, c.widthHint)
		case lookRowStroke:
			return layoutOptionRow(gtx, theme, "Stroke", c.layoutStrokeControl, c.strokeHint())
		case lookRowTextMode:
			return layoutOptionRow(gtx, theme, "Text", c.textMode.Layout, c.textModeHint())
		default:
			return c.naming.Layout(gtx, theme)
		}
	})
}

func (c *lookControls) textModeHint() string {
	if screenshot.TextModes[c.textMode.selected] == screenshot.TextSmooth {
		return "Smooth is the game's. Crisp and Pixel are sharper, with a hard outline."
	}
	return "Sharper than the game; lines may wrap a little differently."
}

func (c *lookControls) strokeHint() string {
	if c.hasStroke.value.Value {
		return ""
	}
	return "An outline around the text, in place of the shadow."
}

// layoutStrokeControl is the Stroke switch and, while it is on, the width, with the
// colors on a row of their own below.
func (c *lookControls) layoutStrokeControl(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	head := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}
	if !c.hasStroke.value.Value {
		return head.Layout(gtx, layout.Rigid(c.hasStroke.Layout))
	}
	swatches := make([]layout.FlexChild, 0, 2*len(c.swatches))
	for i := range c.swatches {
		swatches = append(swatches,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutSwatch(gtx, &c.swatches[i], strokeSwatches[i], strokeSwatches[i] == c.strokeColor)
			}),
			layout.Rigid(layout.Spacer{Width: spacingTiny}.Layout),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return head.Layout(gtx,
				layout.Rigid(c.hasStroke.Layout),
				layout.Rigid(layout.Spacer{Width: spacingMedium}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return c.strokeWidth.Layout(gtx, theme) }),
			)
		}),
		layout.Rigid(layout.Spacer{Height: spacingSmall}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, swatches...)
		}),
	)
}
