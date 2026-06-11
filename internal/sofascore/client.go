// Package sofascore is a small read-only client for the Sofascore API with
// Chrome TLS impersonation. Plain HTTP clients are blocked at the CDN by TLS
// fingerprinting (403); a Chrome profile plus the x-requested-with header
// clears it. No API keys are needed.
package sofascore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

// DefaultBaseURL is the public Sofascore API root.
const DefaultBaseURL = "https://api.sofascore.com/api/v1"

// Polite inter-request delays, mirrored from the reference scraper.
const (
	defaultPageDelay   = 300 * time.Millisecond
	defaultDetailDelay = 150 * time.Millisecond
)

// ErrorKind classifies an API failure for callers (and the UI's stale state).
type ErrorKind int

const (
	ErrUnknown ErrorKind = iota
	ErrAccessDenied
	ErrNotFound
	ErrRateLimited
	ErrServerError
)

func (k ErrorKind) String() string {
	switch k {
	case ErrAccessDenied:
		return "access denied"
	case ErrNotFound:
		return "not found"
	case ErrRateLimited:
		return "rate limited"
	case ErrServerError:
		return "server error"
	default:
		return "unknown error"
	}
}

// APIError is returned for any non-2xx response.
type APIError struct {
	Kind   ErrorKind
	Status int
	URL    string
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("sofascore: %s (HTTP %d) for %s", e.Kind, e.Status, e.URL)
}

// kindForStatus maps an HTTP status to an ErrorKind, following the reference
// scraper's STATUS_EXCEPTIONS table.
func kindForStatus(status int) ErrorKind {
	switch {
	case status == http.StatusForbidden:
		return ErrAccessDenied
	case status == http.StatusNotFound:
		return ErrNotFound
	case status == http.StatusTooManyRequests, status == http.StatusServiceUnavailable:
		return ErrRateLimited
	case status >= 500:
		return ErrServerError
	default:
		return ErrUnknown
	}
}

// retryable reports whether an error is worth retrying with backoff.
func retryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Kind == ErrRateLimited || apiErr.Kind == ErrServerError
	}
	return false
}

// httpDoer is the subset of tls_client.HttpClient we use; narrowing it lets
// tests inject a fake or point a real client at an httptest server.
type httpDoer interface {
	Do(req *fhttp.Request) (*fhttp.Response, error)
}

// Client talks to the Sofascore API. It is safe for sequential use; create one
// and pass it explicitly (no global state).
type Client struct {
	http        httpDoer
	baseURL     string
	pageDelay   time.Duration
	detailDelay time.Duration
	maxRetries  int
	backoffBase time.Duration
	sleep       func(time.Duration)
	userAgent   string
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API root (used by tests).
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = u } }

// WithHTTPClient injects the HTTP doer (used by tests).
func WithHTTPClient(d httpDoer) Option { return func(c *Client) { c.http = d } }

// WithSleep overrides the backoff/delay sleep (tests pass a no-op).
func WithSleep(fn func(time.Duration)) Option { return func(c *Client) { c.sleep = fn } }

// WithDelays overrides the polite inter-request delays.
func WithDelays(page, detail time.Duration) Option {
	return func(c *Client) { c.pageDelay = page; c.detailDelay = detail }
}

// New builds a Client. By default it constructs a Chrome-impersonation
// tls-client; pass WithHTTPClient to supply your own doer.
func New(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:     DefaultBaseURL,
		pageDelay:   defaultPageDelay,
		detailDelay: defaultDetailDelay,
		maxRetries:  3,
		backoffBase: 2 * time.Second,
		sleep:       time.Sleep,
		userAgent:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	}
	for _, o := range opts {
		o(c)
	}
	if c.http == nil {
		jar := tls_client.NewCookieJar()
		hc, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(),
			tls_client.WithTimeoutSeconds(30),
			tls_client.WithClientProfile(profiles.Chrome_133),
			tls_client.WithCookieJar(jar),
		)
		if err != nil {
			return nil, fmt.Errorf("sofascore: build tls client: %w", err)
		}
		c.http = hc
	}
	return c, nil
}

// get fetches a path (relative to baseURL) and returns the raw body, retrying
// rate-limit and server errors with exponential backoff.
func (c *Client) get(path string) ([]byte, error) {
	url := c.baseURL + path
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			c.sleep(c.backoffBase * (1 << (attempt - 1)))
		}
		body, err := c.doOnce(url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retryable(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

// doOnce performs a single request without retry.
func (c *Client) doOnce(url string) ([]byte, error) {
	req, err := fhttp.NewRequest(fhttp.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("sofascore: build request: %w", err)
	}
	req.Header = fhttp.Header{
		"accept":          {"*/*"},
		"accept-language": {"en-US,en;q=0.9"},
		"origin":          {"https://www.sofascore.com"},
		"referer":         {"https://www.sofascore.com/"},
		"user-agent":      {c.userAgent},
		// The header that clears Sofascore's "challenge" 403 — TLS
		// impersonation alone is no longer sufficient.
		"x-requested-with": {"XMLHttpRequest"},
		fhttp.HeaderOrderKey: {
			"accept", "accept-language", "origin", "referer",
			"user-agent", "x-requested-with",
		},
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sofascore: GET %s: %w", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("sofascore: GET %s: read body: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			Kind:   kindForStatus(resp.StatusCode),
			Status: resp.StatusCode,
			URL:    url,
			Body:   truncate(string(body), 200),
		}
	}
	return body, nil
}

// getJSON fetches a path and decodes the body into v.
func (c *Client) getJSON(path string, v any) error {
	body, err := c.get(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("sofascore: decode %s: %w", path, err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
