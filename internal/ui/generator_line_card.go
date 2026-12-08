package ui

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"world-kit/internal/chatgen"
)

// linePlace is where a line card sits: its index among count lines (for the move
// buttons), and the characters on the page (for its character menu).
type linePlace struct {
	index, count int
	characters   []string
}

// layoutGeneratorLine draws one line's card: its kind and character; for speech, who it
// is said to and through what; for plain text, its color; then the text with the
// add-below, move and remove buttons.
func layoutGeneratorLine(gtx layout.Context, theme *material.Theme, line *generatorLine, place linePlace) layout.Dimensions {
	card := surfaceBox{fill: colorSurface, border: colorBorder, radius: radiusCard, padding: spacingMedium}
	return card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layoutLineHead(gtx, theme, line, place) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layoutLineDetails(gtx, theme, line) }),
			layout.Rigid(layout.Spacer{Height: spacingSmall}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layoutLineText(gtx, theme, line, place) }),
		)
	})
}

// layoutLineText is the text field, then the add-below, move and remove buttons.
func layoutLineText(gtx layout.Context, theme *material.Theme, line *generatorLine, place linePlace) layout.Dimensions {
	smallIcon := func(click *widget.Clickable, icon strokeIcon, isEnabled bool) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			button := iconButton(click, icon).withKind(buttonGhost).withHeight(controlHeightSmall)
			return layoutEnabled(gtx, isEnabled, button.Widget(theme))
		})
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return textField{editor: &line.text, hint: lineTextHint(line.kind), height: controlHeightCompact}.Layout(gtx, theme)
		}),
		layout.Rigid(layout.Spacer{Width: spacingSmall}.Layout),
		smallIcon(&line.addBelow, iconPlus, true),
		smallIcon(&line.moveUp, iconChevronUp, place.index > 0),
		smallIcon(&line.moveDown, iconChevronDown, place.index < place.count-1),
		smallIcon(&line.remove, iconClose, true),
	)
}

// lineTextHint shows what to type for a kind of line.
func lineTextHint(kind chatgen.Kind) string {
	switch kind {
	case chatgen.KindMe, chatgen.KindAme:
		return "What they do: waves."
	case chatgen.KindMy:
		return "What of theirs: hand shakes."
	case chatgen.KindDo:
		return "What is there: The door is locked."
	case chatgen.KindPlain:
		return "Any text, shown as typed."
	default:
		return "What they say. /italic/ and *actions* work."
	}
}

// layoutLineHead is the kind menu, then the character menu and field.
func layoutLineHead(gtx layout.Context, theme *material.Theme, line *generatorLine, place linePlace) layout.Dimensions {
	items := make([]menuItem, len(chatgen.Kinds))
	for i, kind := range chatgen.Kinds {
		items[i] = menuItem{label: kind.String()}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(generatorKindWidth)
			return line.kindMenu.LayoutButton(gtx, theme, line.kind.String(), false, items)
		}),
		layout.Rigid(layout.Spacer{Width: spacingSmall}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if line.kind == chatgen.KindPlain {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}
			return layoutCharacterInput(gtx, theme, line, place.characters)
		}),
	)
}

// layoutCharacterInput is the character menu (the page's characters; disabled while
// there are none) beside the character field.
func layoutCharacterInput(gtx layout.Context, theme *material.Theme, line *generatorLine, characters []string) layout.Dimensions {
	items := make([]menuItem, len(characters))
	for i, name := range characters {
		items[i] = menuItem{label: name}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutEnabled(gtx, len(characters) > 0, func(gtx layout.Context) layout.Dimensions {
				return line.characterMenu.LayoutIconButton(gtx, theme, iconUsers, items)
			})
		}),
		layout.Rigid(layout.Spacer{Width: spacingTiny}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return textField{editor: &line.character, hint: "Character (optional)", height: controlHeightCompact}.Layout(gtx, theme)
		}),
	)
}

// layoutLineDetails is what only some kinds have: speech's To and Via, plain text's color.
func layoutLineDetails(gtx layout.Context, theme *material.Theme, line *generatorLine) layout.Dimensions {
	switch {
	case line.kind.IsSpeech():
		return layout.Inset{Top: spacingSmall}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return textField{editor: &line.target, hint: "Said to (optional)", height: controlHeightCompact}.Layout(gtx, theme)
				}),
				layout.Rigid(layout.Spacer{Width: spacingSmall}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return line.channel.Layout(gtx, theme) }),
			)
		})
	case line.kind == chatgen.KindPlain:
		children := make([]layout.FlexChild, 0, 2*len(line.swatches))
		for i := range line.swatches {
			children = append(children,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layoutSwatch(gtx, &line.swatches[i], textSwatches[i], textSwatches[i] == line.plainColor)
				}),
				layout.Rigid(layout.Spacer{Width: spacingTiny}.Layout),
			)
		}
		return layout.Inset{Top: spacingSmall}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	default:
		return layout.Dimensions{}
	}
}
