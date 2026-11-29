package web

import "unicode"

const (
	// A name longer than splitNameThreshold characters is divided so the file
	// browser can shorten it in the middle. Its second half, up to
	// splitNameTail characters, stays visible at the end.
	splitNameThreshold = 12
	splitNameTail      = 14

	zeroWidthJoiner = '\u200d'
)

// nameParts is a file-browser name divided for middle-shortening. Head and
// Tail always concatenate to the complete name; Tail is empty for short names.
type nameParts struct {
	Head string
	Tail string
}

// splitName divides a long name on a character boundary, never between a base
// character and its combining marks or inside a joined sequence.
func splitName(name string) nameParts {
	runes := []rune(name)
	if len(runes) <= splitNameThreshold {
		return nameParts{Head: name}
	}
	cut := len(runes) - min(splitNameTail, len(runes)/2)
	for cut > 0 && (unicode.IsMark(runes[cut]) || runes[cut] == zeroWidthJoiner || runes[cut-1] == zeroWidthJoiner) {
		cut--
	}
	if cut == 0 {
		return nameParts{Head: name}
	}
	return nameParts{Head: string(runes[:cut]), Tail: string(runes[cut:])}
}
