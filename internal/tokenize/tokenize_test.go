package tokenize

import (
	"strings"
	"testing"
)

type collected struct {
	text  string
	isWord bool
	index int
}

func collect(s string) []collected {
	var out []collected
	Tokenize(s, func(text string, isWord bool, wordIndex int) {
		out = append(out, collected{text, isWord, wordIndex})
	})
	return out
}

func joinCollected(cols []collected) string {
	var b strings.Builder
	for _, c := range cols {
		b.WriteString(c.text)
	}
	return b.String()
}

func TestRoundTrip(t *testing.T) {
	inputs := []string{
		"hello world",
		"don't",
		"well-known",
		"U.S.A",
		"hello\nworld",
		"你好hello世界",
		"",
		"a\tb",
		"it's a fine-day",
	}
	for _, in := range inputs {
		cols := collect(in)
		got := joinCollected(cols)
		if got != in {
			t.Errorf("round-trip: got %q, want %q", got, in)
		}
	}
}

func TestDontIsOneWord(t *testing.T) {
	cols := collect("don't")
	if len(cols) != 1 || !cols[0].isWord || cols[0].text != "don't" {
		t.Errorf("don't: got %+v", cols)
	}
}

func TestWellKnownOneWord(t *testing.T) {
	cols := collect("well-known")
	if len(cols) != 1 || !cols[0].isWord || cols[0].text != "well-known" {
		t.Errorf("well-known: got %+v", cols)
	}
}

func TestUSASplits(t *testing.T) {
	cols := collect("U.S.A")
	if len(cols) != 5 {
		t.Fatalf("U.S.A: got %d tokens, want 5", len(cols))
	}
	if !cols[0].isWord || cols[0].text != "U" {
		t.Errorf("U.S.A[0]: got %+v", cols[0])
	}
	if cols[1].isWord || cols[1].text != "." {
		t.Errorf("U.S.A[1]: got %+v", cols[1])
	}
	if !cols[2].isWord || cols[2].text != "S" {
		t.Errorf("U.S.A[2]: got %+v", cols[2])
	}
}

func TestNewlinePreserved(t *testing.T) {
	cols := collect("hello\nworld")
	if len(cols) != 3 {
		t.Fatalf("got %d tokens", len(cols))
	}
	if cols[1].text != "\n" || cols[1].isWord {
		t.Errorf("newline: got %+v", cols[1])
	}
}

func TestChineseMixed(t *testing.T) {
	cols := collect("你好hello世界")
	if len(cols) != 3 {
		t.Fatalf("got %d tokens", len(cols))
	}
	if cols[0].text != "你好" || cols[0].isWord {
		t.Errorf("Chinese: got %+v", cols[0])
	}
	if cols[1].text != "hello" || !cols[1].isWord {
		t.Errorf("English: got %+v", cols[1])
	}
	if cols[2].text != "世界" || cols[2].isWord {
		t.Errorf("Chinese: got %+v", cols[2])
	}
}

func TestEmpty(t *testing.T) {
	cols := collect("")
	if len(cols) != 0 {
		t.Errorf("empty: got %d tokens", len(cols))
	}
}

func TestWordIndices(t *testing.T) {
	cols := collect("hello world test")
	var indices []int
	for _, c := range cols {
		if c.isWord {
			indices = append(indices, c.index)
		}
	}
	if len(indices) != 3 || indices[0] != 0 || indices[1] != 1 || indices[2] != 2 {
		t.Errorf("indices: got %v", indices)
	}
}

func TestReEndHyphen(t *testing.T) {
	// "re-" at end — hyphen is NOT included (no following letter)
	cols := collect("re- end")
	// Should split: "re" (word), "- " (non-word), "end" (word)
	if joinCollected(cols) != "re- end" {
		t.Errorf("round-trip: got %q", joinCollected(cols))
	}
}

func TestDigitsNonWord(t *testing.T) {
	cols := collect("hello123")
	if joinCollected(cols) != "hello123" {
		t.Errorf("round-trip: got %q", joinCollected(cols))
	}
	// "hello" word, "123" non-word
	foundWord := false
	foundDigits := false
	for _, c := range cols {
		if c.text == "hello" && c.isWord {
			foundWord = true
		}
		if c.text == "123" && !c.isWord {
			foundDigits = true
		}
	}
	if !foundWord || !foundDigits {
		t.Errorf("hello123: got %+v", cols)
	}
}
