package screenshot

import "image/color"

// The SA-MP look: the chat of the old SA-MP roleplay servers and of the LSRP+ screenshot
// tool players still use, Arial Bold with a hard black outline and no soft shadow, letters
// set without extra spacing. Unlike Arial and Mukta, these values are NOT measured against
// a reference: they are a first approximation, to be tuned against LSRP+'s own PNGs. Sizes,
// line heights and the width limit are the in-game chat's, so Chat scale and Max width act
// the same for every font.
const (
	sampOutlinePx       = 1
	sampLetterSpacingPx = 0
)

var sampOutlineColor = color.NRGBA{A: 0xFF}

// lookOutline is the outline a font draws its text with on its own: SA-MP's, or none
// (GTA World's fonts get the soft shadow).
func lookOutline(f ChatFont) Stroke {
	if f == FontSAMP {
		return Stroke{Width: sampOutlinePx, Color: sampOutlineColor}
	}
	return Stroke{}
}
