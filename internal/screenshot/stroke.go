package screenshot

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Stroke is a solid outline around the text, drawn in place of the game's soft shadow.
// It is WorldKit's own option (the game has none), so unlike the shadow it isn't measured
// against Chromium.
type Stroke struct {
	Width int // in pixels; zero: no stroke
	Color color.NRGBA
}

// The stroke widths a screenshot can be drawn with, in pixels.
const (
	MinStrokeWidth = 1
	MaxStrokeWidth = 4
)

// ClampStrokeWidth returns width within MinStrokeWidth..MaxStrokeWidth; zero (no stroke)
// stays zero.
func ClampStrokeWidth(width int) int {
	if width <= 0 {
		return 0
	}
	return min(width, MaxStrokeWidth)
}

// IsSet reports whether the stroke draws anything.
func (s Stroke) IsSet() bool {
	return s.Width > 0
}

// effectiveStroke is the stroke style's text is drawn with: the one picked, else the
// look's own outline (SA-MP), else sharp text's hard outline, else none.
func effectiveStroke(style Style) Stroke {
	if style.Stroke.IsSet() {
		return Stroke{Width: ClampStrokeWidth(style.Stroke.Width), Color: style.Stroke.Color}
	}
	if outline := lookOutline(style.Font); outline.IsSet() || !style.Text.isSharp() {
		return outline
	}
	return sharpOutline
}

// sharpOutline stands in for the soft shadow on sharp text: a blur would soften the
// edges sharp text is for.
var sharpOutline = Stroke{Width: 1, Color: color.NRGBA{A: 0xFF}}

// reachOf is how far the text's ink reaches past its letters: the stroke, or the shadow.
func reachOf(stroke Stroke) int {
	return max(shadowReachPx, stroke.Width)
}

// drawStroke draws an outline of stroke's width around glyphs, in its color.
func drawStroke(canvas *image.RGBA, glyphs []placedGlyph, stroke Stroke) {
	mask := strokeMask(glyphs, stroke.Width)
	if mask == nil {
		return
	}
	draw.DrawMask(canvas, mask.Rect, image.NewUniform(stroke.Color), image.Point{}, mask, mask.Rect.Min, draw.Over)
}

// strokeMask is the glyphs' coverage grown by width pixels in every direction: each pixel
// takes the strongest coverage within a disk of that radius, so the outline keeps the
// letters' smooth edges. nil when there is no ink.
func strokeMask(glyphs []placedGlyph, width int) *image.Alpha {
	var bounds image.Rectangle
	for _, g := range glyphs {
		bounds = bounds.Union(g.bounds())
	}
	if bounds.Empty() {
		return nil
	}
	bounds = bounds.Inset(-width)
	coverage := make([]float64, bounds.Dx()*bounds.Dy())
	table := coverageTable(color.NRGBA{A: 0xFF})
	for _, g := range glyphs {
		addCoverage(coverage, bounds, g, table)
	}
	grown := dilate(coverage, bounds.Dx(), bounds.Dy(), diskOffsets(width))
	mask := image.NewAlpha(bounds)
	for i, v := range grown {
		mask.Pix[i] = uint8(math.Round(255 * max(0, min(1, v))))
	}
	return mask
}

// diskOffsets are the pixel offsets within radius of a pixel. The radius is widened by
// half a pixel so a 1 px stroke covers all eight neighbors, as a hard outline should.
func diskOffsets(radius int) []image.Point {
	limit := float64(radius) + 0.5
	var offsets []image.Point
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if math.Hypot(float64(dx), float64(dy)) <= limit {
				offsets = append(offsets, image.Pt(dx, dy))
			}
		}
	}
	return offsets
}

// dilate returns values (width × height) where each pixel holds the largest value at any
// of offsets from it.
func dilate(values []float64, width, height int, offsets []image.Point) []float64 {
	out := make([]float64, len(values))
	for y := range height {
		for x := range width {
			strongest := 0.0
			for _, d := range offsets {
				sx, sy := x+d.X, y+d.Y
				if sx >= 0 && sx < width && sy >= 0 && sy < height {
					strongest = max(strongest, values[sy*width+sx])
				}
			}
			out[y*width+x] = strongest
		}
	}
	return out
}
