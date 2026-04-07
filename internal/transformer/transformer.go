package transformer

import "strings"

// Stage is a transformation stage interface
type Stage interface {
	Transform(input string) (string, error)
	Name() string
}

// Transformer is a pipeline of transformation stages
type Transformer struct {
	stages []Stage
}

// NewTransformer creates a new Transformer with the given stages
func NewTransformer(stages ...Stage) *Transformer {
	return &Transformer{stages: stages}
}

// Transform applies all stages in sequence
func (t *Transformer) Transform(input string) (string, error) {
	result := input
	var lastErr error
	for _, stage := range t.stages {
		result, lastErr = stage.Transform(result)
		if lastErr != nil {
			return result, lastErr
		}
	}
	return result, nil
}

// AddStage adds a stage to the pipeline
func (t *Transformer) AddStage(stage Stage) {
	t.stages = append(t.stages, stage)
}

// CleanupOptions holds options for content cleanup
type CleanupOptions struct {
	RemoveComments    bool
	RemoveFrontmatter bool
	RemoveBadges     bool
	RemoveImages     bool
	RemoveBlockquotes bool
}

// DefaultCleanupOptions returns default cleanup options
func DefaultCleanupOptions() CleanupOptions {
	return CleanupOptions{
		RemoveComments:    true,
		RemoveFrontmatter: true,
		RemoveBadges:      true,
		RemoveImages:      true,
		RemoveBlockquotes: true,
	}
}

// CleanupStage removes unwanted content
type CleanupStage struct {
	options CleanupOptions
}

// NewCleanupStage creates a new CleanupStage
func NewCleanupStage(opts CleanupOptions) *CleanupStage {
	return &CleanupStage{options: opts}
}

// Name returns the stage name
func (s *CleanupStage) Name() string {
	return "Cleanup"
}

// Transform removes unwanted content from markdown
func (s *CleanupStage) Transform(input string) (string, error) {
	result := input

	if s.options.RemoveComments {
		result = removeHTMLComments(result)
		result = removeMarkdownComments(result)
	}

	if s.options.RemoveFrontmatter {
		result = removeFrontmatter(result)
	}

	if s.options.RemoveBadges {
		result = removeBadges(result)
	}

	if s.options.RemoveImages {
		result = removeImages(result)
	}

	if s.options.RemoveBlockquotes {
		result = removeBlockquotes(result)
	}

	return result, nil
}

func removeHTMLComments(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if i+4 <= len(s) && s[i:i+4] == "<!--" {
			end := strings.Index(s[i+4:], "-->")
			if end == -1 {
				result.WriteByte(s[i])
				i++
			} else {
				i += end + 7
			}
		} else {
			result.WriteByte(s[i])
			i++
		}
	}
	return result.String()
}

func removeMarkdownComments(s string) string {
	// Markdown comments are similar to HTML comments
	return removeHTMLComments(s)
}

func removeFrontmatter(s string) string {
	lines := strings.Split(s, "\n")
	var result []string
	inFrontmatter := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "---") {
			if !inFrontmatter {
				inFrontmatter = true
				continue
			} else {
				inFrontmatter = false
				continue
			}
		}
		if !inFrontmatter {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

func removeBadges(s string) string {
	// Remove badges like [![Badge](url)](url)
	re := strings.NewReplacer(
		`[![`, `[`,
		`](`, `](`,
	)
	result := re.Replace(s)

	return result
}

func removeImages(s string) string {
	var result strings.Builder
	lines := strings.Split(s, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip lines that are only images
		if strings.HasPrefix(trimmed, "![") && strings.HasSuffix(trimmed, ")") {
			continue
		}
		// Remove image links from lines
		result.WriteString(removeImageLinks(line))
		result.WriteString("\n")
	}

	return result.String()
}

func removeImageLinks(s string) string {
	// Remove ![alt](url) patterns
	var result strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '!' && i+1 < len(s) && s[i+1] == '[' {
			// Found ![ at position i - find the closing ]
			j := i + 2
			for j < len(s) && s[j] != ']' {
				j++
			}
			if j < len(s) && s[j] == ']' && j+1 < len(s) && s[j+1] == '(' {
				// Found ![...]( - find the closing )
				k := j + 2
				for k < len(s) && s[k] != ')' {
					k++
				}
				if k < len(s) && s[k] == ')' {
					// Skip the entire ![...](...)
					i = k + 1
					continue
				}
			}
		}
		result.WriteByte(s[i])
		i++
	}
	return result.String()
}

