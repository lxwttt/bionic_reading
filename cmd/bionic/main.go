// Command bionic is the CLI entry point for the bionic reading converter.
// It uses the standard flag package and supports file, inline, and stdin input.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"bionicreader/internal/batch"
	"bionicreader/internal/config"
	"bionicreader/internal/encoding"
	"bionicreader/internal/formats"
	"bionicreader/internal/pipeline"
	"bionicreader/internal/render"
	"bionicreader/internal/tokenize"
)

// multiFlag is a repeatable flag value (for -rule and -no-rule).
type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

// extMap maps file extensions and short format names to format-adapter keys.
var extMap = map[string]string{
	"txt":       "txt",
	"md":        "markdown",
	"markdown":  "markdown",
	"html":      "html",
	"htm":       "html",
}

func main() {
	exitCode := 0

	// Locate "--" separator in os.Args.  Everything after "--" is inline text;
	// only arguments before it are passed to flag parsing.  We scan os.Args
	// ourselves because the flag package consumes "--" when it appears as the
	// first non-flag argument.
	var inlineText string
	var flagArgs []string
	sepIdx := -1
	for i, a := range os.Args[1:] {
		if a == "--" {
			sepIdx = i + 1
			break
		}
	}
	if sepIdx >= 0 {
		inlineText = strings.Join(os.Args[sepIdx+1:], " ")
		flagArgs = os.Args[1:sepIdx]
	} else {
		flagArgs = os.Args[1:]
	}

	// Flags.
	fPreset := flag.String("preset", "standard", "preset name: minimal, standard, full, html-rich")
	fOrder := flag.String("order", "", "comma-separated rule order (overrides preset)")
	fFixation := flag.Int("fixation", 0, "fixation point (1-5; 0 = use preset)")
	fSaccade := flag.Float64("saccade", -1, "saccade skip amount (0-1; -1 = use preset)")
	fOpacity := flag.Float64("opacity", -1, "bold segment opacity (0-1; -1 = use preset)")
	fRestOp := flag.Float64("rest-opacity", -1, "rest segment opacity (0-1; -1 = use preset)")
	fSelect := flag.String("select", "", `selection mode: "auto" or "marker"`)
	fMode := flag.String("mode", "", `render mode: "inline" or "document"`)
	fTo := flag.String("to", "", `output format: "md", "html", "ansi", "txt"`)
	fAs := flag.String("as", "", `force input format: "txt", "markdown", "html"`)
	fOutDir := flag.String("out-dir", "", "output directory for batch processing")
	fInclude := flag.String("include", "*.txt,*.md,*.markdown,*.html,*.htm", "comma-separated input glob filters")
	fRecursive := flag.Bool("r", false, "recurse into subdirectories")
	fForce := flag.Bool("force", false, "overwrite existing output files")
	fJobs := flag.Int("jobs", runtime.NumCPU(), "concurrent workers")
	fBOM := flag.Bool("bom", false, "preserve BOM in output")
	fOut := flag.String("o", "", "single output file")
	fHelp := flag.Bool("h", false, "print help and exit")

	var fRule, fNoRule multiFlag
	flag.Var(&fRule, "rule", "add rule (name or name=val, repeatable)")
	flag.Var(&fNoRule, "no-rule", "remove rule (repeatable)")

	flag.Usage = printHelp

	if err := flag.CommandLine.Parse(flagArgs); err != nil {
		os.Exit(1)
	}
	if *fHelp {
		flag.Usage()
		return
	}

	// Which flags were explicitly set by the user?
	visited := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { visited[f.Name] = true })

	// Build config overrides.
	ov := config.Overrides{
		Order:       *fOrder,
		RemoveRules: []string(fNoRule),
	}

	// -rule flags: add names to the rule order; name=val also sets the
	// corresponding parameter when the dedicated flag was not given.
	for _, r := range fRule {
		name, rest, hasVal := strings.Cut(r, "=")
		if name == "" {
			continue
		}
		ov.AddRules = append(ov.AddRules, name)

		if !hasVal {
			continue
		}
		if !visited["fixation"] && name == "fixation" {
			if v, err := strconv.Atoi(rest); err == nil && v >= 1 && v <= 5 {
				ov.Fixation = v
			}
		}
		if !visited["saccade"] && name == "saccade" {
			if v, err := strconv.ParseFloat(rest, 64); err == nil && v >= 0 && v <= 1 {
				ov.Saccade = v
			}
		}
	}

	// Explicitly-set dedicated flags override -rule values.
	if visited["fixation"] {
		ov.Fixation = *fFixation
	}
	if visited["saccade"] {
		ov.Saccade = *fSaccade
	}
	if visited["opacity"] {
		ov.Opacity = *fOpacity
	}
	if visited["rest-opacity"] {
		ov.RestOpacity = *fRestOp
	}
	if visited["select"] {
		ov.Select = *fSelect
	}
	if visited["mode"] {
		ov.Mode = *fMode
	}
	if visited["to"] {
		ov.Target = *fTo
	}

	cfg, err := config.Resolve(*fPreset, ov)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bionic: %v\n", err)
		os.Exit(1)
	}

	p, err := pipeline.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bionic: %v\n", err)
		os.Exit(1)
	}

	// Input resolution.
	// Priority: 1) inline text after "--", 2) positional arguments (files),
	//           3) stdin pipe.
	positional := flag.Args()

	switch {
	case inlineText != "":
		// 1. Inline text (single input).
		fmtName := inputFormat("", *fAs)
		result := transformText(inlineText, cfg, p, fmtName)
		writeOutput(result, *fOut, *fBOM, encoding.NoBOM)

	case len(positional) > 0:
		// 2. Files / directories.
		batchOpts := batch.Options{
			OutDir:    *fOutDir,
			Recursive: *fRecursive,
			Include:   includeGlobForBatch(*fInclude),
			Force:     *fForce,
			To:        cfg.Render.Target,
			Cfg:       cfg,
			Jobs:      *fJobs,
			BOM:       *fBOM,
		}

		jobs, err := batch.Discover(positional, batchOpts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bionic: %v\n", err)
			os.Exit(1)
		}
		jobs = applyIncludeFilter(jobs, *fInclude)
		if len(jobs) == 0 {
			fmt.Fprintln(os.Stderr, "bionic: no matching input files")
			os.Exit(1)
		}

		if len(jobs) == 1 {
			// Single file -- process inline, honour -o.
			data, err := os.ReadFile(jobs[0].InPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "bionic: %v\n", err)
				os.Exit(1)
			}
			text, bom := encoding.Decode(data)
			fmtName := inputFormat(jobs[0].InPath, *fAs)
			result := transformText(text, cfg, p, fmtName)
			writeOutput(result, *fOut, *fBOM, bom)
		} else {
			// Multiple files -- batch mode.  -o is incompatible.
			if *fOut != "" {
				fmt.Fprintln(os.Stderr, "bionic: cannot use -o with multiple inputs")
				os.Exit(1)
			}
			summary := batch.Run(jobs, batchOpts)
			fmt.Fprintf(os.Stderr, "bionic: %d ok, %d failed\n", summary.OK, summary.Fail)
			if summary.Fail > 0 {
				exitCode = 1
			}
		}

	default:
		// 3. Stdin (pipe or redirect).
		fi, err := os.Stdin.Stat()
		if err != nil || (fi.Mode()&os.ModeCharDevice) != 0 {
			fmt.Fprintln(os.Stderr, "bionic: no input (use -h for help)")
			os.Exit(1)
		}

		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bionic: read stdin: %v\n", err)
			os.Exit(1)
		}

		detectNonASCII(data)

		text, bom := encoding.Decode(data)
		fmtName := inputFormat("", *fAs)
		result := transformText(text, cfg, p, fmtName)
		writeOutput(result, *fOut, *fBOM, bom)
	}

	os.Exit(exitCode)
}

