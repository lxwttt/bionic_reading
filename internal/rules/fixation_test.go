package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestFixationRegistration(t *testing.T) {
	if !Known("fixation") {
		t.Fatal("fixation rule not registered")
	}
}

func TestFixationApply(t *testing.T) {
	tests := []struct {
		point    int
		wordLen  int
		wantBold int
	}{
		// Point 1: {{2,2},{5,3},{8,4},{12,5}}
		{1, 1, 0},
		{1, 2, 2},
		{1, 4, 2},
		{1, 5, 3},
		{1, 8, 4},
		{1, 12, 5},
		// Point 2: {{2,1},{4,2},{7,3},{11,4}}
		{2, 1, 0},
		{2, 2, 1},
		{2, 4, 2},
		{2, 5, 2},
		{2, 8, 3},
		{2, 12, 4},
		// Point 3: {{2,1},{5,2},{9,3}}
		{3, 1, 0},
		{3, 2, 1},
		{3, 4, 1},
		{3, 5, 2},
		{3, 8, 2},
		{3, 12, 3},
		// Point 4: {{3,1},{7,2}}
		{4, 1, 0},
		{4, 2, 0},
		{4, 4, 1},
		{4, 5, 1},
		{4, 8, 2},
		{4, 12, 2},
		// Point 5: {{5,1}}
		{5, 1, 0},
		{5, 2, 0},
		{5, 4, 0},
		{5, 5, 1},
		{5, 8, 1},
		{5, 12, 1},
		// Default (out of range) — falls back to point 1
		{0, 2, 2},
		{0, 5, 3},
		{6, 2, 2},
		{6, 5, 3},
	}

	for _, tc := range tests {
		r := NewFixation(config.RuleParams{
			Fixation: config.FixationParams{Point: tc.point},
		})
		s := &State{
			Word: "x",
			Len:  tc.wordLen,
		}
		r.Apply(s, config.RuleParams{
			Fixation: config.FixationParams{Point: tc.point},
		})
		if s.BoldLen != tc.wantBold {
			t.Errorf("point=%d len=%d: got BoldLen=%d, want %d", tc.point, tc.wordLen, s.BoldLen, tc.wantBold)
		}
	}
}
