// Package textcontent validates user-entered Unicode text without modifying it.
package textcontent

import (
	"unicode"
	"unicode/utf8"
)

// HasVisibleText reports whether text contains a visible text base. Combining
// marks and joiners are preserved when text also contains a visible base.
func HasVisibleText(text string) bool {
	if !utf8.ValidString(text) {
		return false
	}
	for _, r := range text {
		if unicode.In(r, unicode.L, unicode.N, unicode.P, unicode.S) &&
			!unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) && r != '\u2800' {
			return true
		}
	}
	return false
}

// HasUnsafeDirection detects Unicode direction marks, embeddings, overrides,
// isolates, and deprecated directional formatting characters.
func HasUnsafeDirection(text string) bool {
	for _, r := range text {
		if unicode.Is(unicode.Bidi_Control, r) || '\u206a' <= r && r <= '\u206f' {
			return true
		}
	}
	return false
}

// ValidName checks lexical visibility and directionality. The caller still
// decides name length, uniqueness, and other application-specific rules.
func ValidName(text string) bool {
	return HasVisibleText(text) && !HasUnsafeDirection(text)
}
