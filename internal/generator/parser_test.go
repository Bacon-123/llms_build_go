package generator

import (
	"strings"
	"testing"

	"github.com/llms-build-go/llms/pkg/llms"
	"github.com/stretchr/testify/assert"
)

func TestParser_Parse(t *testing.T) {
	parser := NewParser()
	content := `# Title

> Description

## Documentation
- [Link1](https://example.com/1): Desc1

## Examples
- [Link2](https://example.com/2)

## Optional
- [Link3](https://example.com/3)
`

	result, err := parser.Parse(strings.NewReader(content))

	assert.NoError(t, err)
	assert.Equal(t, "Title", result.Title)
	assert.Equal(t, "Description", result.Description)
	assert.Len(t, result.DocumentationLinks, 1)
	assert.Len(t, result.ExampleLinks, 1)
	assert.Len(t, result.OptionalLinks, 1)
}

func TestParser_ParseLink(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		line     string
		expected llms.Link
	}{
		{
			name: "simple link",
			line: "- [Link](https://example.com)",
			expected: llms.Link{
				Text: "Link",
				URL:  "https://example.com",
			},
		},
		{
			name: "link with description",
			line: "- [Link](https://example.com): Description",
			expected: llms.Link{
				Text:        "Link",
				URL:         "https://example.com",
				Description: "Description",
			},
		},
		{
			name: "link with metadata",
			line: "- [Link](https://example.com): Description (priority:high)",
			expected: llms.Link{
				Text:        "Link",
				URL:         "https://example.com",
				Description: "Description",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := parser.parseLink(tt.line)
			assert.Equal(t, tt.expected.Text, link.Text)
			assert.Equal(t, tt.expected.URL, link.URL)
			assert.Equal(t, tt.expected.Description, link.Description)
		})
	}
}

func TestParser_InvalidFormat(t *testing.T) {
	parser := NewParser()

	// Missing title - should still parse, just with empty title
	result, err := parser.Parse(strings.NewReader("No title here"))
	assert.NoError(t, err)
	assert.Equal(t, "", result.Title)
}

func TestParser_Empty(t *testing.T) {
	parser := NewParser()
	result, err := parser.Parse(strings.NewReader(""))

	assert.NoError(t, err)
	assert.Equal(t, "", result.Title)
}

func TestParser_NoLinks(t *testing.T) {
	parser := NewParser()
	content := `# Title

> Description

## Documentation
`

	result, err := parser.Parse(strings.NewReader(content))

	assert.NoError(t, err)
	assert.Equal(t, "Title", result.Title)
	assert.Equal(t, "Description", result.Description)
	assert.Len(t, result.DocumentationLinks, 0)
}

func TestParser_DefaultSection(t *testing.T) {
	parser := NewParser()
	content := `# Title

> Description

- [Link](https://example.com)
`

	result, err := parser.Parse(strings.NewReader(content))

	assert.NoError(t, err)
	// Without section header, should default to documentation
	assert.Len(t, result.DocumentationLinks, 1)
	assert.Equal(t, "Link", result.DocumentationLinks[0].Text)
}
