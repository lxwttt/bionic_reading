package render

import (
	"strings"
	"testing"

	"bionicreader/internal/config"
)

func TestWrapHTML_ContainsDocType(t *testing.T) {
	result := WrapHTML("hello", config.RenderParams{}, "test")

	if !strings.HasPrefix(result, "<!DOCTYPE html>") {
		t.Errorf("expected DOCTYPE declaration at the start, got:\n%s", result)
	}
}

func TestWrapHTML_ContainsCharsetMeta(t *testing.T) {
	result := WrapHTML("hello", config.RenderParams{}, "test")

	if !strings.Contains(result, `<meta charset="utf-8">`) {
		t.Errorf("expected charset meta tag, got:\n%s", result)
	}
}

func TestWrapHTML_ContainsStyleBlock(t *testing.T) {
	result := WrapHTML("hello", config.RenderParams{}, "test")

	if !strings.Contains(result, "<style>") {
		t.Errorf("expected style block, got:\n%s", result)
	}
}

func TestWrapHTML_ContainsClosingHtmlTag(t *testing.T) {
	result := WrapHTML("hello", config.RenderParams{}, "test")

	if !strings.HasSuffix(strings.TrimSpace(result), "</html>") {
		t.Errorf("expected closing html tag, got:\n%s", result)
	}
}

func TestWrapMarkdown_PrependsTitleAsH1(t *testing.T) {
	body := "Some content here."
	result := WrapMarkdown(body, "My Title")

	expected := "# My Title\n\nSome content here."
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestWrapMarkdown_EmptyTitleReturnsBody(t *testing.T) {
	body := "Just the body."
	result := WrapMarkdown(body, "")

	if result != body {
		t.Errorf("expected %q, got %q", body, result)
	}
}
