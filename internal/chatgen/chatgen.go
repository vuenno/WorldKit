// Package chatgen writes chat lines from scratch, as GTA World's chat would show them, for
// the Log Generator: a kind of line, who says it and what.
package chatgen

import "strings"

// Kind is the kind of line to write.
type Kind int

// The kinds of line the generator writes.
const (
	KindSay Kind = iota
	KindShout
	KindWhisper
	KindLow
	KindLower
	KindMe
	KindMy
	KindAme
	KindDo
	KindPlain
)

// Kinds lists every kind, in the order the generator offers them.
var Kinds = []Kind{KindSay, KindShout, KindWhisper, KindLow, KindLower, KindMe, KindMy, KindAme, KindDo, KindPlain}

// String names the kind as the generator shows it.
func (k Kind) String() string {
	switch k {
	case KindShout:
		return "Shouts"
	case KindWhisper:
		return "Whispers"
	case KindLow:
		return "Says [low]"
	case KindLower:
		return "Says [lower]"
	case KindMe:
		return "/me"
	case KindMy:
		return "/my"
	case KindAme:
		return "/ame"
	case KindDo:
		return "/do"
	case KindPlain:
		return "Plain text"
	default:
		return "Says"
	}
}

// IsSpeech reports whether the kind is something a character says, which can be said to
// someone and through a phone, car or radio.
func (k Kind) IsSpeech() bool {
	switch k {
	case KindSay, KindShout, KindWhisper, KindLow, KindLower:
		return true
	default:
		return false
	}
}

// IsEmote reports whether the kind is an action, drawn in the /me color.
func (k Kind) IsEmote() bool {
	switch k {
	case KindMe, KindMy, KindAme, KindDo:
		return true
	default:
		return false
	}
}

// Channel is how speech reaches the listener when it isn't face to face.
type Channel int

// The channels speech can go through.
const (
	ChannelNone Channel = iota
	ChannelPhone
	ChannelCar
	ChannelRadio
)

// Channels lists every channel, in the order the generator offers them.
var Channels = []Channel{ChannelNone, ChannelPhone, ChannelCar, ChannelRadio}

// String names the channel as the generator shows it.
func (c Channel) String() string {
	switch c {
	case ChannelPhone:
		return "Phone"
	case ChannelCar:
		return "Car"
	case ChannelRadio:
		return "Radio"
	default:
		return "None"
	}
}

// Line is one line to write.
type Line struct {
	Kind      Kind
	Character string // who says or does it; empty: no one, only the text
	Target    string // for speech: who it is said to; may be empty
	Channel   Channel
	Text      string
}

// Text returns the line as the game's chat shows it ("John Doe says: Hi."), or "" when it
// has no text. Names may be typed as the game stores them ("John_Doe"). Nothing is added
// to the text itself, so its markup (/italic/, *action*) still works.
func Text(line Line) string {
	text := strings.TrimSpace(line.Text)
	if text == "" {
		return ""
	}
	name := CharacterName(line.Character)
	switch {
	case line.Kind == KindPlain:
		return text
	case line.Kind.IsSpeech():
		return speech(line, name, text)
	default:
		return emote(line.Kind, name, text)
	}
}

// CharacterName is a typed name as the chat shows it: "John_Doe" and " John  Doe " are
// "John Doe".
func CharacterName(typed string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(typed, "_", " ")), " ")
}

// speech writes "(Car) John Doe says [low] (to Jane Roe): text".
func speech(line Line, name, text string) string {
	if name == "" {
		return text
	}
	var b strings.Builder
	if line.Channel == ChannelCar || line.Channel == ChannelRadio {
		b.WriteString("(" + line.Channel.String() + ") ")
	}
	b.WriteString(name + " " + speechVerb(line.Kind))
	target := CharacterName(line.Target)
	switch {
	case line.Kind == KindWhisper && target != "":
		b.WriteString(" to " + target)
	case line.Channel == ChannelPhone:
		b.WriteString(" (phone)")
	case target != "":
		b.WriteString(" (to " + target + ")")
	}
	b.WriteString(": " + text)
	return b.String()
}

func speechVerb(k Kind) string {
	switch k {
	case KindShout:
		return "shouts"
	case KindWhisper:
		return "whispers"
	case KindLow:
		return "says [low]"
	case KindLower:
		return "says [lower]"
	default:
		return "says"
	}
}

// emote writes /me, /my, /ame and /do lines; without a name, only their marker and text.
func emote(k Kind, name, text string) string {
	marker := "* "
	if k == KindAme {
		marker = "> "
	}
	switch {
	case name == "":
		return marker + text
	case k == KindDo:
		return "* " + text + " (( " + name + " ))*"
	case k == KindMy:
		return "* " + name + "'s " + text
	default:
		return marker + name + " " + text
	}
}
