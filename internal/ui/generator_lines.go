package ui

import (
	"image/color"

	"gioui.org/widget"

	"world-kit/internal/chatgen"
	"world-kit/internal/screenshot"
)

// generatorLine is one line being written on the Log Generator page, with its inputs:
// the kind of line, who says it, to whom and through what, and the text.
type generatorLine struct {
	kind      chatgen.Kind
	kindMenu  dropdownMenu
	character widget.Editor
	// characterMenu picks a character already on the page, so names aren't typed twice.
	characterMenu dropdownMenu
	target        widget.Editor
	text          widget.Editor
	channel       *segmentedControl // chatgen.Channels, in order
	plainColor    color.NRGBA       // a Plain text line's color
	swatches      []widget.Clickable
	addBelow      widget.Clickable // a new line under this one, by the same character
	moveUp        widget.Clickable
	moveDown      widget.Clickable
	remove        widget.Clickable
}

func newGeneratorLine(kind chatgen.Kind, character string) *generatorLine {
	line := &generatorLine{
		kind:       kind,
		character:  widget.Editor{SingleLine: true},
		target:     widget.Editor{SingleLine: true},
		text:       widget.Editor{SingleLine: true},
		channel:    newSegmentedControl(channelLabels()...),
		plainColor: colorChatSay,
		swatches:   make([]widget.Clickable, len(textSwatches)),
	}
	line.character.SetText(character)
	return line
}

func channelLabels() []string {
	labels := make([]string, len(chatgen.Channels))
	for i, channel := range chatgen.Channels {
		labels[i] = channel.String()
	}
	return labels
}

// Line returns what the inputs say.
func (l *generatorLine) Line() chatgen.Line {
	return chatgen.Line{
		Kind:      l.kind,
		Character: l.character.Text(),
		Target:    l.target.Text(),
		Channel:   chatgen.Channels[l.channel.selected],
		Text:      l.text.Text(),
	}
}

// color is the line's chat color.
func (l *generatorLine) color() color.NRGBA {
	return generatorColor(l.kind, l.plainColor)
}

// generatorColor is the color the game's chat draws a kind of line in (as chatLineColor
// does for logged lines); Plain text lines use plain.
func generatorColor(kind chatgen.Kind, plain color.NRGBA) color.NRGBA {
	switch {
	case kind == chatgen.KindPlain:
		return plain
	case kind.IsEmote():
		return colorChatEmote
	case kind == chatgen.KindWhisper:
		return colorChatWhisper
	case kind == chatgen.KindLow:
		return colorChatLow
	case kind == chatgen.KindLower:
		return colorChatLower
	default:
		return colorChatSay
	}
}

// generatorShotLines turns the lines into chat lines to draw, their markup (/italic/,
// *action*) applied; lines without text are left out.
func generatorShotLines(lines []*generatorLine) []screenshot.Line {
	var shotLines []screenshot.Line
	for _, line := range lines {
		text := chatgen.Text(line.Line())
		if text == "" {
			continue
		}
		shotLines = append(shotLines, screenshot.NewLine(text, line.color(), colorChatEmote))
	}
	return shotLines
}

// withLineAdded returns lines with a new line at the end, of the same kind and by the
// same character as the last one, since conversations go on that way.
func withLineAdded(lines []*generatorLine) []*generatorLine {
	if len(lines) == 0 {
		return append(lines, newGeneratorLine(chatgen.KindSay, ""))
	}
	return withLineInserted(lines, len(lines)-1)
}

// withLineInserted returns lines with a new line right after the one at index, of its
// kind and by its character.
func withLineInserted(lines []*generatorLine, index int) []*generatorLine {
	if index < 0 || index >= len(lines) {
		return lines
	}
	from := lines[index]
	added := newGeneratorLine(from.kind, from.character.Text())
	return append(lines[:index+1:index+1], append([]*generatorLine{added}, lines[index+1:]...)...)
}

// pageCharacters are the characters the lines name, each once, in the order they first
// appear: the choices of every line's character menu.
func pageCharacters(lines []*generatorLine) []string {
	var names []string
	seen := map[string]bool{}
	for _, line := range lines {
		name := chatgen.CharacterName(line.character.Text())
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	return names
}

// withLineMoved returns lines with the line at index moved by delta (−1 up, +1 down); a
// move past either end changes nothing.
func withLineMoved(lines []*generatorLine, index, delta int) []*generatorLine {
	to := index + delta
	if index < 0 || index >= len(lines) || to < 0 || to >= len(lines) {
		return lines
	}
	lines[index], lines[to] = lines[to], lines[index]
	return lines
}

// withLineRemoved returns lines without the line at index. The last line is never
// removed, only emptied, so there is always a line to type in.
func withLineRemoved(lines []*generatorLine, index int) []*generatorLine {
	if index < 0 || index >= len(lines) {
		return lines
	}
	if len(lines) == 1 {
		return []*generatorLine{newGeneratorLine(chatgen.KindSay, "")}
	}
	return append(lines[:index:index], lines[index+1:]...)
}
