package core

import (
	"testing"

	"bionicreader/internal/config"
)

func TestProcessText(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
		Render: config.RenderParams{
			Mode:   "inline",
			Target: "md",
		},
	}
	result, err := ProcessText("hello world", cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := "**hel**lo **wor**ld"
	if result != want {
		t.Errorf("ProcessText() = %q, want %q", result, want)
	}
}

func TestTransform_txt(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
		Render: config.RenderParams{
			Mode:   "inline",
			Target: "md",
		},
	}
	result, err := Transform("hello world", "txt", cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := "**hel**lo **wor**ld"
	if result != want {
		t.Errorf("Transform(txt) = %q, want %q", result, want)
	}
}

func TestProcessText_Empty(t *testing.T) {
	cfg := config.Config{
		Order:  []string{"fixation"},
		Params: config.RuleParams{Fixation: config.FixationParams{Point: 1}},
		Render: config.RenderParams{Mode: "inline", Target: "md"},
	}
	result, err := ProcessText("", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if result != "" {
		t.Errorf("ProcessText(empty) = %q, want empty string", result)
	}
}

func TestTransform_UnknownExt(t *testing.T) {
	cfg := config.Config{
		Order: []string{"fixation"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 1},
		},
		Render: config.RenderParams{
			Mode:   "inline",
			Target: "md",
		},
	}
	result, err := Transform("hello world", "unknown", cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Unknown extension falls back to the txt adapter.
	want := "**hel**lo **wor**ld"
	if result != want {
		t.Errorf("Transform(unknown) = %q, want %q", result, want)
	}
}
