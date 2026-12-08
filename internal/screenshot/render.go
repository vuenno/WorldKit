// Package screenshot turns chat lines into transparent PNG images that players lay over game
// screenshots, and keeps the saved images in one folder.
package screenshot

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Line is one chat line to draw, as styled spans (see NewLine for chat text with markup).
type Line struct {
	Spans []Span
	Color color.NRGBA // the line's own chat color
}

// Style is how a whole screenshot is drawn, beyond its characters' own styles.
type Style struct {
	Look                 // the game's chat font and scale
	Backdrop color.NRGBA // the box behind each row of text; zero (transparent): no box
	// WidthLimit is the widest the image may be, in pixels (MinWidthLimit to
	// MaxWidthLimit); longer lines wrap to fit. Zero: DefaultWidthLimit, the in-game chat
	// box's width.
	WidthLimit int
	// Stroke outlines the text in place of the soft shadow; zero: the look's own effect.
	Stroke Stroke
	// Text is how sharply the text is drawn; the zero value, TextSmooth, is the game's.
	Text TextMode
}

// The width limits a screenshot can be drawn with, in pixels.
const (
	MinWidthLimit = 200
	MaxWidthLimit = 1800
)

// DefaultWidthLimit is the in-game chat box's width as an image width: lines wrap where
// they do in game, whatever the chat scale.
func DefaultWidthLimit() int {
	return chatTextWidthPx + 2*marginPx
}

// ClampWidthLimit returns limit within MinWidthLimit..MaxWidthLimit, and DefaultWidthLimit
// when limit is zero.
func ClampWidthLimit(limit int) int {
	if limit == 0 {
		return DefaultWidthLimit()
	}
	return max(MinWidthLimit, min(limit, MaxWidthLimit))
}

// The look follows the in-game chat (see chat.go): white bold text with a soft black
// shadow on a transparent background, so it stays readable over any screenshot.
const (
	paddingPx = 5
	marginPx  = paddingPx + shadowReachPx // from the image edge to the text
)

// ErrNoLines is returned when there is nothing to draw.
var ErrNoLines = errors.New("no lines to draw")

// Render draws lines top to bottom, wrapping long ones, on a transparent image just big
// enough to hold them, as the game's chat draws them. With a backdrop, each row gets a box
// hugging its text. The picture also records where each character landed, for editing on
// the image.
func Render(lines []Line, style Style) (*Picture, error) {
	if len(lines) == 0 {
		return nil, ErrNoLines
	}
	geometry := geometryFor(style.Look)
	faces := facesFor(geometry.look.Font, geometry.drawPx, style.Text)
	stroke := effectiveStroke(style)
	grid := chatGrid(geometry, reachOf(stroke))
	widthLimit := ClampWidthLimit(style.WidthLimit)
	rows := layoutRows(faces, lines, float64(widthLimit-2*grid.Margin))
	picture := &Picture{Look: geometry.look, Stroke: stroke, rows: rows, grid: grid}
	textRight := 0.0
	for _, row := range rows {
		textRight = max(textRight, grid.Left+row.width)
	}
	width := min(int(math.Ceil(textRight))+grid.Margin, widthLimit)
	height := int(math.Ceil(grid.rowTop(len(rows)))) + grid.Margin
	picture.Image = image.NewRGBA(image.Rect(0, 0, width, height))
	if style.Backdrop.A > 0 {
		drawBackdrop(picture.Image, rows, picture.grid, style.Backdrop)
	}
	ascent, descent := faces.regular.verticalMetrics()
	baselineOffset := geometry.baselineOffset(ascent, descent)
	for index, row := range rows {
		baseline := int(math.Floor(picture.grid.rowTop(index) + baselineOffset + 0.5))
		if err := drawRow(picture.Image, row, rowOrigin{x: grid.Left, baseline: baseline, isSharp: style.Text.isSharp()}, stroke); err != nil {
			return nil, err
		}
	}
	return picture, nil
}

