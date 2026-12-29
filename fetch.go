// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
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
	// Default: 5,000,000 bytes.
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

	tr := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	tr.Proxy = nil // Never bypass IP validation via ambient HTTP_PROXY/HTTPS_PROXY.
	tr.TLSHandshakeTimeout = opts.TLSHandshakeTimeout
	tr.ResponseHeaderTimeout = opts.Timeout
	tr.DisableCompression = true // Bounded gzip/deflate decoding happens in ReadBoundedHTTPBody.
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, opts.ConnectTimeout)
		defer cancel()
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
//     previous URL without its fragment for same-origin hops, the origin for
//     other hops and nothing for HTTPS to HTTP redirects.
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
				URL:     DiagnosticURL(initialURL),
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
						URL:     DiagnosticURL(initialURL),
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
			if prev.URL.Scheme == "https" && nextReq.URL.Scheme == "http" {
				nextReq.Header.Del("Referer")
				return nil
			}
			ref := *prev.URL
			ref.Fragment, ref.RawFragment = "", ""
			if !sameOrigin(prev.URL, nextReq.URL) {
				ref = url.URL{Scheme: ref.Scheme, Host: ref.Host, Path: "/"}
			}
			nextReq.Header.Set("Referer", ref.String())
		}

		return nil
	}
}

// SafeHTTPClient fetches web pages, oEmbed endpoints, and provider APIs over
// HTTP/HTTPS with SSRF protection, DNS-rebinding prevention (IP pinning),
// per-hop redirect validation, cross-origin credential scrubbing, timeouts,
// binary body skipping, and bounded decompression.
type SafeHTTPClient struct {
	customTransport bool
	opts            FetchOptions
	transport       http.RoundTripper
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
// The supplied transport is responsible for pinning connections to validated addresses.
func NewSafeHTTPClientWithTransport(opts FetchOptions, transport http.RoundTripper) *SafeHTTPClient {
	if transport == nil {
		return NewSafeHTTPClient(opts)
	}
	opts = opts.withDefaults()
	return &SafeHTTPClient{
		opts:      opts,
		transport: transport, customTransport: true,
	}
}

// Policy returns the effective [URLPolicy] used by c.
func (c *SafeHTTPClient) Policy() URLPolicy {
	return c.opts.Policy
}

// EnforcesURLPolicy reports that [*SafeHTTPClient] enforces [URLPolicy]
// before dispatch and on redirects. Only the built-in transport guarantees pinning.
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

	reqCtx, cancel := context.WithTimeout(ctx, c.opts.Timeout)
	defer cancel()
	if c.customTransport {
		if _, _, err := c.opts.Policy.Validate(reqCtx, req.URL); err != nil {
			return nil, err
		}
	} else if _, err := c.opts.Policy.ValidateURL(req.URL); err != nil {
		return nil, err
	}

	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	hreq, err := http.NewRequestWithContext(reqCtx, method, req.URL, nil)
	if err != nil {
		return nil, NewFetchError(req.URL, err)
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
		return nil, NewFetchError(req.URL, err)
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
				embErr.URL = DiagnosticURL(finalURL)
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
	readLimit := maxBytes
	if readLimit < math.MaxInt64 {
		readLimit++
	}
	read := func(src io.Reader, op string) ([]byte, error) {
		data, err := io.ReadAll(io.LimitReader(src, readLimit))
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: op, Message: "response read failed", Err: diagnosticCause(err)}
		}
		if int64(len(data)) > maxBytes {
			return nil, &Error{Kind: ErrLimitExceeded, Op: op, Message: fmt.Sprintf("response body exceeds maximum %d bytes", maxBytes)}
		}
		return data, nil
	}
	raw, err := read(r, "read-body")
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(contentEncoding)) {
	case "gzip", "x-gzip":
		gr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, &Error{Kind: ErrFetchFailed, Op: "decompress", Message: "invalid gzip response", Err: diagnosticCause(err)}
		}
		defer gr.Close()
		return read(gr, "decompress")
	case "deflate":
		// Accept both zlib-wrapped and raw deflate streams.
		if zr, err := zlib.NewReader(bytes.NewReader(raw)); err == nil {
			defer zr.Close()
			if out, err := read(zr, "decompress"); err == nil || errors.Is(err, ErrLimitExceeded) {
				return out, err
			}
		}
		fr := flate.NewReader(bytes.NewReader(raw))
		defer fr.Close()
		return read(fr, "decompress")
	default:
		return raw, nil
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
