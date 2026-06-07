package batch

import (
	"os"
	"path/filepath"
	"testing"

	"bionicreader/internal/config"
)

// ---------------------------------------------------------------------------
// Discover
// ---------------------------------------------------------------------------

func TestDiscover_SingleFile(t *testing.T) {
	dir := t.TempDir()
	txtFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(txtFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{txtFile}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0].InPath != txtFile {
		t.Errorf("expected InPath %q, got %q", txtFile, jobs[0].InPath)
	}
	// OutPath should end with .bionic.txt
	if filepath.Base(jobs[0].OutPath) != "test.bionic.txt" {
		t.Errorf("expected OutPath to end with test.bionic.txt, got %q", jobs[0].OutPath)
	}
}

func TestDiscover_SingleFileBinaryExcluded(t *testing.T) {
	dir := t.TempDir()
	exeFile := filepath.Join(dir, "app.exe")
	if err := os.WriteFile(exeFile, []byte{0x4D, 0x5A}, 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{exeFile}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs for binary .exe file, got %d", len(jobs))
	}
}

func TestDiscover_DirectoryRecursive(t *testing.T) {
	root := t.TempDir()
	// Create files at root level.
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	// Create a nested subdirectory with a txt file.
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "c.txt"), []byte("c"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{root}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs (all .txt files recursive), got %d", len(jobs))
	}
	// Verify all three files are found (by base name).
	names := make(map[string]bool)
	for _, j := range jobs {
		names[filepath.Base(j.InPath)] = true
	}
	for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
		if !names[n] {
			t.Errorf("missing file %q in results", n)
		}
	}
}

func TestDiscover_DirectoryRecursiveWithOnlyFilteredExtension(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.md"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "c.txt"), []byte("c"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true, Include: "*.txt"}
	jobs, err := Discover([]string{root}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs (a.txt, sub/c.txt), got %d", len(jobs))
	}
	for _, j := range jobs {
		if filepath.Ext(j.InPath) != ".txt" {
			t.Errorf("expected .txt extension, got %q", j.InPath)
		}
	}
}

func TestDiscover_NonRecursive(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "c.txt"), []byte("c"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: false}
	jobs, err := Discover([]string{root}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs (top level only), got %d", len(jobs))
	}
	for _, j := range jobs {
		if filepath.Dir(j.InPath) != root {
			t.Errorf("expected file in root dir only, got %q", j.InPath)
		}
	}
}

func TestDiscover_IncludeFilter(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.md"), []byte("c"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true, Include: "*.md"}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs matching *.md, got %d", len(jobs))
	}
	for _, j := range jobs {
		if filepath.Ext(j.InPath) != ".md" {
			t.Errorf("expected .md file, got %q", j.InPath)
		}
	}
}

func TestDiscover_IncludeFilterNoMatch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true, Include: "*.md"}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatalf("expected 0 jobs (no .md files), got %d", len(jobs))
	}
}

func TestDiscover_BinaryExcluded(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.exe"), []byte{0x4D, 0x5A}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "image.png"), []byte("PNG"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job (binary excluded), got %d", len(jobs))
	}
	if filepath.Base(jobs[0].InPath) != "doc.txt" {
		t.Errorf("expected doc.txt, got %q", jobs[0].InPath)
	}
}

func TestDiscover_EmptyInputs(t *testing.T) {
	opts := Options{Recursive: true}
	jobs, err := Discover([]string{}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs from empty inputs, got %d", len(jobs))
	}
}

func TestDiscover_MultiplePathsMixed(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.md")
	if err := os.WriteFile(f1, []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}

	// Pass the directory and an individual file.
	opts := Options{Recursive: false}
	jobs, err := Discover([]string{dir, f1}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs (deduplicated), got %d", len(jobs))
	}
}

func TestDiscover_ExePathIncludedAsFileInput(t *testing.T) {
	// Even when a binary file is passed directly as an input path
	// (not via directory walk), it should be excluded.
	dir := t.TempDir()
	exeFile := filepath.Join(dir, "tool.exe")
	if err := os.WriteFile(exeFile, []byte{0x4D, 0x5A}, 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{exeFile}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs for direct binary path, got %d", len(jobs))
	}
}

