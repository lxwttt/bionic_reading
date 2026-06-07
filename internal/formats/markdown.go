package formats

import (
	"regexp"
	"sort"
	"strings"

	"bionicreader/internal/config"
)

func init() {
	Register("markdown", func(_ config.Config) Adapter {
		return mdAdapter{}
	})
}

// mdAdapter implements Adapter for Markdown content.
// It uses a line-level state machine to classify content into regions:
// structural elements (fences, headings, tables, code, URLs) are marked
// non-processable, while prose text is marked processable for bionic
// reading transformation.
type mdAdapter struct{}

// Parse splits Markdown content into Regions preserving structural elements.
func (mdAdapter) Parse(content string) []Region {
	return parseMarkdown(content)
}

// Render reassembles Regions back into the original Markdown format.
func (mdAdapter) Render(regs []Region) string {
	var b strings.Builder
	// Pre-allocate approximate capacity.
	total := 0
	for _, r := range regs {
		total += len(r.Text)
	}
	b.Grow(total)
	for _, r := range regs {
		b.WriteString(r.Text)
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// Regex patterns (compiled once at package level, P3 from the design plan)
// ---------------------------------------------------------------------------

var (
	// ATX heading: # through ###### followed by a space.
	reATX = regexp.MustCompile(`^#{1,6}\s`)

	// Fence open/close: ``` or ~~~ optionally followed by info string.
	reFenceOpen   = regexp.MustCompile("^`{3,}(?:\\S.*)?$")
	reFenceClose  = regexp.MustCompile("^`{3,}$")
	reTildeFence  = regexp.MustCompile("^~{3,}(?:\\S.*)?$")

	// Setext underline: === or --- (at least 3 chars).
	reSetext = regexp.MustCompile(`^={3,}$|^-{3,}$`)

	// Table separator: contains | and ---.
	reTableSep = regexp.MustCompile(`\|.*---+.*\|`)

	// Blockquote: > optionally followed by a space.
	reBlockquote = regexp.MustCompile(`^>( ?|$)`)
)

// Inline regex patterns for prose line processing.
var (
	// Code span: backtick-delimited inline code (shortest match).
	reCodeSpan = regexp.MustCompile("`(?:[^`\n]+|(?:``[^`\n]*``))`")

	// Link: [text](url) — capture text (group 1) and url (group 2).
	reLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)]*)\)`)

	// Image: ![alt](url) — capture alt (group 1) and url (group 2).
	reImage = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]*)\)`)

	// Autolink: <http...> or <https...>.
	reAutolink = regexp.MustCompile(`<https?://[^>\s]+>`)

	// Bare URL: http:// or https:// not preceded by quotes or parens.
	reBareURL = regexp.MustCompile(`(?:^|[(\s])https?://[^\s<>"'\]\)]+`)
)

// ---------------------------------------------------------------------------
// Main parser
// ---------------------------------------------------------------------------

