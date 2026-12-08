package ui

import (
	"image"
	"log/slog"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"world-kit/internal/chatgen"
	"world-kit/internal/screenshot"
)

// GeneratorPage is the Log Generator: write chat lines from scratch (a kind such as says,
// /me or /do, an optional character, the text) and get them as a chat image, drawn the
// way extracted log lines are, to copy or save to Log Screenshots.
type GeneratorPage struct {
	look        lookControls
	lines       []*generatorLine
	addLine     widget.Clickable
	linesList   widget.List
	optionsList widget.List
	renderer    *backgroundLoad[*screenshot.Picture]
	picture     *screenshot.Picture
	preview     paint.ImageOp // made once per picture
	errText     string
	save        widget.Clickable
	copyImage   widget.Clickable
	copier      *imageCopy
	saver       *backgroundLoad[screenshot.Shot]
	savedShot   string // the last saved screenshot, for the toast's View
	toast       toast
}

// NewGeneratorPage creates the page with one empty Says line; its look presets are the
// Extract dialog's, read from and saved to settings.
func NewGeneratorPage(invalidate func(), settings SettingsStore) *GeneratorPage {
	look := newLookControls(settings)
	look.applyPresetNamed(settings.Get().DefaultExtractPreset)
	return &GeneratorPage{
		look:        look,
		lines:       withLineAdded(nil),
		linesList:   widget.List{List: layout.List{Axis: layout.Vertical}},
		optionsList: widget.List{List: layout.List{Axis: layout.Vertical}},
		renderer:    newBackgroundLoad[*screenshot.Picture](invalidate),
		copier:      newImageCopy(invalidate),
		saver:       newBackgroundLoad[screenshot.Shot](invalidate),
	}
}

// ViewShotClicked reports the screenshot to open when View is clicked on the
// "Screenshot saved" toast.
func (p *GeneratorPage) ViewShotClicked(gtx layout.Context) (string, bool) {
	if !p.toast.ActionClicked(gtx) {
		return "", false
	}
	return p.savedShot, true
}

// Layout handles input, then draws the lines beside the preview and the look options.
func (p *GeneratorPage) Layout(gtx layout.Context, theme *material.Theme, services Services) layout.Dimensions {
	p.receivePreview()
	p.receiveSavedShot(gtx)
	p.copier.ShowResult(gtx, &p.toast)
	if p.update(gtx, services) {
		p.renderPreview()
	}
	if p.picture == nil && !p.renderer.IsLoading() && p.errText == "" {
		p.renderPreview() // the first frame
	}
	dims := p.layoutContent(gtx, theme)
	layoutCornerToast(gtx, theme, &p.toast)
	return dims
}

// update handles the page's input and reports whether the image needs drawing again.
func (p *GeneratorPage) update(gtx layout.Context, services Services) bool {
	// Read before the fields, which would otherwise take Ctrl+C. With text selected in a
	// field it is left to the field, so copying text still works.
	isCopyRequested := !p.hasSelectedText() && copyShortcutPressed(gtx)
	isChanged, err := p.look.Update(gtx)
	if err != nil {
		p.toast.ShowError(gtx.Now, errPresetNotSaved)
	}
	isChanged = p.updateLines(gtx) || isChanged
	shotLines := generatorShotLines(p.lines)
	if (p.copyImage.Clicked(gtx) || isCopyRequested) && len(shotLines) > 0 && !p.copier.IsCopying() {
		style := p.look.Style()
		p.copier.Start(func() (image.Image, error) {
			picture, err := screenshot.Render(shotLines, style)
			if err != nil {
				return nil, err
			}
			return picture.Image, nil
		})
	}
	if p.save.Clicked(gtx) && len(shotLines) > 0 && !p.saver.IsLoading() {
		style, store := p.look.Style(), services.Screenshots
		p.saver.Start(func() (screenshot.Shot, error) { return store.Save(shotLines, style) })
	}
	return isChanged
}

