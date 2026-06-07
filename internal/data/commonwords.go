package data

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed commonwords.txt
var commonWordsData string

// Set is a string set backed by map[string]struct{}.
type Set map[string]struct{}

// Has reports whether word is in the set.
func (s Set) Has(word string) bool {
	_, ok := s[word]
	return ok
}

var (
	commonWordsOnce sync.Once
	commonWords     Set
)

// CommonWords returns the set of frequent English words loaded from the
// embedded commonwords.txt. The set is lazily parsed on first call.
func CommonWords() Set {
	commonWordsOnce.Do(func() {
		commonWords = make(Set)
		for _, w := range strings.Fields(commonWordsData) {
			commonWords[strings.ToLower(w)] = struct{}{}
		}
	})
	return commonWords
}
