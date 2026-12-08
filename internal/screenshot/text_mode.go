package screenshot

// TextMode is how sharply chat text is drawn. Only TextSmooth copies the game; the other
// two are WorldKit's own, not measured against Chromium: characters start on whole
// pixels, their outlines are fitted to the pixel grid, and a hard 1 px outline replaces
// the soft shadow (unless a stroke is chosen). Lines may wrap a little differently than
// in game.
type TextMode int

// The text modes.
const (
	TextSmooth TextMode = iota // as the game draws it
	TextCrisp                  // hinted, still antialiased
	TextPixel                  // hinted, no antialiasing: every pixel on or off
)

// TextModes are the text modes in the order the UI offers them.
var TextModes = []TextMode{TextSmooth, TextCrisp, TextPixel}

// String names the mode for people and for presets.
func (m TextMode) String() string {
	switch m {
	case TextCrisp:
		return "Crisp"
	case TextPixel:
		return "Pixel"
	default:
		return "Smooth"
	}
}

// ParseTextMode returns the mode called name; unknown names, and "" from presets saved
// before text modes, are TextSmooth.
func ParseTextMode(name string) TextMode {
	for _, mode := range TextModes {
		if mode.String() == name {
			return mode
		}
	}
	return TextSmooth
}

// isSharp reports whether the mode moves characters to whole pixels.
func (m TextMode) isSharp() bool {
	return m == TextCrisp || m == TextPixel
}
