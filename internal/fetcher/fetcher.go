package fetcher

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Fetcher interface for fetching remote content
type Fetcher interface {
	Fetch(url string) (string, error)
}

// DefaultFetcher implements Fetcher interface
type DefaultFetcher struct {
	userAgent   string
	maxRedirect int
	timeout     time.Duration
	httpClient  *http.Client
}

// Option is a functional option for DefaultFetcher
type Option func(*DefaultFetcher)

// WithUserAgent sets the user agent
func WithUserAgent(ua string) Option {
	return func(f *DefaultFetcher) {
		f.userAgent = ua
	}
}

// WithMaxRedirect sets the max redirect count
func WithMaxRedirect(n int) Option {
	return func(f *DefaultFetcher) {
		f.maxRedirect = n
	}
}

// WithTimeout sets the timeout
func WithTimeout(timeout time.Duration) Option {
	return func(f *DefaultFetcher) {
		f.timeout = timeout
	}
}

// NewFetcher creates a new DefaultFetcher
func NewFetcher(opts ...Option) *DefaultFetcher {
	f := &DefaultFetcher{
		userAgent:   "llms-build-go/1.0 (+https://github.com/llms-build-go)",
		maxRedirect: 10,
		timeout:     30 * time.Second,
	}

	for _, opt := range opts {
		opt(f)
	}

	f.httpClient = &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: f.timeout,
	}

	return f
}

// Fetch fetches content from a URL, following redirects
func (f *DefaultFetcher) Fetch(targetURL string) (string, error) {
	return f.fetch(targetURL, 0)
}

func (f *DefaultFetcher) fetch(targetURL string, redirectCount int) (string, error) {
	if redirectCount >= f.maxRedirect {
		return "", errors.New("too many redirects")
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

	if parsedURL.Host == "" {
		return "", fmt.Errorf("missing host in URL")
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", f.userAgent)

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read response: %w", err)
		}
		return string(body), nil
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		location := resp.Header.Get("Location")
		if location == "" {
			return "", errors.New("redirect without location header")
		}

		absoluteURL, err := f.absoluteURL(parsedURL, location)
		if err != nil {
			return "", fmt.Errorf("invalid redirect URL: %w", err)
		}

		return f.fetch(absoluteURL, redirectCount+1)
	default:
		return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
}

func (f *DefaultFetcher) absoluteURL(base *url.URL, location string) (string, error) {
	parsed, err := url.Parse(location)
	if err != nil {
		return "", err
	}

	if parsed.IsAbs() {
		return parsed.String(), nil
	}

	joined := base.ResolveReference(parsed)
	return joined.String(), nil
}

// FetchOptions holds options for fetching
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

// FetchWithOptions is a convenience function
func FetchWithOptions(targetURL string, opts FetchOptions) (string, error) {
	f := NewFetcher(
		WithUserAgent(opts.UserAgent),
		WithMaxRedirect(opts.MaxRedirect),
		WithTimeout(opts.Timeout),
	)
	return f.Fetch(targetURL)
}
