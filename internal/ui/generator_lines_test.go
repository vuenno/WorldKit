package ui

import (
	"slices"
	"testing"

	"world-kit/internal/chatgen"
)

func typedLine(kind chatgen.Kind, character, text string) *generatorLine {
	line := newGeneratorLine(kind, character)
	line.text.SetText(text)
	return line
}

func TestGeneratorColor(t *testing.T) {
	tests := []struct {
		kind chatgen.Kind
		want string
	}{
		{chatgen.KindSay, "say"},
		{chatgen.KindShout, "say"},
		{chatgen.KindWhisper, "whisper"},
		{chatgen.KindLow, "low"},
		{chatgen.KindLower, "lower"},
		{chatgen.KindMe, "emote"},
		{chatgen.KindMy, "emote"},
		{chatgen.KindAme, "emote"},
		{chatgen.KindDo, "emote"},
		{chatgen.KindPlain, "plain"},
	}
	colors := map[string]any{
		"say": colorChatSay, "whisper": colorChatWhisper, "low": colorChatLow, "lower": colorChatLower,
		"emote": colorChatEmote, "plain": colorChatPink,
	}
	for _, test := range tests {
		if got := generatorColor(test.kind, colorChatPink); got != colors[test.want] {
			t.Errorf("%v color = %v, want the %s color", test.kind, got, test.want)
		}
	}
}

func TestGeneratorShotLinesSkipEmptyLines(t *testing.T) {
	lines := []*generatorLine{
		typedLine(chatgen.KindSay, "John_Doe", "Hi."),
		typedLine(chatgen.KindMe, "John Doe", ""),
		typedLine(chatgen.KindDo, "", "The door is *locked*."),
	}
	shotLines := generatorShotLines(lines)
	if len(shotLines) != 2 {
		t.Fatalf("got %d lines, want 2", len(shotLines))
	}
	if got := shotLines[0].Spans[0].Text; got != "John Doe says: Hi." {
		t.Errorf("first line = %q", got)
	}
	if shotLines[1].Color != colorChatEmote {
		t.Errorf("/do color = %v, want the emote color", shotLines[1].Color)
	}
}

func TestWithLineAddedContinuesTheConversation(t *testing.T) {
	lines := withLineAdded(nil)
	if len(lines) != 1 || lines[0].kind != chatgen.KindSay {
		t.Fatalf("first line = %+v, want one Says line", lines)
	}
	lines[0].kind = chatgen.KindWhisper
	lines[0].character.SetText("Jane Roe")
	lines = withLineAdded(lines)
	if added := lines[1]; added.kind != chatgen.KindWhisper || added.character.Text() != "Jane Roe" || added.text.Text() != "" {
		t.Errorf("added line = kind %v by %q with %q; want the last line's kind and character, no text", added.kind, added.character.Text(), added.text.Text())
	}
}

func TestWithLineMovedAndRemoved(t *testing.T) {
	a, b, c := typedLine(chatgen.KindSay, "", "a"), typedLine(chatgen.KindSay, "", "b"), typedLine(chatgen.KindSay, "", "c")
	lines := withLineMoved([]*generatorLine{a, b, c}, 2, -1)
	if lines[1] != c || lines[2] != b {
		t.Errorf("move up: got %v", texts(lines))
	}
	if moved := withLineMoved(lines, 0, -1); moved[0] != a {
		t.Errorf("moving the first line up changed the order: %v", texts(moved))
	}
	lines = withLineRemoved(lines, 1)
	if len(lines) != 2 || lines[0] != a || lines[1] != b {
		t.Errorf("remove: got %v", texts(lines))
	}
	last := withLineRemoved([]*generatorLine{a}, 0)
	if len(last) != 1 || last[0] == a || last[0].text.Text() != "" {
		t.Errorf("removing the only line = %v, want one new empty line", texts(last))
	}
}

func texts(lines []*generatorLine) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = line.text.Text()
	}
	return out
}

func TestWithLineInsertedKeepsTheCharacter(t *testing.T) {
	a, b := typedLine(chatgen.KindMe, "Jane_Roe", "a"), typedLine(chatgen.KindSay, "John Doe", "b")
	lines := withLineInserted([]*generatorLine{a, b}, 0)
	if len(lines) != 3 || lines[0] != a || lines[2] != b {
		t.Fatalf("insert after the first line: got %v", texts(lines))
	}
	if added := lines[1]; added.kind != chatgen.KindMe || added.character.Text() != "Jane_Roe" || added.text.Text() != "" {
		t.Errorf("inserted line = kind %v by %q with %q; want a's kind and character, no text", added.kind, added.character.Text(), added.text.Text())
	}
}

func TestPageCharacters(t *testing.T) {
	lines := []*generatorLine{
		typedLine(chatgen.KindSay, "John_Doe", "a"),
		typedLine(chatgen.KindSay, "", "b"),
		typedLine(chatgen.KindMe, "Jane Roe", "c"),
		typedLine(chatgen.KindDo, " John  Doe ", "d"),
	}
	got := pageCharacters(lines)
	if want := []string{"John Doe", "Jane Roe"}; !slices.Equal(got, want) {
		t.Errorf("pageCharacters = %q, want %q", got, want)
	}
}
