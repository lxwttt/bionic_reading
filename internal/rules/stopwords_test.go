package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestStopwordsRule_Apply(t *testing.T) {
	r := StopwordsRule{}
	params := config.RuleParams{}

	t.Run("lowercase stopword 'the' gets BoldLen 1", func(t *testing.T) {
		s := &State{Word: "the", Len: 3}
		r.Apply(s, params)
		if s.BoldLen != 1 {
			t.Errorf("BoldLen = %d, want 1", s.BoldLen)
		}
		if !s.IsStopword {
			t.Errorf("IsStopword = false, want true")
		}
		if !s.FreqExempt {
			t.Errorf("FreqExempt = false, want true")
		}
	})

	t.Run("capitalized 'The' treated same as lowercase", func(t *testing.T) {
		s := &State{Word: "The", Len: 3}
		r.Apply(s, params)
		if s.BoldLen != 1 {
			t.Errorf("BoldLen = %d, want 1", s.BoldLen)
		}
		if !s.IsStopword {
			t.Errorf("IsStopword = false, want true")
		}
		if !s.FreqExempt {
			t.Errorf("FreqExempt = false, want true")
		}
	})

	t.Run("non-stopword 'Bionic' unchanged from base", func(t *testing.T) {
		s := &State{Word: "Bionic", Len: 6, BoldLen: 2}
		r.Apply(s, params)
		if s.BoldLen != 2 {
			t.Errorf("BoldLen = %d, want 2 (unchanged)", s.BoldLen)
		}
		if s.IsStopword {
			t.Errorf("IsStopword = true, want false")
		}
		if s.FreqExempt {
			t.Errorf("FreqExempt = true, want false")
		}
	})
}