func TestDiscover_SortedOutput(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "z.txt"), []byte("z"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "m.txt"), []byte("m"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}
	for i := 1; i < len(jobs); i++ {
		if jobs[i].InPath < jobs[i-1].InPath {
			t.Errorf("jobs not sorted: %s < %s", jobs[i].InPath, jobs[i-1].InPath)
		}
	}
}

func TestDiscover_UppercaseExtension(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file.TXT"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
}

func TestDiscover_EmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	opts := Options{Recursive: true}
	jobs, err := Discover([]string{dir}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs from empty directory, got %d", len(jobs))
	}
}

// ---------------------------------------------------------------------------
// OutPath
// ---------------------------------------------------------------------------

func TestOutPath_Default(t *testing.T) {
	got := OutPath("in.txt", "", "txt")
	want := "in.bionic.txt"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"txt\") = %q, want %q", "in.txt", got, want)
	}
}

func TestOutPath_WithOutDir(t *testing.T) {
	got := OutPath("in.txt", "out", "txt")
	want := filepath.FromSlash("out/in.txt")
	if got != want {
		t.Errorf("OutPath(%q, \"out\", \"txt\") = %q, want %q", "in.txt", got, want)
	}
}

func TestOutPath_WithExt(t *testing.T) {
	got := OutPath("in.txt", "", "html")
	want := "in.bionic.html"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"html\") = %q, want %q", "in.txt", got, want)
	}
}

func TestOutPath_DeepPath(t *testing.T) {
	got := OutPath("subdir/in.txt", "out", "txt")
	want := filepath.FromSlash("out/subdir/in.txt")
	if got != want {
		t.Errorf("OutPath(%q, \"out\", \"txt\") = %q, want %q", "subdir/in.txt", got, want)
	}
}

func TestOutPath_NestedDirPreserved(t *testing.T) {
	got := OutPath("a/b/c.txt", "", "md")
	want := filepath.FromSlash("a/b/c.bionic.md")
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"md\") = %q, want %q", "a/b/c.txt", got, want)
	}
}

func TestOutPath_NonEmptyToPreservesDirStructure(t *testing.T) {
	got := OutPath("a/b/c.txt", "myout", "html")
	want := filepath.FromSlash("myout/a/b/c.txt")
	if got != want {
		t.Errorf("OutPath(%q, \"myout\", \"html\") = %q, want %q", "a/b/c.txt", got, want)
	}
}

func TestOutPath_NoExtension(t *testing.T) {
	got := OutPath("README", "", "txt")
	want := "README.bionic.txt"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"txt\") = %q, want %q", "README", got, want)
	}
}

func TestOutPath_EmptyToKeepsOriginalExtension(t *testing.T) {
	got := OutPath("notes.txt", "", "")
	want := "notes.bionic.txt"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"\") = %q, want %q", "notes.txt", got, want)
	}
}

func TestOutPath_DoubleExtension(t *testing.T) {
	got := OutPath("archive.tar.gz", "", "bz2")
	want := "archive.tar.bionic.bz2"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \"bz2\") = %q, want %q", "archive.tar.gz", got, want)
	}
}

func TestOutPath_ToWithLeadingDot(t *testing.T) {
	got := OutPath("in.txt", "", ".html")
	want := "in.bionic.html"
	if got != want {
		t.Errorf("OutPath(%q, \"\", \".html\") = %q, want %q", "in.txt", got, want)
	}
}

// ---------------------------------------------------------------------------
// Run
// ---------------------------------------------------------------------------

