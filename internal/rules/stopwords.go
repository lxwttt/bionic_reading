package rules

import (
	"strings"

	"bionicreader/internal/config"
	"bionicreader/internal/data"
)

// StopwordsRule flags common English stopwords so the frequency rule skips them.
type StopwordsRule struct{}

// NewStopwords creates a StopwordsRule. The rule is parameterless.
func NewStopwords(_ config.RuleParams) Rule {
	return StopwordsRule{}
}

// Name returns "stopwords".
func (r StopwordsRule) Name() string {
	return "stopwords"
}

// DependsOnIndex returns false — stopwords do not need the saccade index.
func (r StopwordsRule) DependsOnIndex() bool {
	return false
}

// Apply checks whether s.Word is a stopword (case-insensitive). If so it sets
// BoldLen to 1, marks the word as a stopword, and exempts it from frequency
// adjustment.
func (r StopwordsRule) Apply(s *State, _ config.RuleParams) {
	if _, ok := data.Stopwords[strings.ToLower(s.Word)]; ok {
		s.BoldLen = 1
		s.IsStopword = true
		s.FreqExempt = true
	}
}

func init() {
	Register("stopwords", NewStopwords)
}
