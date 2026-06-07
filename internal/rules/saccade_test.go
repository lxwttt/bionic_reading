package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestSaccadeSkipZero(t *testing.T) {
	r := NewSaccade(config.RuleParams{
		Saccade: config.SaccadeParams{Amount: 0},
	}).(*SaccadeRule)

	for i := 0; i < 50; i++ {
		if r.Skip(i) {
			t.Errorf("amount=0, Skip(%d) = true, want false (never skip)", i)
		}
	}
}

func TestSaccadeSkipOne(t *testing.T) {
	r := NewSaccade(config.RuleParams{
		Saccade: config.SaccadeParams{Amount: 1},
	}).(*SaccadeRule)

	for i := 0; i < 50; i++ {
		if !r.Skip(i) {
			t.Errorf("amount=1, Skip(%d) = false, want true (skip all)", i)
		}
	}
}

func TestSaccadeSkipAmount03(t *testing.T) {
	// amount=0.3 -> interval = max(1, round(0.7*5)) = max(1, 4) = 4
	// skip when idx%4 != 0, so ~3 of 4 words are skipped.
	r := NewSaccade(config.RuleParams{
		Saccade: config.SaccadeParams{Amount: 0.3},
	}).(*SaccadeRule)

	for i := 0; i < 20; i++ {
		want := i%4 != 0
		if got := r.Skip(i); got != want {
			t.Errorf("amount=0.3, Skip(%d) = %v, want %v", i, got, want)
		}
	}
}

func TestSaccadeSkipAmount05(t *testing.T) {
	// amount=0.5 -> interval = max(1, round(0.5*5)) = max(1, 3) = 3
	// skip when idx%3 != 0, so ~2 of 3 words are skipped.
	r := NewSaccade(config.RuleParams{
		Saccade: config.SaccadeParams{Amount: 0.5},
	}).(*SaccadeRule)

	for i := 0; i < 20; i++ {
		want := i%3 != 0
		if got := r.Skip(i); got != want {
			t.Errorf("amount=0.5, Skip(%d) = %v, want %v", i, got, want)
		}
	}
}

func TestSaccadeSkipAmount08(t *testing.T) {
	// amount=0.8 -> interval = max(1, round(0.2*5)) = max(1, 1) = 1
	// skip when idx%1 != 0, which is always false -> ~4 of 5 words pass through.
	r := NewSaccade(config.RuleParams{
		Saccade: config.SaccadeParams{Amount: 0.8},
	}).(*SaccadeRule)

	for i := 0; i < 20; i++ {
		if r.Skip(i) {
			t.Errorf("amount=0.8, Skip(%d) = true, want false (interval=1, nothing skips)", i)
		}
	}
}