// textOriginX is where each row's text starts with the shadow's margin: the margin, plus
// the fraction of a pixel the in-game chat's text starts at.
const textOriginX = float64(marginPx) + chatTextLeftFraction

// RowGrid is where a screenshot's rows of text are, in image pixels: the first row's top
// and every row's height. Rows can start between pixels, as they do in game.
type RowGrid struct {
	Top, Height float64
	Left        float64 // where each row's text starts
	// Reach is how far the text's shadow (or outline) reaches past its letters.
	Reach int
	// Margin is the room from the image's edges to the text.
	Margin int
}

// chatGrid is the grid Render draws a look on, with room for ink reaching reach pixels
// past the letters.
func chatGrid(geometry chatGeometry, reach int) RowGrid {
	margin := paddingPx + reach
	return RowGrid{
		Top:    float64(margin) + chatTextTopFraction,
		Height: geometry.lineHeight,
		Left:   float64(margin) + chatTextLeftFraction,
		Reach:  reach,
		Margin: margin,
	}
}

func (g RowGrid) rowTop(index int) float64 {
	return g.Top + float64(index)*g.Height
}

// rowSpan is the whole pixels row index covers: from its top to the next row's top.
func (g RowGrid) rowSpan(index int) (top, bottom int) {
	return int(math.Round(g.rowTop(index))), int(math.Round(g.rowTop(index + 1)))
}

// rowOrigin is where a row's text starts (x) and its baseline (y), in image pixels.
type rowOrigin struct {
	x        float64
	baseline int
	isSharp  bool // characters land on whole pixels (TextMode)
}

// glyphRun is the glyphs of a run: characters of one color and style, as the game's chat
// puts them in one element.
type glyphRun struct {
	glyphs []placedGlyph
	color  color.NRGBA
}

// drawRow draws a row's text. Without a stroke it goes run by run, each run's shadow and
// then its glyphs, as Chromium does; with one, the whole row's outline first, so no run's
// outline covers another run's letters, then every run's glyphs.
func drawRow(canvas *image.RGBA, row textRow, origin rowOrigin, stroke Stroke) error {
	runs, err := placeRuns(row, origin)
	if err != nil {
		return err
	}
	if !stroke.IsSet() {
		for _, run := range runs {
			drawShadow(canvas, run.glyphs)
			drawGlyphs(canvas, run.glyphs, run.color)
		}
		return nil
	}
	var all []placedGlyph
	for _, run := range runs {
		all = append(all, run.glyphs...)
	}
	drawStroke(canvas, all, stroke)
	for _, run := range runs {
		drawGlyphs(canvas, run.glyphs, run.color)
	}
	return nil
}

// placeRuns splits a row into runs and places each run's glyphs.
func placeRuns(row textRow, origin rowOrigin) ([]glyphRun, error) {
	var runs []glyphRun
	for start := 0; start < len(row.chars); {
		end := start + 1
		for end < len(row.chars) && sameRun(row.chars[start].char, row.chars[end].char) {
			end++
		}
		glyphs, err := placeGlyphs(row.chars[start:end], origin)
		if err != nil {
			return nil, err
		}
		runs = append(runs, glyphRun{glyphs: glyphs, color: row.chars[start].char.Color})
		start = end
	}
	return runs, nil
}

func sameRun(a, b Char) bool {
	return a.Color == b.Color && a.IsItalic == b.IsItalic
}

