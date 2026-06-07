// Package batch discovers files and processes them through the bionic reading
// pipeline in batch mode. It handles file discovery (recursive/non-recursive,
// extension filters, binary exclusion), output path computation, and
// batch execution with force/skip semantics.
package batch

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"bionicreader/internal/config"
	"bionicreader/internal/core"
	"bionicreader/internal/encoding"
)

// Job represents a single file to process.
type Job struct {
	InPath  string
	OutPath string
}

// Summary holds the result counts from a batch run.
type Summary struct {
	OK   int
	Fail int
}

// Options controls batch discovery and processing behaviour.
type Options struct {
	OutDir    string        // output directory prefix (optional)
	Recursive bool          // recurse into subdirectories during discovery
	Include   string        // glob-style extension filter, e.g. "*.md"
	Force     bool          // overwrite existing output files
	To        string        // output format extension: "txt", "md", "html", "ansi"
	Cfg       config.Config // pipeline configuration
	Jobs      int           // concurrent workers (0 = runtime.NumCPU)
	BOM       bool          // preserve byte-order mark in output files
}

// binaryExts lists extensions that are unconditionally skipped.
var binaryExts = map[string]bool{
	"exe":  true,
	"dll":  true,
	"png":  true,
	"jpg":  true,
	"jpeg": true,
	"pdf":  true,
	"zip":  true,
}

// Discover walks the given paths and returns a sorted, deduplicated list of
// processing jobs. Directories are walked according to opts.Recursive. Binary
// extensions and the optional Include filter are applied.
func Discover(paths []string, opts Options) ([]Job, error) {
	seen := map[string]Job{}

	// Compile include pattern to regular expression.
	var includeRE *regexp.Regexp
	if opts.Include != "" {
		reStr := "^" + regexp.QuoteMeta(opts.Include) + "$"
		reStr = strings.ReplaceAll(reStr, `\*`, ".*")
		var err error
		includeRE, err = regexp.Compile(reStr)
		if err != nil {
			return nil, fmt.Errorf("batch: invalid include pattern %q: %w", opts.Include, err)
		}
	}

	addFile := func(path string) {
		ext := strings.ToLower(filepath.Ext(path))
		if len(ext) > 0 {
			ext = ext[1:] // strip leading dot
		}

		// Skip known binary extensions.
		if binaryExts[ext] {
			return
		}

		// Filter by include glob when provided.
		if includeRE != nil {
			base := filepath.Base(path)
			if !includeRE.MatchString(base) {
				return
			}
		}

		outPath := OutPath(path, opts.OutDir, opts.To)
		seen[path] = Job{InPath: path, OutPath: outPath}
	}

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("batch: stat %s: %w", p, err)
		}

		if !info.IsDir() {
			addFile(p)
			continue
		}

		// Directory – walk its contents.
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if !opts.Recursive && path != p {
					return fs.SkipDir
				}
				return nil
			}
			addFile(path)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("batch: walk %s: %w", p, err)
		}
	}

	// Deduplicate and sort by InPath.
	jobs := make([]Job, 0, len(seen))
	for _, j := range seen {
		jobs = append(jobs, j)
	}
	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].InPath < jobs[j].InPath
	})
	return jobs, nil
}

// OutPath computes the output path for a transformed file.
//
// When outDir is empty, ".bionic." is inserted before the original extension,
// and if to is non-empty its extension replaces the original:
//
//	OutPath("in.txt", "", "txt")  -> "in.bionic.txt"
//	OutPath("in.txt", "", "html") -> "in.bionic.html"
//
// When outDir is non-empty, the relative inPath is placed under outDir with
// no filename transformation:
//
//	OutPath("in.txt", "out", "txt")        -> "out/in.txt"
//	OutPath("sub/in.txt", "out", "txt")    -> "out/sub/in.txt"
//
// Absolute paths with a non-empty outDir use only the base name (the
// absolute directory structure cannot be mirrored under a relative outDir).
func OutPath(inPath string, outDir string, to string) string {
	if outDir != "" {
		if filepath.IsAbs(inPath) {
			return filepath.Join(outDir, filepath.Base(inPath))
		}
		return filepath.Join(outDir, inPath)
	}

	dir, file := filepath.Split(inPath)
	ext := filepath.Ext(file)
	name := file[:len(file)-len(ext)]

	outExt := strings.TrimPrefix(to, ".")
	if outExt == "" {
		outExt = strings.TrimPrefix(ext, ".")
	}

	outBase := name + ".bionic." + outExt
	return filepath.Join(dir, outBase)
}

// Run processes all jobs concurrently. Each file is decoded from its original
// encoding, transformed through the bionic reading pipeline, encoded back,
// and written to its output path.
func Run(jobs []Job, opts Options) Summary {
	nWorkers := opts.Jobs
	if nWorkers <= 0 {
		nWorkers = runtime.NumCPU()
	}

	cfg := opts.Cfg
	if cfg.Order == nil {
		cfg = defaultConfig()
	}

	jobCh := make(chan Job, len(jobs))
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var summary Summary

	for i := 0; i < nWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				// Skip existing output unless Force — not counted in summary.
				if _, err := os.Stat(j.OutPath); err == nil && !opts.Force {
					continue
				}
				if processOne(j, cfg, opts) {
					mu.Lock()
					summary.OK++
					mu.Unlock()
				} else {
					mu.Lock()
					summary.Fail++
					mu.Unlock()
				}
			}
		}()
	}

	wg.Wait()
	return summary
}

// defaultConfig returns a sensible default pipeline configuration.
func defaultConfig() config.Config {
	return config.Config{
		Order: []string{"fixation", "saccade", "stopwords", "frequency"},
		Params: config.RuleParams{
			Fixation: config.FixationParams{Point: 3},
			Saccade:  config.SaccadeParams{Amount: 0.5},
		},
		Render: config.RenderParams{
			Mode:   "inline",
			Target: "txt",
		},
	}
}

// processOne handles a single job: read, decode, transform, encode, write.
// Returns true on success, false on failure (errors go to stderr).
func processOne(j Job, cfg config.Config, opts Options) bool {
	data, err := os.ReadFile(j.InPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "batch: read %s: %v\n", j.InPath, err)
		return false
	}

	text, bom := encoding.Decode(data)
	ext := strings.TrimPrefix(filepath.Ext(j.InPath), ".")
	result, err := core.Transform(text, ext, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "batch: transform %s: %v\n", j.InPath, err)
		return false
	}
	out := encoding.Encode(result, opts.BOM, bom)

	if err := os.MkdirAll(filepath.Dir(j.OutPath), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "batch: mkdir %s: %v\n", j.OutPath, err)
		return false
	}

	if err := os.WriteFile(j.OutPath, out, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "batch: write %s: %v\n", j.OutPath, err)
		return false
	}

	return true
}
