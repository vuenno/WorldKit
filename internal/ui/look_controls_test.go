package ui

import (
	"strings"
	"testing"

	"world-kit/internal/screenshot"
	"world-kit/internal/settings"
)

func TestStrokeOnlyOnTransparentBackground(t *testing.T) {
	c := newLookControls(&memorySettings{})
	if c.Style().Stroke.IsSet() {
		t.Fatal("stroke set before the switch is turned on")
	}
	c.hasStroke.value.Value = true
	c.strokeWidth.value, c.strokeColor = 3, strokeSwatches[1]
	want := screenshot.Stroke{Width: 3, Color: strokeSwatches[1]}
	if got := c.Style().Stroke; got != want {
		t.Errorf("transparent stroke = %+v, want %+v", got, want)
	}
	c.backdrop.selected = backdropDark
	if got := c.Style().Stroke; got.IsSet() {
		t.Errorf("stroke on Dark = %+v, want none", got)
	}
}

func TestStrokePresetsSaveAndApply(t *testing.T) {
	store := &memorySettings{}
	c := newLookControls(store)
	c.chatFont.selected = chatFontIndex(screenshot.FontSAMP)
	c.hasStroke.value.Value = true
	c.strokeWidth.value, c.strokeColor = 4, strokeSwatches[1]
	preset := c.currentPreset("Outlined")
	if preset.StrokeWidth != 4 || preset.StrokeColor != "#FFFFFF" || preset.ChatFont != "SA-MP" {
		t.Fatalf("saved preset = %+v", preset)
	}
	store.current.SaveExtractPreset(preset)

	other := newLookControls(store)
	other.applyPresetNamed("Outlined")
	got := other.Style()
	if got.Stroke != (screenshot.Stroke{Width: 4, Color: strokeSwatches[1]}) || got.Font != screenshot.FontSAMP {
		t.Errorf("applied preset gives %+v", got)
	}
	if description := describeExtractPreset(preset); !strings.HasSuffix(description, ", stroke 4 px") {
		t.Errorf("description = %q, want the stroke", description)
	}
}

func TestOldPresetHasNoStroke(t *testing.T) {
	c := newLookControls(&memorySettings{})
	c.hasStroke.value.Value = true
	c.applyPreset(settings.ExtractPreset{Name: "Old", Backdrop: "transparent", ChatFont: "Arial"})
	if c.Style().Stroke.IsSet() {
		t.Error("a preset saved before strokes turned a stroke on")
	}
	if stroke := presetStroke(settings.ExtractPreset{StrokeWidth: 2, StrokeColor: "nonsense"}); stroke.Color != strokeSwatches[0] {
		t.Errorf("unreadable stroke color = %v, want black", stroke.Color)
	}
}

func TestTextModePresetsSaveAndApply(t *testing.T) {
	store := &memorySettings{}
	c := newLookControls(store)
	if preset := c.currentPreset("Smooth"); preset.TextMode != "" {
		t.Errorf("smooth preset saves TextMode %q, want it left out", preset.TextMode)
	}
	c.textMode.selected = textModeIndex(screenshot.TextPixel)
	preset := c.currentPreset("Pixel")
	if preset.TextMode != "Pixel" {
		t.Fatalf("saved TextMode = %q, want Pixel", preset.TextMode)
	}
	store.current.SaveExtractPreset(preset)

	other := newLookControls(store)
	other.applyPresetNamed("Pixel")
	if got := other.Style().Text; got != screenshot.TextPixel {
		t.Errorf("applied text mode = %v, want Pixel", got)
	}
	if description := describeExtractPreset(preset); !strings.HasSuffix(description, ", pixel text") {
		t.Errorf("description = %q, want the text mode", description)
	}
	other.applyPreset(settings.ExtractPreset{Name: "Old", Backdrop: "dark"})
	if got := other.Style().Text; got != screenshot.TextSmooth {
		t.Errorf("a preset saved before text modes gives %v, want Smooth", got)
	}
}

func TestPresetMenuDetailSkipsWhatTheNameSays(t *testing.T) {
	tests := []struct {
		preset settings.ExtractPreset
		want   string
	}{
		{settings.ExtractPreset{Name: "Transparent · SA-MP 70%", ChatFont: "SA-MP", ChatScale: 70}, ""},
		{settings.ExtractPreset{Name: "Forum", ChatFont: "Arial", ChatScale: 100}, "Arial 100%"},
	}
	for _, test := range tests {
		if got := presetMenuDetail(test.preset); got != test.want {
			t.Errorf("presetMenuDetail(%q) = %q, want %q", test.preset.Name, got, test.want)
		}
	}
}
