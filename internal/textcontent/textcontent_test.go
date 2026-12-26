package textcontent

import (
	"fmt"
	"testing"
)

func TestHasVisibleTextRejectsInvisibleOnlyAndInvalidText(t *testing.T) {
	tests := map[string]string{
		"empty":                 "",
		"ascii white space":     " \t\r\n\v\f",
		"unicode spaces":        "\u0085\u00a0\u1680\u2002\u2028\u2029\u202f\u205f\u3000",
		"control characters":    "\x00\x07\x1b\x7f",
		"zero-width formatting": "\u00ad\u180e\u200b\u200c\u200d\u2060\ufeff",
		"direction marks":       "\u061c\u200e\u200f\u2068\u2069",
		"hangul fillers":        "\u115f\u1160\u3164\uffa0",
		"braille blank":         "\u2800",
		"variation selectors":   "\ufe0e\ufe0f\U000e0100\U000e01ef",
		"combining marks":       "\u0301\u035c\u034f\u093e\u20e3",
		"tag characters":        "\U000e0020\U000e0067\U000e007f",
		"private use only":      "\ue000\U000f0000",
		"unassigned only":       "\u0378\U0010ffff",
		"mixed invisibles":      "\u00a0\u200d\u2800\u3164\ufe0f\n",
		"invalid utf8":          "hello\xff",
	}
	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			if HasVisibleText(text) || ValidName(text) {
				t.Fatalf("accepted invisible or invalid input %q", text)
			}
		})
	}
}

func TestVisibleTextKeepsNaturalRTLAndShapingSequences(t *testing.T) {
	for _, text := range []string{
		"中文",
		"\t 42\n",
		"…?!「」",
		"مرحبا بالعالم",
		"שָׁלוֹם",
		"می\u200cروم",
		"o\u0308",
		"\u2800⠁",
		"\u115fᅡ",
		"\u200b👩\u200d💻\ufeff",
		"🏳️\u200d🌈",
		"1\ufe0f\u20e3",
		"\ufffd",
	} {
		if !HasVisibleText(text) || HasUnsafeDirection(text) || !ValidName(text) {
			t.Errorf("rejected normal visible text %q", text)
		}
	}
}

func TestNameRejectsAllExplicitDirectionalControls(t *testing.T) {
	for _, r := range []rune{
		'\u061c', '\u200e', '\u200f',
		'\u202a', '\u202b', '\u202c', '\u202d', '\u202e',
		'\u2066', '\u2067', '\u2068', '\u2069',
		'\u206a', '\u206b', '\u206c', '\u206d', '\u206e', '\u206f',
	} {
		t.Run(fmt.Sprintf("%U", r), func(t *testing.T) {
			text := "abc" + string(r) + "שלום"
			if !HasVisibleText(text) || !HasUnsafeDirection(text) || ValidName(text) {
				t.Fatalf("explicit control %U was not rejected in a visible name", r)
			}
		})
	}
}
