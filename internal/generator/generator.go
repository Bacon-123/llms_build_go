package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/llms-build-go/llms/pkg/llms"
)

// Generator generates llms.txt from documentation
type Generator struct {
	options GeneratorOptions
}

// GeneratorOptions holds options for generation
type GeneratorOptions struct {
	BaseURL         string
	Title           string
	Description     string
	IncludeMetadata bool
	IncludePriority bool
	IncludeTokens   bool
}

// NewGenerator creates a new Generator
func NewGenerator(opts GeneratorOptions) *Generator {
	return &Generator{options: opts}
}

// Generate generates llms.txt content from a directory
func (g *Generator) Generate(docsPath string) (string, error) {
	files, err := g.scanDirectory(docsPath)
	if err != nil {
		return "", err
	}

	// Sort files by priority
	sort.Slice(files, func(i, j int) bool {
		return files[i].Priority < files[j].Priority
	})

	// Build llms.txt
	return g.buildLLMSTxt(files)
}

func (g *Generator) scanDirectory(docsPath string) ([]*llms.DocFile, error) {
	var files []*llms.DocFile

	err := filepath.Walk(docsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Only process markdown files
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".markdown" {
			return nil
		}

		// Skip hidden files
		if filepath.Base(path)[0] == '.' {
			return nil
		}

		docFile := g.analyzeFile(path, docsPath)
		files = append(files, docFile)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func (g *Generator) analyzeFile(path, docsPath string) *llms.DocFile {
	df := llms.NewDocFile(path)

	content, err := os.ReadFile(path)
	if err != nil {
		return df
	}
	df.Content = string(content)

	// Extract title from first H1
	lines := strings.Split(df.Content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			df.Title = strings.TrimPrefix(trimmed, "# ")
			break
		}
	}

	// If no title, use filename
	if df.Title == "" {
		df.Title = filepath.Base(path)
		df.Title = strings.TrimSuffix(df.Title, filepath.Ext(df.Title))
		df.Title = strings.ReplaceAll(df.Title, "_", " ")
		df.Title = strings.ReplaceAll(df.Title, "-", " ")
	}

	// Extract description from first paragraph
	var descLines []string
	inDescription := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			if inDescription {
				break
			}
			continue
		}
		if trimmed == "" {
			if inDescription {
				break
			}
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			continue
		}
		if strings.HasPrefix(trimmed, "-") {
			break
		}
		if strings.HasPrefix(trimmed, "```") {
			continue
		}
		descLines = append(descLines, trimmed)
		if len(descLines) >= 3 {
			break
		}
		inDescription = true
	}

	if len(descLines) > 0 {
		df.Description = strings.Join(descLines, " ")
		if len(df.Description) > 200 {
			df.Description = df.Description[:200]
		}
	}

	// Calculate priority based on filename
	df.Priority = g.calculatePriority(filepath.Base(path))

	// Estimate tokens
	df.Tokens = len(df.Content) / 4 // rough estimate

	// Get modified time
	if info, err := os.Stat(path); err == nil {
		df.Updated = info.ModTime().Format("2006-01-02")
	}

	return df
}

func (g *Generator) calculatePriority(filename string) int {
	lower := strings.ToLower(filename)

	switch {
	case strings.HasPrefix(lower, "readme"):
		return 1
	case strings.Contains(lower, "getting"):
		return 2
	case strings.Contains(lower, "guide"):
		return 3
	case strings.Contains(lower, "tutorial"):
		return 4
	case strings.Contains(lower, "api"):
		return 5
	case strings.Contains(lower, "reference"):
		return 6
	default:
		return 7
	}
}

func (g *Generator) buildLLMSTxt(files []*llms.DocFile) (string, error) {
	var lines []string

	// Title
	title := g.options.Title
	if title == "" {
		// Try to find title from README
		for _, f := range files {
			if f.Priority == 1 {
				title = f.Title
				break
			}
		}
		if title == "" && len(files) > 0 {
			title = files[0].Title
		}
	}
	lines = append(lines, "# "+title)

	// Description
	description := g.options.Description
	if description == "" {
		for _, f := range files {
			if f.Description != "" {
				description = f.Description
				break
			}
		}
	}
	if description != "" {
		lines = append(lines, "")
		lines = append(lines, "> "+description)
	}

	// Group files by priority
	var documentation, examples, optional []*llms.DocFile
	for _, f := range files {
		switch {
		case f.Priority <= 3:
			documentation = append(documentation, f)
		case f.Priority <= 5:
			examples = append(examples, f)
		default:
			optional = append(optional, f)
		}
	}

	// Documentation section
	if len(documentation) > 0 {
		lines = append(lines, "")
		lines = append(lines, "## Documentation")
		lines = append(lines, "")
		for _, f := range documentation {
			lines = append(lines, g.formatLink(f))
		}
	}

	// Examples section
	if len(examples) > 0 {
		lines = append(lines, "")
		lines = append(lines, "## Examples")
		lines = append(lines, "")
		for _, f := range examples {
			lines = append(lines, g.formatLink(f))
		}
	}

	// Optional section
	if len(optional) > 0 {
		lines = append(lines, "")
		lines = append(lines, "## Optional")
		lines = append(lines, "")
		for _, f := range optional {
			lines = append(lines, g.formatLink(f))
		}
	}

	return strings.Join(lines, "\n"), nil
}

func (g *Generator) formatLink(f *llms.DocFile) string {
	url := f.Path
	if g.options.BaseURL != "" {
		// Use filepath.Join to properly handle path separators
		url = strings.TrimSuffix(g.options.BaseURL, "/") + "/" + strings.TrimPrefix(f.Path, "/")
	}

	line := fmt.Sprintf("- [%s](%s)", f.Title, url)

	if f.Description != "" {
		line += ": " + f.Description
	}

	if g.options.IncludeMetadata {
		var metadata []string
		if g.options.IncludePriority {
			metadata = append(metadata, "priority:"+f.PriorityLabel())
		}
		if g.options.IncludeTokens && f.Tokens > 0 {
			metadata = append(metadata, fmt.Sprintf("tokens:%d", f.Tokens))
		}
		if len(metadata) > 0 {
			line += " (" + strings.Join(metadata, ", ") + ")"
		}
	}

	return line
}
