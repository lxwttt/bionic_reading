package formats

import (
	"strings"
	"unicode"

	"bionicreader/internal/config"
)

func init() {
	Register("html", func(_ config.Config) Adapter {
		return &htmlAdapter{selectMode: "auto"}
	})
}

// NewHTMLAdapter creates an HTML adapter that uses cfg.Select to determine
// which text regions are eligible for bionic processing.
func NewHTMLAdapter(cfg config.Config) Adapter {
	return &htmlAdapter{selectMode: cfg.Select}
}

type htmlAdapter struct {
	selectMode string
}

func (a *htmlAdapter) Parse(input string) []Region {
	p := &htmlParser{
		input:      input,
		selectMode: a.selectMode,
	}
	p.parse()
	return p.regions
}

func (a *htmlAdapter) Render(regs []Region) string {
	var b strings.Builder
	// Pre-allocate total length to avoid reallocation.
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
// State machine
// ---------------------------------------------------------------------------

type state int

const (
	stateText state = iota
	stateInTag
	stateComment
	stateRawText
)

// htmlParser is the character-by-character HTML state machine.
type htmlParser struct {
	input      string
	pos        int
	state      state
	rawTagName string // normalized tag name for raw-text mode (script|style)

	skipStack   []string // tag names whose content must not be processed
	bionicStack []string // tag names that carry data-bionic or class="bionic"
	bionicActive bool    // toggled by <!-- bionic:on --> / <!-- bionic:off -->
	selectMode  string   // "auto" | "marker"

	buf     strings.Builder // accumulated text for the current region
	regions []Region
}

// prose reports whether the current buffer, when flushed, should be marked as
// eligible for bionic processing.
func (p *htmlParser) prose() bool {
	// Only Text-state content can be processed.
	if p.state != stateText {
		return false
	}
	// Content inside skip elements (script, style, pre, code) is never processed.
	if len(p.skipStack) > 0 {
		return false
	}
	if p.selectMode == "auto" {
		return true
	}
	// Marker mode: only when inside a bionic fence or a data-bionic element.
	return p.bionicActive || len(p.bionicStack) > 0
}

// flush appends the current buffer to regions as a new Region.
func (p *htmlParser) flush() {
	if p.buf.Len() == 0 {
		return
	}
	p.regions = append(p.regions, Region{
		Text:      p.buf.String(),
		Processable: p.prose(),
	})
	p.buf.Reset()
}

func (p *htmlParser) parse() {
	for p.pos < len(p.input) {
		switch p.state {
		case stateText:
			p.parseText()
		case stateInTag:
			p.parseInTag()
		case stateComment:
			p.parseComment()
		case stateRawText:
			p.parseRawText()
		}
	}
	p.flush()
}

// --- Text state ------------------------------------------------------------

func (p *htmlParser) parseText() {
	n := len(p.input)
	for p.pos < n {
		ch := p.input[p.pos]
		switch {
		case ch == '<':
			p.flush()
			// Check for HTML comment <!--
			if p.pos+3 < n && p.input[p.pos+1] == '!' &&
				p.input[p.pos+2] == '-' && p.input[p.pos+3] == '-' {
				p.buf.WriteString("<!--")
				p.pos += 4
				p.state = stateComment
			} else {
				p.buf.WriteByte('<')
				p.pos++
				p.state = stateInTag
			}
			return

		case ch == '&':
			entity := p.consumeEntity()
			p.buf.WriteString(entity)
			p.pos += len(entity)

		default:
			p.buf.WriteByte(ch)
			p.pos++
		}
	}
}

// consumeEntity reads from the current & position forward until the closing ;
// and returns the entire entity text. If no valid entity end is found, returns
// just the leading &.
func (p *htmlParser) consumeEntity() string {
	start := p.pos
	pos := start + 1
	n := len(p.input)
	for pos < n {
		if p.input[pos] == ';' {
			return p.input[start : pos+1]
		}
		r := rune(p.input[pos])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '#' {
			break
		}
		pos++
	}
	return p.input[start:pos]
}

// --- In-tag state ----------------------------------------------------------

func (p *htmlParser) parseInTag() {
	n := len(p.input)
	for p.pos < n {
		ch := p.input[p.pos]
		switch {
		case ch == '>':
			p.buf.WriteByte('>')
			p.pos++
			// Process the completed tag (update stacks, possibly change state).
			p.handleTag()
			// Flush the tag region (always non-prose).
			p.flush()
			// Unless we transitioned to RawText, go back to Text.
			if p.state == stateInTag {
				p.state = stateText
			}
			return

		case ch == '"':
			p.buf.WriteByte('"')
			p.pos++
			for p.pos < n {
				if p.input[p.pos] == '"' {
					p.buf.WriteByte('"')
					p.pos++
					break
				}
				if p.input[p.pos] == '&' {
					entity := p.consumeEntity()
					p.buf.WriteString(entity)
					p.pos += len(entity)
				} else {
					p.buf.WriteByte(p.input[p.pos])
					p.pos++
				}
			}

		case ch == '\'':
			p.buf.WriteByte('\'')
			p.pos++
			for p.pos < n {
				if p.input[p.pos] == '\'' {
					p.buf.WriteByte('\'')
					p.pos++
					break
				}
				if p.input[p.pos] == '&' {
					entity := p.consumeEntity()
					p.buf.WriteString(entity)
					p.pos += len(entity)
				} else {
					p.buf.WriteByte(p.input[p.pos])
					p.pos++
				}
			}

		default:
			p.buf.WriteByte(ch)
			p.pos++
		}
	}
}

// handleTag inspects the tag that was just accumulated in buf, updates the
// parser stacks and state accordingly. It does NOT modify buf.
func (p *htmlParser) handleTag() {
	tagContent := p.buf.String()
	lower := strings.ToLower(tagContent)

	if len(lower) < 2 {
		return
	}

	switch {
	case strings.HasPrefix(lower, "</"):
		// Closing tag: </tagname ...>
		tagName := extractTagName(lower[2:])
		p.handleClosingTag(tagName)

	case lower[0] == '<' && lower[1] == '!':
		// <!DOCTYPE ...> or similar markup declaration. No-op.

	case lower[0] == '<' && lower[1] == '?':
		// <?xml ...?> processing instruction. No-op.

	default:
		// Opening tag: <tagname ...>
		tagName := extractTagName(lower[1:])
		isSelfClosing := strings.HasSuffix(strings.TrimRight(tagContent, " >"), "/")
		if !isSelfClosing && !voidElements[tagName] {
			p.handleOpeningTag(tagName, tagContent)
		}
	}
}

// extractTagName returns the tag name from a string like "script" or "div class=...".
func extractTagName(s string) string {
	s = strings.TrimSpace(s)
	for i, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '>' {
			return s[:i]
		}
	}
	return s
}

