// Package core implements the bionic reading transformation pipeline.
package core

import (
	"strings"

	"bionicreader/internal/config"
	"bionicreader/internal/formats"
	"bionicreader/internal/pipeline"
	"bionicreader/internal/render"
	"bionicreader/internal/tokenize"
)

// Transform applies bionic reading rules to content in the given format
// (identified by file extension ext). It parses content into regions using
// the format adapter, processes each processable region through the pipeline,
// and reassembles the result. When cfg.Render.Mode is "document" the output
// is wrapped in a document shell (HTML or Markdown); txt is left unchanged.
func Transform(content string, ext string, cfg config.Config) (string, error) {
	adapter := formats.ByExt(ext, cfg)
	regions := adapter.Parse(content)

	p, err := pipeline.New(cfg)
	if err != nil {
		return "", err
	}

	for i, r := range regions {
		if !r.Processable {
			continue
		}

		var b strings.Builder
		b.Grow(len(r.Text))

		wordIdx := 0
		tokenize.Tokenize(r.Text, func(text string, isWord bool, _ int) {
			if isWord {
				boldLen := p.BoldLenOf(text)
				skip := p.ShouldSkip(wordIdx)
				render.RenderWord(&b, text, boldLen, skip, cfg.Render)
				wordIdx++
			} else {
				// Preserve non-word text (whitespace, punctuation) as-is.
				b.WriteString(text)
			}
		})

		regions[i].Text = b.String()
	}

	result := adapter.Render(regions)

	if cfg.Render.Mode == "document" {
		switch cfg.Render.Target {
		case "html":
			result = render.WrapHTML(result, cfg.Render, "")
		case "md":
			result = render.WrapMarkdown(result, "")
		}
	}

	return result, nil
}

// ProcessText is a convenience function that transforms plain text using
// the bionic reading pipeline. It is equivalent to calling Transform with
// the "txt" extension.
func ProcessText(text string, cfg config.Config) (string, error) {
	return Transform(text, "txt", cfg)
}
