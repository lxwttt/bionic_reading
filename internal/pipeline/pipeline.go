package pipeline

import (
	"fmt"

	"bionicreader/internal/config"
	"bionicreader/internal/rules"
)

// Pipeline processes words through a configured sequence of rules.
// It splits rules into word-level rules (applied per-word via Apply)
// and the saccade rule (applied per-index via Skip), and memoizes
// BoldLenOf results.
type Pipeline struct {
	wordRules []rules.Rule
	saccade   *rules.SaccadeRule
	memo      map[string]int
	params    config.RuleParams
}

// New builds a Pipeline from a Config. It validates that every name in
// cfg.Order is a known rule, splits rules into wordRules (those not
// depending on index) and the optional saccade rule, and returns an
// error when a rule name is unknown or a DependsOnIndex rule is not a
// *rules.SaccadeRule.
func New(cfg config.Config) (*Pipeline, error) {
	var wordRules []rules.Rule
	var saccade *rules.SaccadeRule

	for _, name := range cfg.Order {
		rule, ok := rules.Build(name, cfg.Params)
		if !ok {
			return nil, fmt.Errorf("pipeline: unknown rule %q", name)
		}
		if rule.DependsOnIndex() {
			sr, ok := rule.(*rules.SaccadeRule)
			if !ok {
				return nil, fmt.Errorf("pipeline: rule %q depends on index but is not a SaccadeRule", name)
			}
			saccade = sr
		} else {
			wordRules = append(wordRules, rule)
		}
	}

	return &Pipeline{
		wordRules: wordRules,
		saccade:   saccade,
		memo:      make(map[string]int),
		params:    cfg.Params,
	}, nil
}

// BoldLenOf returns the number of leading characters to bold in word.
// Results are memoized so repeated calls for the same word are O(1).
// Each wordRule is applied in order, then the result is clamped:
//   - Len <= 1  -> 0
//   - BoldLen < 0 -> 0
//   - BoldLen >= Len -> Len - 1
func (p *Pipeline) BoldLenOf(word string) int {
	if v, ok := p.memo[word]; ok {
		return v
	}

	ln := len([]rune(word))
	s := &rules.State{
		Word: word,
		Len:  ln,
	}

	for _, rule := range p.wordRules {
		rule.Apply(s, p.params)
	}

	// Clamp.
	if s.Len <= 1 {
		s.BoldLen = 0
	} else if s.BoldLen < 0 {
		s.BoldLen = 0
	} else if s.BoldLen >= s.Len {
		s.BoldLen = s.Len - 1
	}

	p.memo[word] = s.BoldLen
	return s.BoldLen
}

// ShouldSkip reports whether the word at the given index should be
// skipped (hidden) by the saccade rule. Returns false when no saccade
// rule is configured.
func (p *Pipeline) ShouldSkip(idx int) bool {
	if p.saccade == nil {
		return false
	}
	return p.saccade.Skip(idx)
}
