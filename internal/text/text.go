// Package text cleans the sources' text, so that the dictionaries hold no special characters beyond the language's own.
package text

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The plain replacer turns typographic characters into their plain equivalent, or removes them.
var plain = strings.NewReplacer(
	"\u2500", "-", // Maryknoll uses this box-drawing character as a dash.
	"\u2014", "-",
	"\u2013", "-",
	"\u2010", "-",
	"\u2011", "-",
	"\u2018", "'",
	"\u2019", "'",
	"`", "'",
	"\u201c", `"`,
	"\u201d", `"`,
	"\u2026", "...",
	"\u3000", " ",
	"\u00a0", " ",
	"\u00b7", "-", // Some sources join syllables with a middle dot, as in kha-báng.
	"\u2640", "",
	"\u2642", "",
	"\u200b", "",
	"\u200c", "",
	"\u200d", "",
	"\ufeff", "",
)

// The encoded replacer gives the Unicode character of the private use codes found in iTaigi.
// Each one was checked by its reading: siāng, tshāi, ko, hiù and hân.
var encoded = strings.NewReplacer(
	"\ue35c", "𫝛",
	"\ue703", "𫞼",
	"\uf5e7", "𰣻",
	"\U000ff5e7", "𰣻",
	"\uf5ea", "𫝺",
	"\uf5ef", "𫟂",
)

// IsUnknown tells whether a character stands for one the source could not encode, such as private use characters, U+FFFD, a white square or an ideographic description character.
func IsUnknown(character rune) bool {
	return unicode.Is(unicode.Co, character) || character == '\ufffd' || character == '\u25a1' ||
		(character >= 0x2ff0 && character <= 0x2fff) || (character >= 0xf0000 && character <= 0x10ffff)
}

// HasUnknown tells whether a text contains an unknown character.
func HasUnknown(value string) bool {
	return strings.IndexFunc(value, IsUnknown) >= 0
}

// Clean gives NFC text with known private use codes decoded, plain punctuation, ASCII letters and digits instead of fullwidth ones, and single spaces.
// CJK punctuation is kept because it belongs to the language.
func Clean(value string) string {
	value = plain.Replace(encoded.Replace(norm.NFC.String(value)))
	value = strings.Map(func(character rune) rune {
		if (character >= '\uff10' && character <= '\uff19') || (character >= '\uff21' && character <= '\uff3a') ||
			(character >= '\uff41' && character <= '\uff5a') {
			return character - 0xfee0
		}
		return character
	}, value)
	return strings.Join(strings.Fields(value), " ")
}

// IsHan tells whether a text is made of known Han characters only, as Taiwanese hanji are.
func IsHan(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if IsUnknown(character) || !unicode.Is(unicode.Han, character) || character == '〇' || character == '々' {
			return false
		}
	}
	return true
}
