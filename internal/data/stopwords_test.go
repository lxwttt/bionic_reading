package data

import "testing"

func TestStopwordsContains(t *testing.T) {
	entries := []struct {
		word  string
		want  bool
	}{
		{"the", true},
		{"a", true},
		{"an", true},
		{"and", true},
		{"or", true},
		{"but", true},
		{"i", true},
		{"am", true},
		{"mine", true},
		{"your", true},
		{"is", true},
		{"not", true},
		{"xyzzy", false},
		{"", false},
	}

	for _, e := range entries {
		_, got := Stopwords[e.word]
		if got != e.want {
			t.Errorf("Stopwords[%q] = %v, want %v", e.word, got, e.want)
		}
	}
}

func TestStopwordsCount(t *testing.T) {
	// The list in section 3.1 contains exactly 112 words (including "i" and
	// "am"). This is a sanity check against accidental truncation.
	const want = 112
	if got := len(Stopwords); got != want {
		t.Errorf("len(Stopwords) = %d, want %d", got, want)
	}
}
