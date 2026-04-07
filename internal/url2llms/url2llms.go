package url2llms

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/llms-build-go/llms/internal/converter"
	"github.com/llms-build-go/llms/internal/fetcher"
	"github.com/llms-build-go/llms/internal/transformer"
	"github.com/llms-build-go/llms/internal/validator"
)

// Options holds options for URL to llms conversion
type Options struct {
	BaseURL     string
	OutputPath  string
	Verbose     bool
	FetchOpts   fetcher.FetchOptions
}

// Convert converts a URL to llms.txt
func Convert(targetURL string, opts Options) error {
	if opts.Verbose {
		fmt.Printf("Fetching: %s\n", targetURL)
	}

	// 1. Fetch URL content
	f := fetcher.NewFetcher(
		fetcher.WithUserAgent(opts.FetchOpts.UserAgent),
		fetcher.WithMaxRedirect(opts.FetchOpts.MaxRedirect),
		fetcher.WithTimeout(opts.FetchOpts.Timeout),
	)

	content, err := f.Fetch(targetURL)
	if err != nil {
		return fmt.Errorf("failed to fetch URL: %w", err)
	}

	if opts.Verbose {
		fmt.Printf("Fetched %d bytes\n", len(content))
	}

	// 2. Convert HTML to Markdown
	c := converter.NewConverter()
	markdown, err := c.Convert(content)
	if err != nil {
		return fmt.Errorf("failed to convert HTML: %w", err)
	}

	if opts.Verbose {
		fmt.Println("Converted to Markdown")
	}

	// 3. Transform markdown (cleanup, links, etc.)
	t := transformer.NewTransformer(
		transformer.NewCleanupStage(transformer.DefaultCleanupOptions()),
		transformer.NewLinkStage(transformer.LinkOptions{
			BaseURL:     getBaseURL(targetURL),
			ConvertURLs: false,
		}),
		transformer.NewWhitespaceStage(transformer.DefaultWhitespaceOptions()),
	)

	transformed, err := t.Transform(markdown)
	if err != nil {
		return fmt.Errorf("failed to transform: %w", err)
	}

	// 4. Extract links and generate llms.txt
	links := extractLinks(transformed, getBaseURL(targetURL))

	llmsContent := buildLlmsFromLinks(targetURL, links)

	// 5. Validate
	v := validator.NewValidator(llmsContent)
	if !v.Validate() {
		if opts.Verbose {
			fmt.Printf("Validation warnings: %v\n", v.Errors())
		}
	}

	// 6. Output
	outputPath := opts.OutputPath
	if outputPath == "" {
		outputPath = "llms.txt"
	}

	if err := os.WriteFile(outputPath, []byte(llmsContent), 0644); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	if opts.Verbose {
		fmt.Printf("Generated: %s (%d links)\n", outputPath, len(links))
	}

	fmt.Printf("Successfully generated %s\n", outputPath)
	return nil
}

func getBaseURL(targetURL string) string {
	u, err := url.Parse(targetURL)
	if err != nil {
		return targetURL
	}
	return u.Scheme + "://" + u.Host
}

type link struct {
	Text string
	URL  string
}

func extractLinks(markdown, baseURL string) []link {
	var links []link
	seen := make(map[string]bool)

	// Find all markdown links [text](url)
	re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := re.FindAllStringSubmatch(markdown, -1)

	for _, match := range matches {
		text := match[1]
		rawURL := match[2]

		// Skip images
		if strings.HasPrefix(text, "!") {
			continue
		}

		// Skip empty text or URLs
		if strings.TrimSpace(text) == "" || strings.TrimSpace(rawURL) == "" {
			continue
		}

		// Skip image files
		if strings.HasSuffix(rawURL, ".png") ||
			strings.HasSuffix(rawURL, ".jpg") ||
			strings.HasSuffix(rawURL, ".jpeg") ||
			strings.HasSuffix(rawURL, ".gif") ||
			strings.HasSuffix(rawURL, ".svg") ||
			strings.HasSuffix(rawURL, ".ico") {
			continue
		}

		// Convert relative URLs to absolute
		fullURL := rawURL
		if strings.HasPrefix(rawURL, "/") {
			fullURL = baseURL + rawURL
		} else if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
			continue // Skip invalid URLs
		}

		// Deduplicate by URL only
		key := fullURL
		if seen[key] {
			continue
		}
		seen[key] = true

		links = append(links, link{Text: text, URL: fullURL})
	}

	return links
}

