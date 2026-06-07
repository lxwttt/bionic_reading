# bionic-reading — marker convention

Markers let you control exactly which parts of a document the bionic pipeline processes. Useful when you only want to transform a specific section of a larger document. Markers are active only in **`-select marker`** mode; in the default `-select auto` mode the HTML adapter processes all text nodes outside `script` / `style` / `pre` / `code` regardless of markers.

## Comment fences (Markdown and HTML)

Wrap content you want processed with `<!--bionic:start-->` and `<!--bionic:end-->`. Everything between them is eligible; content outside is left untouched.

```markdown
# Document Title

This text is NOT processed by bionic reading.

<!--bionic:start-->
This paragraph WILL be bionic-processed for faster reading.
So will this one.
<!--bionic:end-->

This text is again left as-is.
```

Works the same in HTML:

```html
<h1>Document Title</h1>
<p>This text is NOT processed.</p>

<!--bionic:start-->
<p>This paragraph WILL be bionic-processed.</p>
<!--bionic:end-->
```

Pass `-select marker` to activate fences:

```
./bin/bionic.exe -select marker -o output.html input.html
```

**Note:** In markdown mode, comment fences pass through verbatim (markdown treats HTML comments as raw HTML and preserves them). The markdown adapter processes all prose content regardless of markers; the comment-fence convention is honored primarily by the HTML adapter in `-select marker` mode.

## HTML attribute markers

On HTML elements, use the `data-bionic` attribute (any value, or value-less) or `class="bionic"` to mark content for processing in marker mode:

```html
<!-- data-bionic attribute -->
<div data-bionic>
  <p>All text inside will be bionic-processed.</p>
</div>

<!-- class="bionic" -->
<p class="bionic">This paragraph will be bionic-processed.</p>

<!-- Without any marker, content is left as-is in marker mode -->
<p>This paragraph is NOT processed.</p>
```

## Comment directives (HTML only)

Inside HTML comments, `bionic:on` and `bionic:off` toggle processing on and off for subsequent content in `-select marker` mode:

```html
<p>This text is not processed.</p>
<!-- bionic:on -->
<p>This text IS processed.</p>
<p>So is this.</p>
<!-- bionic:off -->
<p>This text is not processed again.</p>
```
