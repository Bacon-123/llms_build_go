package transformer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCleanupStage_RemoveComments(t *testing.T) {
	stage := NewCleanupStage(CleanupOptions{
		RemoveComments: true,
	})

	input := "<!-- comment -->\nText"
	output, _ := stage.Transform(input)

	assert.NotContains(t, output, "<!-- comment -->")
	assert.Contains(t, output, "Text")
}

func TestCleanupStage_RemoveHTMLComments(t *testing.T) {
	stage := NewCleanupStage(DefaultCleanupOptions())

	input := `<!-- This is a comment -->
# Title
<!-- Another comment -->
Text`

	output, _ := stage.Transform(input)

	assert.NotContains(t, output, "<!-- This is a comment -->")
	assert.NotContains(t, output, "<!-- Another comment -->")
	assert.Contains(t, output, "# Title")
	assert.Contains(t, output, "Text")
}

func TestCleanupStage_RemoveFrontmatter(t *testing.T) {
	stage := NewCleanupStage(DefaultCleanupOptions())

	input := `---
title: Test
---
# Title

Content`

	output, _ := stage.Transform(input)

	assert.NotContains(t, output, "title: Test")
	assert.Contains(t, output, "# Title")
}

func TestCleanupStage_RemoveImages(t *testing.T) {
	stage := NewCleanupStage(CleanupOptions{
		RemoveImages: true,
	})

	input := `# Title

![Alt text](image.png)

More text`

	output, _ := stage.Transform(input)

	assert.NotContains(t, output, "![Alt text]")
	assert.Contains(t, output, "More text")
}

func TestLinkStage_ExpandRelativeLinks(t *testing.T) {
	stage := NewLinkStage(LinkOptions{
		BaseURL: "https://example.com",
	})

	input := "[Link](/docs/page.html)"

	output, _ := stage.Transform(input)

	assert.Contains(t, output, "https://example.com/docs/page.html")
	assert.NotContains(t, output, "](/")
}

func TestLinkStage_ConvertHtmlToMd(t *testing.T) {
	stage := NewLinkStage(LinkOptions{
		ConvertURLs: true,
	})

	input := "[Link](page.html)"

	output, _ := stage.Transform(input)

	assert.Contains(t, output, "page.md")
	assert.NotContains(t, output, "page.html")
}

func TestWhitespaceStage(t *testing.T) {
	stage := NewWhitespaceStage(DefaultWhitespaceOptions())

	input := `# Title

Line 1

Line 2

`

	output, _ := stage.Transform(input)

	// Should remove trailing empty lines
	assert.NotEqual(t, "\n", string(output[len(output)-2:]))
}

func TestTransformer_Pipeline(t *testing.T) {
	transformer := NewTransformer(
		NewCleanupStage(DefaultCleanupOptions()),
		NewLinkStage(LinkOptions{BaseURL: "https://example.com"}),
		NewWhitespaceStage(DefaultWhitespaceOptions()),
	)

	input := `<!-- comment -->
[Link](/docs/page.html)

Text`

	output, err := transformer.Transform(input)

	assert.NoError(t, err)
	assert.NotContains(t, output, "<!-- comment -->")
	assert.Contains(t, output, "https://example.com/docs/page.html")
}

func TestTransformer_Empty(t *testing.T) {
	transformer := NewTransformer()

	input := "Some text"
	output, err := transformer.Transform(input)

	assert.NoError(t, err)
	assert.Equal(t, input, output)
}

func TestRemoveImageLinks(t *testing.T) {
	input := `Text ![img](url) more`
	result := removeImageLinks(input)
	assert.NotContains(t, result, "![img]")
	assert.Contains(t, result, "Text")
	assert.Contains(t, result, "more")
}

func TestRemoveBlockquotes(t *testing.T) {
	stage := NewCleanupStage(CleanupOptions{
		RemoveBlockquotes: true,
	})

	input := `# Title

> This is a quote

More text`

	output, _ := stage.Transform(input)

	assert.NotContains(t, output, "> This is a quote")
	assert.Contains(t, output, "More text")
}