// voidElements are HTML elements that must not have end tags.
var voidElements = map[string]bool{
	"area":   true,
	"base":   true,
	"br":     true,
	"col":    true,
	"embed":  true,
	"hr":     true,
	"img":    true,
	"input":  true,
	"link":   true,
	"meta":   true,
	"param":  true,
	"source": true,
	"track":  true,
	"wbr":    true,
}

// rawTextElements are HTML elements whose content is raw text (no child HTML).
var rawTextElements = map[string]bool{
	"script": true,
	"style":  true,
}

// skipElements are HTML elements whose content should never be bionic-processed.
var skipElements = map[string]bool{
	"pre":  true,
	"code": true,
}

func (p *htmlParser) handleOpeningTag(tagName, fullTag string) {
	// Check if this element enters raw-text mode.
	if rawTextElements[tagName] {
		p.skipStack = append(p.skipStack, tagName)
		p.rawTagName = tagName
		p.state = stateRawText
		return
	}

	// Check if this element enters skip mode (content preserved as-is).
	if skipElements[tagName] {
		p.skipStack = append(p.skipStack, tagName)
	}

	// Check for bionic markers.
	if hasDataBionic(fullTag) || hasClassBionic(fullTag) {
		p.bionicStack = append(p.bionicStack, tagName)
	}
}