func removeBlockquotes(s string) string {
	var result strings.Builder
	lines := strings.Split(s, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip lines that are only blockquotes
		if strings.HasPrefix(trimmed, ">") && !strings.Contains(trimmed, "](") {
			continue
		}
		result.WriteString(line)
		result.WriteString("\n")
	}

	return result.String()
}

// LinkOptions holds options for link transformation
type LinkOptions struct {
	BaseURL     string
	ConvertURLs bool
}

// DefaultLinkOptions returns default link options
func DefaultLinkOptions() LinkOptions {
	return LinkOptions{
		BaseURL:     "",
		ConvertURLs: true,
	}
}

// LinkStage transforms links
type LinkStage struct {
	options LinkOptions
}

// NewLinkStage creates a new LinkStage
func NewLinkStage(opts LinkOptions) *LinkStage {
	return &LinkStage{options: opts}
}

// Name returns the stage name
func (s *LinkStage) Name() string {
	return "LinkTransform"
}

// Transform transforms links in markdown
func (s *LinkStage) Transform(input string) (string, error) {
	result := input

	// Convert .html to .md if enabled
	if s.options.ConvertURLs {
		result = convertHtmlToMd(result)
	}

	// Expand relative links if base URL is provided
	if s.options.BaseURL != "" {
		result = expandRelativeLinks(result, s.options.BaseURL)
	}

	return result, nil
}

func convertHtmlToMd(s string) string {
	// Simple approach: find each ](url.html) pattern and replace .html with .md
	var result strings.Builder
	i := 0

	for i < len(s) {
		// Look for the start of a link: ](
		if i+2 <= len(s) && s[i] == ']' && s[i+1] == '(' {
			// Found ]( at position i, now find the closing )
			j := i + 2
			for j < len(s) && s[j] != ')' {
				j++
			}
			if j < len(s) && s[j] == ')' {
				// Extract URL (between i+2 and j)
				url := s[i+2 : j]
				if strings.HasSuffix(url, ".html") {
					// Write the transformed link
					result.WriteString("](")
					result.WriteString(strings.TrimSuffix(url, ".html"))
					result.WriteString(".md)")
					i = j + 1
					continue
				}
			}
		}
		result.WriteByte(s[i])
		i++
	}
	return result.String()
}

func expandRelativeLinks(s string, baseURL string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		// Need at least 3 characters for "](/"
		if i+3 <= len(s) && s[i:i+3] == "](/" {
			// Relative link starting with /
			endParen := -1
			for j := i + 3; j < len(s); j++ {
				if s[j] == ')' {
					endParen = j
					break
				}
			}
			if endParen != -1 {
				path := s[i+3 : endParen]
				result.WriteString("](")
				result.WriteString(baseURL)
				if !strings.HasSuffix(baseURL, "/") {
					result.WriteString("/")
				}
				result.WriteString(path)
				result.WriteString(")")
				i = endParen + 1
				continue
			}
		}
		result.WriteByte(s[i])
		i++
	}
	return result.String()
}

// WhitespaceOptions holds options for whitespace normalization
type WhitespaceOptions struct {
	NormalizeWhitespace bool
}

// DefaultWhitespaceOptions returns default whitespace options
func DefaultWhitespaceOptions() WhitespaceOptions {
	return WhitespaceOptions{
		NormalizeWhitespace: true,
	}
}

// WhitespaceStage normalizes whitespace
type WhitespaceStage struct {
	options WhitespaceOptions
}

// NewWhitespaceStage creates a new WhitespaceStage
func NewWhitespaceStage(opts WhitespaceOptions) *WhitespaceStage {
	return &WhitespaceStage{options: opts}
}

// Name returns the stage name
func (s *WhitespaceStage) Name() string {
	return "Whitespace"
}

// Transform normalizes whitespace in markdown
func (s *WhitespaceStage) Transform(input string) (string, error) {
	if !s.options.NormalizeWhitespace {
		return input, nil
	}

	lines := strings.Split(input, "\n")
	var result []string

	for _, line := range lines {
		// Remove trailing whitespace
		line = strings.TrimRight(line, " \t")
		// Skip lines that become empty after trimming
		if strings.TrimSpace(line) != "" || line == "" {
			result = append(result, line)
		}
	}

	// Remove trailing empty lines
	for len(result) > 0 && result[len(result)-1] == "" {
		result = result[:len(result)-1]
	}

	return strings.Join(result, "\n") + "\n", nil
}
