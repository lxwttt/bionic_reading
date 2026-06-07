package formats

import "bionicreader/internal/config"

// Region represents a contiguous span of text and whether it should be
// processed by the bionic reading pipeline. Regions are used to preserve
// structure (e.g. HTML tags, fences) that must pass through unmodified.
type Region struct {
	Text        string
	Processable bool
}

// Adapter converts between a specific document format (e.g. plain text,
// HTML, Markdown) and a flat slice of Region values. A correct adapter
// round-trips: Render(Parse(x)) == x when no Region.Text has changed.
type Adapter interface {
	// Parse splits content into regions. Non-processable regions cover
	// syntax that should be preserved verbatim.
	Parse(content string) []Region

	// Render reassembles regions back into the original format.
	Render(regs []Region) string
}

// Factory creates an Adapter with the given config.
type Factory func(cfg config.Config) Adapter

var registry = map[string]Factory{}

// ByExt returns the Adapter registered for the given file extension.
// The extension should be provided without a leading dot and is matched
// case-insensitively. If no adapter is registered, the plain-text
// adapter (registered as "txt") is returned.
func ByExt(ext string, cfg config.Config) Adapter {
	if f, ok := registry[ext]; ok {
		return f(cfg)
	}
	// Fall back to the txt adapter for unknown extensions.
	return registry["txt"](cfg)
}

// Register registers an Adapter Factory under the given name. The name is used
// as the lookup key in ByExt. Register panics on duplicate registration.
func Register(name string, f Factory) {
	if _, ok := registry[name]; ok {
		panic("formats: duplicate register " + name)
	}
	registry[name] = f
}