func TestRun_Simple(t *testing.T) {
	dir := t.TempDir()
	in1 := filepath.Join(dir, "a.txt")
	in2 := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(in1, []byte("hello world"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in2, []byte("the cat sat"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}
	jobs := []Job{
		{InPath: in1, OutPath: filepath.Join(dir, "a.bionic.txt")},
		{InPath: in2, OutPath: filepath.Join(dir, "b.bionic.txt")},
	}

	summary := Run(jobs, opts)
	if summary.OK != 2 {
		t.Errorf("expected OK=2, got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0, got %d", summary.Fail)
	}

	// Verify output files created and have content.
	for _, j := range jobs {
		data, err := os.ReadFile(j.OutPath)
		if err != nil {
			t.Errorf("output file %s not created: %v", j.OutPath, err)
			continue
		}
		if len(data) == 0 {
			t.Errorf("output file %s is empty", j.OutPath)
		}
	}
}

func TestRun_ForceOverwrites(t *testing.T) {
	dir := t.TempDir()
	inFile := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inFile, []byte("new content"), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(dir, "input.bionic.txt")
	if err := os.WriteFile(outFile, []byte("old content"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}
	jobs := []Job{{InPath: inFile, OutPath: outFile}}

	summary := Run(jobs, opts)
	if summary.OK != 1 {
		t.Errorf("expected OK=1 (force overwrite), got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0, got %d", summary.Fail)
	}

	// Verify output was overwritten: should now have input content.
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new content" {
		t.Errorf("output not overwritten: got %q, want %q", string(data), "new content")
	}
}

func TestRun_SkipsWhenOutputExists(t *testing.T) {
	dir := t.TempDir()
	inFile := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inFile, []byte("new content"), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(dir, "input.bionic.txt")
	if err := os.WriteFile(outFile, []byte("existing output"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 1, Force: false, BOM: false, Cfg: cfg}
	jobs := []Job{{InPath: inFile, OutPath: outFile}}

	summary := Run(jobs, opts)
	if summary.OK != 0 {
		t.Errorf("expected OK=0 (skipped existing), got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0 (skipped, not failed), got %d", summary.Fail)
	}

	// Verify output file was NOT overwritten.
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing output" {
		t.Errorf("output was overwritten: got %q, want %q", string(data), "existing output")
	}
}

func TestRun_ForceVsSkipRoundTrip(t *testing.T) {
	dir := t.TempDir()
	inFile := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inFile, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(dir, "input.bionic.txt")

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}
	jobs := []Job{{InPath: inFile, OutPath: outFile}}

	// First run (force=true) — creates output.
	summary1 := Run(jobs, Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg})
	if summary1.OK != 1 {
		t.Fatalf("first run: expected OK=1, got %d", summary1.OK)
	}

	// Update input content.
	if err := os.WriteFile(inFile, []byte("modified"), 0644); err != nil {
		t.Fatal(err)
	}

	// Second run without force — should skip.
	summary2 := Run(jobs, Options{Jobs: 1, Force: false, BOM: false, Cfg: cfg})
	if summary2.OK != 0 {
		t.Errorf("skip run: expected OK=0, got %d", summary2.OK)
	}
	data, _ := os.ReadFile(outFile)
	if string(data) != "original" {
		t.Errorf("skip run should not modify output: got %q, want %q", string(data), "original")
	}

	// Third run with force — should overwrite.
	summary3 := Run(jobs, Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg})
	if summary3.OK != 1 {
		t.Errorf("force run: expected OK=1, got %d", summary3.OK)
	}
	data, _ = os.ReadFile(outFile)
	if string(data) != "modified" {
		t.Errorf("force run should overwrite output: got %q, want %q", string(data), "modified")
	}
}

func TestRun_EmptyJobs(t *testing.T) {
	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	summary := Run([]Job{}, Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg})
	if summary.OK != 0 {
		t.Errorf("expected OK=0 for empty jobs, got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0 for empty jobs, got %d", summary.Fail)
	}
}

func TestRun_NonExistentInput(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "nonexistent.bionic.txt")

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}
	jobs := []Job{{InPath: filepath.Join(dir, "missing.txt"), OutPath: outFile}}

	summary := Run(jobs, opts)
	if summary.OK != 0 {
		t.Errorf("expected OK=0 for missing input, got %d", summary.OK)
	}
	if summary.Fail != 1 {
		t.Errorf("expected Fail=1 for missing input, got %d", summary.Fail)
	}
}

func TestRun_DefaultWorkerCount(t *testing.T) {
	// Verify that Jobs=0 defaults to runtime.NumCPU and does not panic.
	dir := t.TempDir()
	inFile := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 0, Force: true, BOM: false, Cfg: cfg}
	jobs := []Job{{InPath: inFile, OutPath: filepath.Join(dir, "input.bionic.txt")}}

	summary := Run(jobs, opts)
	if summary.OK != 1 {
		t.Errorf("expected OK=1, got %d", summary.OK)
	}
}

