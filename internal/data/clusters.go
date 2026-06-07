package data

// newSet creates a Set populated with the given items.
func newSet(items ...string) Set {
	s := make(Set, len(items))
	for _, item := range items {
		s[item] = struct{}{}
	}
	return s
}

var (
	// Digraph2 is the set of consonant digraphs.
	Digraph2 = newSet("ch", "sh", "th", "ph", "wh", "ck", "gh", "ng", "kn", "gn", "wr", "mb", "qu")

	// Cluster2 is the set of 2-letter consonant clusters.
	Cluster2 = newSet("bl", "br", "cl", "cr", "dr", "fl", "fr", "gl", "gr", "pl", "pr", "sc", "sk", "sl", "sm", "sn", "sp", "st", "sw", "tr", "tw")

	// Cluster3 is the set of 3-letter consonant clusters.
	Cluster3 = newSet("scr", "spr", "squ", "thr")

	// Vowel2 is the set of vowel pairs (diphthongs and digraphs).
	Vowel2 = newSet("ae", "ai", "au", "ea", "ee", "ei", "eu", "ie", "oa", "oe", "oi", "oo", "ou", "ui")
)

// Has2 reports whether s is a known 2-letter consonant digraph or cluster.
func Has2(s string) bool {
	_, ok := Digraph2[s]
	if ok {
		return true
	}
	_, ok = Cluster2[s]
	return ok
}

// Has3 reports whether s is a known 3-letter consonant cluster.
func Has3(s string) bool {
	_, ok := Cluster3[s]
	return ok
}
