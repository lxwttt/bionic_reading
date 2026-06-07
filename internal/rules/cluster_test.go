package rules

import (
	"testing"

	"bionicreader/internal/config"
)

func TestClusterAstro(t *testing.T) {
	// "astro" k=2 splits Cluster2 unit "st" at [1,3) -> k=3, bold "ast".
	r := &ClusterRule{}
	s := &State{Word: "astro", BoldLen: 2, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("astro k=2: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestClusterDigraphWh(t *testing.T) {
	// "what" k=1 splits Digraph2 unit "wh" at [0,2) -> k=2, bold "wh".
	r := &ClusterRule{}
	s := &State{Word: "what", BoldLen: 1, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("what k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestClusterDigraphCh(t *testing.T) {
	// "chop" k=1 splits Digraph2 unit "ch" at [0,2) -> k=2, bold "ch".
	r := &ClusterRule{}
	s := &State{Word: "chop", BoldLen: 1, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("chop k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestClusterDigraphPh(t *testing.T) {
	// "phone" k=1 splits Digraph2 unit "ph" at [0,2) -> k=2, bold "ph".
	r := &ClusterRule{}
	s := &State{Word: "phone", BoldLen: 1, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("phone k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestCluster2Bread(t *testing.T) {
	// "bread" k=1 splits Cluster2 unit "br" at [0,2) -> k=2, bold "br".
	r := &ClusterRule{}
	s := &State{Word: "bread", BoldLen: 1, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("bread k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestCluster2Stripe(t *testing.T) {
	// "stripe" k=1 splits Cluster2 unit "st" at [0,2) -> k=2, bold "st".
	r := &ClusterRule{}
	s := &State{Word: "stripe", BoldLen: 1, Len: 6}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("stripe k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestCluster3Priority(t *testing.T) {
	// "spring" k=2: Cluster3 "spr" at [0,3) is checked before
	// Cluster2 "sp" at [0,2) -> k=3, bold "spr".
	r := &ClusterRule{}
	s := &State{Word: "spring", BoldLen: 2, Len: 6}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("spring k=2: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestCluster3Thr(t *testing.T) {
	// "thrift" k=1 splits Digraph2 "th" at [0,2) -> k=2 (Digraph2
	// has highest priority). Verify that "thr" at Cluster3 doesn't
	// override Digraph2 priority.
	r := &ClusterRule{}
	s := &State{Word: "thrift", BoldLen: 1, Len: 6}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("thrift k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestVowel2Seat(t *testing.T) {
	// "seat" k=2: no digraph or 3-cluster match; Cluster2 misses "ea";
	// Vowel2 hit for "ea" at [1,3) -> k=3, bold "sea".
	r := &ClusterRule{}
	s := &State{Word: "seat", BoldLen: 2, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("seat k=2: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestVowel2Boat(t *testing.T) {
	// "boat" k=1 splits Vowel2 "oa" at [1,3)? No — k=1, window [1,3)
	// is "oa" but a=1 is NOT < k=1. So no adjustment.
	// With k=2: window [1,3)="oa", a=1 < 2 < 3, hit Vowel2 -> k=3.
	r := &ClusterRule{}
	s := &State{Word: "boat", BoldLen: 2, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("boat k=2: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestExcludeAtEnd(t *testing.T) {
	// "smith" k=4: Digraph2 "th" at [3,5) crosses k=4.
	// Include (k=5) is rejected because a+L=5 >= n=5.
	// Fallback: exclude -> k = a = 3.
	r := &ClusterRule{}
	s := &State{Word: "smith", BoldLen: 4, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("smith k=4: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestExcludeAtEndPh(t *testing.T) {
	// "triumph" k=5: Digraph2 "ph" at [4,6) crosses k=5.
	// Include (k=6) rejected because a+L=6 >= n=7? Wait, n=7, 6 < 7.
	// Hmm — let's use "morph": n=5, k=3, "ph" at [3,5).
	// a+L=5 >= n=5, include fails; a=3 >= 1 -> k=3 (no-op since k was 3).
	// Better: "morph" k=4, "ph" at [3,5), a=3 < 4 < 5.
	// Include fails (5 >= 5). a=3 >= 1 -> k=3. Bold "mor".
	r := &ClusterRule{}
	s := &State{Word: "morph", BoldLen: 4, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 3 {
		t.Errorf("morph k=4: got BoldLen=%d, want 3", s.BoldLen)
	}
}

func TestIncludeMidWordCluster(t *testing.T) {
	// "waspy" k=3: Cluster2 "sp" at [2,4), a=2 < 3 < 4.
	// a+L=4 < n=5 -> include, k=4. Bold "wasp".
	r := &ClusterRule{}
	s := &State{Word: "waspy", BoldLen: 3, Len: 5}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 4 {
		t.Errorf("waspy k=3: got BoldLen=%d, want 4", s.BoldLen)
	}
}

func TestNoAdjustKZero(t *testing.T) {
	r := &ClusterRule{}
	s := &State{Word: "test", BoldLen: 0, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 0 {
		t.Errorf("k=0: got BoldLen=%d, want 0", s.BoldLen)
	}
}

func TestNoAdjustKLen(t *testing.T) {
	r := &ClusterRule{}
	s := &State{Word: "test", BoldLen: 4, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 4 {
		t.Errorf("k=len: got BoldLen=%d, want 4", s.BoldLen)
	}
}

func TestNoAdjustNoMatch(t *testing.T) {
	// "test" k=2: window [1,3)="es" matches no set -> no change.
	r := &ClusterRule{}
	s := &State{Word: "test", BoldLen: 2, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("test k=2: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestNoAdjustUpperCase(t *testing.T) {
	// "CLUB" k=1: lowercase "club", "cl" at [0,2) is Cluster2 -> k=2.
	r := &ClusterRule{}
	s := &State{Word: "CLUB", BoldLen: 1, Len: 4}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("CLUB k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}

func TestNoAdjustEdgeStartDigraph(t *testing.T) {
	// "thistle" k=1: Digraph2 "th" at [0,2), a=0 < 1 < 2.
	// a+L=2 < n=7, include -> k=2, bold "th".
	r := &ClusterRule{}
	s := &State{Word: "thistle", BoldLen: 1, Len: 7}
	r.Apply(s, config.RuleParams{})
	if s.BoldLen != 2 {
		t.Errorf("thistle k=1: got BoldLen=%d, want 2", s.BoldLen)
	}
}
