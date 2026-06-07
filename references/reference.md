# bionic-reading — reference

Full flag list, advanced examples, and operational notes. Read this when the common examples in `SKILL.md` don't cover the flag or behavior you need. For selective/marker-based processing see `markers.md`.

## All flags

| Flag            | Description                                              |
|-----------------|----------------------------------------------------------|
| `-preset`       | Preset name: `minimal`, `standard`, `full`, `html-rich`  |
| `-order`        | Comma-separated rule order, overrides the preset's order |
| `-rule`         | Add or override a rule (`-rule fixation=4`, repeatable)  |
| `-no-rule`      | Remove a rule from the preset (repeatable)               |
| `-fixation`     | Fixation point 1-5 (higher = more characters bolded)     |
| `-saccade`      | Saccade skip amount 0-1 (periodically skips whole words) |
| `-opacity`      | Bold-segment opacity 0-1 (html target only)              |
| `-rest-opacity` | Non-bold-segment opacity 0-1 (html target only)          |
| `-mode`         | Render mode: `inline` or `document`                      |
| `-to`           | Output format: `md`, `html`, `ansi`, `txt`               |
| `-as`           | Force input format: `txt`, `markdown`, `html`            |
| `-select`       | Selection mode: `auto` (default) or `marker`             |
| `-o`            | Single output file                                       |
| `-out-dir`      | Output directory for batch processing                    |
| `-r`            | Recurse into subdirectories                              |
| `-include`      | Comma-separated input glob filters (e.g. `*.md`)         |
| `-force`        | Overwrite existing output files                          |
| `-jobs`         | Concurrent workers (default = CPU count)                 |
| `-bom`          | Preserve byte-order mark in output                       |

## Examples

### Choose fixation strength
Higher `-fixation` bolds more of each word. `-preset full -to ansi` is good for previewing aggressively:

```
./bin/bionic.exe -preset full -to ansi input.txt
```

### Markdown transform
The markdown adapter preserves structure automatically — only prose paragraphs, list-item bodies, and blockquote text are processed; headings, tables, and code fences pass through untouched.

```
./bin/bionic.exe -o processed.md article.md
```

### Document mode for the browser
Wraps the output in a complete HTML document (DOCTYPE, `<meta charset>`, basic CSS) so it opens directly in a browser:

```
./bin/bionic.exe -mode document -to html -o output.html input.md
```

The `html-rich` preset is this preconfigured: document mode + html target + reduced opacity on the non-bolded segments.

```
./bin/bionic.exe -preset html-rich -o output.html input.md
```

### Limit a batch to one file type
```
./bin/bionic.exe -r -include "*.md" -out-dir out/ input/
```

### Custom rule pipeline
Override the preset's rules directly:

```
./bin/bionic.exe -preset full -rule fixation=4 -no-rule frequency -r -out-dir out/ input/
```

## Encoding & CJK

- Input is auto-detected: UTF-8 BOM, UTF-16LE, and UTF-16BE. Output is UTF-8, with no BOM unless `-bom` is set.
- CJK / non-Latin characters pass through unchanged — only Latin-letter words are bolded.
- **Prefer file I/O (`-o` / `-out-dir`) over pipes for non-ASCII content** to avoid PowerShell console corruption. If you must pipe non-ASCII, set UTF-8 first:
  ```powershell
  [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()
  $PSDefaultParameterValues['*:Encoding'] = 'utf8'
  ```

## Build from source

```
go build -o bin/bionic.exe ./cmd/bionic
```
