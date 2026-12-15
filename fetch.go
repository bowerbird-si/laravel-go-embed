// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultUserAgent matches embed/embed's default browser-compatible User-Agent.
const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:73.0) Gecko/20100101 Firefox/73.0"

// HTTPRequest describes an outgoing HTTP request executed by an [HTTPClient].
type HTTPRequest struct {
	Method  string
	URL     string
	Headers http.Header
}

// HTTPResponse holds the fetched HTTP response payload, status, headers, and
// final resolved URL after any redirects.
type HTTPResponse struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
	FinalURL   string
}

// HTTPClient executes HTTP requests for page extraction, oEmbed discovery,
// meta-refresh redirects, and provider API lookups.
//
// Implementations must enforce timeouts, redirect limits, response size caps,
// and SSRF protections.
type HTTPClient interface {
	Do(ctx context.Context, req HTTPRequest) (*HTTPResponse, error)
}

// PolicyEnforcingClient is an optional interface implemented by [HTTPClient]
// adapters (such as [*SafeHTTPClient] and framework transports built on
// [NewSafeTransport]) that enforce [URLPolicy] directly during validation and
// connection dialing.
type PolicyEnforcingClient interface {
	HTTPClient
	EnforcesURLPolicy() bool
}

// HTTPClientFunc adapts a plain function into an [HTTPClient].
type HTTPClientFunc func(ctx context.Context, req HTTPRequest) (*HTTPResponse, error)

// Do invokes f.
func (f HTTPClientFunc) Do(ctx context.Context, req HTTPRequest) (*HTTPResponse, error) {
	return f(ctx, req)
}

// FetchOptions configures [SafeHTTPClient], [NewSafeTransport], and
// [NewSafeCheckRedirect].
type FetchOptions struct {
	// Timeout is the total wall-clock budget for a request including redirects.
	// Default: 10s (matching embed/embed).
	Timeout time.Duration
	// ConnectTimeout bounds TCP connection establishment. Default: 10s.
	ConnectTimeout time.Duration
	// TLSHandshakeTimeout bounds TLS handshake completion. Default: 5s.
	TLSHandshakeTimeout time.Duration
	// MaxRedirects caps HTTP redirects followed per request. Default: 10.
	MaxRedirects int
	// DisableRedirects rejects all HTTP redirects (0 hops allowed).
	DisableRedirects bool
	// MaxResponseBytes caps both raw wire bytes and decompressed response body bytes.
	// Default: 5 MiB.
	MaxResponseBytes int64
	// UserAgent sets the outgoing User-Agent header.
	UserAgent string
	// DefaultHeaders are merged onto every outgoing request unless overridden.
	DefaultHeaders http.Header
	// Policy enforces SSRF, scheme, host, and port rules on initial and redirect URLs.
	Policy URLPolicy
	// hasPolicy tracks whether Policy was explicitly set so zero FetchOptions
	// gets DefaultURLPolicy().
	hasPolicy bool
}

// DefaultFetchOptions returns secure default HTTP fetching parameters matching
// embed/embed's defaults with SSRF protection enabled.
func DefaultFetchOptions() FetchOptions {
	limits := DefaultLimits()
	headers := make(http.Header)
	headers.Set("Cache-Control", "max-age=0")
	return FetchOptions{
		Timeout:             10 * time.Second,
		ConnectTimeout:      10 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
		MaxRedirects:        limits.MaxRedirects,
		MaxResponseBytes:    limits.MaxResponseBytes,
		UserAgent:           DefaultUserAgent,
		DefaultHeaders:      headers,
		Policy:              DefaultURLPolicy(),
		hasPolicy:           true,
	}
}

func (o FetchOptions) withDefaults() FetchOptions {
	d := DefaultFetchOptions()
	if o.Timeout <= 0 {
		o.Timeout = d.Timeout
	}
	if o.ConnectTimeout <= 0 {
		o.ConnectTimeout = d.ConnectTimeout
	}
	if o.TLSHandshakeTimeout <= 0 {
		o.TLSHandshakeTimeout = d.TLSHandshakeTimeout
	}
	if o.MaxRedirects <= 0 && !o.DisableRedirects {
		o.MaxRedirects = d.MaxRedirects
	}
	if o.MaxRedirects > MaxAllowedRedirects {
		o.MaxRedirects = MaxAllowedRedirects
	}
	if o.MaxResponseBytes <= 0 {
		o.MaxResponseBytes = d.MaxResponseBytes
	}
	if o.UserAgent == "" {
		o.UserAgent = d.UserAgent
	}
	if !o.hasPolicy && o.Policy.maxURLLength == 0 && !o.Policy.allowPrivate && len(o.Policy.allowedHosts) == 0 && o.Policy.allowedPorts == nil && o.Policy.resolver == nil {
		o.Policy = d.Policy
		o.hasPolicy = true
	}
	return o
}

