package ui

import (
	"fmt"
	"log/slog"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"world-kit/internal/screenshot"
	"world-kit/internal/settings"
)

// backdropNames are the backdrops as extract presets store them, in segmented-control
// order (backdropTransparent, backdropDark, backdropLight).
var backdropNames = []string{"transparent", "dark", "light"}

// backdropLabels name the backdrops for people, in the same order.
var backdropLabels = []string{"Transparent", "Dark", "Light"}

// backdropIndex returns the backdrop a preset names; unknown names are transparent.
func backdropIndex(name string) int {
	for i, known := range backdropNames {
		if known == name {
			return i
		}
	}
	return backdropTransparent
}

// errPresetNotSaved is what the dialogs show when a preset can't be written.
const errPresetNotSaved = "Couldn't save the preset."

// updatePresets applies a preset picked from the menu and saves the current look as one,
// and reports whether the look changed.
func (c *lookControls) updatePresets(gtx layout.Context) (bool, error) {
	presets := c.settings.Get().ExtractPresets
	isChanged := false
	if index, ok := c.presetMenu.Update(gtx, len(presets)); ok {
		c.applyPreset(presets[index])
		isChanged = true
	}
	name, ok := c.naming.Update(gtx, extractPresetSuggestion(c.currentPreset("")))
	if !ok {
		return isChanged, nil
	}
	preset := c.currentPreset(name)
	if err := c.settings.Update(func(s *settings.Settings) { s.SaveExtractPreset(preset) }); err != nil {
		slog.Error("save extract preset", "error", err)
		return isChanged, err
	}
	c.presetName = name
	c.naming.Saved(name)
	return isChanged, nil
}

// currentPreset is the look as a preset called name. The in-game width is saved as zero,
// so the preset keeps meaning "as in game".
func (c *lookControls) currentPreset(name string) settings.ExtractPreset {
	look := c.look()
	preset := settings.ExtractPreset{Name: name, Backdrop: backdropNames[c.backdrop.selected], ChatFont: look.Font.String(), ChatScale: look.ChatScale}
	if c.widthLimit.value != screenshot.DefaultWidthLimit() {
		preset.WidthLimit = c.widthLimit.value
	}
	if stroke := c.stroke(); stroke.IsSet() {
		preset.StrokeWidth, preset.StrokeColor = stroke.Width, screenshot.HexColor(stroke.Color)
	}
	if mode := screenshot.TextModes[c.textMode.selected]; mode != screenshot.TextSmooth {
		preset.TextMode = mode.String()
	}
	return preset
}

// applyPresetNamed applies the saved preset called name, if there is one.
func (c *lookControls) applyPresetNamed(name string) {
	if preset, ok := c.settings.Get().ExtractPreset(name); ok {
		c.applyPreset(preset)
	}
}

// applyPreset sets the background, chat font and scale, max width, stroke and text mode
// from preset.
func (c *lookControls) applyPreset(preset settings.ExtractPreset) {
	look := presetLook(preset)
	c.backdrop.selected = backdropIndex(preset.Backdrop)
	c.chatFont.selected = chatFontIndex(look.Font)
	c.chatScale.value = look.ChatScale
	c.widthLimit.value = screenshot.ClampWidthLimit(preset.WidthLimit)
	stroke := presetStroke(preset)
	c.hasStroke.value.Value = stroke.IsSet()
	if stroke.IsSet() {
		c.strokeWidth.value, c.strokeColor = stroke.Width, stroke.Color
	}
	c.textMode.selected = textModeIndex(screenshot.ParseTextMode(preset.TextMode))
	c.presetName = preset.Name
}

// presetStroke is a preset's stroke; presets saved before strokes have none. An unreadable
// color is black.
func presetStroke(preset settings.ExtractPreset) screenshot.Stroke {
	width := screenshot.ClampStrokeWidth(preset.StrokeWidth)
	if width == 0 {
		return screenshot.Stroke{}
	}
	c, ok := screenshot.ParseHexColor(preset.StrokeColor)
	if !ok {
		c = strokeSwatches[0]
	}
	return screenshot.Stroke{Width: width, Color: c}
}