func TestRun_MultipleWorkers(t *testing.T) {
	dir := t.TempDir()
	var jobs []Job
	for i := 0; i < 10; i++ {
		name := string(rune('a' + i)) + ".txt"
		inPath := filepath.Join(dir, name)
		if err := os.WriteFile(inPath, []byte("file "+name), 0644); err != nil {
			t.Fatal(err)
		}
		outPath := filepath.Join(dir, name[:1]+".bionic.txt")
		jobs = append(jobs, Job{InPath: inPath, OutPath: outPath})
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	opts := Options{Jobs: 4, Force: true, BOM: false, Cfg: cfg}
	summary := Run(jobs, opts)
	if summary.OK != 10 {
		t.Errorf("expected OK=10, got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0, got %d", summary.Fail)
	}

	// Verify all output files exist.
	for _, j := range jobs {
		if _, err := os.Stat(j.OutPath); os.IsNotExist(err) {
			t.Errorf("output file %s missing", j.OutPath)
		}
	}
}

func TestRun_WithOutDir(t *testing.T) {
	dir := t.TempDir()
	inFile := filepath.Join(dir, "a", "b", "input.txt")
	if err := os.MkdirAll(filepath.Dir(inFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inFile, []byte("nested content"), 0644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(dir, "out")
	expectedOut := filepath.Join(outDir, "a", "b", "input.txt")

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	jobs := []Job{{InPath: inFile, OutPath: expectedOut}}
	opts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}
	summary := Run(jobs, opts)

	if summary.OK != 1 {
		t.Errorf("expected OK=1, got %d", summary.OK)
	}
	if _, err := os.Stat(expectedOut); os.IsNotExist(err) {
		t.Errorf("output file %s not created", expectedOut)
	}
}

func TestRun_PartialFailure(t *testing.T) {
	dir := t.TempDir()

	// One valid file.
	goodFile := filepath.Join(dir, "good.txt")
	if err := os.WriteFile(goodFile, []byte("good"), 0644); err != nil {
		t.Fatal(err)
	}
	goodOut := filepath.Join(dir, "good.bionic.txt")

	// One missing file.
	badOut := filepath.Join(dir, "bad.bionic.txt")

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}

	jobs := []Job{
		{InPath: goodFile, OutPath: goodOut},
		{InPath: filepath.Join(dir, "nonexistent.txt"), OutPath: badOut},
	}

	opts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}
	summary := Run(jobs, opts)

	if summary.OK != 1 {
		t.Errorf("expected OK=1, got %d", summary.OK)
	}
	if summary.Fail != 1 {
		t.Errorf("expected Fail=1, got %d", summary.Fail)
	}
}

// ---------------------------------------------------------------------------
// Integration: Discover + Run end-to-end
// ---------------------------------------------------------------------------

func TestDiscoverAndRun_Integration(t *testing.T) {
	root := t.TempDir()

	// Create a file structure.
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("file a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("file b"), 0644); err != nil {
		t.Fatal(err)
	}
	// Binary file that should be excluded.
	if err := os.WriteFile(filepath.Join(root, "img.png"), []byte("PNG"), 0644); err != nil {
		t.Fatal(err)
	}
	// File that should be filtered out.
	if err := os.WriteFile(filepath.Join(root, "doc.md"), []byte("# doc"), 0644); err != nil {
		t.Fatal(err)
	}

	// Discover only .txt files, non-recursive.
	discoverOpts := Options{
		Recursive: false,
		Include:   "*.txt",
		To:        "txt",
	}
	jobs, err := Discover([]string{root}, discoverOpts)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 discovered jobs, got %d", len(jobs))
	}

	cfg := config.Config{
		Order:  []string{},
		Params: config.RuleParams{},
		Render: config.RenderParams{Mode: "inline", Target: "txt"},
	}
	runOpts := Options{Jobs: 1, Force: true, BOM: false, Cfg: cfg}

	summary := Run(jobs, runOpts)
	if summary.OK != 2 {
		t.Errorf("expected OK=2, got %d", summary.OK)
	}
	if summary.Fail != 0 {
		t.Errorf("expected Fail=0, got %d", summary.Fail)
	}

	// Verify output files.
	expected := []string{
		filepath.Join(root, "a.bionic.txt"),
		filepath.Join(root, "b.bionic.txt"),
	}
	for _, outPath := range expected {
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Errorf("missing output %s: %v", outPath, err)
			continue
		}
		if len(data) == 0 {
			t.Errorf("output %s is empty", outPath)
		}
	}
}
