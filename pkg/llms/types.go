package llms

import "time"

// Link represents a link in llms.txt
type Link struct {
	Text        string
	URL         string
	Description string
	Priority    string // "high", "medium", "low"
	Tokens      int
}

// NewLink creates a new Link
func NewLink(text, url, description string) *Link {
	return &Link{
		Text:        text,
		URL:         url,
		Description: description,
	}
}

// LLMSTxt represents an llms.txt document
type LLMSTxt struct {
	Title               string
	Description         string
	DocumentationLinks  []Link
	ExampleLinks        []Link
	OptionalLinks       []Link
}

// NewLLMSTxt creates a new LLMSTxt
func NewLLMSTxt(title, description string) *LLMSTxt {
	return &LLMSTxt{
		Title:               title,
		Description:         description,
		DocumentationLinks:  []Link{},
		ExampleLinks:        []Link{},
		OptionalLinks:       []Link{},
	}
}

// AddDocumentationLink adds a link to Documentation section
func (l *LLMSTxt) AddDocumentationLink(link Link) {
	l.DocumentationLinks = append(l.DocumentationLinks, link)
}

// AddExampleLink adds a link to Examples section
func (l *LLMSTxt) AddExampleLink(link Link) {
	l.ExampleLinks = append(l.ExampleLinks, link)
}

// AddOptionalLink adds a link to Optional section
func (l *LLMSTxt) AddOptionalLink(link Link) {
	l.OptionalLinks = append(l.OptionalLinks, link)
}

// TotalLinks returns the total number of links
func (l *LLMSTxt) TotalLinks() int {
	return len(l.DocumentationLinks) + len(l.ExampleLinks) + len(l.OptionalLinks)
}

// DocFile represents a documentation file
type DocFile struct {
	Path        string
	Title       string
	Description string
	Priority    int // 1-7, lower is higher priority
	Tokens      int
	Updated     string // YYYY-MM-DD format
	Content     string
}

// NewDocFile creates a new DocFile
func NewDocFile(path string) *DocFile {
	return &DocFile{
		Path:     path,
		Priority: 7, // default priority
	}
}

// PriorityLabel returns human-readable priority
func (d *DocFile) PriorityLabel() string {
	switch {
	case d.Priority <= 2:
		return "high"
	case d.Priority <= 5:
		return "medium"
	default:
		return "low"
	}
}

// Options holds configuration options
type Options struct {
	// General
	BaseURL   string
	Title     string
	Output    string
	Verbose   bool

	// Content removal
	RemoveComments    bool
	RemoveBadges      bool
	RemoveFrontmatter bool
	RemoveCodeExamples bool
	RemoveImages      bool
	RemoveBlockquotes bool
	RemoveStopwords   bool
	RemoveDuplicates  bool

	// Content enhancement
	ConvertURLs         bool
	SimplifyLinks       bool
	NormalizeWhitespace  bool
	GenerateTOC         bool
	NormalizeHeadings   bool
	HeadingSeparator    string

	// Metadata
	IncludeMetadata   bool
	IncludePriority   bool
	IncludeTokens     bool
	IncludeTimestamps bool

	// Exclusions
	Excludes []string

	// Suffix for bulk transform
	Suffix string
}

// DefaultOptions returns default options
func DefaultOptions() Options {
	return Options{
		RemoveComments:    true,
		RemoveBadges:      true,
		RemoveFrontmatter: true,
		RemoveImages:      true,
		RemoveBlockquotes: true,
		ConvertURLs:       true,
		SimplifyLinks:     true,
		NormalizeWhitespace: true,
		NormalizeHeadings: true,
		HeadingSeparator:  " / ",
		IncludeMetadata:   true,
		IncludePriority:   true,
		IncludeTokens:     true,
		IncludeTimestamps: true,
		Suffix:            ".llm",
		Excludes:          []string{},
	}
}

// FetchOptions holds options for URL fetching
type FetchOptions struct {
	UserAgent   string
	MaxRedirect int
	Timeout     time.Duration
}

// DefaultFetchOptions returns default fetch options
func DefaultFetchOptions() FetchOptions {
	return FetchOptions{
		UserAgent:   "llms-build-go/1.0 (+https://github.com/llms-build-go)",
		MaxRedirect: 10,
		Timeout:     30 * time.Second,
	}
}
