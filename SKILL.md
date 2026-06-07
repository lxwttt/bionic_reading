---
name: bionic-reading
description: Batch convert text/md/html files to bionic reading format — bolds the initial letters of words for faster scanning. Use to make prose-heavy files easier to read, convert whole directories at once, or generate self-contained bionic HTML for the browser.
---

# bionic-reading

Applies the bionic reading algorithm to text, Markdown, and HTML: bolds the leading characters of each word so the eye fixates faster. Structure-aware — skips code fences, tables, and headings automatically.

## Call

Binary lives at `bin/bionic.exe`. Run from the project root:

```
./bin/bionic.exe [flags] [files...] [-- inline text]
```

## Common usage (PowerShell)

```powershell
# Inline text, ANSI preview in the terminal
./bin/bionic.exe -to ansi -- "Hello world! This is bionic reading."

# Single file -> output file (format set with -to, else inferred)
./bin/bionic.exe -o output.md input.md

# Batch a directory recursively into out/ (preserves structure)
./bin/bionic.exe -r -out-dir out/ input/

# Self-contained HTML document to open in a browser
./bin/bionic.exe -preset html-rich -o output.html input.md


```

## Presets

| Preset      | Rules                                                | Best for                        |
|-------------|------------------------------------------------------|---------------------------------|
| `minimal`   | fixation(1)                                          | Every word bolded, lightweight  |
| `standard`  | fixation + stopwords + cluster (default)             | General reading                 |
| `full`      | fixation + stopwords + frequency + cluster + saccade | Fast readers, aggressive skip   |
| `html-rich` | standard + document mode + html target               | Browser HTML with opacity fade  |

## More detail (read on demand)

- **All flags, advanced examples, encoding/CJK notes, build** → read `references/reference.md`
- **Selective processing** (comment fences, `data-bionic` / `class="bionic"`, on/off directives) → read `references/markers.md`
