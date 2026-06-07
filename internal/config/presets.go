package config

import (
	"fmt"
	"strings"
)

// Overrides holds user-specified overrides to merge into a preset Config.
// Zero/empty values are treated as "not set" and do not override.
// For int fields, 0 and -1 are treated as "not set".
// For float64 fields, 0 is treated as "not set".
type Overrides struct {
	Order       string   // comma-separated rule names; non-empty replaces Order
	AddRules    []string // rules to append (unique) to Order
	RemoveRules []string // rules to remove from Order
	Fixation    int      // 0 or -1 = no override
	Saccade     float64  // 0 = no override
	Mode        string   // non-empty overrides Render.Mode
	Target      string   // non-empty overrides Render.Target
	Opacity     float64  // 0 = no override
	RestOpacity float64  // 0 = no override
	Select      string   // non-empty overrides Select
}

// defaultRender returns the default RenderParams.
func defaultRender() RenderParams {
	return RenderParams{
		Mode:        "inline",
		Target:      "md",
		Opacity:     1,
		RestOpacity: 0.55,
	}
}

// presets is the built-in named configurations.
var presets = map[string]Config{
	"minimal": {
		Order:  []string{"fixation"},
		Params: RuleParams{Fixation: FixationParams{Point: 1}},
		Render: defaultRender(),
		Select: "auto",
	},
	"standard": {
		Order:  []string{"fixation", "stopwords", "cluster"},
		Params: RuleParams{Fixation: FixationParams{Point: 2}},
		Render: defaultRender(),
		Select: "auto",
	},
	"full": {
		Order: []string{"fixation", "stopwords", "frequency", "cluster", "saccade"},
		Params: RuleParams{
			Fixation: FixationParams{Point: 2},
			Saccade:  SaccadeParams{Amount: 0.3},
		},
		Render: defaultRender(),
		Select: "auto",
	},
	"html-rich": {
		Order:  []string{"fixation", "stopwords", "cluster"},
		Params: RuleParams{Fixation: FixationParams{Point: 2}},
		Render: RenderParams{
			Mode:        "document",
			Target:      "html",
			Opacity:     1,
			RestOpacity: 0.5,
		},
		Select: "auto",
	},
}

// Resolve looks up a preset by name, applies user overrides, and validates
// the result. The cluster/syllable coexistence conflict is NOT treated as an
// error (per D2); callers should check HasClusterSyllableConflict() separately
// if they wish to emit a warning.
func Resolve(preset string, ov Overrides) (Config, error) {
	if preset == "" {
		preset = "standard"
	}
	cfg, ok := presets[preset]
	if !ok {
		return Config{}, fmt.Errorf("unknown preset: %q", preset)
	}

	// --- Apply overrides ---

	// Order: comma-separated string replaces entirely.
	if ov.Order != "" {
		parts := strings.Split(ov.Order, ",")
		order := make([]string, 0, len(parts))
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				order = append(order, trimmed)
			}
		}
		cfg.Order = order
	}

	// AddRules: append unique rules.
	for _, r := range ov.AddRules {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		found := false
		for _, existing := range cfg.Order {
			if existing == r {
				found = true
				break
			}
		}
		if !found {
			cfg.Order = append(cfg.Order, r)
		}
	}

	// RemoveRules: remove matching rules.
	if len(ov.RemoveRules) > 0 {
		keep := make([]string, 0, len(cfg.Order))
		for _, existing := range cfg.Order {
			remove := false
			for _, r := range ov.RemoveRules {
				if existing == r {
					remove = true
					break
				}
			}
			if !remove {
				keep = append(keep, existing)
			}
		}
		cfg.Order = keep
	}

	// Fixation: non-zero and not -1 overrides.
	if ov.Fixation != 0 && ov.Fixation != -1 {
		cfg.Params.Fixation.Point = ov.Fixation
	}

	// Saccade: non-zero overrides.
	if ov.Saccade != 0 {
		cfg.Params.Saccade.Amount = ov.Saccade
	}

	// Render string fields: non-empty overrides.
	if ov.Mode != "" {
		cfg.Render.Mode = ov.Mode
	}
	if ov.Target != "" {
		cfg.Render.Target = ov.Target
	}
	if ov.Select != "" {
		cfg.Select = ov.Select
	}

	// Opacity: non-zero overrides.
	if ov.Opacity != 0 {
		cfg.Render.Opacity = ov.Opacity
	}
	if ov.RestOpacity != 0 {
		cfg.Render.RestOpacity = ov.RestOpacity
	}

	// --- Validate ---

	// Every rule name in Order must be known.
	for _, name := range cfg.Order {
		if !KnownRules[name] {
			return Config{}, fmt.Errorf("unknown rule in order: %q", name)
		}
	}

	// Full validation (ranges, mode/target compatibility, etc.).
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// HasClusterSyllableConflict returns true when both "cluster" and "syllable"
// appear in the Order list. Per D2, coexistence is allowed (syllable wins
// in the last-wins ordering) but most callers should warn about it.
func (c Config) HasClusterSyllableConflict() bool {
	hasCluster := false
	hasSyllable := false
	for _, name := range c.Order {
		if name == "cluster" {
			hasCluster = true
		}
		if name == "syllable" {
			hasSyllable = true
		}
	}
	return hasCluster && hasSyllable
}
