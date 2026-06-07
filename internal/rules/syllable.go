package rules

import (
	"sort"
	"unicode"

	"bionicreader/internal/config"
)

func init() {
	Register("syllable", NewSyllable)
}

// SyllableRule adjusts BoldLen to the nearest syllable boundary.
type SyllableRule struct{}

// NewSyllable constructs a SyllableRule. RuleParams is unused.
func NewSyllable(_ config.RuleParams) Rule {
	return &SyllableRule{}
}

func (r *SyllableRule) Name() string            { return "syllable" }
func (r *SyllableRule) DependsOnIndex() bool     { return false }

// Apply computes syllable break positions in s.Word via heuristic and, if a
// break at or before the current s.BoldLen is found, sets s.BoldLen to that
// break position.
func (r *SyllableRule) Apply(s *State, _ config.RuleParams) {
	boundaries := findSyllableBoundaries(s.Word)
	if len(boundaries) == 0 {
		return
	}
	// Pick the largest boundary <= current BoldLen (closest to it).
	best := 0
	for _, b := range boundaries {
		if b <= s.BoldLen && b > best {
			best = b
		}
	}
	if best > 0 {
		s.BoldLen = best
	}
}

func isVowel(r rune) bool {
	switch unicode.ToLower(r) {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}

// findSyllableBoundaries returns all syllable-boundary positions (in runes)
// for word, computed with these heuristics:
//
//  1. VCCV — a vowel followed by two consonants then a vowel: split between
//     the two consonants (VC-CV).
//  2. VCV — a vowel followed by one consonant then a vowel: split before the
//     consonant (V-CV). If the first vowel is preceded by another vowel (i.e.
//     a vowel pair /VV-C-V/), the consonant closes the first syllable: split
//     after the consonant (VVC-V).
//  3. -le ending — if the word ends with C+"le", the consonant+le group forms
//     a syllable unit: split before that consonant.
//
// Boundaries inside a -le group from rules 1/2 are suppressed; rule 3 supplies
// the only boundary for that group.
func findSyllableBoundaries(word string) []int {
	runes := []rune(word)
	n := len(runes)
	if n < 3 {
		return nil
	}

	vc := make([]bool, n) // true = vowel, false = consonant
	for i, r := range runes {
		vc[i] = isVowel(r)
	}

	// Detect -le ending: word ends with consonant + 'l' + 'e'.
	leEnding := n >= 3 &&
		unicode.ToLower(runes[n-2]) == 'l' &&
		unicode.ToLower(runes[n-1]) == 'e' &&
		!isVowel(runes[n-3])

	boundaries := make([]int, 0, 2)
	seen := make([]bool, n)

	// Pass 1 — VCCV (Vowel-Consonant-Consonant-Vowel)
	for i := 0; i+3 < n; i++ {
		if vc[i] && !vc[i+1] && !vc[i+2] && vc[i+3] {
			b := i + 2 // split between the two consonants
			if b > 0 && b < n && !seen[b] {
				if leEnding && b >= n-3 {
					continue // suppressed by -le rule
				}
				boundaries = append(boundaries, b)
				seen[b] = true
			}
		}
	}

	// Pass 2 — VCV (Vowel-Consonant-Vowel)
	for i := 0; i+2 < n; i++ {
		if vc[i] && !vc[i+1] && vc[i+2] {
			b := i + 1 // split before the consonant (V-CV)
			if i > 0 && vc[i-1] {
				b = i + 2 // preceded by another vowel: split after C (VVC-V)
			}
			if b > 0 && b < n && !seen[b] {
				if leEnding && b >= n-3 {
					continue // suppressed by -le rule
				}
				boundaries = append(boundaries, b)
				seen[b] = true
			}
		}
	}

	// Pass 3 — -le ending
	if leEnding {
		b := n - 3 // before the consonant that starts the -le group
		if b > 0 && !seen[b] {
			boundaries = append(boundaries, b)
		}
	}

	sort.Ints(boundaries)
	return boundaries
}
