package screenshot

import (
	"image/color"
	"math"
	"testing"
)

func TestParseTextMode(t *testing.T) {
	for _, mode := range TextModes {
		if got := ParseTextMode(mode.String()); got != mode {
			t.Errorf("ParseTextMode(%q) = %v, want %v", mode.String(), got, mode)
		}
	}
	for _, name := range []string{"", "Sharp"} {
		if got := ParseTextMode(name); got != TextSmooth {
			t.Errorf("ParseTextMode(%q) = %v, want Smooth", name, got)
		}
	}
}

func TestSharpTextStartsCharactersOnWholePixels(t *testing.T) {
	lines := []Line{NewLine("John Doe says: Hey, you got a minute? /Fine./", color.NRGBA{A: 0xFF}, color.NRGBA{A: 0xFF})}
	for _, mode := range []TextMode{TextCrisp, TextPixel} {
		for _, font := range ChatFonts {
			faces := facesFor(font, 16, mode)
			for _, row := range layoutRows(faces, lines, 1000) {
				for _, placed := range row.chars {
					if placed.x != math.Round(placed.x) {
						t.Fatalf("%v %v: %q at x = %v, want a whole pixel", font, mode, placed.char.R, placed.x)
					}
				}
			}
		}
	}
}

func TestPixelTextIsFullyOnOrOff(t *testing.T) {
	for _, font := range ChatFonts {
		face := facesFor(font, 16, TextPixel).regular
		_, glyph, ok := face.lookup('a')
		if !ok {
			t.Fatalf("%v has no 'a'", font)
		}
		mask, err := face.raster.rasterize(glyph, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, coverage := range mask.Pix {
			if coverage != 0 && coverage != 0xFF {
				t.Fatalf("%v: coverage %d, want only 0 or 255", font, coverage)
			}
		}
	}
}

func TestSharpTextOutline(t *testing.T) {
	samp := Look{Font: FontSAMP, ChatScale: DefaultChatScale}
	arial := Look{Font: FontArial, ChatScale: DefaultChatScale}
	tests := []struct {
		name  string
		style Style
		want  Stroke
	}{
		{"smooth keeps the shadow", Style{Look: arial}, Stroke{}},
		{"crisp gets a hard outline", Style{Look: arial, Text: TextCrisp}, sharpOutline},
		{"SA-MP keeps its own", Style{Look: samp, Text: TextPixel}, lookOutline(FontSAMP)},
		{"a chosen stroke wins", Style{Look: arial, Text: TextCrisp, Stroke: Stroke{Width: 3}}, Stroke{Width: 3}},
	}
	for _, test := range tests {
		if got := effectiveStroke(test.style); got != test.want {
			t.Errorf("%s: stroke = %+v, want %+v", test.name, got, test.want)
		}
	}
}
