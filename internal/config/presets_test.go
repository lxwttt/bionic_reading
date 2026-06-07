package config

import (
	"testing"
)

// defaultStandard returns the expected Config for the "standard" preset.
func defaultStandard() Config {
	return Config{
		Order:  []string{"fixation", "stopwords", "cluster"},
		Params: RuleParams{Fixation: FixationParams{Point: 2}},
		Render: RenderParams{
			Mode:        "inline",
			Target:      "md",
			Opacity:     1,
			RestOpacity: 0.55,
		},
		Select: "auto",
	}
}

func TestResolve_standard_noOverrides(t *testing.T) {
	got, err := Resolve("standard", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(standard, {}) unexpected error: %v", err)
	}
	want := defaultStandard()
	if !configEqual(got, want) {
		t.Errorf("Resolve(standard, {}) = %+v, want %+v", got, want)
	}
}

func TestResolve_standard_fixationOverride(t *testing.T) {
	got, err := Resolve("standard", Overrides{Fixation: 3})
	if err != nil {
		t.Fatalf("Resolve(standard, {Fixation:3}) unexpected error: %v", err)
	}
	if got.Params.Fixation.Point != 3 {
		t.Errorf("Fixation.Point = %d, want 3", got.Params.Fixation.Point)
	}
	// Other fields should match standard defaults.
	want := defaultStandard()
	want.Params.Fixation.Point = 3
	if !configEqual(got, want) {
		t.Errorf("Resolve(standard, {Fixation:3}) = %+v, want %+v", got, want)
	}
}

func TestResolve_minimal(t *testing.T) {
	got, err := Resolve("minimal", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(minimal, {}) unexpected error: %v", err)
	}
	want := Config{
		Order:  []string{"fixation"},
		Params: RuleParams{Fixation: FixationParams{Point: 1}},
		Render: RenderParams{
			Mode:        "inline",
			Target:      "md",
			Opacity:     1,
			RestOpacity: 0.55,
		},
		Select: "auto",
	}
	if !configEqual(got, want) {
		t.Errorf("Resolve(minimal, {}) = %+v, want %+v", got, want)
	}
}

func TestResolve_full(t *testing.T) {
	got, err := Resolve("full", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(full, {}) unexpected error: %v", err)
	}
	want := Config{
		Order: []string{"fixation", "stopwords", "frequency", "cluster", "saccade"},
		Params: RuleParams{
			Fixation: FixationParams{Point: 2},
			Saccade:  SaccadeParams{Amount: 0.3},
		},
		Render: RenderParams{
			Mode:        "inline",
			Target:      "md",
			Opacity:     1,
			RestOpacity: 0.55,
		},
		Select: "auto",
	}
	if !configEqual(got, want) {
		t.Errorf("Resolve(full, {}) = %+v, want %+v", got, want)
	}
}

func TestResolve_htmlRich(t *testing.T) {
	got, err := Resolve("html-rich", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(html-rich, {}) unexpected error: %v", err)
	}
	want := Config{
		Order:  []string{"fixation", "stopwords", "cluster"},
		Params: RuleParams{Fixation: FixationParams{Point: 2}},
		Render: RenderParams{
			Mode:        "document",
			Target:      "html",
			Opacity:     1,
			RestOpacity: 0.5,
		},
		Select: "auto",
	}
	if !configEqual(got, want) {
		t.Errorf("Resolve(html-rich, {}) = %+v, want %+v", got, want)
	}
}

func TestResolve_nonexistentPreset_errors(t *testing.T) {
	_, err := Resolve("nonexistent", Overrides{})
	if err == nil {
		t.Fatal("Resolve(nonexistent, {}) expected error, got nil")
	}
}

func TestResolve_empty_defaultsToStandard(t *testing.T) {
	got, err := Resolve("", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(\"\", {}) unexpected error: %v", err)
	}
	want := defaultStandard()
	if !configEqual(got, want) {
		t.Errorf("Resolve(\"\", {}) = %+v, want %+v", got, want)
	}
}

func TestResolve_unknownRuleInOrder_errors(t *testing.T) {
	_, err := Resolve("standard", Overrides{Order: "fixation,noSuch"})
	if err == nil {
		t.Fatal("Resolve(standard, {Order:'fixation,noSuch'}) expected error, got nil")
	}
}

func TestResolve_orderOverrideReplaces(t *testing.T) {
	got, err := Resolve("standard", Overrides{Order: "fixation,saccade"})
	if err != nil {
		t.Fatalf("Resolve(standard, {Order:'fixation,saccade'}) unexpected error: %v", err)
	}
	want := []string{"fixation", "saccade"}
	if !stringSliceEqual(got.Order, want) {
		t.Errorf("Order = %v, want %v", got.Order, want)
	}
}

func TestResolve_addRulesAppendsUnique(t *testing.T) {
	got, err := Resolve("standard", Overrides{AddRules: []string{"saccade", "frequency"}})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	want := []string{"fixation", "stopwords", "cluster", "saccade", "frequency"}
	if !stringSliceEqual(got.Order, want) {
		t.Errorf("Order = %v, want %v", got.Order, want)
	}
}

