package data

import "testing"

func TestCommonWords_NonEmpty(t *testing.T) {
	s := CommonWords()
	if len(s) == 0 {
		t.Fatal("CommonWords() returned an empty set")
	}
}

func TestCommonWords_ContainsBasicWords(t *testing.T) {
	s := CommonWords()
	basic := []string{"the", "be", "to", "of", "and", "a", "in"}
	for _, w := range basic {
		if !s.Has(w) {
			t.Errorf("CommonWords() missing basic word %q", w)
		}
	}
}

func TestCommonWords_CaseSensitive(t *testing.T) {
	s := CommonWords()
	if s.Has("The") {
		t.Error("CommonWords() should not contain uppercase 'The', only lowercase 'the'")
	}
	if !s.Has("the") {
		t.Error("CommonWords() missing lowercase 'the'")
	}
}

func TestCommonWords_ReturnsSameSet(t *testing.T) {
	s1 := CommonWords()
	s2 := CommonWords()
	if len(s1) != len(s2) {
		t.Errorf("CommonWords() returned different sizes on successive calls: %d vs %d", len(s1), len(s2))
	}
	for w := range s1 {
		if !s2.Has(w) {
			t.Errorf("CommonWords() returned different content on successive calls: missing %q", w)
		}
	}
}
