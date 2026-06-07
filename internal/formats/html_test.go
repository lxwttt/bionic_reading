package formats

import (
	"os"
	"strings"
	"testing"

	"bionicreader/internal/config"
)

// hasProcessableRegionWithText reports whether any region with Processable == true
// contains the given substring.
func hasProcessableRegionWithText(regs []Region, substr string) bool {
	for _, r := range regs {
		if r.Processable && strings.Contains(r.Text, substr) {
			return true
		}
	}
	return false
}

func TestHTMLAdapter_AutoMode(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	input := string(data)

	adapter := NewHTMLAdapter(config.Config{Select: "auto"})
	regs := adapter.Parse(input)

	// Round-trip fidelity.
	if rendered := adapter.Render(regs); rendered != input {
		t.Fatalf("Render does not reproduce input.\ngot:  %q\nwant: %q",
			rendered[:min(len(rendered), 120)],
			input[:min(len(input), 120)])
	}

	// Paragraph text outside special elements should be processable.
	if !hasProcessableRegionWithText(regs,
		"This paragraph should be bionic-processed in auto mode.") {
		t.Error("paragraph text should be processable in auto mode")
	}

	// Script content must NOT be processable.
	if hasProcessableRegionWithText(regs,
		"this script content must not be bolded") {
		t.Error("script content must not be processable")
	}

	// Code content must NOT be processable.
	if hasProcessableRegionWithText(regs, "code content preserved") {
		t.Error("code content must not be processable")
	}

	// Link text (between <a> and </a>) should be processable.
	if !hasProcessableRegionWithText(regs, "link text to process") {
		t.Error("link text should be processable in auto mode")
	}

	// The href URL is part of a tag attribute and must never be processable.
	if hasProcessableRegionWithText(regs, "https://example.com/page?q=1") {
		t.Error("href URL (inside attribute) must not be processable")
	}
}

func TestHTMLAdapter_MarkerMode(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	input := string(data)

	adapter := NewHTMLAdapter(config.Config{Select: "marker"})
	regs := adapter.Parse(input)

	// Round-trip fidelity.
	if rendered := adapter.Render(regs); rendered != input {
		t.Fatalf("Render does not reproduce input.\ngot:  %q\nwant: %q",
			rendered[:min(len(rendered), 120)],
			input[:min(len(input), 120)])
	}

	// The first paragraph sits outside any data-bionic or class=bionic element
	// so it must NOT be processable in marker mode.
	if hasProcessableRegionWithText(regs,
		"This paragraph should be bionic-processed in auto mode.") {
		t.Error("paragraph outside bionic markers must not be processable in marker mode")
	}

	// Text inside <div data-bionic> should be processable.
	if !hasProcessableRegionWithText(regs,
		"This marked div should be processed in marker mode.") {
		t.Error("text inside data-bionic element should be processable in marker mode")
	}

	// Text inside <p class="bionic"> should be processable.
	if !hasProcessableRegionWithText(regs,
		"This bionic class paragraph too.") {
		t.Error("text inside class=bionic element should be processable in marker mode")
	}

	// Link text outside bionic markers must NOT be processable in marker mode.
	if hasProcessableRegionWithText(regs, "link text to process") {
		t.Error("link text outside bionic markers must not be processable in marker mode")
	}
}

func TestHTMLAdapter_EntitiesPreserved(t *testing.T) {
	input := `<p>AT&amp;T &amp; &lt;test&gt;</p>`

	adapter := NewHTMLAdapter(config.Config{Select: "auto"})
	regs := adapter.Parse(input)

	// Round-trip fidelity.
	if rendered := adapter.Render(regs); rendered != input {
		t.Fatalf("Render does not reproduce input.\ngot:  %q\nwant: %q", rendered, input)
	}

	// Entities appear as part of processable text (they are character content,
	// not markup).
	if !hasProcessableRegionWithText(regs, "&amp;") {
		t.Error("HTML entities in text content should be in processable regions")
	}
}

func TestHTMLAdapter_CommentFences(t *testing.T) {
	input := "<!-- bionic:on -->\n<p>this should be processed</p>\n<!-- bionic:off -->\n<p>this should not be processed</p>"

	adapter := NewHTMLAdapter(config.Config{Select: "marker"})
	regs := adapter.Parse(input)

	// Round-trip fidelity.
	if rendered := adapter.Render(regs); rendered != input {
		t.Fatalf("Render does not reproduce input.\ngot:  %q\nwant: %q", rendered, input)
	}

	// Text after bionic:on marker should be processable.
	if !hasProcessableRegionWithText(regs, "this should be processed") {
		t.Error("text after bionic:on should be processable in marker mode")
	}

	// Text after bionic:off marker should NOT be processable.
	if hasProcessableRegionWithText(regs, "this should not be processed") {
		t.Error("text after bionic:off must not be processable")
	}
}

func TestHTMLAdapter_Registered(t *testing.T) {
	adapter := ByExt("html", config.Config{Select: "auto"})
	if adapter == nil {
		t.Fatal("ByExt(\"html\") returned nil")
	}
	regs := adapter.Parse("<p>hello</p>")
	if len(regs) < 2 {
		t.Fatalf("expected at least 2 regions, got %d", len(regs))
	}
	if rendered := adapter.Render(regs); rendered != "<p>hello</p>" {
		t.Fatalf("round-trip failed: got %q", rendered)
	}
}
