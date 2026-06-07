package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestSyllableApply(t *testing.T) {
	rule := &SyllableRule{}

	tests := []struct {
		word     string
		want     int
	}{
		{"reading", 4}, // read|ing
		{"paper", 2},   // pa|per
		{"letter", 3},  // let|ter
		{"table", 2},   // ta|ble
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			runes := []rune(tt.word)
			s := &State{
				Word:    tt.word,
				BoldLen: len(runes),
				Len:     len(runes),
			}
			rule.Apply(s, config.RuleParams{})
			if s.BoldLen != tt.want {
				t.Errorf("BoldLen = %d, want %d", s.BoldLen, tt.want)
			}
		})
	}
}

func TestSyllableApply_BoldLenAlreadySmaller(t *testing.T) {
	// If BoldLen is already smaller than any boundary, it stays unchanged.
	rule := &SyllableRule{}

	// "reading" has boundary at 4; start with BoldLen=2 (which is < 4).
	s := &State{Word: "reading", BoldLen: 2, Len: 7}
	rule.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("expected BoldLen to remain 2, got %d", s.BoldLen)
	}
}

func TestSyllableApply_NoPanicAllUppercase(t *testing.T) {
	rule := &SyllableRule{}
	s := &State{Word: "READING", BoldLen: 7, Len: 7}
	rule.Apply(s, config.RuleParams{})
	// Should produce the same result as lowercase.
	if s.BoldLen != 4 {
		t.Errorf("READING: BoldLen = %d, want 4", s.BoldLen)
	}
}

func TestSyllableApply_NoPanicVowelless(t *testing.T) {
	rule := &SyllableRule{}
	s := &State{Word: "HMM", BoldLen: 3, Len: 3}
	rule.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("vowelless: expected BoldLen to remain 3, got %d", s.BoldLen)
	}
}

func TestSyllableApply_NoPanicEmpty(t *testing.T) {
	rule := &SyllableRule{}
	s := &State{Word: "", BoldLen: 0, Len: 0}
	rule.Apply(s, config.RuleParams{})
	if s.BoldLen != 0 {
		t.Errorf("empty: expected BoldLen to remain 0, got %d", s.BoldLen)
	}
}

func TestSyllableApply_ShortWord(t *testing.T) {
	// Words shorter than 3 runes have no syllable boundary.
	rule := &SyllableRule{}
	s := &State{Word: "an", BoldLen: 2, Len: 2}
	rule.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("short: expected BoldLen to remain 2, got %d", s.BoldLen)
	}
}