func parseMarkdown(content string) []Region {
	// Preserve line endings by splitting with \n kept on each line.
	// SplitAfter keeps the delimiter; trailing text without \n is the final chunk.
	// For \r\n, the \r stays attached to the text portion.
	lines := splitLines(content)

	var regs []Region

	type parseState struct {
		inFence   bool
		fenceChar string // first char of fence delimiter (` or ~)
	}

	state := parseState{}

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		// -- Fenced code blocks ------------------------------------------------
		if state.inFence {
			if isFenceCloseLine(line, state.fenceChar) {
				state.inFence = false
				state.fenceChar = ""
			}
			regs = append(regs, Region{Text: line, Processable: false})
			continue
		}

		if isFenceOpenLine(line) {
			state.inFence = true
			if strings.HasPrefix(line, "`") {
				state.fenceChar = "`"
			} else {
				state.fenceChar = "~"
			}
			regs = append(regs, Region{Text: line, Processable: false})
			continue
		}

		// -- Indented code (4+ spaces) -----------------------------------------
		if isIndentedCode(line) {
			regs = append(regs, Region{Text: line, Processable: false})
			continue
		}

		// -- ATX heading -------------------------------------------------------
		if reATX.MatchString(stripLineEnding(line)) {
			regs = append(regs, Region{Text: line, Processable: false})
			continue
		}

		// -- Table (lookahead for separator) -----------------------------------
		if i+1 < len(lines) && isTableRow(line) && isTableSep(lines[i+1]) {
			// Consume all consecutive table rows.
			for i < len(lines) && looksLikeTableRow(lines[i]) {
				regs = append(regs, Region{Text: lines[i], Processable: false})
				i++
			}
			i-- // loop increments
			continue
		}

		// -- Blockquote --------------------------------------------------------
		if isBlockquoteLine(line) {
			regs = append(regs, parseBlockquoteLine(line)...)
			continue
		}

		// -- List item ---------------------------------------------------------
		if isListItemLine(line) {
			regs = append(regs, parseListItemLine(line)...)
			continue
		}

		// -- Blank line --------------------------------------------------------
		if isBlankLine(line) {
			regs = append(regs, Region{Text: line, Processable: false})
			continue
		}

		// -- Setext heading (lookahead) ----------------------------------------
		if i+1 < len(lines) && isSetextLine(lines[i+1]) {
			// The current prose line and the setext underline form a heading.
			headingRegs := processInline(line)
			for j := range headingRegs {
				headingRegs[j].Processable = false
			}
			regs = append(regs, headingRegs...)
			regs = append(regs, Region{Text: lines[i+1], Processable: false})
			i++
			continue
		}

		// -- Prose line (with inline protection) -------------------------------
		regs = append(regs, processInline(line)...)
	}

	return regs
}

// ---------------------------------------------------------------------------
// Line classification helpers
// ---------------------------------------------------------------------------

// splitLines splits content by \n, keeping the delimiter attached to each line.
// This preserves line endings for round-trip fidelity.
func splitLines(content string) []string {
	// Simple split, then reattach newlines.
	raw := strings.Split(content, "\n")
	result := make([]string, 0, len(raw))
	for i, s := range raw {
		if i < len(raw)-1 {
			result = append(result, s+"\n")
		} else {
			result = append(result, s)
		}
	}
	return result
}

// stripLineEnding removes trailing \n and \r from a line for pattern matching.
func stripLineEnding(s string) string {
	// Strip \r\n or \n from end.
	if len(s) >= 2 && s[len(s)-2] == '\r' && s[len(s)-1] == '\n' {
		return s[:len(s)-2]
	}
	if len(s) >= 1 && s[len(s)-1] == '\n' {
		return s[:len(s)-1]
	}
	return s
}

// textOnly returns the line without its trailing line ending.
func textOnly(line string) string {
	trimmed := strings.TrimRight(line, "\r\n")
	return trimmed
}

func isFenceOpenLine(line string) bool {
	text := stripLineEnding(line)
	return reFenceOpen.MatchString(text) || reTildeFence.MatchString(text)
}

func isFenceCloseLine(line string, fenceChar string) bool {
	text := stripLineEnding(line)
	if fenceChar == "`" {
		return reFenceClose.MatchString(text)
	}
	return reTildeFence.MatchString(text)
}

func isIndentedCode(line string) bool {
	text := textOnly(line)
	if text == "" {
		return false
	}
	// Check if starts with 4+ spaces.
	spaces := 0
	for _, ch := range text {
		if ch == ' ' {
			spaces++
		} else {
			break
		}
	}
	return spaces >= 4
}

func isTableRow(line string) bool {
	text := textOnly(line)
	return strings.Count(text, "|") >= 1
}

func isTableSep(line string) bool {
	text := stripLineEnding(line)
	return reTableSep.MatchString(text)
}