// placeGlyphs draws each character's glyph where it lands: its x rounded to the nearest
// quarter pixel, as Chromium does.
func placeGlyphs(chars []placedChar, origin rowOrigin) ([]placedGlyph, error) {
	var glyphs []placedGlyph
	for _, placed := range chars {
		if placed.face == nil {
			continue
		}
		quarters := int(math.Floor((origin.x+placed.x)*subpixelSteps + 0.5))
		if origin.isSharp {
			quarters = int(math.Floor(origin.x+placed.x+0.5)) * subpixelSteps
		}
		penX := floorDiv(quarters, subpixelSteps)
		mask, err := glyphMask(placed.face, placed.glyph, quarters-penX*subpixelSteps)
		if err != nil {
			return nil, fmt.Errorf("draw %q: %w", placed.char.R, err)
		}
		if !mask.Rect.Empty() {
			glyphs = append(glyphs, placedGlyph{mask: mask, origin: image.Pt(penX, origin.baseline)})
		}
	}
	return glyphs, nil
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// drawGlyphs draws the glyphs in c, each through c's coverage table.
func drawGlyphs(canvas *image.RGBA, glyphs []placedGlyph, c color.NRGBA) {
	table := coverageTable(c)
	paint := image.NewUniform(c)
	for _, g := range glyphs {
		tinted := image.NewAlpha(g.bounds())
		for i, v := range g.mask.Pix {
			tinted.Pix[i] = table[v]
		}
		draw.DrawMask(canvas, tinted.Rect, paint, image.Point{}, tinted, tinted.Rect.Min, draw.Over)
	}
}

// drawBackdrop fills one box per row with text, each exactly as wide as that row's text:
// no box reaches past the row's first or last letter. Rows sit flush, so a block of lines
// reads as one stepped shape, like the Chatlog Magician's per-line background.
func drawBackdrop(canvas *image.RGBA, rows []textRow, grid RowGrid, backdrop color.NRGBA) {
	fill := image.NewUniform(backdrop)
	for index, row := range rows {
		if len(row.chars) == 0 {
			continue
		}
		top, bottom := grid.rowSpan(index)
		left := int(math.Floor(grid.Left))
		right := int(math.Ceil(grid.Left + row.width))
		draw.Draw(canvas, image.Rect(left, top, right, bottom), fill, image.Point{}, draw.Src)
	}
}

// RowBoxes finds the backdrop boxes of an image drawn on grid: one per row that has text,
// placed as Render places them. It lets a viewer show a backdrop behind screenshots saved
// without one.
func RowBoxes(img image.Image, grid RowGrid) []image.Rectangle {
	bounds := img.Bounds()
	var boxes []image.Rectangle
	for index := 0; ; index++ {
		top, bottom := grid.rowSpan(index)
		top, bottom = top+bounds.Min.Y, bottom+bounds.Min.Y
		if bottom > bounds.Max.Y-grid.Margin || grid.Height <= 0 {
			return boxes
		}
		left, right, hasInk := inkRange(img, top, bottom)
		if !hasInk {
			continue
		}
		// The ink includes the shadow, which reaches past the text.
		box := image.Rect(left+grid.Reach, top, right-grid.Reach, bottom)
		boxes = append(boxes, box.Intersect(bounds))
	}
}

// inkRange returns the leftmost and one-past-rightmost x of non-transparent pixels in the
// rows top..bottom.
func inkRange(img image.Image, top, bottom int) (left, right int, hasInk bool) {
	bounds := img.Bounds()
	left, right = bounds.Max.X, bounds.Min.X
	for y := top; y < bottom; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha == 0 {
				continue
			}
			left, right = min(left, x), max(right, x+1)
		}
	}
	return left, right, left < right
}

// OnBackdrop returns a copy of img with a backdrop box behind each of boxes, as Render
// would have drawn them: what a viewer shows, baked into pixels (to copy or share). A zero
// backdrop returns a plain copy.
func OnBackdrop(img image.Image, boxes []image.Rectangle, backdrop color.NRGBA) *image.RGBA {
	bounds := img.Bounds()
	backed := image.NewRGBA(bounds)
	if backdrop.A > 0 {
		fill := image.NewUniform(backdrop)
		for _, box := range boxes {
			draw.Draw(backed, box.Intersect(bounds), fill, image.Point{}, draw.Src)
		}
	}
	draw.Draw(backed, bounds, img, bounds.Min, draw.Over)
	return backed
}