func (p *htmlParser) handleClosingTag(tagName string) {
	// Pop from skipStack if the top matches.
	if len(p.skipStack) > 0 && p.skipStack[len(p.skipStack)-1] == tagName {
		p.skipStack = p.skipStack[:len(p.skipStack)-1]
	}

	// Pop from bionicStack if the top matches.
	if len(p.bionicStack) > 0 && p.bionicStack[len(p.bionicStack)-1] == tagName {
		p.bionicStack = p.bionicStack[:len(p.bionicStack)-1]
	}
}

// hasDataBionic reports whether the tag contains a data-bionic attribute
// (with any value or value-less).
func hasDataBionic(fullTag string) bool {
	// Normalise to lower case.
	lower := strings.ToLower(fullTag)
	// Match data-bionic as a standalone attribute name.
	return strings.Contains(lower, "data-bionic")
}

// hasClassBionic reports whether the tag has class="bionic" or class='bionic'
// with "bionic" as one of the space-separated class tokens.
func hasClassBionic(fullTag string) bool {
	lower := strings.ToLower(fullTag)
	idx := strings.Index(lower, "class=")
	if idx < 0 {
		return false
	}
	valStart := idx + 6 // skip "class="
	if valStart >= len(lower) {
		return false
	}
	quote := lower[valStart]
	if quote != '"' && quote != '\'' {
		return false
	}
	valEnd := strings.IndexByte(lower[valStart+1:], quote)
	if valEnd < 0 {
		return false
	}
	classValue := lower[valStart+1 : valStart+1+valEnd]
	for _, cls := range strings.Fields(classValue) {
		if cls == "bionic" {
			return true
		}
	}
	return false
}

// --- Comment state ---------------------------------------------------------

func (p *htmlParser) parseComment() {
	n := len(p.input)
	idx := strings.Index(p.input[p.pos:], "-->")
	if idx >= 0 {
		commentContent := p.input[p.pos : p.pos+idx]
		p.handleCommentDirectives(commentContent)
		p.buf.WriteString(commentContent)
		p.buf.WriteString("-->")
		p.pos += idx + 3

		// Flush comment region as non-prose before leaving comment state.
		p.flush()
		p.state = stateText
	} else {
		// Unterminated comment — treat rest of input as comment content.
		p.buf.WriteString(p.input[p.pos:])
		p.pos = n
	}
}

// handleCommentDirectives checks for bionic:on / bionic:off markers.
func (p *htmlParser) handleCommentDirectives(content string) {
	lower := strings.ToLower(content)
	if strings.Contains(lower, "bionic:on") {
		p.bionicActive = true
	}
	if strings.Contains(lower, "bionic:off") {
		p.bionicActive = false
	}
}

// --- Raw-text state (script / style) ---------------------------------------

func (p *htmlParser) parseRawText() {
	n := len(p.input)
	closeLower := "</" + p.rawTagName

	idx := strings.Index(strings.ToLower(p.input[p.pos:]), closeLower)
	if idx >= 0 {
		// Everything up to the closing tag is raw text.
		if idx > 0 {
			p.buf.WriteString(p.input[p.pos : p.pos+idx])
			p.pos += idx
		}

		// Flush raw-text region (non-prose because state=RawText).
		p.flush()

		// Begin handling the closing tag in InTag state.
		p.buf.WriteByte('<')
		p.pos++
		p.state = stateInTag
	} else {
		// Rest of input is raw text.
		p.buf.WriteString(p.input[p.pos:])
		p.pos = n
	}
}
