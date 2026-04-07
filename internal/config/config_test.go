package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	content := `
docs: ./docs
base_url: https://example.com
title: Test Project
output: llms.txt
verbose: true

remove_comments: true
remove_badges: true
remove_frontmatter: true
remove_images: true

convert_urls: true
normalize_whitespace: true
normalize_headings: true
heading_separator: " / "

include_metadata: true
include_priority: true
include_tokens: true
`

	cfg, err := LoadBytes([]byte(content))
	assert.NoError(t, err)
	assert.Equal(t, "./docs", cfg.Docs)
	assert.Equal(t, "https://example.com", cfg.BaseURL)
	assert.Equal(t, "Test Project", cfg.Title)
	assert.Equal(t, "llms.txt", cfg.Output)
	assert.True(t, cfg.Verbose)
	assert.True(t, cfg.RemoveComments)
	assert.True(t, cfg.ConvertURLs)
	assert.True(t, cfg.NormalizeHeadings)
	assert.Equal(t, " / ", cfg.HeadingSeparator)
}

func TestLoadFile(t *testing.T) {
	// Create temp file
	content := `
docs: ./test
title: Test
`
	tmpfile, err := os.CreateTemp("", "config-*.yml")
	assert.NoError(t, err)
	defer os.Remove(tmpfile.Name())

	_, err = tmpfile.Write([]byte(content))
	assert.NoError(t, err)
	tmpfile.Close()

	cfg, err := Load(tmpfile.Name())
	assert.NoError(t, err)
	assert.Equal(t, "./test", cfg.Docs)
	assert.Equal(t, "Test", cfg.Title)
}

func TestLoadDefaults(t *testing.T) {
	content := `
docs: ./docs
`

	cfg, err := LoadBytes([]byte(content))
	assert.NoError(t, err)
	assert.Equal(t, " / ", cfg.HeadingSeparator)
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/config.yml")
	assert.Error(t, err)
}

func TestMergeWithOptions(t *testing.T) {
	cfg := &Config{
		Docs:    "./docs",
		Title:   "Original Title",
		Verbose: false,
	}

	options := map[string]interface{}{
		"docs":   "./newdocs",
		"title":  "New Title",
		"verbose": true,
	}

	merged := cfg.MergeWithOptions(options)

	assert.Equal(t, "./newdocs", merged.Docs)
	assert.Equal(t, "New Title", merged.Title)
	assert.True(t, merged.Verbose)
}

func TestMergeWithOptions_Partial(t *testing.T) {
	cfg := &Config{
		Docs:    "./docs",
		Title:   "Original Title",
		Verbose: false,
	}

	// Only override some options
	options := map[string]interface{}{
		"title": "New Title",
	}

	merged := cfg.MergeWithOptions(options)

	assert.Equal(t, "./docs", merged.Docs)     // unchanged
	assert.Equal(t, "New Title", merged.Title) // changed
	assert.False(t, merged.Verbose)           // unchanged
}
