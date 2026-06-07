package rules

import "bionicreader/internal/config"

func init() {
	Register("fixation", NewFixation)
}

// FixationRule sets BoldLen based on word length and a fixation point.
type FixationRule struct{}

// NewFixation constructs a FixationRule.
func NewFixation(config.RuleParams) Rule {
	return &FixationRule{}
}

func (r *FixationRule) Name() string        { return "fixation" }
func (r *FixationRule) DependsOnIndex() bool { return false }

var fixTable = map[int][][2]int{
	1: {{2, 2}, {5, 3}, {8, 4}, {12, 5}},
	2: {{2, 1}, {4, 2}, {7, 3}, {11, 4}},
	3: {{2, 1}, {5, 2}, {9, 3}},
	4: {{3, 1}, {7, 2}},
	5: {{5, 1}},
}

// Apply sets s.BoldLen per the fixation-point lookup table.
// For each (threshold, count) entry, if the word length is >= threshold,
// BoldLen is set to count. The last matching entry wins (largest threshold).
func (r *FixationRule) Apply(s *State, p config.RuleParams) {
	point := p.Fixation.Point
	if point < 1 || point > 5 {
		point = 1
	}

	bl := 0
	for _, entry := range fixTable[point] {
		if s.Len >= entry[0] {
			bl = entry[1]
		}
	}
	s.BoldLen = bl
}
