package tokenize

import (
	"unicode"
	"unicode/utf8"
)

// Handler is called for each segment during tokenization.
// text is the original substring for this segment.
// isWord is true when the segment is a Latin-letter word.
// wordIndex is the 0-based index of word tokens (-1 for non-word segments).
type Handler func(text string, isWord bool, wordIndex int)

// Tokenize scans s rune by rune and calls h for each segment.
//
// Only Unicode Latin letters form words (unicode.Is(unicode.Latin, r)).
// Word-internal apostrophe (') and hyphen (-) are only included when
// immediately followed by another Latin letter; otherwise they begin a
// non-word segment. CJK ideographs, digits, punctuation, and whitespace
// are always non-word.
//
// Concatenating all handler text arguments in call order exactly
// reproduces the original input string.
func Tokenize(s string, h Handler) {
	wordIndex := 0
	segStart := 0
	pos := 0
	n := len(s)

	for pos < n {
		r, size := utf8.DecodeRuneInString(s[pos:])

		if unicode.Is(unicode.Latin, r) {
			// Emit any pending non-word segment before this word.
			if segStart < pos {
				h(s[segStart:pos], false, -1)
			}

			wordStart := pos
			pos += size

			// Consume the rest of the word, allowing apostrophe and hyphen
			// only when followed by a Latin letter.
			for pos < n {
				r, size = utf8.DecodeRuneInString(s[pos:])
				if unicode.Is(unicode.Latin, r) {
					pos += size
					continue
				}
				if r == '\'' || r == '-' {
					nextPos := pos + size
					if nextPos < n {
						nextR, nextSize := utf8.DecodeRuneInString(s[nextPos:])
						if unicode.Is(unicode.Latin, nextR) {
							pos = nextPos + nextSize
							continue
						}
					}
				}
				break
			}

			h(s[wordStart:pos], true, wordIndex)
			wordIndex++
			segStart = pos
		} else {
			pos += size
		}
	}

	// Emit any trailing non-word segment.
	if segStart < n {
		h(s[segStart:], false, -1)
	}
}