func looksLikeTableRow(line string) bool {
	return strings.Count(stripLineEnding(line), "|") >= 1
}

func isBlockquoteLine(line string) bool {
	return reBlockquote.MatchString(stripLineEnding(line))
}

func isListItemLine(line string) bool {
	// Match: optional spaces, then -, *, +, or digit+.) then space.
	text := stripLineEnding(line)
	if text == "" {
		return false
	}
	// Trim leading spaces.
	trimmed := strings.TrimLeft(text, " \t")
	if trimmed == "" {
		return false
	}
	// Check for -, *, +
	if trimmed[0] == '-' || trimmed[0] == '*' || trimmed[0] == '+' {
		if len(trimmed) > 1 && (trimmed[1] == ' ' || trimmed[1] == '\t') {
			return true
		}
		return false
	}
	// Check for digit+.) or digit+.)
	digits := 0
	for _, ch := range trimmed {
		if ch >= '0' && ch <= '9' {
			digits++
		} else {
			break
		}
	}
	if digits > 0 && len(trimmed) > digits {
		suf := trimmed[digits]
		if (suf == '.' || suf == ')') && len(trimmed) > digits+1 {
			next := trimmed[digits+1]
			if next == ' ' || next == '\t' {
				return true
			}
		}
	}
	return false
}

func isSetextLine(line string) bool {
	text := stripLineEnding(line)
	return reSetext.MatchString(text)
}

func isBlankLine(line string) bool {
	return strings.TrimRight(line, "\r\n\t ") == ""
}

// ---------------------------------------------------------------------------
// Block-level structure parsers
// ---------------------------------------------------------------------------

// parseBlockquoteLine splits "> text" into the > prefix (protected) and
// the remainder as processable prose with inline protection.
func parseBlockquoteLine(line string) []Region {
	eol := trailingLineEnding(line)
	text := textOnly(line)

	// Find the > and optional space.
	idx := 0
	for idx < len(text) && text[idx] == '>' {
		idx++
	}
	// Capture >... prefix up to and including the space after the last >.
	prefix := text[:idx]
	rest := text[idx:]
	if len(rest) > 0 && rest[0] == ' ' {
		prefix += " "
		rest = rest[1:]
	}

	var regs []Region
	regs = append(regs, Region{Text: prefix, Processable: false})

	// Attach EOL to the content so it lands on the last region.
	content := rest + eol
	if content != "" {
		inlineRegs := processInline(content)
		regs = append(regs, inlineRegs...)
	}
	if len(regs) == 1 && prefix == "" && rest == "" {
		// Edge case: line is just ">\n" — keep EOL on the prefix.
		regs[0].Text = prefix + eol
	}

	return regs
}

// parseListItemLine splits "- content" into the marker (protected) and
// the remainder as processable prose with inline protection.
func parseListItemLine(line string) []Region {
	eol := trailingLineEnding(line)
	text := textOnly(line)

	// Find where the marker ends: after whitespace prefix, marker, and
	// the space following the marker.
	markerEnd := 0
	// Leading whitespace.
	for markerEnd < len(text) && (text[markerEnd] == ' ' || text[markerEnd] == '\t') {
		markerEnd++
	}
	// Marker itself (-, *, +, or digit+.)).
	rest := text[markerEnd:]
	if rest == "" {
		return []Region{{Text: line, Processable: false}}
	}

	// Find end of marker.
	mEnd := markerEnd
	if rest[0] == '-' || rest[0] == '*' || rest[0] == '+' {
		mEnd = markerEnd + 1
	} else {
		for mEnd < len(text) {
			ch := text[mEnd]
			if ch >= '0' && ch <= '9' {
				mEnd++
			} else if ch == '.' || ch == ')' {
				mEnd++
				break
			} else {
				break
			}
		}
	}

	// Include the space/tab after the marker.
	contentStart := mEnd
	for contentStart < len(text) && (text[contentStart] == ' ' || text[contentStart] == '\t') {
		contentStart++
	}

	prefix := text[:contentStart]
	content := text[contentStart:]

	var regs []Region
	regs = append(regs, Region{Text: prefix, Processable: false})

	// Attach EOL to content so it lands on the last region.
	contentWithEOL := content + eol
	if contentWithEOL != "" {
		inlineRegs := processInline(contentWithEOL)
		regs = append(regs, inlineRegs...)
	}
	return regs
}

