package rules

import "bionicreader/internal/config"

// State is the mutable working state for a single word in the pipeline.
// Rules modify it in-place to avoid per-word allocation.
type State struct {
	Word       string // original word form (case preserved; memo key)
	BoldLen    int    // number of runes to bold from the front (final result)
	Len        int    // length of the word in runes
	IsStopword bool
	FreqExempt bool // set by stopwords rule to prevent frequency from applying
}

// Rule is a single pluggable rule. Apply modifies State in-place.
type Rule interface {
	Name() string
	DependsOnIndex() bool // true only for saccade; splits memo in the pipeline
	Apply(s *State, p config.RuleParams)
}

// Factory constructs a Rule from its parameters.
type Factory func(config.RuleParams) Rule

var registry = map[string]Factory{}

// Register registers a rule factory under the given name.
// Panics on duplicate registration.
func Register(name string, f Factory) {
	if _, ok := registry[name]; ok {
		panic("rules: duplicate register " + name)
	}
	registry[name] = f
}

// Build constructs a Rule by name. Returns false if the name is unknown.
func Build(name string, p config.RuleParams) (Rule, bool) {
	f, ok := registry[name]
	if !ok {
		return nil, false
	}
	return f(p), true
}

// Known reports whether a rule name is registered.
func Known(name string) bool {
	_, ok := registry[name]
	return ok
}

// Names returns all registered rule names in unspecified order.
func Names() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	return names
}
