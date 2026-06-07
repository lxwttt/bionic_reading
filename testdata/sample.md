# Sample Document

This is a paragraph with **bold** and *italic* text. The bionic reading algorithm should only process prose like this and leave markdown structure alone.

## Section Two

Here is another paragraph with a [link to example](https://example.com/page) and an image ![alt text](img.png).

```go
func main() {
    fmt.Println("code block should not be processed")
    // this is a comment with words that look like prose
}
```

| Name  | Age | Role         |
|-------|-----|------------- |
| Alice | 30  | Engineer     |
| Bob   | 25  | Designer     |

- List item with `inline code` preserved
- Another item with **nested bold**

> Blockquote text should be processable but the `>` prefix kept.