// hasSelectedText reports whether any of the page's text fields has text selected.
func (p *GeneratorPage) hasSelectedText() bool {
	if p.look.naming.editor.SelectionLen() > 0 {
		return true
	}
	for _, line := range p.lines {
		for _, editor := range []*widget.Editor{&line.character, &line.target, &line.text} {
			if editor.SelectionLen() > 0 {
				return true
			}
		}
	}
	return false
}

// updateLines handles every line's inputs and Add line; moves and removals apply after
// the lines' own input, so no line's state is read at the wrong index.
func (p *GeneratorPage) updateLines(gtx layout.Context) bool {
	isChanged := false
	move, moveIndex, removeIndex, insertIndex := 0, -1, -1, -1
	characters := pageCharacters(p.lines)
	for i, line := range p.lines {
		isChanged = updateGeneratorLine(gtx, line, characters) || isChanged
		switch {
		case line.addBelow.Clicked(gtx):
			insertIndex = i
		case line.moveUp.Clicked(gtx):
			move, moveIndex = -1, i
		case line.moveDown.Clicked(gtx):
			move, moveIndex = 1, i
		case line.remove.Clicked(gtx):
			removeIndex = i
		}
	}
	if insertIndex >= 0 {
		p.lines = withLineInserted(p.lines, insertIndex)
		gtx.Execute(key.FocusCmd{Tag: &p.lines[insertIndex+1].text})
		isChanged = true
	}
	if moveIndex >= 0 {
		p.lines = withLineMoved(p.lines, moveIndex, move)
		isChanged = true
	}
	if removeIndex >= 0 {
		p.lines = withLineRemoved(p.lines, removeIndex)
		isChanged = true
	}
	if p.addLine.Clicked(gtx) {
		p.lines = withLineAdded(p.lines)
		gtx.Execute(key.FocusCmd{Tag: &p.lines[len(p.lines)-1].text})
		isChanged = true
	}
	return isChanged
}

// updateGeneratorLine handles one line's inputs and reports whether it changed;
// characters are the character menu's choices.
func updateGeneratorLine(gtx layout.Context, line *generatorLine, characters []string) bool {
	isChanged := false
	if index, ok := line.kindMenu.Update(gtx, len(chatgen.Kinds)); ok {
		line.kind = chatgen.Kinds[index]
		isChanged = true
	}
	if index, ok := line.characterMenu.Update(gtx, len(characters)); ok {
		line.character.SetText(characters[index])
		isChanged = true
	}
	for _, editor := range []*widget.Editor{&line.character, &line.target, &line.text} {
		isChanged = editorChanged(gtx, editor) || isChanged
	}
	isChanged = line.channel.Update(gtx) || isChanged
	for i := range line.swatches {
		if line.swatches[i].Clicked(gtx) {
			line.plainColor = textSwatches[i]
			isChanged = true
		}
	}
	return isChanged
}

// editorChanged reads editor's events and reports whether its text changed.
func editorChanged(gtx layout.Context, editor *widget.Editor) bool {
	isChanged := false
	for {
		ev, ok := editor.Update(gtx)
		if !ok {
			return isChanged
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			isChanged = true
		}
	}
}

// renderPreview draws the lines with text in the chosen look, off the UI goroutine.
func (p *GeneratorPage) renderPreview() {
	lines, style := generatorShotLines(p.lines), p.look.Style()
	if len(lines) == 0 {
		p.picture, p.errText = nil, ""
		return
	}
	p.renderer.Start(func() (*screenshot.Picture, error) { return screenshot.Render(lines, style) })
}

func (p *GeneratorPage) receivePreview() {
	result, ok := p.renderer.Result()
	if !ok {
		return
	}
	if result.err != nil {
		slog.Error("draw generated chat preview", "error", result.err)
		p.errText = "Couldn't draw the preview."
		return
	}
	if len(generatorShotLines(p.lines)) == 0 {
		return // emptied while it was drawing
	}
	p.errText = ""
	p.picture = result.value
	p.preview = paint.NewImageOp(result.value.Image)
}

func (p *GeneratorPage) receiveSavedShot(gtx layout.Context) {
	result, ok := p.saver.Result()
	if !ok {
		return
	}
	if result.err != nil {
		slog.Error("save generated chat screenshot", "error", result.err)
		p.toast.ShowError(gtx.Now, "Couldn't save the screenshot.")
		return
	}
	p.savedShot = result.value.Path
	p.toast.Show(gtx.Now, "Screenshot saved", "View")
}