// NewSafeTransport returns an [*http.Transport] that resolves DNS once per
// connection via opts.Policy, rejects non-public IP addresses (unless allowed
// by opts.Policy), dials the validated IP directly to prevent DNS rebinding,
// disables implicit environment proxy bypasses (Proxy: nil), and disables
// automatic gzip decoding so callers can enforce bounded decompression.
func NewSafeTransport(opts FetchOptions) *http.Transport {
	opts = opts.withDefaults()
	baseDialer := &net.Dialer{
		Timeout:   opts.ConnectTimeout,
		KeepAlive: 30 * time.Second,
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil // Never bypass IP validation via ambient HTTP_PROXY/HTTPS_PROXY.
	tr.TLSHandshakeTimeout = opts.TLSHandshakeTimeout
	tr.ResponseHeaderTimeout = opts.Timeout
	tr.DisableCompression = true // Bounded gzip/deflate decoding happens in ReadBoundedHTTPBody.
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonHost,
				Op:      "dial",
				Message: "invalid dial address " + addr,
				Err:     err,
			}
		}
		ips, err := opts.Policy.ResolveHost(ctx, host)
		if err != nil {
			return nil, err
		}
		var lastErr error
		for _, ip := range ips {
			target := net.JoinHostPort(ip.String(), port)
			conn, dialErr := baseDialer.DialContext(ctx, network, target)
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		return nil, &Error{
			Kind:    ErrFetchFailed,
			Op:      "dial",
			Message: fmt.Sprintf("failed to connect to %s", host),
			Err:     lastErr,
		}
	}
	return tr
}

// NewSafeCheckRedirect returns an [http.Client.CheckRedirect] callback shared
// by [SafeHTTPClient] and framework adapters.
//
// On every redirect hop it:
//  1. Enforces the redirect limit (returning [ErrRedirectLimit]).
//  2. Rejects control characters in the Location target and validates the
//     resolved target URL against opts.Policy (and DNS when checkDNS is true).
//  3. Permanently strips Authorization, Proxy-Authorization, and Cookie headers
//     once any hop crosses an origin boundary (scheme, host, or port).
//  4. Preserves an explicit caller-supplied Referer across hops (matching
//     embed/embed's Vimeo referer behaviour); otherwise sets Referer to the
//     previous hop URL.
func NewSafeCheckRedirect(opts FetchOptions, initialURL string, explicitReferer bool, checkDNS bool) func(*http.Request, []*http.Request) error {
	opts = opts.withDefaults()
	maxRedirects := opts.MaxRedirects
	if opts.DisableRedirects {
		maxRedirects = 0
	}
	crossedOrigin := false

	return func(nextReq *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects {
			return &Error{
				Kind:    ErrRedirectLimit,
				Op:      "fetch",
				URL:     initialURL,
				Message: fmt.Sprintf("stopped after %d redirects", maxRedirects),
			}
		}

		// Inspect the raw Location header for control characters before proceeding.
		if nextReq.Response != nil {
			rawLoc := strings.TrimSpace(nextReq.Response.Header.Get("Location"))
			for i := 0; i < len(rawLoc); i++ {
				if rawLoc[i] < 0x20 || rawLoc[i] == 0x7f {
					return &Error{
						Kind:    ErrBlockedURL,
						Reason:  BlockReasonRedirect,
						Op:      "redirect",
						URL:     initialURL,
						Message: "The redirect target is not allowed.",
					}
				}
			}
		}

		nextURL := nextReq.URL.String()
		if checkDNS {
			if _, _, err := opts.Policy.Validate(nextReq.Context(), nextURL); err != nil {
				return err
			}
		} else {
			if _, err := opts.Policy.ValidateURL(nextURL); err != nil {
				return err
			}
		}

		prev := via[len(via)-1]
		initial := via[0]
		if !crossedOrigin && (!sameOrigin(initial.URL, nextReq.URL) || !sameOrigin(prev.URL, nextReq.URL)) {
			crossedOrigin = true
		}
		if crossedOrigin {
			nextReq.Header.Del("Authorization")
			nextReq.Header.Del("Proxy-Authorization")
			nextReq.Header.Del("Cookie")
		}

		if explicitReferer {
			if ref := initial.Header.Get("Referer"); ref != "" {
				nextReq.Header.Set("Referer", ref)
			}
		} else {
			nextReq.Header.Set("Referer", prev.URL.String())
		}

		return nil
	}
}