func TestResolve_addRulesNoDuplicate(t *testing.T) {
	got, err := Resolve("standard", Overrides{AddRules: []string{"cluster"}})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	want := []string{"fixation", "stopwords", "cluster"}
	if !stringSliceEqual(got.Order, want) {
		t.Errorf("Order = %v, want %v (duplicate should not appear)", got.Order, want)
	}
}

func TestResolve_removeRules(t *testing.T) {
	got, err := Resolve("standard", Overrides{RemoveRules: []string{"stopwords", "cluster"}})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	want := []string{"fixation"}
	if !stringSliceEqual(got.Order, want) {
		t.Errorf("Order = %v, want %v", got.Order, want)
	}
}

func TestResolve_removeNonexistentIsNoop(t *testing.T) {
	got, err := Resolve("standard", Overrides{RemoveRules: []string{"saccade"}})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	want := []string{"fixation", "stopwords", "cluster"}
	if !stringSliceEqual(got.Order, want) {
		t.Errorf("Order = %v, want %v (removing nonexistent should be no-op)", got.Order, want)
	}
}

func TestResolve_saccadeOverride(t *testing.T) {
	got, err := Resolve("full", Overrides{Saccade: 0.5})
	if err != nil {
		t.Fatalf("Resolve(full, {Saccade:0.5}) unexpected error: %v", err)
	}
	if got.Params.Saccade.Amount != 0.5 {
		t.Errorf("Saccade.Amount = %f, want 0.5", got.Params.Saccade.Amount)
	}
}

func TestResolve_opacityOverride(t *testing.T) {
	got, err := Resolve("html-rich", Overrides{Opacity: 0.8, RestOpacity: 0.3})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if got.Render.Opacity != 0.8 {
		t.Errorf("Opacity = %f, want 0.8", got.Render.Opacity)
	}
	if got.Render.RestOpacity != 0.3 {
		t.Errorf("RestOpacity = %f, want 0.3", got.Render.RestOpacity)
	}
}

func TestResolve_modeTargetSelectOverride(t *testing.T) {
	got, err := Resolve("standard", Overrides{
		Mode:   "document",
		Target: "html",
		Select: "marker",
	})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if got.Render.Mode != "document" {
		t.Errorf("Mode = %q, want document", got.Render.Mode)
	}
	if got.Render.Target != "html" {
		t.Errorf("Target = %q, want html", got.Render.Target)
	}
	if got.Select != "marker" {
		t.Errorf("Select = %q, want marker", got.Select)
	}
}

func TestResolve_fixationSentinelNoOverride(t *testing.T) {
	got, err := Resolve("standard", Overrides{Fixation: -1})
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if got.Params.Fixation.Point != 2 {
		t.Errorf("Fixation.Point = %d, want 2 (sentinel -1 should not override)", got.Params.Fixation.Point)
	}
}

func TestResolve_validateCatchesBadFixation(t *testing.T) {
	_, err := Resolve("standard", Overrides{Fixation: 99})
	if err == nil {
		t.Fatal("expected error for fixation point 99, got nil")
	}
}

func TestResolve_validateCatchesBadModeTarget(t *testing.T) {
	_, err := Resolve("standard", Overrides{Mode: "document", Target: "ansi"})
	if err == nil {
		t.Fatal("expected error for document+ansi, got nil")
	}
}

func TestHasClusterSyllableConflict_bothPresent(t *testing.T) {
	cfg := Config{
		Order: []string{"fixation", "cluster", "stopwords", "syllable"},
	}
	if !cfg.HasClusterSyllableConflict() {
		t.Error("expected conflict with both cluster and syllable in Order")
	}
}

func TestHasClusterSyllableConflict_onlyCluster(t *testing.T) {
	cfg := Config{
		Order: []string{"fixation", "cluster"},
	}
	if cfg.HasClusterSyllableConflict() {
		t.Error("expected no conflict with only cluster")
	}
}

func TestHasClusterSyllableConflict_onlySyllable(t *testing.T) {
	cfg := Config{
		Order: []string{"fixation", "syllable"},
	}
	if cfg.HasClusterSyllableConflict() {
		t.Error("expected no conflict with only syllable")
	}
}

func TestHasClusterSyllableConflict_neither(t *testing.T) {
	cfg := Config{
		Order: []string{"fixation", "stopwords"},
	}
	if cfg.HasClusterSyllableConflict() {
		t.Error("expected no conflict with neither")
	}
}

func TestHasClusterSyllableConflict_standardFalse(t *testing.T) {
	got, err := Resolve("standard", Overrides{})
	if err != nil {
		t.Fatalf("Resolve(standard, {}) unexpected error: %v", err)
	}
	if got.HasClusterSyllableConflict() {
		t.Error("expected no cluster/syllable conflict for standard preset")
	}
}

// --- helpers ---

func configEqual(a, b Config) bool {
	if !stringSliceEqual(a.Order, b.Order) {
		return false
	}
	if a.Params.Fixation != b.Params.Fixation {
		return false
	}
	if a.Params.Saccade != b.Params.Saccade {
		return false
	}
	if a.Render != b.Render {
		return false
	}
	if a.Select != b.Select {
		return false
	}
	return true
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
