package laravelembed

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/httpclient"

	embed "github.com/bowerbird-si/laravel-go-embed"
)

// laravelHTTPClient adapts Laravel for Go's [httpclient] to [embed.HTTPClient]
// while enforcing SSRF protection (via [embed.NewSafeTransport]), redirect
// validation and cross-origin credential scrubbing (via
// [embed.NewSafeCheckRedirect]), timeouts, binary body skipping, and bounded
// compressed/uncompressed response reading.
type laravelHTTPClient struct {
	opts      embed.FetchOptions
	transport http.RoundTripper
}

func newLaravelHTTPClient(opts embed.FetchOptions) *laravelHTTPClient {
	return &laravelHTTPClient{
		opts:      opts,
		transport: embed.NewSafeTransport(opts),
	}
}

// EnforcesURLPolicy reports that laravelHTTPClient enforces URLPolicy during
// ValidateURL, CheckRedirect, and NewSafeTransport's IP-pinned DialContext.
func (c *laravelHTTPClient) EnforcesURLPolicy() bool {
	return true
}

// Do executes req through Laravel for Go's [httpclient] in ctx, retaining full
// SSRF, redirect, timeout, binary-skip, and size protections. Fakes installed
// via go.laravel.com/httpclienttest automatically intercept requests sent
// through the configured transport.
func (c *laravelHTTPClient) Do(ctx context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
	if _, err := c.opts.Policy.ValidateURL(req.URL); err != nil {
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, c.opts.Timeout)
	defer cancel()

	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	mergedHeaders := make(http.Header)
	for k, vals := range c.opts.DefaultHeaders {
		for _, v := range vals {
			mergedHeaders.Add(k, v)
		}
	}
	for k, vals := range req.Headers {
		mergedHeaders.Del(k)
		for _, v := range vals {
			mergedHeaders.Add(k, v)
		}
	}
	explicitReferer := mergedHeaders.Get("Referer") != ""

	// Real dials validate post-DNS IPs and pin them inside NewSafeTransport.DialContext
	// on every hop; checkDNS is false here so httpclienttest.Fake works without real DNS
	// while URL/scheme/localhost/IP-literal/zoned-IPv6/port/userinfo/credential-scrubbing
	// checks run on every redirect hop.
	checkRedirect := embed.NewSafeCheckRedirect(c.opts, req.URL, explicitReferer, false)

	// Note: do NOT call .ConnectTimeout(...) after .Transport(c.transport),
	// because httpclient.Client.ConnectTimeout resets transport to the default
	// pool. ConnectTimeout is already enforced by NewSafeTransport's dialer.
	client := httpclient.Transport(c.transport).
		Timeout(c.opts.Timeout).
		TotalTimeout(c.opts.Timeout).
		CheckRedirect(checkRedirect).
		UserAgent(c.opts.UserAgent).
		Header("Accept-Encoding", "gzip, deflate")

	for k, vals := range mergedHeaders {
		if len(vals) == 0 {
			continue
		}
		client = client.Header(k, strings.Join(vals, ", "))
	}

	resp, err := client.Stream(reqCtx, method, req.URL)
	if err != nil {
		var embErr *embed.Error
		if errors.As(err, &embErr) {
			return nil, embErr
		}
		return nil, &embed.Error{
			Kind:    embed.ErrFetchFailed,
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
	var body []byte
	if !embed.IsBinaryContentType(headers.Get("Content-Type")) {
		body, err = embed.ReadBoundedHTTPBody(resp.Body, headers.Get("Content-Encoding"), c.opts.MaxResponseBytes)
		if err != nil {
			var embErr *embed.Error
			if errors.As(err, &embErr) && embErr.URL == "" {
				embErr.URL = finalURL
			}
			return nil, err
		}
	}

	return &embed.HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       body,
		FinalURL:   finalURL,
	}, nil
}