// SafeHTTPClient fetches web pages, oEmbed endpoints, and provider APIs over
// HTTP/HTTPS with SSRF protection, DNS-rebinding prevention (IP pinning),
// per-hop redirect validation, cross-origin credential scrubbing, timeouts,
// binary body skipping, and bounded decompression.
type SafeHTTPClient struct {
	opts      FetchOptions
	transport http.RoundTripper
}

// NewSafeHTTPClient creates a [*SafeHTTPClient] with an SSRF-safe transport.
func NewSafeHTTPClient(opts FetchOptions) *SafeHTTPClient {
	opts = opts.withDefaults()
	return &SafeHTTPClient{
		opts:      opts,
		transport: NewSafeTransport(opts),
	}
}

// NewSafeHTTPClientWithTransport creates a [*SafeHTTPClient] using a custom
// [http.RoundTripper] while retaining URL validation, redirect checks,
// cross-origin credential scrubbing, timeouts, and bounded body reading.
func NewSafeHTTPClientWithTransport(opts FetchOptions, transport http.RoundTripper) *SafeHTTPClient {
	opts = opts.withDefaults()
	if transport == nil {
		transport = NewSafeTransport(opts)
	}
	return &SafeHTTPClient{
		opts:      opts,
		transport: transport,
	}
}

// Policy returns the effective [URLPolicy] used by c.
func (c *SafeHTTPClient) Policy() URLPolicy {
	return c.opts.Policy
}

// EnforcesURLPolicy reports that [*SafeHTTPClient] enforces [URLPolicy]
// directly during URL validation, redirect checks, and IP-pinned dialing.
func (c *SafeHTTPClient) EnforcesURLPolicy() bool {
	return true
}

// Options returns a copy of c's effective [FetchOptions].
func (c *SafeHTTPClient) Options() FetchOptions {
	cp := c.opts
	if c.opts.DefaultHeaders != nil {
		cp.DefaultHeaders = c.opts.DefaultHeaders.Clone()
	}
	return cp
}

// Do executes req with full SSRF, redirect, timeout, binary-skip, and body-size
// protections.
func (c *SafeHTTPClient) Do(ctx context.Context, req HTTPRequest) (*HTTPResponse, error) {
	if _, err := c.opts.Policy.ValidateURL(req.URL); err != nil {
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, c.opts.Timeout)
	defer cancel()

	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	hreq, err := http.NewRequestWithContext(reqCtx, method, req.URL, nil)
	if err != nil {
		return nil, &Error{
			Kind:    ErrFetchFailed,
			Op:      "fetch",
			URL:     req.URL,
			Message: err.Error(),
			Err:     err,
		}
	}

	hreq.Header.Set("User-Agent", c.opts.UserAgent)
	hreq.Header.Set("Accept-Encoding", "gzip, deflate")
	for k, vals := range c.opts.DefaultHeaders {
		for i, v := range vals {
			if i == 0 {
				hreq.Header.Set(k, v)
			} else {
				hreq.Header.Add(k, v)
			}
		}
	}
	for k, vals := range req.Headers {
		for i, v := range vals {
			if i == 0 {
				hreq.Header.Set(k, v)
			} else {
				hreq.Header.Add(k, v)
			}
		}
	}

	explicitReferer := hreq.Header.Get("Referer") != ""

	httpClient := &http.Client{
		Transport:     c.transport,
		CheckRedirect: NewSafeCheckRedirect(c.opts, req.URL, explicitReferer, true),
	}

	resp, err := httpClient.Do(hreq)
	if err != nil {
		var embErr *Error
		if errors.As(err, &embErr) {
			return nil, embErr
		}
		return nil, &Error{
			Kind:    ErrFetchFailed,
			Op:      "fetch",
			URL:     req.URL,
			Message: err.Error(),
			Err:     err,
		}
	}
	defer resp.Body.Close()

	finalURL := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	headers := resp.Header.Clone()
	contentType := headers.Get("Content-Type")

	// Skip downloading binary bodies (images, videos, audio, PDFs, etc.),
	// matching embed/embed's CurlDispatcher binary guard so huge media URLs
	// still return headers/Content-Type for EmbedCode/Image detection without
	// transferring megabytes of binary payload.
	var body []byte
	if !IsBinaryContentType(contentType) {
		body, err = ReadBoundedHTTPBody(resp.Body, headers.Get("Content-Encoding"), c.opts.MaxResponseBytes)
		if err != nil {
			var embErr *Error
			if errors.As(err, &embErr) && embErr.URL == "" {
				embErr.URL = finalURL
			}
			return nil, err
		}
	}

	return &HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       body,
		FinalURL:   finalURL,
	}, nil
}

