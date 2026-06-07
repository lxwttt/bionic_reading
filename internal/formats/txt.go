package formats

import "bionicreader/internal/config"

func init() {
	Register("txt", func(_ config.Config) Adapter { return &txtAdapter{} })
}

// txtAdapter is the default plain-text adapter — everything is one
// processable region.
type txtAdapter struct{}

func (txtAdapter) Parse(content string) []Region {
	return []Region{{Text: content, Processable: true}}
}

func (txtAdapter) Render(regs []Region) string {
	return regs[0].Text
}
