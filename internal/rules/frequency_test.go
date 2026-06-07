package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestFrequencyRegistration(t *testing.T) {
	if !Known("frequency") {
		t.Fatal("frequency rule not registered")
	}
}

func TestFrequencyApply(t *testing.T) {
	tests := []struct {
		name       string
		word       string
		freqExempt bool
		startBold  int
		wantBold   int
	}{
		{
			name:      "common word unchanged",
			word:      "the",
			startBold: 1,
			wantBold:  1,
		},
		{
			name:      "rare word gets +1",
			word:      "xylophone",
			startBold: 2,
			wantBold:  3,
		},
		{
			name:       "stopword is exempt",
			word:       "xylophone",
			freqExempt: true,
			startBold:  2,
			wantBold:   2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := NewFrequency(config.RuleParams{})
			s := &State{
				Word:       tc.word,
				BoldLen:    tc.startBold,
				FreqExempt: tc.freqExempt,
			}
			r.Apply(s, config.RuleParams{})
			if s.BoldLen != tc.wantBold {
				t.Errorf("word=%q freqExempt=%v startBold=%d: got BoldLen=%d, want %d",
					tc.word, tc.freqExempt, tc.startBold, s.BoldLen, tc.wantBold)
			}
		})
	}
}