func categorize(link link) string {
	urlLower := strings.ToLower(link.URL)
	textLower := strings.ToLower(link.Text)

	// Documentation links
	if strings.Contains(urlLower, "docs") ||
		strings.Contains(urlLower, "document") ||
		strings.Contains(textLower, "文档") ||
		strings.Contains(textLower, "手册") ||
		strings.Contains(textLower, "doc") ||
		strings.Contains(urlLower, "agreement") ||
		strings.Contains(urlLower, "btcode") ||
		strings.Contains(urlLower, "product") ||
		strings.Contains(urlLower, "download") ||
		strings.Contains(urlLower, "pricing") ||
		strings.Contains(urlLower, "domain") ||
		strings.Contains(urlLower, "ssl") ||
		strings.Contains(urlLower, "ops") ||
		strings.Contains(textLower, "安装") ||
		strings.Contains(textLower, "注册") ||
		strings.Contains(textLower, "面板") ||
		strings.Contains(textLower, "产品") {
		return "documentation"
	}

	// Examples links
	if strings.Contains(urlLower, "about") ||
		strings.Contains(urlLower, "developer") ||
		strings.Contains(urlLower, "auth") ||
		strings.Contains(urlLower, "demo") ||
		strings.Contains(textLower, "关于") ||
		strings.Contains(textLower, "简介") {
		return "examples"
	}

	return "optional"
}

func buildLlmsFromLinks(pageTitle string, links []link) string {
	documentation := []string{}
	examples := []string{}
	optional := []string{}

	for _, l := range links {
		formatted := fmt.Sprintf("- [%s](%s)", l.Text, l.URL)
		switch categorize(l) {
		case "documentation":
			documentation = append(documentation, formatted)
		case "examples":
			examples = append(examples, formatted)
		default:
			optional = append(optional, formatted)
		}
	}

	// Extract title from page title
	title := pageTitle
	if strings.HasPrefix(title, "http") {
		u, _ := url.Parse(title)
		title = u.Host
	}

	var sb strings.Builder

	sb.WriteString("# ")
	sb.WriteString(title)
	sb.WriteString("\n\n")

	sb.WriteString("> Converted from URL\n\n")

	if len(documentation) > 0 {
		sb.WriteString("## Documentation\n\n")
		for _, l := range documentation {
			sb.WriteString(l)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	if len(examples) > 0 {
		sb.WriteString("## Examples\n\n")
		for _, l := range examples {
			sb.WriteString(l)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	if len(optional) > 0 {
		sb.WriteString("## Optional\n\n")
		for _, l := range optional {
			sb.WriteString(l)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// ConvertToWriter converts URL to llms.txt and writes to writer
func ConvertToWriter(targetURL string, opts Options, w io.Writer) error {
	if opts.Verbose {
		fmt.Printf("Fetching: %s\n", targetURL)
	}

	f := fetcher.NewFetcher()
	content, err := f.Fetch(targetURL)
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}

	c := converter.NewConverter()
	markdown, err := c.Convert(content)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	t := transformer.NewTransformer(
		transformer.NewCleanupStage(transformer.DefaultCleanupOptions()),
		transformer.NewLinkStage(transformer.LinkOptions{
			BaseURL:     getBaseURL(targetURL),
			ConvertURLs: false,
		}),
	)

	transformed, _ := t.Transform(markdown)
	links := extractLinks(transformed, getBaseURL(targetURL))
	llmsContent := buildLlmsFromLinks(targetURL, links)

	_, err = w.Write([]byte(llmsContent))
	return err
}

// GetOutputPath returns the default output path
func GetOutputPath(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "llms.txt"
	}
	host := strings.ReplaceAll(u.Host, ".", "_")
	return filepath.Join(".", host+"_llms.txt")
}
