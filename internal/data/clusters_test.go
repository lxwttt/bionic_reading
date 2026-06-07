package data

import "testing"

func TestDigraph2(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"ch", true}, {"sh", true}, {"th", true}, {"ph", true}, {"wh", true},
		{"ck", true}, {"gh", true}, {"ng", true}, {"kn", true}, {"gn", true},
		{"wr", true}, {"mb", true}, {"qu", true},
		{"xy", false}, {"aa", false}, {"", false}, {"a", false}, {"xyz", false},
	}
	for _, c := range cases {
		_, got := Digraph2[c.s]
		if got != c.want {
			t.Errorf("Digraph2[%q] = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestCluster2(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"bl", true}, {"br", true}, {"cl", true}, {"cr", true}, {"dr", true},
		{"fl", true}, {"fr", true}, {"gl", true}, {"gr", true}, {"pl", true},
		{"pr", true}, {"sc", true}, {"sk", true}, {"sl", true}, {"sm", true},
		{"sn", true}, {"sp", true}, {"st", true}, {"sw", true}, {"tr", true},
		{"tw", true},
		{"bz", false}, {"sr", false}, {"", false}, {"a", false}, {"abc", false},
	}
	for _, c := range cases {
		_, got := Cluster2[c.s]
		if got != c.want {
			t.Errorf("Cluster2[%q] = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestCluster3(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"scr", true}, {"spr", true}, {"squ", true}, {"thr", true},
		{"xyz", false}, {"abc", false}, {"", false}, {"a", false}, {"ab", false},
	}
	for _, c := range cases {
		_, got := Cluster3[c.s]
		if got != c.want {
			t.Errorf("Cluster3[%q] = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestVowel2(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"ae", true}, {"ai", true}, {"au", true}, {"ea", true}, {"ee", true},
		{"ei", true}, {"eu", true}, {"ie", true}, {"oa", true}, {"oe", true},
		{"oi", true}, {"oo", true}, {"ou", true}, {"ui", true},
		{"aa", false}, {"ii", false}, {"", false}, {"a", false}, {"abc", false},
	}
	for _, c := range cases {
		_, got := Vowel2[c.s]
		if got != c.want {
			t.Errorf("Vowel2[%q] = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestHas2(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		// Digraph2 entries
		{"ch", true}, {"sh", true}, {"th", true}, {"qu", true},
		// Cluster2 entries
		{"bl", true}, {"br", true}, {"st", true}, {"tr", true},
		// Not a cluster
		{"xy", false}, {"aa", false},
		// Wrong length
		{"", false}, {"a", false}, {"abc", false},
	}
	for _, c := range cases {
		got := Has2(c.s)
		if got != c.want {
			t.Errorf("Has2(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestHas3(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		// Cluster3 entries
		{"scr", true}, {"spr", true}, {"squ", true}, {"thr", true},
		// Not a cluster
		{"xyz", false},
		// Wrong length
		{"", false}, {"a", false}, {"ab", false}, {"abcd", false},
	}
	for _, c := range cases {
		got := Has3(c.s)
		if got != c.want {
			t.Errorf("Has3(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}
