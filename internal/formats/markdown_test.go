package formats

import (
	"os"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Round-trip verification
// ---------------------------------------------------------------------------

func TestMarkdown_RoundTrip_Sample(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	input := string(data)

	ad := mdAdapter{}
	regs := ad.Parse(input)
	got := ad.Render(regs)

	if got != input {
		t.Fatalf("round-trip failed:\n--- input:\n%s\n--- output:\n%s", input, got)
	}
}

func TestMarkdown_RoundTrip_Empty(t *testing.T) {
	ad := mdAdapter{}
	regs := ad.Parse("")
	got := ad.Render(regs)
	if got != "" {
		t.Errorf("empty round-trip: got %q", got)
	}
}

func TestMarkdown_RoundTrip_SimpleProse(t *testing.T) {
	input := "Hello, world! This is simple prose.\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)
	got := ad.Render(regs)
	if got != input {
		t.Errorf("simple prose round-trip: got %q, want %q", got, input)
	}
}

func TestMarkdown_RoundTrip_NoTrailingNewline(t *testing.T) {
	input := "Hello, world!"
	ad := mdAdapter{}
	regs := ad.Parse(input)
	got := ad.Render(regs)
	if got != input {
		t.Errorf("no trailing newline round-trip: got %q, want %q", got, input)
	}
}

// ---------------------------------------------------------------------------
// Structural element protection
// ---------------------------------------------------------------------------

func TestMarkdown_HeadingsProtected(t *testing.T) {
	input := "# Heading 1\n\n## Heading 2\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	// Find heading regions by text content.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "# Heading 1" || text == "## Heading 2" {
			if r.Processable {
				t.Errorf("heading %q should be protected (Processable=false), got Processable=true", text)
			}
		}
	}
}

func TestMarkdown_ATXHeadingProtected(t *testing.T) {
	input := "# Level 1\n## Level 2\n### Level 3\n#### Level 4\n##### Level 5\n###### Level 6\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	headings := []string{"# Level 1", "## Level 2", "### Level 3", "#### Level 4", "##### Level 5", "###### Level 6"}
	found := make(map[string]bool)
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		for _, h := range headings {
			if text == h {
				found[h] = true
				if r.Processable {
					t.Errorf("ATX heading %q should be Processable=false", h)
				}
			}
		}
	}
	for _, h := range headings {
		if !found[h] {
			t.Errorf("expected to find heading %q in parsed regions", h)
		}
	}
}

