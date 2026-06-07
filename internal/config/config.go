package config

import "fmt"

// FixationParams holds parameters for the fixation rule.
type FixationParams struct {
	Point int // 1..5
}

// SaccadeParams holds parameters for the saccade rule.
type SaccadeParams struct {
	Amount float64 // 0..1
}

// RenderParams holds parameters for rendering (not pipeline rules).
type RenderParams struct {
	Mode        string  // "inline" | "document"
	Target      string  // "md" | "html" | "ansi" | "txt"
	Opacity     float64 // bold segment opacity (default 1)
	RestOpacity float64 // rest segment opacity (default 0.55)
	BOM         bool
}

// RuleParams is the union of per-rule parameters passed to Rule.Apply.
// Each rule accesses only its own fields.
type RuleParams struct {
	Fixation FixationParams
	Saccade  SaccadeParams
	// Stopwords, cluster, syllable, frequency rules are parameterless.
}

// Config is the top-level configuration for the pipeline and renderer.
type Config struct {
	Order  []string    // ordered list of rule names
	Params RuleParams
	Render RenderParams
	Select string // "auto" | "marker"
}

// KnownRules is the set of all registered rule names.
var KnownRules = map[string]bool{
	"fixation":  true,
	"stopwords": true,
	"frequency": true,
	"cluster":   true,
	"syllable":  true,
	"saccade":   true,
}

// Validate checks that all Config fields are within valid ranges.
// It does NOT check for cluster/syllable coexistence (see HasClusterSyllableConflict).
func (c Config) Validate() error {
	for _, name := range c.Order {
		if !KnownRules[name] {
			return fmt.Errorf("unknown rule: %q", name)
		}
	}
	if pt := c.Params.Fixation.Point; pt < 1 || pt > 5 {
		return fmt.Errorf("fixation point must be 1..5, got %d", pt)
	}
	if amt := c.Params.Saccade.Amount; amt < 0 || amt > 1 {
		return fmt.Errorf("saccade amount must be 0..1, got %f", amt)
	}
	if op := c.Render.Opacity; op < 0 || op > 1 {
		return fmt.Errorf("opacity must be 0..1, got %f", op)
	}
	if rop := c.Render.RestOpacity; rop < 0 || rop > 1 {
		return fmt.Errorf("rest opacity must be 0..1, got %f", rop)
	}
	switch c.Render.Mode {
	case "inline", "document":
	default:
		return fmt.Errorf("render mode must be %q or %q, got %q", "inline", "document", c.Render.Mode)
	}
	switch c.Render.Target {
	case "md", "html", "ansi", "txt":
	default:
		return fmt.Errorf("render target must be %q, %q, %q, or %q, got %q", "md", "html", "ansi", "txt", c.Render.Target)
	}
	if c.Render.Mode == "document" && c.Render.Target == "ansi" {
		return fmt.Errorf("document mode cannot use ansi target")
	}
	switch c.Select {
	case "auto", "marker":
	default:
		return fmt.Errorf("select must be %q or %q, got %q", "auto", "marker", c.Select)
	}
	return nil
}
