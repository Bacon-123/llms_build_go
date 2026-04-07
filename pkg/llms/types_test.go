package llms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLink(t *testing.T) {
	link := NewLink("test text", "https://example.com", "description")

	assert.Equal(t, "test text", link.Text)
	assert.Equal(t, "https://example.com", link.URL)
	assert.Equal(t, "description", link.Description)
	assert.Equal(t, "", link.Priority)
	assert.Equal(t, 0, link.Tokens)
}

func TestLLMSTxt(t *testing.T) {
	txt := NewLLMSTxt("Test Title", "Test Description")

	assert.Equal(t, "Test Title", txt.Title)
	assert.Equal(t, "Test Description", txt.Description)
	assert.NotNil(t, txt.DocumentationLinks)
	assert.NotNil(t, txt.ExampleLinks)
	assert.NotNil(t, txt.OptionalLinks)
	assert.Equal(t, 0, txt.TotalLinks())
}

func TestLLMSTxt_AddLinks(t *testing.T) {
	txt := NewLLMSTxt("Title", "Description")

	txt.AddDocumentationLink(Link{Text: "Doc1", URL: "https://example.com/1"})
	txt.AddDocumentationLink(Link{Text: "Doc2", URL: "https://example.com/2"})
	txt.AddExampleLink(Link{Text: "Example1", URL: "https://example.com/3"})
	txt.AddOptionalLink(Link{Text: "Optional1", URL: "https://example.com/4"})

	assert.Equal(t, 2, len(txt.DocumentationLinks))
	assert.Equal(t, 1, len(txt.ExampleLinks))
	assert.Equal(t, 1, len(txt.OptionalLinks))
	assert.Equal(t, 4, txt.TotalLinks())
}

func TestDocFile(t *testing.T) {
	df := NewDocFile("/path/to/doc.md")

	assert.Equal(t, "/path/to/doc.md", df.Path)
	assert.Equal(t, 7, df.Priority) // default priority
}

func TestDocFile_PriorityLabel(t *testing.T) {
	tests := []struct {
		priority    int
		expected    string
	}{
		{1, "high"},
		{2, "high"},
		{3, "medium"},
		{5, "medium"},
		{6, "low"},
		{7, "low"},
	}

	for _, tt := range tests {
		df := &DocFile{Priority: tt.priority}
		assert.Equal(t, tt.expected, df.PriorityLabel())
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	assert.True(t, opts.RemoveComments)
	assert.True(t, opts.RemoveBadges)
	assert.True(t, opts.RemoveFrontmatter)
	assert.True(t, opts.RemoveImages)
	assert.True(t, opts.ConvertURLs)
	assert.True(t, opts.SimplifyLinks)
	assert.True(t, opts.NormalizeWhitespace)
	assert.True(t, opts.NormalizeHeadings)
	assert.Equal(t, " / ", opts.HeadingSeparator)
	assert.Equal(t, ".llm", opts.Suffix)
}

func TestDefaultFetchOptions(t *testing.T) {
	opts := DefaultFetchOptions()

	assert.Equal(t, "llms-build-go/1.0 (+https://github.com/llms-build-go)", opts.UserAgent)
	assert.Equal(t, 10, opts.MaxRedirect)
	assert.Equal(t, float64(30), opts.Timeout.Seconds())
}