func TestMarkdown_FencedCodeProtected(t *testing.T) {
	input := "before\n```go\nfmt.Println(\"hello\")\n```\nafter\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	// The fence lines and content inside should be protected.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		switch text {
		case "```go", "```", `fmt.Println("hello")`:
			if r.Processable {
				t.Errorf("fenced code content %q should be Processable=false", text)
			}
		}
	}

	// "before" and "after" should be processable.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		switch text {
		case "before", "after":
			if !r.Processable {
				t.Errorf("prose %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_TildeFencedCodeProtected(t *testing.T) {
	input := "prose\n~~~\ncode block\n~~~\nend\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		switch text {
		case "~~~", "code block":
			if r.Processable {
				t.Errorf("tilde-fenced content %q should be Processable=false", text)
			}
		case "prose", "end":
			if !r.Processable {
				t.Errorf("prose %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_IndentedCodeProtected(t *testing.T) {
	input := "prose\n    indented code\nmore prose\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "    indented code" {
			if r.Processable {
				t.Errorf("indented code %q should be Processable=false", text)
			}
		}
		if text == "prose" || text == "more prose" {
			if !r.Processable {
				t.Errorf("prose %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_TableProtected(t *testing.T) {
	input := "prose\n| H1 | H2 |\n|---|----|\n| A | B  |\nend\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		// All lines containing | should be protected (table rows and separator).
		if strings.Contains(text, "|") {
			if r.Processable {
				t.Errorf("table content %q should be Processable=false", text)
			}
		}
	}
	// Verify prose around the table is processable.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "prose" || text == "end" {
			if !r.Processable {
				t.Errorf("prose around table %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_SetextHeadingProtected(t *testing.T) {
	input := "Heading text\n---\nmore prose\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "Heading text" || text == "---" {
			if r.Processable {
				t.Errorf("setext heading line %q should be Processable=false", text)
			}
		}
		if text == "more prose" {
			if !r.Processable {
				t.Errorf("prose after setext heading %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_SetextH2Protected(t *testing.T) {
	input := "A heading\n===\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "A heading" || text == "===" {
			if r.Processable {
				t.Errorf("setext heading %q should be Processable=false", text)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// List items
// ---------------------------------------------------------------------------

func TestMarkdown_ListItem(t *testing.T) {
	input := "- item one\n- item two\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	foundMarker := false
	foundContent := false
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "- " || text == "-" {
			foundMarker = true
			if r.Processable {
				t.Errorf("list marker %q should be Processable=false", text)
			}
		}
		if text == "item one" || text == "item two" {
			foundContent = true
			if !r.Processable {
				t.Errorf("list item content %q should be Processable=true", text)
			}
		}
	}
	if !foundMarker {
		t.Error("expected to find list markers")
	}
	if !foundContent {
		t.Error("expected to find list item content")
	}
}

func TestMarkdown_OrderedListItem(t *testing.T) {
	input := "1. first\n2. second\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "1. " || text == "2. " {
			if r.Processable {
				t.Errorf("ordered list marker %q should be Processable=false", text)
			}
		}
		if text == "first" || text == "second" {
			if !r.Processable {
				t.Errorf("ordered list content %q should be Processable=true", text)
			}
		}
	}
}

func TestMarkdown_NestedListItem(t *testing.T) {
	input := "- outer\n  - inner\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "  - " {
			if r.Processable {
				t.Errorf("nested list marker %q should be Processable=false", text)
			}
		}
		if text == "inner" || text == "outer" {
			if !r.Processable {
				t.Errorf("list content %q should be Processable=true", text)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Blockquotes
// ---------------------------------------------------------------------------

func TestMarkdown_Blockquote(t *testing.T) {
	input := "> quoted text\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "> " {
			if r.Processable {
				t.Errorf("blockquote prefix %q should be Processable=false", text)
			}
		}
		if text == "quoted text" {
			if !r.Processable {
				t.Errorf("blockquote content %q should be Processable=true", text)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Inline protection
// ---------------------------------------------------------------------------

func TestMarkdown_InlineCodeProtected(t *testing.T) {
	input := "text `code` more\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "`code`" {
			if r.Processable {
				t.Errorf("inline code %q should be Processable=false", text)
			}
		}
	}
}

func TestMarkdown_LinkURLProtected(t *testing.T) {
	input := "click [here](https://example.com) now\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	foundURL := false
	for _, r := range regs {
		if strings.Contains(r.Text, "https://example.com") {
			foundURL = true
			if r.Processable {
				t.Errorf("link URL should be Processable=false, got Processable=true in %q", r.Text)
			}
		}
	}
	if !foundURL {
		t.Error("expected to find link URL in parsed regions")
	}
}

func TestMarkdown_ImageURLProtected(t *testing.T) {
	input := "![alt](image.png)\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	foundURL := false
	for _, r := range regs {
		if strings.Contains(r.Text, "image.png") {
			foundURL = true
			if r.Processable {
				t.Errorf("image URL should be Processable=false, got Processable=true in %q", r.Text)
			}
		}
	}
	if !foundURL {
		t.Error("expected to find image URL in parsed regions")
	}
}

func TestMarkdown_LinkTextProcessable(t *testing.T) {
	input := "[click here](url)\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	// The URL "(url)" portion should be protected; display text should be
	// in a processable region (may be grouped with surrounding brackets).
	urlProtected := false
	displayProcessable := false
	for _, r := range regs {
		if strings.Contains(r.Text, "url") && !strings.Contains(r.Text, "(url)") {
			// This is the URL captured as a group — it should be protected.
			if r.Processable {
				t.Errorf("raw URL should be Processable=false, got true in %q", r.Text)
			}
			urlProtected = true
		} else if strings.Contains(r.Text, "click here") {
			if !r.Processable {
				t.Errorf("link display text region %q should be Processable=true", r.Text)
			}
			displayProcessable = true
		}
	}
	if !urlProtected {
		t.Error("expected to find protected URL from link")
	}
	if !displayProcessable {
		t.Error("expected to find processable display text from link")
	}
}

func TestMarkdown_AutolinkProtected(t *testing.T) {
	input := "see <https://example.com> for details\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		if strings.Contains(r.Text, "<https://example.com>") {
			if r.Processable {
				t.Errorf("autolink %q should be Processable=false", r.Text)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Full sample.md fixture tests
// ---------------------------------------------------------------------------

func TestMarkdown_SampleMD_ProseProcessable(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	// The first paragraph (line 3) should be processable.
	firstPara := "This is a paragraph with **bold** and *italic* text. The bionic reading algorithm should only process prose like this and leave markdown structure alone."
	found := false
	for _, r := range regs {
		if strings.Contains(r.Text, firstPara) {
			found = true
			if !r.Processable {
				t.Errorf("first paragraph should be Processable=true")
			}
		}
	}
	if !found {
		t.Error("expected to find first paragraph in parsed regions")
	}
}

func TestMarkdown_SampleMD_FenceProtected(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	// Lines inside the fenced code block should be protected.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if strings.Contains(text, "fmt.Println") || strings.Contains(text, "func main") {
			if r.Processable {
				t.Errorf("code fence content %q should be Processable=false", text)
			}
		}
	}
}

func TestMarkdown_SampleMD_TableProtected(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	// Table content should be protected.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if strings.HasPrefix(text, "|") && (strings.Contains(text, "Name") ||
			strings.Contains(text, "Alice") ||
			strings.Contains(text, "Bob")) {
			if r.Processable {
				t.Errorf("table row %q should be Processable=false", text)
			}
		}
	}
}

func TestMarkdown_SampleMD_ListItems(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	// "- " markers should be protected; list content should be processable.
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "- " || text == "-" {
			if r.Processable {
				t.Errorf("list marker %q should be Processable=false", text)
			}
		}
		if text == "List item with " {
			if !r.Processable {
				t.Errorf("list item content should be Processable=true")
			}
		}
	}
}

func TestMarkdown_SampleMD_Blockquote(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	foundPrefix := false
	foundContent := false
	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		if text == "> " {
			foundPrefix = true
			if r.Processable {
				t.Errorf("blockquote prefix should be Processable=false")
			}
		}
		if text == "Blockquote text should be processable but the " {
			foundContent = true
			if !r.Processable {
				t.Errorf("blockquote content should be Processable=true")
			}
		}
	}
	if !foundPrefix {
		t.Error("expected to find blockquote prefix '> '")
	}
	if !foundContent {
		t.Error("expected to find blockquote content")
	}
}

func TestMarkdown_SampleMD_InlineCodeProtected(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	for _, r := range regs {
		text := strings.TrimRight(r.Text, "\r\n")
		// The sample has `inline code` and `>` inside blockquote.
		if text == "`inline code`" || text == "`>`" {
			if r.Processable {
				t.Errorf("inline code %q should be Processable=false", text)
			}
		}
	}
}

func TestMarkdown_SampleMD_LinkURLProtected(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	foundURL := false
	for _, r := range regs {
		if strings.Contains(r.Text, "https://example.com/page") {
			foundURL = true
			if r.Processable {
				t.Errorf("link URL should be Processable=false")
			}
		}
	}
	if !foundURL {
		t.Error("expected to find link URL in parsed regions")
	}
}

func TestMarkdown_SampleMD_ImageURLProtected(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	ad := mdAdapter{}
	regs := ad.Parse(string(data))

	foundURL := false
	for _, r := range regs {
		if strings.Contains(r.Text, "img.png") {
			foundURL = true
			if r.Processable {
				t.Errorf("image URL should be Processable=false")
			}
		}
	}
	if !foundURL {
		t.Error("expected to find image URL in parsed regions")
	}
}

// ---------------------------------------------------------------------------
// Blank lines
// ---------------------------------------------------------------------------

func TestMarkdown_BlankLinesProtected(t *testing.T) {
	input := "\n\nhello\n\nworld\n\n"
	ad := mdAdapter{}
	regs := ad.Parse(input)

	for _, r := range regs {
		if strings.TrimRight(r.Text, "\r\n") == "" && r.Processable {
			t.Errorf("blank line should be Processable=false")
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// renderRegions is a test helper that concatenates region text for debugging.
func renderRegions(regs []Region) string {
	var b strings.Builder
	for _, r := range regs {
		b.WriteString(r.Text)
	}
	return b.String()
}
