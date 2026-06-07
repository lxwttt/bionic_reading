package rules

import (
	"strings"

	"bionicreader/internal/config"
	"bionicreader/internal/data"
)

func init() {
	Register("cluster", NewCluster)
}

// ClusterRule adjusts BoldLen so that the cut does NOT land inside a
// protected letter combination (digraph, consonant cluster, or vowel pair).
// It checks windows of length 2 and 3 that cross the cut point k=BoldLen
// against four sets in priority order:
//
//	Digraph2 > Cluster3 > Cluster2 > Vowel2
//
// When a protected unit [a, a+L) straddles k (a < k < a+L) the rule
// prefers to move k to a+L (include the unit in bold). If including would
// push k past the last character (a+L >= len), it moves k to a (exclude
// the unit from bold) provided a >= 1.
type ClusterRule struct{}

func NewCluster(_ config.RuleParams) Rule {
	return &ClusterRule{}
}

func (r *ClusterRule) Name() string { return "cluster" }

func (r *ClusterRule) DependsOnIndex() bool { return false }

func (r *ClusterRule) Apply(s *State, _ config.RuleParams) {
	k := s.BoldLen
	if k <= 0 || k >= s.Len {
		return
	}

	runes := []rune(strings.ToLower(s.Word))
	n := len(runes)

	// Priority-ordered checks: highest priority first.
	checks := []struct {
		set data.Set
		L   int
	}{
		{data.Digraph2, 2},
		{data.Cluster3, 3},
		{data.Cluster2, 2},
		{data.Vowel2, 2},
	}

	for _, ch := range checks {
		if adjust(runes, n, &k, ch.set, ch.L) {
			s.BoldLen = k
			return
		}
	}
}

// adjust checks all windows of length L that strictly contain k against
// the given set. If a match is found it updates *k and returns true.
//
// Include-preference: when a protected unit [a, a+L) crosses k,
// prefer k = a+L (include the unit) unless a+L >= n, in which case
// k = a (exclude the unit) provided a >= 1.
func adjust(runes []rune, n int, k *int, set data.Set, L int) bool {
	// Windows of length L that cross k have a in [k-L+1, k-1].
	lo := *k - L + 1
	if lo < 0 {
		lo = 0
	}
	for a := lo; a <= *k-1 && a+L <= n; a++ {
		if _, ok := set[string(runes[a:a+L])]; ok {
			if a+L < n {
				*k = a + L // include unit in bold
				return true
			}
			if a >= 1 {
				*k = a // exclude unit from bold
				return true
			}
			// Neither adjustment is possible; try next window.
		}
	}
	return false
}
