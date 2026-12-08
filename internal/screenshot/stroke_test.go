package screenshot

import (
	"image"
	"image/color"
	"testing"
)

func TestClampStrokeWidth(t *testing.T) {
	tests := []struct{ width, want int }{
		{-1, 0},
		{0, 0},
		{MinStrokeWidth, MinStrokeWidth},
		{3, 3},
		{MaxStrokeWidth + 5, MaxStrokeWidth},
	}
	for _, test := range tests {
		if got := ClampStrokeWidth(test.width); got != test.want {
			t.Errorf("ClampStrokeWidth(%d) = %d, want %d", test.width, got, test.want)
		}
	}
}

func TestDiskOffsets(t *testing.T) {
	tests := []struct{ radius, want int }{
		{1, 9},  // all eight neighbors: a hard outline
		{2, 21}, // 5×5 less its corners
	}
	for _, test := range tests {
		if got := len(diskOffsets(test.radius)); got != test.want {
			t.Errorf("diskOffsets(%d) = %d offsets, want %d", test.radius, got, test.want)
		}
	}
}

func TestStrokeMaskGrowsCoverage(t *testing.T) {
	dot := image.NewAlpha(image.Rect(0, 0, 1, 1))
	dot.Pix[0] = 0xFF
	glyph := placedGlyph{mask: dot, origin: image.Pt(10, 10)}
	mask := strokeMask([]placedGlyph{glyph}, 2)
	if want := image.Rect(8, 8, 13, 13); mask.Rect != want {
		t.Fatalf("mask bounds = %v, want %v", mask.Rect, want)
	}
	tests := []struct {
		point  image.Point
		isInk  bool
		reason string
	}{
		{image.Pt(10, 10), true, "the glyph itself"},
		{image.Pt(12, 10), true, "two pixels right"},
		{image.Pt(11, 12), true, "within the disk"},
		{image.Pt(12, 12), false, "the square's corner, outside the disk"},
	}
	for _, test := range tests {
		if got := mask.AlphaAt(test.point.X, test.point.Y).A > 0; got != test.isInk {
			t.Errorf("%s %v: ink = %v, want %v", test.reason, test.point, got, test.isInk)
		}
	}
}

func TestStrokeReplacesShadowAndWidensMargins(t *testing.T) {
	lines := []Line{sayLine("Outlined text")}
	shadowed := render(t, lines, Style{})
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	stroked := render(t, lines, Style{Stroke: Stroke{Width: MaxStrokeWidth, Color: white}})
	extra := MaxStrokeWidth - shadowReachPx
	if got, want := stroked.Image.Bounds().Dy(), shadowed.Image.Bounds().Dy()+2*extra; got != want {
		t.Errorf("stroked height = %d, want %d", got, want)
	}
	if stroked.grid.Margin != paddingPx+MaxStrokeWidth {
		t.Errorf("stroked margin = %d, want %d", stroked.grid.Margin, paddingPx+MaxStrokeWidth)
	}
	if stroked.Stroke.Width != MaxStrokeWidth {
		t.Errorf("picture stroke = %+v, want width %d", stroked.Stroke, MaxStrokeWidth)
	}
	// The first opaque pixel of the row, left of the first letter, is the outline.
	y := rowMiddle(stroked, 0)
	for x := 0; x < stroked.Image.Bounds().Dx(); x++ {
		pixel := stroked.Image.RGBAAt(x, y)
		if pixel.A < 0xFF {
			continue
		}
		if pixel.R != 0xFF || pixel.G != 0xFF || pixel.B != 0xFF {
			t.Errorf("first ink at x %d = %v, want the white stroke", x, pixel)
		}
		return
	}
	t.Error("no ink in the stroked row")
}

func TestSAMPDrawsItsOwnOutline(t *testing.T) {
	picture := render(t, []Line{sayLine("John Doe says: hi")}, Style{Look: Look{Font: FontSAMP}})
	if want := lookOutline(FontSAMP); picture.Stroke != want {
		t.Errorf("SA-MP stroke = %+v, want %+v", picture.Stroke, want)
	}
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	picked := render(t, []Line{sayLine("hi")}, Style{Look: Look{Font: FontSAMP}, Stroke: Stroke{Width: 3, Color: white}})
	if picked.Stroke.Width != 3 || picked.Stroke.Color != white {
		t.Errorf("picked stroke = %+v, want it to replace the outline", picked.Stroke)
	}
	if arial := render(t, []Line{sayLine("hi")}, Style{}); arial.Stroke.IsSet() {
		t.Errorf("Arial stroke = %+v, want none", arial.Stroke)
	}
}

func TestStoreKeepsStroke(t *testing.T) {
	store := NewStore(t.TempDir())
	style := Style{Stroke: Stroke{Width: 4, Color: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xFF}}}
	lines := []Line{sayLine("First line"), sayLine("second")}
	shot, err := store.Save(lines, style)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	saved, err := store.Load(shot.Path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := chatGrid(geometryFor(Look{}), 4); saved.Grid != want {
		t.Errorf("loaded grid = %+v, want %+v", saved.Grid, want)
	}
	if boxes := RowBoxes(saved.Image, saved.Grid); len(boxes) != len(lines) {
		t.Errorf("RowBoxes = %d boxes, want %d", len(boxes), len(lines))
	}
}

func TestParseHexColor(t *testing.T) {
	tests := []struct {
		text string
		want color.NRGBA
		ok   bool
	}{
		{"#C2A2DA", color.NRGBA{R: 0xC2, G: 0xA2, B: 0xDA, A: 0xFF}, true},
		{"#000000", color.NRGBA{A: 0xFF}, true},
		{"C2A2DA", color.NRGBA{}, false},
		{"#C2A2", color.NRGBA{}, false},
		{"#GGGGGG", color.NRGBA{}, false},
	}
	for _, test := range tests {
		got, ok := ParseHexColor(test.text)
		if got != test.want || ok != test.ok {
			t.Errorf("ParseHexColor(%q) = %v, %v; want %v, %v", test.text, got, ok, test.want, test.ok)
		}
		if ok && HexColor(got) != test.text {
			t.Errorf("HexColor(%v) = %q, want %q", got, HexColor(got), test.text)
		}
	}
}