// inputFormat returns the format-adapter name to use for the given input.
// The -as flag takes priority.  For file paths the extension is mapped;
// unrecognised extensions and empty paths default to "txt".
func inputFormat(path, as string) string {
	if as != "" {
		if f, ok := extMap[as]; ok {
			return f
		}
		return as
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if f, ok := extMap[ext]; ok {
		return f
	}
	return "txt"
}

// includeGlobForBatch returns the Include value to pass to batch.Discover.
// For a single glob pattern it returns it as-is; for comma-separated lists
// it returns "" so batch.Discover skips filtering (we handle it ourselves).
func includeGlobForBatch(pattern string) string {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return ""
	}
	if strings.Contains(pattern, ",") {
		return "" // multi-pattern: batch.Discover's single-glob regex won't work
	}
	return pattern
}

// applyIncludeFilter filters jobs against a comma-separated list of glob
// patterns using filepath.Match.  When pattern is empty every job passes.
func applyIncludeFilter(jobs []batch.Job, pattern string) []batch.Job {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return jobs
	}
	parts := strings.Split(pattern, ",")
	globs := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			globs = append(globs, p)
		}
	}
	if len(globs) == 0 {
		return jobs
	}
	if len(globs) == 1 {
		// Single glob -- let batch.Discover handle it.  We should only
		// reach here when batch already handled it, so return as-is.
		return jobs
	}
	filtered := make([]batch.Job, 0, len(jobs))
	for _, job := range jobs {
		base := filepath.Base(job.InPath)
		for _, g := range globs {
			if ok, _ := filepath.Match(g, base); ok {
				filtered = append(filtered, job)
				break
			}
		}
	}
	return filtered
}

