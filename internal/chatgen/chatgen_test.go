package chatgen

import (
	"strings"
	"testing"

	"world-kit/internal/chatlog"
)

func TestText(t *testing.T) {
	tests := []struct {
		name string
		line Line
		want string
	}{
		{"say", Line{Kind: KindSay, Character: "John Doe", Text: "Hi."}, "John Doe says: Hi."},
		{"underscored name", Line{Kind: KindSay, Character: " John_Doe ", Text: "Hi."}, "John Doe says: Hi."},
		{"shout", Line{Kind: KindShout, Character: "John Doe", Text: "Hey!"}, "John Doe shouts: Hey!"},
		{"shout to", Line{Kind: KindShout, Character: "John Doe", Target: "Jane Roe", Text: "Hey!"}, "John Doe shouts (to Jane Roe): Hey!"},
		{"whisper", Line{Kind: KindWhisper, Character: "John Doe", Text: "psst"}, "John Doe whispers: psst"},
		{"whisper to", Line{Kind: KindWhisper, Character: "John Doe", Target: "Jane_Roe", Text: "psst"}, "John Doe whispers to Jane Roe: psst"},
		{"low", Line{Kind: KindLow, Character: "John Doe", Text: "hm"}, "John Doe says [low]: hm"},
		{"lower to", Line{Kind: KindLower, Character: "John Doe", Target: "Jane Roe", Text: "hm"}, "John Doe says [lower] (to Jane Roe): hm"},
		{"phone", Line{Kind: KindSay, Character: "John Doe", Channel: ChannelPhone, Text: "Hello?"}, "John Doe says (phone): Hello?"},
		{"car", Line{Kind: KindSay, Character: "John Doe", Channel: ChannelCar, Text: "Go."}, "(Car) John Doe says: Go."},
		{"radio to", Line{Kind: KindSay, Character: "John Doe", Channel: ChannelRadio, Target: "Jane Roe", Text: "Copy."}, "(Radio) John Doe says (to Jane Roe): Copy."},
		{"speech without name", Line{Kind: KindSay, Channel: ChannelCar, Text: "Hi."}, "Hi."},
		{"me", Line{Kind: KindMe, Character: "John Doe", Text: "waves."}, "* John Doe waves."},
		{"me without name", Line{Kind: KindMe, Text: "waves."}, "* waves."},
		{"my", Line{Kind: KindMy, Character: "John Doe", Text: "hand shakes."}, "* John Doe's hand shakes."},
		{"ame", Line{Kind: KindAme, Character: "John Doe", Text: "nods."}, "> John Doe nods."},
		{"do", Line{Kind: KindDo, Character: "John Doe", Text: "The door is locked."}, "* The door is locked. (( John Doe ))*"},
		{"do without name", Line{Kind: KindDo, Text: "The door is locked."}, "* The door is locked."},
		{"plain ignores name", Line{Kind: KindPlain, Character: "John Doe", Text: "[INFO] Saved."}, "[INFO] Saved."},
		{"markup kept", Line{Kind: KindSay, Character: "John Doe", Text: "/really/ *sighs*"}, "John Doe says: /really/ *sighs*"},
		{"no text", Line{Kind: KindSay, Character: "John Doe", Text: "  "}, ""},
	}
	for _, test := range tests {
		if got := Text(test.line); got != test.want {
			t.Errorf("%s: Text = %q, want %q", test.name, got, test.want)
		}
	}
}

// TestTextParsesBack checks that the chat log parser reads generated lines as the kind
// they were written as, so generated images match extracted ones.
func TestTextParsesBack(t *testing.T) {
	tests := []struct {
		line   Line
		kind   chatlog.Kind
		volume chatlog.Volume
		target string
	}{
		{Line{Kind: KindSay, Character: "John Doe", Text: "Hi."}, chatlog.KindSay, chatlog.VolumeNormal, ""},
		{Line{Kind: KindLow, Character: "John Doe", Target: "Jane Roe", Text: "Hi."}, chatlog.KindSay, chatlog.VolumeLow, "Jane Roe"},
		{Line{Kind: KindLower, Character: "John Doe", Text: "Hi."}, chatlog.KindSay, chatlog.VolumeLower, ""},
		{Line{Kind: KindSay, Character: "John Doe", Channel: ChannelRadio, Text: "Hi."}, chatlog.KindSay, chatlog.VolumeNormal, ""},
		{Line{Kind: KindShout, Character: "John Doe", Target: "Jane Roe", Text: "Hey!"}, chatlog.KindShout, chatlog.VolumeNormal, "Jane Roe"},
		{Line{Kind: KindWhisper, Character: "John Doe", Target: "Jane Roe", Text: "psst"}, chatlog.KindWhisper, chatlog.VolumeNormal, "Jane Roe"},
		{Line{Kind: KindMe, Character: "John Doe", Text: "waves."}, chatlog.KindMe, chatlog.VolumeNormal, ""},
		{Line{Kind: KindDo, Character: "John Doe", Text: "The door is locked."}, chatlog.KindDo, chatlog.VolumeNormal, ""},
	}
	for _, test := range tests {
		text := Text(test.line)
		records, err := chatlog.Parse(strings.NewReader(text))
		if err != nil || len(records) != 1 {
			t.Fatalf("Parse(%q) = %v, %v", text, records, err)
		}
		got := records[0]
		if got.Kind != test.kind || got.Volume != test.volume || got.Target != test.target {
			t.Errorf("%q parsed as kind %v volume %v target %q; want %v, %v, %q", text, got.Kind, got.Volume, got.Target, test.kind, test.volume, test.target)
		}
		if got.Speaker != "John Doe" {
			t.Errorf("%q speaker = %q, want John Doe", text, got.Speaker)
		}
	}
}