// trailingLineEnding returns the \n or \r\n suffix of line, if any.
func trailingLineEnding(line string) string {
	if len(line) >= 2 && line[len(line)-2] == '\r' && line[len(line)-1] == '\n' {
		return "\r\n"
	}
	if len(line) >= 1 && line[len(line)-1] == '\n' {
		return "\n"
	}
	return ""
}

// ---------------------------------------------------------------------------
// Inline processing for prose lines
// ---------------------------------------------------------------------------

// A span represents a range [start, end) in a string.
type span struct{ start, end int }

// processInline splits a prose text string into Regions, marking code spans,
// URLs, and other inline syntax as non-processable while leaving the
// surrounding text processable.
func processInline(line string) []Region {

	var protected []span

	// 1. Code spans (processed first to avoid matching inside them).
	for _, m := range reCodeSpan.FindAllStringIndex(line, -1) {
		protected = append(protected, span{m[0], m[1]})
	}

	// 2. Image URLs: ![alt](url) — protect the (url) part.
	for _, m := range reImage.FindAllStringSubmatchIndex(line, -1) {
		// Full match: [m[0], m[1]]
		// Group 1 (alt): [m[2], m[3]]
		// Group 2 (url): [m[4], m[5]]
		if m[4] >= 0 && m[5] >= 0 {
			protected = append(protected, span{m[4], m[5]})
		}
	}

	// 3. Link URLs: [text](url) — protect the (url) part.
	for _, m := range reLink.FindAllStringSubmatchIndex(line, -1) {
		if m[4] >= 0 && m[5] >= 0 {
			protected = append(protected, span{m[4], m[5]})
		}
	}

	// 4. Autolinks: <url> — protected.
	for _, m := range reAutolink.FindAllStringIndex(line, -1) {
		protected = append(protected, span{m[0], m[1]})
	}

	// 5. Bare URLs: http://... — protected.
	for _, m := range reBareURL.FindAllStringSubmatchIndex(line, -1) {
		// Group 1 captures the preceding character if any; full match is the
		// URL (possibly with leading char). Use start of actual URL match.
		// Full match position: [m[0], m[1]].
		if m[1] > m[0] {
			protected = append(protected, span{m[0], m[1]})
		}
	}

	// Sort by start position and merge overlapping spans.
	sort.Slice(protected, func(i, j int) bool {
		return protected[i].start < protected[j].start
	})
	protected = mergeOverlapping(protected)

	// Build regions from gaps and protected spans.
	var regs []Region
	cursor := 0
	for _, s := range protected {
		if cursor < s.start {
			regs = append(regs, Region{Text: line[cursor:s.start], Processable: true})
		}
		regs = append(regs, Region{Text: line[s.start:s.end], Processable: false})
		cursor = s.end
	}
	if cursor < len(line) {
		regs = append(regs, Region{Text: line[cursor:], Processable: true})
	}

	return regs
}

// mergeOverlapping merges spans that overlap or are adjacent.
func mergeOverlapping(spans []span) []span {
	if len(spans) <= 1 {
		return spans
	}
	merged := make([]span, 0, len(spans))
	current := spans[0]
	for _, s := range spans[1:] {
		if s.start <= current.end {
			// Overlapping or adjacent — extend.
			if s.end > current.end {
				current.end = s.end
			}
		} else {
			merged = append(merged, current)
			current = s
		}
	}
	merged = append(merged, current)
	return merged
}
