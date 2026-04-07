package validator

import (
	"regexp"
	"strings"
)

// Validator validates llms.txt content
type Validator struct {
	content string
	errors  []string
}

// NewValidator creates a new Validator
func NewValidator(content string) *Validator {
	return &Validator{
		content: content,
		errors:  []string{},
	}
}

// Validate validates the llms.txt content
func (v *Validator) Validate() bool {
	v.errors = []string{}

	v.validateRequiredSections()
	v.validateStructure()
	v.validateLinks()
	v.validateFileSize()
	v.validateLineLength()

	return len(v.errors) == 0
}

// Errors returns the validation errors
func (v *Validator) Errors() []string {
	return v.errors
}

func (v *Validator) validateRequiredSections() {
	lines := strings.Split(v.content, "\n")

	// Must have H1 title as first non-empty line
	foundTitle := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			foundTitle = true
			// Title length check
			title := strings.TrimPrefix(trimmed, "# ")
			if len(title) > 80 {
				v.errors = append(v.errors, "Title is too long (max 80 characters)")
			}
			break
		} else {
			// First non-empty line is not a title
			break
		}
	}

	if !foundTitle {
		v.errors = append(v.errors, "Missing required H1 title")
	}
}

func (v *Validator) validateStructure() {
	lines := strings.Split(v.content, "\n")

	// Count H1 headers
	h1Count := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			h1Count++
		}
	}

	if h1Count > 1 {
		v.errors = append(v.errors, "Multiple H1 headers found (only one allowed)")
	}

	// Description length check
	if len(lines) > 1 {
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "> ") {
				desc := strings.TrimPrefix(trimmed, "> ")
				if len(desc) > 200 {
					v.errors = append(v.errors, "Description is too long (max 200 characters)")
				}
				break
			}
			if i > 5 {
				break // Only check first few lines
			}
		}
	}
}

func (v *Validator) validateLinks() {
	// Find all markdown links [text](url)
	linkRegex := regexp.MustCompile(`\[([^\]]*)\]\(([^)]*)\)`)
	matches := linkRegex.FindAllStringSubmatch(v.content, -1)

	for _, match := range matches {
		text := match[1]
		url := match[2]

		// Check for empty text
		if strings.TrimSpace(text) == "" {
			v.errors = append(v.errors, "Empty link text found")
		}

		// Check for empty URL
		if strings.TrimSpace(url) == "" {
			v.errors = append(v.errors, "Empty link URL found")
		}

		// Check for non-HTTPS URLs (warning)
		if strings.HasPrefix(url, "http://") {
			v.errors = append(v.errors, "Non-HTTPS URL found: "+url+" (consider using HTTPS)")
		}

		// Check URL format
		if url != "" && !v.isValidURLFormat(url) {
			v.errors = append(v.errors, "Invalid URL format: "+url)
		}
	}

	// Check for list items with invalid format
	v.validateListFormat()
}

func (v *Validator) isValidURLFormat(url string) bool {
	// Allow:
	// - http:// and https://
	// - /relative/path
	// - ./relative/path
	// - ../relative/path
	// - filename.txt, filename.md, etc.
	validPatterns := []string{
		`^https?://`,
		`^/`,
		`^\.\.?/`,
		`^[a-zA-Z0-9_.-]+$`,
		`^[a-zA-Z0-9_.-]+\.[a-z]{2,}$`,
	}

	for _, pattern := range validPatterns {
		matched, _ := regexp.MatchString(pattern, url)
		if matched {
			return true
		}
	}
	return false
}

func (v *Validator) validateListFormat() {
	lines := strings.Split(v.content, "\n")

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check list items
		if strings.HasPrefix(trimmed, "- [") || strings.HasPrefix(trimmed, "* [") {
			// Valid format: - [text](url) or - [text](url): description
			if !regexp.MustCompile(`^[-*]\s+\[.+\]\(.+\)(?::\s*.+)?$`).MatchString(trimmed) {
				v.errors = append(v.errors, "Invalid list item format at line "+string(rune(i+1)))
			}
		}
	}
}

func (v *Validator) validateFileSize() {
	// Maximum file size is 50KB
	maxSize := 50 * 1024
	if len(v.content) > maxSize {
		v.errors = append(v.errors, "File size exceeds maximum (50KB)")
	}
}

func (v *Validator) validateLineLength() {
	lines := strings.Split(v.content, "\n")

	for i, line := range lines {
		if len(line) > 120 {
			v.errors = append(v.errors, "Line " + intToString(i+1) + " exceeds maximum length (120 characters)")
		}
	}
}

func intToString(n int) string {
	return string(rune('0'+n/10000%10)) + string(rune('0'+n/1000%10)) + string(rune('0'+n/100%10)) + string(rune('0'+n/10%10)) + string(rune('0'+n%10))
}

// Validate is a convenience function
func Validate(content string) bool {
	return NewValidator(content).Validate()
}
