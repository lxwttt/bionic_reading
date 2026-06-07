# Bionic Reading Converter

A zero-dependency Go CLI that transforms text using the **bionic reading** method — selectively bolding the first portion of each word to create a visual anchor that guides the eye and improves reading speed.

```text
Input:  Bionic Reading revises texts to highlight the most concise parts of words
Output: **Bio**nic **Rea**ding **revi**ses **te**xts **to** **high**light **the** **mo**st **conc**ise **par**ts **of** **wor**ds
```

**Features:** six pluggable rules · four presets · structure-aware Markdown/HTML parsing (preserves fences, code, tables, headings, links) · concurrent batch mode · UTF-8/16 with BOM detection · four output targets (md, html, ansi, txt) · pure Go standard library.

## Install

```powershell
go build -o bin/bionic.exe ./cmd/bionic   # requires Go 1.26+
```

A pre-built `bin/bionic.exe` is also included.

## Quick start

```powershell
# Inline text, ANSI bold to terminal
bionic -preset full -to ansi -- "Hello, world! This is bionic reading."

# Single file -> output file
bionic -o output.md input.md

# Self-contained HTML document for the browser
bionic -preset html-rich -o report.html article.md

# Batch a directory recursively (preserves structure)
bionic -r -out-dir output/ input/

# Pipe from stdin (Windows: non-ASCII content may garble — prefer file I/O)
Get-Content input.txt | bionic -to ansi
```

Input is resolved in order: inline text after `--`, then file/directory paths, then piped stdin.

## CLI options

```
Usage: bionic [flags] [files...] [-- inline text]
```

| Flag | Default | Description |
|------|---------|-------------|
| `-preset` | `standard` | Preset: `minimal`, `standard`, `full`, `html-rich` |
| `-order` | — | Comma-separated rule order (overrides the preset) |
| `-rule` / `-no-rule` | — | Add/override (`-rule fixation=4`) or remove a rule; repeatable |
| `-fixation` | preset | Fixation point 1-5 (higher = more bolding) |
| `-saccade` | preset | Saccade skip amount 0-1 |
| `-opacity` / `-rest-opacity` | `1` / `0.55` | Segment opacity for the html target |
| `-mode` | `inline` | `inline` or `document` (wraps a full HTML/MD shell) |
| `-to` | `md` | Output target: `md`, `html`, `ansi`, `txt` |
| `-as` | — | Force input format: `txt`, `markdown`, `html` |
| `-select` | `auto` | `auto` (all prose) or `marker` (only marked regions) |
| `-o` | stdout | Single output file |
| `-out-dir` | — | Output directory for batch processing |
| `-r` / `-force` / `-jobs` | — | Recurse · overwrite existing · worker count (default NumCPU) |
| `-include` | all text exts | Comma-separated glob filters, e.g. `*.md` |
| `-bom` | `false` | Preserve the input BOM in output |

## Presets

| Preset | Rule order | Key params | Best for |
|--------|-----------|-----------|----------|
| `minimal` | fixation | point 1 | Maximum bold, lightweight |
| `standard` | fixation + stopwords + cluster | point 2 | General reading (default) |
| `full` | fixation + stopwords + frequency + cluster + saccade | point 2, saccade 0.3 | Fast readers |
| `html-rich` | fixation + stopwords + cluster | document mode, html, rest-opacity 0.5 | Browser HTML |

Customise any preset with flags:

```powershell
bionic -preset full -fixation 3 -no-rule frequency -to ansi input.txt
bionic -order "fixation,syllable,saccade" -saccade 0.3 -- "Custom order"
```

## Rule system

Each word passes through an ordered list of rules; each sets or adjusts `BoldLen` (the number of leading characters to bold). **Last-writer-wins** — a later rule overrides an earlier one, so early rules set defaults that later rules refine.

| Rule | Effect |
|------|--------|
| `fixation` | Sets BoldLen from a length × point lookup table (the base rule) |
| `stopwords` | Forces BoldLen to 1 for common function words (the, and, of…) |
| `frequency` | +1 BoldLen for uncommon words (not stopwords) |
| `cluster` | Shifts the cut off of digraphs/clusters/vowel pairs (ch, str, ea) |
| `syllable` | Snaps the cut to the nearest syllable boundary (VCV/VCCV/-le) |
| `saccade` | Skips whole words at an interval (index-based, not a BoldLen change) |

`cluster` and `syllable` both protect cut points; if both are listed the later one wins. `standard`/`full` use `cluster` by default.

## Format handling

Adapters parse input into processable and protected regions, guaranteeing a round-trip (unmodified structure passes through byte-for-byte):

- **Markdown** — preserves fenced/indented code, ATX & setext headings, tables, inline code, link/image URLs, autolinks; processes prose, list-item bodies, and blockquote text.
- **HTML** — skips `script`/`style`/`pre`/`code`; passes entities through. In `-select marker` mode only `data-bionic` / `class="bionic"` elements (or `<!--bionic:on-->`…`<!--bionic:off-->` regions) are processed; `auto` mode processes all visible text.
- **txt** — the whole input is one processable region.

## Encoding

Input BOM is auto-detected (UTF-8, UTF-16LE, UTF-16BE) and UTF-16 is decoded to UTF-8. Output is UTF-8 without BOM unless `-bom` is set. Non-Latin characters (e.g. CJK) pass through unchanged — only Latin-letter words are bolded.

For non-ASCII content, prefer file I/O (`-o` / `-out-dir`) over pipes. If you must pipe through PowerShell, set UTF-8 first:

```powershell
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()
$PSDefaultParameterValues['*:Encoding'] = 'utf8'
```

## License

MIT.
