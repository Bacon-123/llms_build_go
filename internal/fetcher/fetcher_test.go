package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFetcher_Fetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html><body>Hello World</body></html>"))
	}))
	defer server.Close()

	f := NewFetcher()
	content, err := f.Fetch(server.URL)

	assert.NoError(t, err)
	assert.Contains(t, content, "Hello World")
}

func TestFetcher_FetchInvalidURL(t *testing.T) {
	f := NewFetcher()

	_, err := f.Fetch("not-a-url")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported URL scheme")
}

func TestFetcher_FetchUnsupportedScheme(t *testing.T) {
	f := NewFetcher()

	_, err := f.Fetch("ftp://example.com")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported URL scheme")
}

func TestFetcher_Redirect(t *testing.T) {
	redirected := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !redirected {
			redirected = true
			http.Redirect(w, r, "/target", http.StatusFound)
			return
		}
		w.Write([]byte("<html><body>Redirected Content</body></html>"))
	}))
	defer server.Close()

	f := NewFetcher()
	content, err := f.Fetch(server.URL)

	assert.NoError(t, err)
	assert.Contains(t, content, "Redirected Content")
}

func TestFetcher_TooManyRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/self", http.StatusFound)
	}))
	defer server.Close()

	f := NewFetcher(WithMaxRedirect(2))
	_, err := f.Fetch(server.URL)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too many redirects")
}

func TestFetcher_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Write([]byte("slow"))
	}))
	defer server.Close()

	f := NewFetcher(WithTimeout(10 * time.Millisecond))
	_, err := f.Fetch(server.URL)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestFetcher_MissingHost(t *testing.T) {
	f := NewFetcher()

	_, err := f.Fetch("http://")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing host")
}

func TestFetcher_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	f := NewFetcher()
	_, err := f.Fetch(server.URL)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}

func TestFetcher_RedirectWithoutLocation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "")
		w.WriteHeader(http.StatusFound)
	}))
	defer server.Close()

	f := NewFetcher()
	_, err := f.Fetch(server.URL)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "without location")
}
