package rules

import (
	"math"

	"bionicreader/internal/config"
)

func init() {
	Register("saccade", NewSaccade)
}

// SaccadeRule skips words based on a configured amount.
// Higher amount means more words are skipped.
type SaccadeRule struct {
	amount float64
}

// NewSaccade creates a SaccadeRule from rule parameters.
func NewSaccade(p config.RuleParams) Rule {
	return &SaccadeRule{amount: p.Saccade.Amount}
}

// Name returns "saccade".
func (r *SaccadeRule) Name() string { return "saccade" }

// DependsOnIndex returns true — saccade uses the word index for Skip.
func (r *SaccadeRule) DependsOnIndex() bool { return true }

// Apply is a no-op. Saccade operates via Skip, not Apply.
func (r *SaccadeRule) Apply(s *State, p config.RuleParams) {}

// Skip reports whether the word at the given index should be skipped.
//   - amount >= 1: skip all words
//   - amount <= 0: skip nothing
//   - otherwise: interval = max(1, round((1-amount)*5)); skip when idx is not a
//     multiple of interval, keeping roughly (1/interval) of words.
func (r *SaccadeRule) Skip(idx int) bool {
	if r.amount >= 1 {
		return true
	}
	if r.amount <= 0 {
		return false
	}
	interval := int(math.Max(1, math.Round((1-r.amount)*5)))
	return idx%interval != 0
}
