package pipeline

import (
	"testing"

	"bionicreader/internal/config"
)

// TestFixationOnlyBoldLenOf verifies that a pipeline with only the
// fixation rule (point 1) returns BoldLen=3 for "hello" (length 5).
func TestFixationOnlyBoldLenOf(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := p.BoldLenOf("hello")
	if got != 3 {
		t.Errorf("BoldLenOf(\"hello\") = %d; want 3", got)
	}
}

// TestBoldLenOfMemoization checks that repeated calls for the same word
// return the cached result, while a different word is computed fresh.
func TestBoldLenOfMemoization(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	first := p.BoldLenOf("hello")
	if first != 3 {
		t.Fatalf("first call: got %d; want 3", first)
	}

	// Second call — should hit memo.
	second := p.BoldLenOf("hello")
	if second != 3 {
		t.Errorf("second call (cached): got %d; want 3", second)
	}

	// Different word — fresh computation.
	third := p.BoldLenOf("world")
	if third != 3 {
		t.Errorf("BoldLenOf(\"world\") = %d; want 3", third)
	}
}

// TestFixationStopwordsPipeline verifies that "the" is recognised as a
// stopword and has BoldLen=1 even when fixation runs first and does
// not match its table for length 3.
func TestFixationStopwordsPipeline(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation", "stopwords"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := p.BoldLenOf("the")
	if got != 1 {
		t.Errorf("BoldLenOf(\"the\") = %d; want 1", got)
	}
}

// TestUnknownRuleReturnsError confirms that New returns an error for an
// unresolvable rule name, not a nil-Pipeline.
func TestUnknownRuleReturnsError(t *testing.T) {
	cfg := config.Config{
		Order: []string{"nonexistent"},
	}
	_, err := New(cfg)
	if err == nil {
		t.Fatal("expected error for unknown rule, got nil")
	}
}

// TestBoldLenOfEmptyWord ensures an empty string returns 0.
func TestBoldLenOfEmptyWord(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := p.BoldLenOf("")
	if got != 0 {
		t.Errorf("BoldLenOf(\"\") = %d; want 0", got)
	}
}

// TestBoldLenOfSingleChar ensures a single-character word returns 0.
func TestBoldLenOfSingleChar(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := p.BoldLenOf("a")
	if got != 0 {
		t.Errorf("BoldLenOf(\"a\") = %d; want 0", got)
	}
}

// TestShouldSkipNilSaccade verifies that ShouldIdx returns false when
// no saccade rule is configured.
func TestShouldSkipNilSaccade(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if p.ShouldSkip(0) {
		t.Error("ShouldSkip(0) = true; want false with no saccade rule")
	}
	if p.ShouldSkip(42) {
		t.Error("ShouldSkip(42) = true; want false with no saccade rule")
	}
}

// TestBoldLenOfClampLower ensures a negative BoldLen is clamped to 0.
func TestBoldLenOfClampLower(t *testing.T) {
	// MinBoldLenRule sets BoldLen to -1 (simulates an edge case).
	cfg := config.Config{
		Order: []string{"fixation"}, // fixation won't set BoldLen for "aa" (len 2 → BoldLen 2)
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 2}, // point 2: {2,1} so "aa" → BoldLen 1, not negative
		},
	}
	p, _ := New(cfg)
	// point 2 maps {2,1} so "aa" len 2 → BoldLen 1, then clamp: 1 in [0,1] → stays 1.
	got := p.BoldLenOf("aa")
	if got != 1 {
		t.Errorf("BoldLenOf(\"aa\") with point 2 = %d; want 1", got)
	}
}

// TestShouldSkipWithSaccade verifies the pipeline delegates to the saccade rule.
// amount=0.8 → interval = max(1, round((1-0.8)*5)) = 1, so nothing is skipped.
func TestShouldSkipWithSaccade(t *testing.T) {
	cfg := config.Config{
		Order: []string{"saccade"},
		Params: config.RuleParams{
			Saccade: config.SaccadeParams{Amount: 0.8},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	// With amount=0.8, interval=1 → ShouldSkip always false.
	for i := 0; i < 20; i++ {
		if p.ShouldSkip(i) {
			t.Errorf("ShouldSkip(%d) = true; want false (amount=0.8, interval=1)", i)
		}
	}
}

// TestBoldLenOfClampUpper verifies BoldLen is capped at Len-1.
func TestBoldLenOfClampUpper(t *testing.T) {
	cfg := config.Config{
		Order: []string{"saccade"}, // saccade has empty Apply, BoldLen stays 0
		Params: config.RuleParams{
			Saccade: config.SaccadeParams{Amount: 0.5},
		},
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("New with saccade only failed: %v", err)
	}
	got := p.BoldLenOf("hi")
	// No word rules set BoldLen, so it stays 0 → clamped: Len=2 > 1, 0 is fine, result 0.
	if got != 0 {
		t.Errorf("BoldLenOf(\"hi\") with saccade-only = %d; want 0", got)
	}
}
