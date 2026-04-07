package generator

import (
	"bufio"
	"strings"

	"github.com/llms-build-go/llms/pkg/llms"
)

// Parser parses llms.txt content
type Parser struct{}

// NewParser creates a new Parser
func NewParser() *Parser {
	return &Parser{}
}

// ParseResult holds the parsed llms.txt content
type ParseResult struct {
	Title               string
	Description         string
	DocumentationLinks  []llms.Link
	ExampleLinks        []llms.Link
	OptionalLinks       []llms.Link
}

// Parse parses llms.txt content
func (p *Parser) Parse(reader *strings.Reader) (*ParseResult, error) {
	scanner := bufio.NewScanner(reader)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	result := &ParseResult{
		DocumentationLinks: []llms.Link{},
		ExampleLinks:       []llms.Link{},
		OptionalLinks:      []llms.Link{},
	}

	var currentSection string
	state := "init" // init, title, description, content

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		switch state {
		case "init":
			// First non-empty line should be H1 title
			if strings.HasPrefix(trimmed, "# ") {
				result.Title = strings.TrimPrefix(trimmed, "# ")
				state = "title"
			} else if trimmed == "" {
				// Skip empty lines
				continue
			} else if strings.HasPrefix(trimmed, "> ") {
				// Description without title
				result.Description = strings.TrimPrefix(trimmed, "> ")
				state = "description"
			} else if strings.HasPrefix(trimmed, "## ") {
				// No title, go directly to section
				currentSection = strings.ToLower(strings.TrimPrefix(trimmed, "## "))
				state = "content"
			} else if strings.HasPrefix(trimmed, "- [") {
				// Links without title or section
				currentSection = "documentation"
				link := p.parseLink(trimmed)
				if link.Text != "" && link.URL != "" {
					result.DocumentationLinks = append(result.DocumentationLinks, link)
				}
				state = "content"
			}
			continue

		case "title":
			if trimmed == "" {
				// Skip empty lines after title
				continue
			}
			if strings.HasPrefix(trimmed, "> ") {
				result.Description = strings.TrimPrefix(trimmed, "> ")
				state = "description"
			} else if strings.HasPrefix(trimmed, "## ") {
				currentSection = strings.ToLower(strings.TrimPrefix(trimmed, "## "))
				state = "content"
			} else if strings.HasPrefix(trimmed, "- [") {
				currentSection = "documentation"
				link := p.parseLink(trimmed)
				if link.Text != "" && link.URL != "" {
					result.DocumentationLinks = append(result.DocumentationLinks, link)
				}
				state = "content"
			}
			continue

		case "description":
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "## ") {
				currentSection = strings.ToLower(strings.TrimPrefix(trimmed, "## "))
				state = "content"
			} else if strings.HasPrefix(trimmed, "- [") {
				currentSection = "documentation"
				link := p.parseLink(trimmed)
				if link.Text != "" && link.URL != "" {
					result.DocumentationLinks = append(result.DocumentationLinks, link)
				}
				state = "content"
			}
			continue

		case "content":
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "## ") {
				currentSection = strings.ToLower(strings.TrimPrefix(trimmed, "## "))
			} else if strings.HasPrefix(trimmed, "- [") {
				link := p.parseLink(trimmed)
				if link.Text != "" && link.URL != "" {
					switch currentSection {
					case "documentation":
						result.DocumentationLinks = append(result.DocumentationLinks, link)
					case "examples":
						result.ExampleLinks = append(result.ExampleLinks, link)
					case "optional":
						result.OptionalLinks = append(result.OptionalLinks, link)
					default:
						result.DocumentationLinks = append(result.DocumentationLinks, link)
					}
				}
			}
			continue
		}
	}

	return result, nil
}

func (p *Parser) parseLink(line string) llms.Link {
	link := llms.Link{}

	// Format: - [text](url): description (optional metadata)
	// or: - [text](url)

	// Find [text](url) pattern
	startIdx := strings.Index(line, "[")
	endIdx := strings.Index(line, "]")
	if startIdx == -1 || endIdx == -1 {
		return link
	}

	link.Text = line[startIdx+1 : endIdx]

	// Find (url)
	urlStart := strings.Index(line, "(")
	urlEnd := strings.Index(line, ")")
	if urlStart == -1 || urlEnd == -1 || urlEnd < urlStart {
		return link
	}

	link.URL = line[urlStart+1 : urlEnd]

	// Look for description after the URL
	rest := line[urlEnd+1:]
	if strings.TrimSpace(rest) != "" {
		desc := strings.TrimSpace(rest)
		// Remove leading colon if present
		if strings.HasPrefix(desc, ":") {
			desc = strings.TrimPrefix(desc, ":")
			desc = strings.TrimSpace(desc)
		}
		// Remove metadata in parentheses at the end
		if idx := strings.Index(desc, "("); idx != -1 {
			desc = strings.TrimSpace(desc[:idx])
		}
		link.Description = desc
	}

	return link
}
