package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/llms-build-go/llms/pkg/llms"
	"github.com/stretchr/testify/assert"
)

func TestGenerator_Priority(t *testing.T) {
	g := NewGenerator(GeneratorOptions{})

	tests := []struct {
		filename string
		expected int
	}{
		{"README.md", 1},
		{"readme.md", 1},
		{"getting-started.md", 2},
		{"guide.md", 3},
		{"tutorial.md", 4},
		{"api.md", 5},
		{"reference.md", 6},
		{"other.md", 7},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			priority := g.calculatePriority(tt.filename)
			assert.Equal(t, tt.expected, priority)
		})
	}
}

func TestGenerator_AnalyzeFile(t *testing.T) {
	// Create temp directory and file
	dir := t.TempDir()
	testFile := filepath.Join(dir, "test.md")
	content := `# Test Title

This is a description paragraph.

More content here.
`
	err := os.WriteFile(testFile, []byte(content), 0644)
	assert.NoError(t, err)

	g := NewGenerator(GeneratorOptions{})
	docFile := g.analyzeFile(testFile, dir)

	assert.Equal(t, "Test Title", docFile.Title)
	assert.Contains(t, docFile.Description, "This is a description")
	assert.Equal(t, 7, docFile.Priority) // default priority
}

func TestGenerator_AnalyzeReadme(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "README.md")
	content := `# Main README

This is the main readme file.
`
	err := os.WriteFile(testFile, []byte(content), 0644)
	assert.NoError(t, err)

	g := NewGenerator(GeneratorOptions{})
	docFile := g.analyzeFile(testFile, dir)

	assert.Equal(t, "Main README", docFile.Title)
	assert.Equal(t, 1, docFile.Priority) // README gets priority 1
}

func TestGenerator_Generate(t *testing.T) {
	// Create temp directory with test files
	dir := t.TempDir()

	files := map[string]string{
		"README.md":     "# Readme\n\nReadme description",
		"guide.md":      "# Guide\n\nGuide description",
		"other.md":      "# Other\n\nOther description",
	}

	for name, content := range files {
		err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644)
		assert.NoError(t, err)
	}

	g := NewGenerator(GeneratorOptions{
		BaseURL: "https://example.com",
	})

	result, err := g.Generate(dir)
	assert.NoError(t, err)
	assert.Contains(t, result, "# ")
	assert.Contains(t, result, "## Documentation")
	assert.Contains(t, result, "README.md")
	assert.Contains(t, result, "guide.md")
}

func TestGenerator_FormatLink(t *testing.T) {
	g := NewGenerator(GeneratorOptions{
		IncludeMetadata: true,
		IncludePriority: true,
		IncludeTokens:   true,
	})

	docFile := &llms.DocFile{
		Title:       "Test",
		Description: "Test description",
		Priority:    1,
		Tokens:      100,
	}

	link := g.formatLink(docFile)
	assert.Contains(t, link, "[Test]()")
	assert.Contains(t, link, ": Test description")
	assert.Contains(t, link, "priority:high")
	assert.Contains(t, link, "tokens:100")
}

func TestGenerator_BuildLLMSTxt(t *testing.T) {
	g := NewGenerator(GeneratorOptions{
		Title:   "Test Project",
		BaseURL: "https://example.com",
	})

	// Priority 1-3: Documentation, 4-5: Examples, 6-7: Optional
	files := []*llms.DocFile{
		{Title: "Readme", Path: "README.md", Description: "Main readme", Priority: 1, Tokens: 100},
		{Title: "Guide", Path: "guide.md", Description: "User guide", Priority: 3, Tokens: 200},
		{Title: "Tutorial", Path: "tutorial.md", Description: "Tutorial", Priority: 4, Tokens: 150},
		{Title: "API", Path: "api.md", Description: "API docs", Priority: 5, Tokens: 300},
		{Title: "Advanced", Path: "advanced.md", Description: "Advanced topics", Priority: 6, Tokens: 400},
	}

	result, err := g.buildLLMSTxt(files)
	assert.NoError(t, err)

	assert.Contains(t, result, "# Test Project")
	assert.Contains(t, result, "## Documentation")
	assert.Contains(t, result, "## Examples")
	assert.Contains(t, result, "## Optional")
}

func TestGenerator_GenerateFromSingleFile(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "test.md")
	content := `# Single File

This is content.
`
	err := os.WriteFile(testFile, []byte(content), 0644)
	assert.NoError(t, err)

	g := NewGenerator(GeneratorOptions{})
	result, err := g.Generate(dir)
	assert.NoError(t, err)
	assert.Contains(t, result, "# Single File")
}
