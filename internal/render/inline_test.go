package render

import (
	"strings"
	"testing"

	"bionicreader/internal/config"
)

func TestRenderWord_md(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "md"}
	RenderWord(&b, "hello", 3, false, rp)
	want := "**hel**lo"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(md) = %q, want %q", got, want)
	}
}

func TestRenderWord_html(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "html", Opacity: 1, RestOpacity: 1}
	RenderWord(&b, "hello", 3, false, rp)
	want := "<b>hel</b>lo"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(html) = %q, want %q", got, want)
	}
}

func TestRenderWord_ansi(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "ansi"}
	RenderWord(&b, "hello", 3, false, rp)
	want := "\x1b[1mhel\x1b[22mlo"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(ansi) = %q, want %q", got, want)
	}
}

func TestRenderWord_htmlOpacity(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "html", Opacity: 0.8, RestOpacity: 0.55}
	RenderWord(&b, "hello", 3, false, rp)
	want := `<span style="opacity:0.8">hel</span><span style="opacity:0.55">lo</span>`
	if got := b.String(); got != want {
		t.Errorf("RenderWord(html with opacity) = %q, want %q", got, want)
	}
}

func TestRenderWord_txt(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "txt"}
	RenderWord(&b, "hello", 3, false, rp)
	want := "hello"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(txt) = %q, want %q", got, want)
	}
}

func TestRenderWord_skip(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "md"}
	RenderWord(&b, "hello", 3, true, rp)
	want := "hello"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(skip=true) = %q, want %q", got, want)
	}
}

func TestRenderWord_boldLenZero(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "md"}
	RenderWord(&b, "hello", 0, false, rp)
	want := "hello"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(boldLen=0) = %q, want %q", got, want)
	}
}

func TestRenderWord_htmlEscaping(t *testing.T) {
	var b strings.Builder
	rp := config.RenderParams{Target: "html", Opacity: 1, RestOpacity: 1}
	RenderWord(&b, "a<>&b", 1, false, rp)
	want := "<b>a</b>&lt;&gt;&amp;b"
	if got := b.String(); got != want {
		t.Errorf("RenderWord(html escaping) = %q, want %q", got, want)
	}
}