func (p *GeneratorPage) layoutContent(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	inset := layout.Inset{Left: spacingPage, Right: spacingPage, Top: spacingXLarge, Bottom: spacingXLarge}
	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return pageHeader(gtx, theme, "Log Generator", "Write chat lines and get them as an in-game chat image.", nil)
			}),
			layout.Rigid(layout.Spacer{Height: spacingXLarge}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(generatorLinesWeight, func(gtx layout.Context) layout.Dimensions { return p.layoutLines(gtx, theme) }),
					layout.Rigid(layout.Spacer{Width: spacingXLarge}.Layout),
					layout.Flexed(1-generatorLinesWeight, func(gtx layout.Context) layout.Dimensions { return p.layoutImageSide(gtx, theme) }),
				)
			}),
		)
	})
}

// layoutLines is the scrolling list of line cards, with Add line under the last.
func (p *GeneratorPage) layoutLines(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	count := len(p.lines) + 1
	characters := pageCharacters(p.lines)
	return styledList(theme, &p.linesList).Layout(gtx, count, func(gtx layout.Context, index int) layout.Dimensions {
		if index == len(p.lines) {
			return secondaryButton(&p.addLine, "Add line").withIcon(iconPlus).Layout(gtx, theme)
		}
		return layout.Inset{Bottom: spacingMedium, Right: spacingMedium}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layoutGeneratorLine(gtx, theme, p.lines[index], linePlace{index: index, count: len(p.lines), characters: characters})
		})
	})
}

// Rows of the image side: the preview, the buttons, then the look's rows (lookControls).
const (
	generatorRowPreview = iota
	generatorRowButtons
	generatorRowLook // the first of lookRowCount
)

func (p *GeneratorPage) layoutImageSide(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	return styledList(theme, &p.optionsList).Layout(gtx, generatorRowLook+lookRowCount, func(gtx layout.Context, index int) layout.Dimensions {
		switch index {
		case generatorRowPreview:
			return p.layoutPreview(gtx, theme)
		case generatorRowButtons:
			return layout.Inset{Top: spacingMedium}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return p.layoutButtons(gtx, theme) })
		default:
			return p.look.layoutRow(gtx, theme, index-generatorRowLook)
		}
	})
}

// layoutPreview draws the image on a checkerboard, as it will be saved: 1:1, or scaled
// down to fit.
func (p *GeneratorPage) layoutPreview(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	padding := gtx.Dp(spacingLarge)
	height := gtx.Dp(screenshotPreviewHeight)
	var shown image.Point
	if p.picture != nil {
		shown = fittedSize(p.picture.Image.Bounds().Size(), gtx.Constraints.Max.X-2*padding)
		height = max(height, shown.Y+2*padding)
	}
	size := image.Pt(gtx.Constraints.Max.X, height)
	defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(radiusCard)).Push(gtx.Ops).Pop()
	drawChecker(gtx, size)
	gtx.Constraints = layout.Exact(size)
	switch {
	case p.errText != "":
		return layout.Center.Layout(gtx, secondaryText(theme, p.errText).Layout)
	case p.picture == nil:
		return layout.Center.Layout(gtx, caption(theme, "Type a line to see it here.").Layout)
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layoutImageFitted(gtx, p.preview, p.picture.Image.Bounds().Size(), shown)
	})
}

func (p *GeneratorPage) layoutButtons(gtx layout.Context, theme *material.Theme) layout.Dimensions {
	hasLines := p.picture != nil
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutEnabled(gtx, hasLines && !p.saver.IsLoading(), primaryButton(&p.save, "Save to Log Screenshots").withIcon(iconImage).Widget(theme))
		}),
		layout.Rigid(layout.Spacer{Width: spacingSmall}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutEnabled(gtx, hasLines && !p.copier.IsCopying(), secondaryButton(&p.copyImage, "Copy image").withIcon(iconCopy).Widget(theme))
		}),
	)
}
