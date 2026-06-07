package rules

import (
	"strings"

	"bionicreader/internal/config"
	"bionicreader/internal/data"
)

func init() {
	Register("frequency", NewFrequency)
}

// FrequencyRule increments BoldLen for uncommon words.
// It is parameterless and only acts on words not exempted by stopwords.
type FrequencyRule struct{}

// NewFrequency constructs a FrequencyRule.
func NewFrequency(config.RuleParams) Rule {
	return &FrequencyRule{}
}

func (r *FrequencyRule) Name() string            { return "frequency" }
func (r *FrequencyRule) DependsOnIndex() bool     { return false }

// Apply increments s.BoldLen by 1 if the word (lowercased) is not in the
// common-words set. Words marked FreqExempt (e.g. stopwords) are skipped.
func (r *FrequencyRule) Apply(s *State, _ config.RuleParams) {
	if s.FreqExempt {
		return
	}
	if !data.CommonWords().Has(strings.ToLower(s.Word)) {
		s.BoldLen++
	}
}
