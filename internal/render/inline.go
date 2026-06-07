package render

import (
	"strconv"
	"strings"

	"bionicreader/internal/config"
)

// RenderWord writes word to b. When skip is false and boldLen > 0,
// the first boldLen runes are rendered as bold (or with reduced opacity in html)
// and the remainder as normal text. The rendering depends on rp.Target.
func RenderWord(b *strings.Builder, word string, boldLen int, skip bool, rp config.RenderParams) {
	if skip || boldLen <= 0 {
		writeRaw(b, word, rp.Target)
		return
	}

	runes := []rune(word)
	if boldLen > len(runes) {
		boldLen = len(runes)
	}
	head := string(runes[:boldLen])
	tail := string(runes[boldLen:])

	switch rp.Target {
	case "md":
		b.WriteString("**")
		b.WriteString(head)
		b.WriteString("**")
		b.WriteString(tail)
	case "ansi":
		b.WriteString("\x1b[1m")
		b.WriteString(head)
		b.WriteString("\x1b[22m")
		b.WriteString(tail)
	case "html":
		if rp.Opacity < 1 || rp.RestOpacity < 1 {
			writeSpan(b, head, rp.Opacity)
			writeSpan(b, tail, rp.RestOpacity)
		} else {
			b.WriteString("<b>")
			b.WriteString(htmlEscape(head))
			b.WriteString("</b>")
			b.WriteString(htmlEscape(tail))
		}
	default: // "txt"
		b.WriteString(word)
	}
}

// RenderTokens is a convenience function that writes a single token from
// a tokenize.Handler callback. If isWord is true and skip is false and
// boldLen > 0, it delegates to RenderWord. Otherwise it writes the token
// text as-is (html-escaped for html target).
func RenderTokens(sb *strings.Builder, text string, isWord bool, skip bool, boldLen int, wordIndex int, rp config.RenderParams) {
	if isWord && !skip && boldLen > 0 {
		RenderWord(sb, text, boldLen, false, rp)
	} else {
		writeRaw(sb, text, rp.Target)
	}
}

// writeRaw writes s to b, html-escaping when target is "html".
func writeRaw(b *strings.Builder, s string, target string) {
	if target == "html" {
		b.WriteString(htmlEscape(s))
	} else {
		b.WriteString(s)
	}
}

// writeSpan writes s wrapped in a span with the given inline opacity.
func writeSpan(b *strings.Builder, s string, opacity float64) {
	b.WriteString(`<span style="opacity:`)
	b.WriteString(strconv.FormatFloat(opacity, 'f', -1, 64))
	b.WriteString(`">`)
	b.WriteString(htmlEscape(s))
	b.WriteString(`</span>`)
}

// htmlEscape escapes &, <, > for safe HTML inclusion.
func htmlEscape(s string) string {
	var buf strings.Builder
	buf.Grow(len(s))
	for _, r := range s {
		switch r {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		default:
			buf.WriteRune(r)
		}
	}
	return buf.String()
}
