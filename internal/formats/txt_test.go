package formats

import (
	"testing"

	"bionicreader/internal/config"
)

func TestTxtRoundTrip(t *testing.T) {
	tests := []string{
		"",
		"hello world",
		"Hello, 世界!",
		"line one\nline two\nline three",
		"  spaces and\ttabs  ",
		"単純な日本語テキスト",
	}
	for _, input := range tests {
		regs := txtAdapter{}.Parse(input)
		got := txtAdapter{}.Render(regs)
		if got != input {
			t.Errorf("round-trip failed:\n  input:  %q\n  output: %q", input, got)
		}
	}
}

func TestTxtRegistered(t *testing.T) {
	ad := ByExt("txt", config.Config{})
	if ad == nil {
		t.Fatal("ByExt(\"txt\") returned nil")
	}
	// Verify it behaves as the txt adapter.
	regs := ad.Parse("hello")
	if len(regs) != 1 || !regs[0].Processable || regs[0].Text != "hello" {
		t.Fatalf("unexpected Parse result: %+v", regs)
	}
	if got := ad.Render(regs); got != "hello" {
		t.Fatalf("unexpected Render result: %q", got)
	}
}