// transformText applies the bionic reading pipeline to every processable
// region of text after parsing it with the selected format adapter.
func transformText(text string, cfg config.Config, p *pipeline.Pipeline, formatName string) string {
	adapter := formats.ByExt(formatName, cfg)
	regs := adapter.Parse(text)

	for i, reg := range regs {
		if !reg.Processable {
			continue
		}
		regs[i].Text = processProse(reg.Text, cfg, p)
	}

	return adapter.Render(regs)
}

// processProse tokenises a block of plain prose and applies the bionic
// pipeline (fixation, stopwords, cluster, saccade, etc.) word by word.
func processProse(text string, cfg config.Config, p *pipeline.Pipeline) string {
	var sb strings.Builder
	wordIdx := 0
	tokenize.Tokenize(text, func(seg string, isWord bool, _ int) {
		if isWord {
			boldLen := p.BoldLenOf(seg)
			skip := p.ShouldSkip(wordIdx)
			render.RenderTokens(&sb, seg, true, skip, boldLen, wordIdx, cfg.Render)
			wordIdx++
		} else {
			render.RenderTokens(&sb, seg, false, false, 0, 0, cfg.Render)
		}
	})
	return sb.String()
}

// writeOutput writes result to the -o file or to stdout.
func writeOutput(result, outPath string, keepBOM bool, bom encoding.BOM) {
	out := encoding.Encode(result, keepBOM, bom)
	if outPath != "" {
		if err := os.WriteFile(outPath, out, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "bionic: write %s: %v\n", outPath, err)
			os.Exit(1)
		}
		return
	}
	os.Stdout.Write(out)
}

// detectNonASCII scans data for bytes with the high bit set and prints a
// PowerShell UTF-8 encoding suggestion when found.
func detectNonASCII(data []byte) {
	for _, b := range data {
		if b > 127 {
			fmt.Fprintf(os.Stderr, "bionic: non-ASCII content detected on stdin.\n")
			fmt.Fprintf(os.Stderr, "bionic: if garbled, set PowerShell UTF-8 encoding:\n")
			fmt.Fprintf(os.Stderr, "bionic:   [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()\n")
			fmt.Fprintf(os.Stderr, "bionic:   $PSDefaultParameterValues['*:Encoding'] = 'utf8'\n")
			return
		}
	}
}

// printHelp writes the full usage message, including PowerShell examples.
func printHelp() {
	o := flag.CommandLine.Output()
	fmt.Fprintf(o, `Usage: bionic [flags] [files...] [-- inline text]

Apply bionic reading transformations to text files.

Flags:
`)
	flag.PrintDefaults()
	fmt.Fprintf(o, `
Input sources (tried in order):
  1. Inline text after "--"       bionic -- "Hello world"
  2. File or directory paths      bionic -r -out-dir out/ src/
  3. Piped stdin                  Get-Content file.txt | bionic

PowerShell examples:

  # Process a single file, print to terminal
  bionic -preset full -to ansi input.txt

  # Process inline text
  bionic -- "Hello, world! This is bionic reading."

  # Process a single file and save to output
  bionic -o output.md input.md

  # Batch process a directory recursively
  bionic -r -out-dir out/ input/

  # Batch with custom rules
  bionic -preset full -rule fixation=4 -no-rule frequency -r -out-dir out/ input/

  # Pipe content through bionic
  Get-Content input.txt | bionic -to ansi

  # Set UTF-8 encoding in PowerShell before piping non-ASCII text
  [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()
  $PSDefaultParameterValues['*:Encoding'] = 'utf8'

Build: go build -o bin/bionic.exe ./cmd/bionic
`)
}