// IsBinaryContentType reports whether contentType denotes a non-textual binary
// resource (such as image/*, video/*, audio/*, application/octet-stream) whose
// response body should not be downloaded or parsed as HTML/JSON/XML.
//
// Empty Content-Type is treated as potentially textual so servers omitting the
// header still parse cleanly.
func IsBinaryContentType(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if ct == "" {
		return false
	}
	return !strings.Contains(ct, "text") &&
		!strings.Contains(ct, "html") &&
		!strings.Contains(ct, "json") &&
		!strings.Contains(ct, "xml")
}

// ReadBoundedHTTPBody reads up to maxBytes from r, transparently decoding gzip
// or deflate (zlib-wrapped or raw RFC 1951) Content-Encoding while capping BOTH
// raw wire bytes and decompressed output bytes to prevent decompression bombs.
func ReadBoundedHTTPBody(r io.Reader, contentEncoding string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultLimits().MaxResponseBytes
	}
	rawLimited := io.LimitReader(r, maxBytes+1)

	enc := strings.ToLower(strings.TrimSpace(contentEncoding))
	switch enc {
	case "", "identity":
		data, err := io.ReadAll(rawLimited)
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "read-body", Message: err.Error(), Err: err}
		}
		if int64(len(data)) > maxBytes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "read-body",
				Message: fmt.Sprintf("response body exceeds maximum %d bytes", maxBytes),
			}
		}
		return data, nil

	case "gzip", "x-gzip":
		gr, err := gzip.NewReader(rawLimited)
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "decompress", Message: "invalid gzip response: " + err.Error(), Err: err}
		}
		defer gr.Close()
		out, err := io.ReadAll(io.LimitReader(gr, maxBytes+1))
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "decompress", Message: err.Error(), Err: err}
		}
		if int64(len(out)) > maxBytes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "decompress",
				Message: fmt.Sprintf("decompressed response body exceeds maximum %d bytes", maxBytes),
			}
		}
		return out, nil

	case "deflate":
		rawBytes, err := io.ReadAll(rawLimited)
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "read-body", Message: err.Error(), Err: err}
		}
		if int64(len(rawBytes)) > maxBytes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "read-body",
				Message: fmt.Sprintf("response body exceeds maximum %d bytes", maxBytes),
			}
		}
		// HTTP "deflate" may be zlib-wrapped (RFC 1950) or raw deflate (RFC 1951).
		if zr, zerr := zlib.NewReader(strings.NewReader(string(rawBytes))); zerr == nil {
			defer zr.Close()
			out, rerr := io.ReadAll(io.LimitReader(zr, maxBytes+1))
			if rerr == nil {
				if int64(len(out)) > maxBytes {
					return nil, &Error{
						Kind:    ErrLimitExceeded,
						Op:      "decompress",
						Message: fmt.Sprintf("decompressed response body exceeds maximum %d bytes", maxBytes),
					}
				}
				return out, nil
			}
		}
		fr := flate.NewReader(strings.NewReader(string(rawBytes)))
		defer fr.Close()
		out, err := io.ReadAll(io.LimitReader(fr, maxBytes+1))
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "decompress", Message: err.Error(), Err: err}
		}
		if int64(len(out)) > maxBytes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "decompress",
				Message: fmt.Sprintf("decompressed response body exceeds maximum %d bytes", maxBytes),
			}
		}
		return out, nil

	default:
		data, err := io.ReadAll(rawLimited)
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "read-body", Message: err.Error(), Err: err}
		}
		if int64(len(data)) > maxBytes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "read-body",
				Message: fmt.Sprintf("response body exceeds maximum %d bytes", maxBytes),
			}
		}
		return data, nil
	}
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePortString(a) == effectivePortString(b)
}

func effectivePortString(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}