// presetLook is a preset's chat font and scale. A preset saved before chat scales has a
// font size instead; it gets the nearest scale.
func presetLook(preset settings.ExtractPreset) screenshot.Look {
	scale := screenshot.ClampChatScale(preset.ChatScale)
	if preset.ChatScale == 0 && preset.FontSize > 0 {
		scale = screenshot.ChatScaleForFontSize(preset.FontSize)
	}
	return screenshot.Look{Font: screenshot.ParseChatFont(preset.ChatFont), ChatScale: scale}
}

func chatFontIndex(chatFont screenshot.ChatFont) int {
	for i, known := range screenshot.ChatFonts {
		if known == chatFont {
			return i
		}
	}
	return 0
}

func textModeIndex(mode screenshot.TextMode) int {
	for i, known := range screenshot.TextModes {
		if known == mode {
			return i
		}
	}
	return 0
}

// extractPresetSuggestion names a preset after its look: "Dark · Arial 60% · 500 wide".
func extractPresetSuggestion(preset settings.ExtractPreset) string {
	name := fmt.Sprintf("%s · %s", backdropLabels[backdropIndex(preset.Backdrop)], presetLook(preset))
	if preset.WidthLimit > 0 {
		name += fmt.Sprintf(" · %d wide", preset.WidthLimit)
	}
	if stroke := presetStroke(preset); stroke.IsSet() {
		name += fmt.Sprintf(" · %d px stroke", stroke.Width)
	}
	if mode := screenshot.ParseTextMode(preset.TextMode); mode != screenshot.TextSmooth {
		name += " · " + mode.String()
	}
	return name
}

// describeExtractPreset sums up a preset for Settings and the menu:
// "Dark · Arial 60% · max 500 px", plus ", stroke 2 px" and ", crisp text" when it has
// them.
func describeExtractPreset(preset settings.ExtractPreset) string {
	width := "in-game width"
	if preset.WidthLimit > 0 {
		width = fmt.Sprintf("max %d px", preset.WidthLimit)
	}
	description := fmt.Sprintf("%s · %s · %s", backdropLabels[backdropIndex(preset.Backdrop)], presetLook(preset), width)
	if stroke := presetStroke(preset); stroke.IsSet() {
		description += fmt.Sprintf(", stroke %d px", stroke.Width)
	}
	if mode := screenshot.ParseTextMode(preset.TextMode); mode != screenshot.TextSmooth {
		description += ", " + strings.ToLower(mode.String()) + " text"
	}
	return description
}

// presetMenuDetail is the look shown beside a preset in the menu, or "" when its name
// already says it (as the suggested names do).
func presetMenuDetail(preset settings.ExtractPreset) string {
	look := presetLook(preset).String()
	if strings.Contains(preset.Name, look) {
		return ""
	}
	return look
}

// layoutPresetMenuRow is the Preset dropdown, shown once any extract preset is saved.
func (c *lookControls) layoutPresetMenuRow(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	presets := c.settings.Get().ExtractPresets
	if len(presets) == 0 {
		return layout.Dimensions{}
	}
	items := make([]menuItem, len(presets))
	for i, preset := range presets {
		items[i] = menuItem{label: preset.Name, detail: presetMenuDetail(preset)}
	}
	label := c.presetName
	if label == "" {
		label = customPresetLabel
	}
	return layout.Inset{Top: spacingMedium}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layoutOptionRow(gtx, theme, "Preset", func(gtx layout.Context, theme *material.Theme) layout.Dimensions {
			return c.presetMenu.LayoutButton(gtx, theme, label, false, items)
		}, "A saved background, chat font, scale, width, stroke and text.")
	})
}
