package converter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConverter_BasicTags(t *testing.T) {
	c := NewConverter()

	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{"h1", "<h1>Title</h1>", "# Title"},
		{"h2", "<h2>Subtitle</h2>", "## Subtitle"},
		{"h3", "<h3>Heading 3</h3>", "### Heading 3"},
		{"link", "<a href=\"https://example.com\">Link</a>", "[Link](https://example.com)"},
		{"code", "<code>test</code>", "`test`"},
		{"bold_strong", "<strong>bold</strong>", "**bold**"},
		{"bold_b", "<b>bold</b>", "**bold**"},
		{"italic_em", "<em>italic</em>", "*italic*"},
		{"italic_i", "<i>italic</i>", "*italic*"},
		{"paragraph", "<p>Paragraph text</p>", "Paragraph text"},
		{"break", "<br>", "\n"},
		{"horizontal", "<hr>", "---\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := c.Convert(tt.html)
			assert.NoError(t, err)
			assert.Contains(t, result, tt.expected)
		})
	}
}

func TestConverter_FullPage(t *testing.T) {
	c := NewConverter()
	html := `<html><head><title>Test</title></head><body><h1>Hello</h1><p>World</p></body></html>`
	result, err := c.Convert(html)

	assert.NoError(t, err)
	assert.Contains(t, result, "# Hello")
	assert.Contains(t, result, "World")
}

func TestConverter_List(t *testing.T) {
	c := NewConverter()

	// Unordered list
	html := "<ul><li>item1</li><li>item2</li></ul>"
	result, err := c.Convert(html)
	assert.NoError(t, err)
	assert.Contains(t, result, "- item1")
	assert.Contains(t, result, "- item2")

	// Ordered list
	html = "<ol><li>first</li><li>second</li></ol>"
	result, err = c.Convert(html)
	assert.NoError(t, err)
	assert.Contains(t, result, "1. first")
	assert.Contains(t, result, "1. second")
}

func TestConverter_Blockquote(t *testing.T) {
	c := NewConverter()
	html := "<blockquote>Quote text</blockquote>"
	result, err := c.Convert(html)

	assert.NoError(t, err)
	assert.Contains(t, result, "> Quote text")
}

func TestConverter_PreAndCode(t *testing.T) {
	c := NewConverter()
	html := "<pre><code>code block</code></pre>"
	result, err := c.Convert(html)

	assert.NoError(t, err)
	assert.Contains(t, result, "```")
	assert.Contains(t, result, "code block")
}

func TestConverter_Empty(t *testing.T) {
	c := NewConverter()
	result, err := c.Convert("")
	assert.NoError(t, err)
	assert.Equal(t, "", result)
}

func TestConverter_Image(t *testing.T) {
	c := NewConverter()
	html := "<img src=\"image.png\" alt=\"Alt text\" />"
	result, err := c.Convert(html)

	assert.NoError(t, err)
	assert.Contains(t, result, "![Alt text](image.png)")
}

func TestConverter_NestedElements(t *testing.T) {
	c := NewConverter()
	html := "<p><strong>Bold</strong> and <em>italic</em></p>"
	result, err := c.Convert(html)

	assert.NoError(t, err)
	assert.Contains(t, result, "**Bold**")
	assert.Contains(t, result, "*italic*")
}
