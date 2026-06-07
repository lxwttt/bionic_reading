package render

import (
	"fmt"

	"bionicreader/internal/config"
)

// WrapHTML returns a complete self-contained HTML document with DOCTYPE,
// html lang=en, head with meta charset=utf-8 and title, a style block with
// basic body styling, and body containing the processed content.
func WrapHTML(body string, rp config.RenderParams, title string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
body{font-family:sans-serif;max-width:800px;margin:auto;padding:2em;line-height:1.8}
b{font-weight:700}
</style>
</head>
<body>
%s
</body>
</html>`, title, body)
}

// WrapMarkdown wraps body in a basic Markdown document. If title is non-empty
// it is prepended as a level-1 heading followed by a blank line.
func WrapMarkdown(body string, title string) string {
	if title != "" {
		return fmt.Sprintf("# %s\n\n%s", title, body)
	}
	return body
}
