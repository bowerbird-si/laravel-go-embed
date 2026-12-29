// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Version is the current package version.
const Version = "0.1.0-dev"

const defaultMaxConcurrency = 8

// Embed fetches web pages and extracts link-preview metadata (OpenGraph,
// Twitter Cards, oEmbed, JSON-LD, HTML meta tags, icons, feeds, and
// provider-specific embeds) with SSRF-safe defaults.
//
// PHP equivalent: Embed\Embed.
type Embed struct {
	client         HTTPClient
	fetchOpts      FetchOptions
	limits         Limits
	factory        *ExtractorFactory
	maxConcurrency int
	customClient   bool
}

// Option configures an [*Embed] instance created via [New].
type Option func(*configBuilder)

type configBuilder struct {
	fetchOpts      FetchOptions
	limits         Limits
	client         HTTPClient
	factory        *ExtractorFactory
	settings       map[string]any
	maxConcurrency int
	policySet      bool
	allowPrivate   *bool
	allowedHosts   []string
	hasHosts       bool
	allowedPorts   []int
	hasPorts       bool
	resolver       HostResolver
	disableRedirs  bool
	maxRedirects   *int
	maxRespBytes   *int64
}

// New creates a configured [*Embed] extractor. With no options, it uses
// [DefaultFetchOptions], [DefaultLimits], an SSRF-safe [SafeHTTPClient], and
// [NewExtractorFactory] with all 24 built-in provider adapters.
//
// PHP equivalent: new Embed\Embed().
func New(opts ...Option) (*Embed, error) {
	b := &configBuilder{
		fetchOpts:      DefaultFetchOptions(),
		limits:         DefaultLimits(),
		settings:       make(map[string]any),
		maxConcurrency: defaultMaxConcurrency,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}

	if b.limits.MaxRedirects > MaxAllowedRedirects {
		return nil, b.limits.Validate()
	}
	limits := b.limits.withDefaults()

	if b.maxRedirects != nil {
		if *b.maxRedirects < 0 || *b.maxRedirects > MaxAllowedRedirects {
			return nil, &Error{
				Kind:    ErrInvalidConfig,
				Op:      "config",
				Message: "max redirects must be between 0 and 50",
			}
		}
		limits.MaxRedirects = *b.maxRedirects
		b.fetchOpts.MaxRedirects = *b.maxRedirects
		if *b.maxRedirects == 0 {
			b.fetchOpts.DisableRedirects = true
		}
	} else {
		b.fetchOpts.MaxRedirects = limits.MaxRedirects
	}
	if b.disableRedirs {
		b.fetchOpts.DisableRedirects = true
		b.fetchOpts.MaxRedirects = 0
	}
	if b.maxRespBytes != nil {
		if *b.maxRespBytes <= 0 {
			return nil, &Error{
				Kind:    ErrInvalidConfig,
				Op:      "config",
				Message: "max response bytes must be > 0",
			}
		}
		limits.MaxResponseBytes = *b.maxRespBytes
		b.fetchOpts.MaxResponseBytes = *b.maxRespBytes
	} else {
		b.fetchOpts.MaxResponseBytes = limits.MaxResponseBytes
	}

	if b.maxConcurrency <= 0 {
		return nil, &Error{
			Kind:    ErrInvalidConfig,
			Op:      "config",
			Message: "max concurrency must be > 0",
		}
	}

	policy := b.fetchOpts.Policy
	if !b.policySet {
		policy = DefaultURLPolicy()
	}
	policy = policy.WithMaxURLLength(limits.MaxURLLength)
	if b.allowPrivate != nil && *b.allowPrivate {
		policy = policy.AllowPrivateNetworks()
	}
	if b.hasHosts {
		policy = policy.WithAllowedHosts(b.allowedHosts...)
	}
	if b.hasPorts {
		policy = policy.WithAllowedPorts(b.allowedPorts...)
	}
	if b.resolver != nil {
		policy = policy.WithResolver(b.resolver)
	}
	b.fetchOpts.Policy = policy
	b.fetchOpts.hasPolicy = true
	fetchOpts := b.fetchOpts.withDefaults()

	factory := b.factory
	if factory == nil {
		factory = NewExtractorFactory(b.settings)
	} else if len(b.settings) > 0 {
		merged := factory.Settings()
		for k, v := range b.settings {
			merged[k] = v
		}
		factory.SetSettings(merged)
	}

	client := b.client
	customClient := client != nil
	if client == nil {
		client = NewSafeHTTPClient(fetchOpts)
	}
	if pec, ok := client.(PolicyEnforcingClient); ok && pec.EnforcesURLPolicy() {
		customClient = false
	}

	return &Embed{
		client:         client,
		fetchOpts:      fetchOpts,
		limits:         limits,
		factory:        factory,
		maxConcurrency: b.maxConcurrency,
		customClient:   customClient,
	}, nil
}

// WithHTTPClient overrides the [HTTPClient] used for all requests.
// Even with a custom client, [Embed] still enforces its [URLPolicy] before
// dispatching requests (matching embed/embed's Crawler custom-client guard).
func WithHTTPClient(client HTTPClient) Option {
	return func(b *configBuilder) {
		b.client = client
	}
}

// WithURLPolicy sets the [URLPolicy] applied to all outgoing requests.
func WithURLPolicy(policy URLPolicy) Option {
	return func(b *configBuilder) {
		b.fetchOpts.Policy = policy
		b.policySet = true
	}
}

// WithLimits sets parsing and HTTP [Limits]. Non-positive fields keep their defaults.
func WithLimits(limits Limits) Option {
	return func(b *configBuilder) {
		b.limits = limits
	}
}

// WithFetchOptions sets base [FetchOptions] for the default [SafeHTTPClient].
func WithFetchOptions(opts FetchOptions) Option {
	return func(b *configBuilder) {
		b.fetchOpts = opts
		if opts.hasPolicy || opts.Policy.allowPrivate || len(opts.Policy.allowedHosts) > 0 || opts.Policy.allowedPorts != nil || opts.Policy.resolver != nil {
			b.policySet = true
		}
	}
}

// WithTimeout sets the total wall-clock timeout per HTTP request.
func WithTimeout(d time.Duration) Option {
	return func(b *configBuilder) {
		b.fetchOpts.Timeout = d
	}
}

// WithConnectTimeout sets the TCP dial timeout.
func WithConnectTimeout(d time.Duration) Option {
	return func(b *configBuilder) {
		b.fetchOpts.ConnectTimeout = d
	}
}

// WithTLSHandshakeTimeout sets the TLS handshake timeout.
func WithTLSHandshakeTimeout(d time.Duration) Option {
	return func(b *configBuilder) {
		b.fetchOpts.TLSHandshakeTimeout = d
	}
}

// WithMaxRedirects sets the maximum HTTP redirect hops per request (0 disables redirects).
func WithMaxRedirects(n int) Option {
	return func(b *configBuilder) {
		v := n
		b.maxRedirects = &v
	}
}

// WithMaxResponseBytes sets the maximum raw and decompressed HTTP body size in bytes.
func WithMaxResponseBytes(n int64) Option {
	return func(b *configBuilder) {
		v := n
		b.maxRespBytes = &v
	}
}

// WithUserAgent sets the outgoing HTTP User-Agent header.
func WithUserAgent(ua string) Option {
	return func(b *configBuilder) {
		b.fetchOpts.UserAgent = ua
	}
}

// WithDefaultHeaders merges extra headers onto every outgoing HTTP request.
func WithDefaultHeaders(headers http.Header) Option {
	return func(b *configBuilder) {
		if b.fetchOpts.DefaultHeaders == nil {
			b.fetchOpts.DefaultHeaders = make(http.Header)
		}
		for k, vals := range headers {
			for i, v := range vals {
				if i == 0 {
					b.fetchOpts.DefaultHeaders.Set(k, v)
				} else {
					b.fetchOpts.DefaultHeaders.Add(k, v)
				}
			}
		}
	}
}

// WithAllowPrivateNetworks controls whether non-public IP addresses are allowed.
func WithAllowPrivateNetworks(allow bool) Option {
	return func(b *configBuilder) {
		v := allow
		b.allowPrivate = &v
	}
}

// WithAllowedHosts configures hosts or `*.suffix` patterns permitted to resolve
// to non-public addresses.
func WithAllowedHosts(hosts ...string) Option {
	return func(b *configBuilder) {
		b.allowedHosts = append([]string(nil), hosts...)
		b.hasHosts = true
	}
}

// WithAllowedPorts restricts effective HTTP(S) ports (80/443 when omitted).
func WithAllowedPorts(ports ...int) Option {
	return func(b *configBuilder) {
		b.allowedPorts = append([]int(nil), ports...)
		b.hasPorts = true
	}
}

// WithHostResolver overrides DNS resolution in [URLPolicy] and [NewSafeTransport].
func WithHostResolver(r HostResolver) Option {
	return func(b *configBuilder) {
		b.resolver = r
	}
}

// WithSettings merges provider/detector settings (such as `twitch:parent`,
// `mastodon:iframe`, `oembed:query_parameters`, `facebook:token`,
// `instagram:token`, `twitter:token`).
func WithSettings(settings map[string]any) Option {
	return func(b *configBuilder) {
		for k, v := range settings {
			b.settings[k] = v
		}
	}
}

// WithSetting sets a single provider or detector setting key.
func WithSetting(key string, value any) Option {
	return func(b *configBuilder) {
		b.settings[key] = value
	}
}

// WithExtractorFactory installs a custom [*ExtractorFactory].
func WithExtractorFactory(factory *ExtractorFactory) Option {
	return func(b *configBuilder) {
		b.factory = factory
	}
}

// WithMaxConcurrency sets the maximum parallel fetches used by [Embed.GetMulti].
func WithMaxConcurrency(n int) Option {
	return func(b *configBuilder) {
		b.maxConcurrency = n
	}
}

// Limits returns a copy of e's effective [Limits].
func (e *Embed) Limits() Limits {
	return e.limits
}

// FetchOptions returns a copy of e's effective [FetchOptions].
func (e *Embed) FetchOptions() FetchOptions {
	cp := e.fetchOpts
	if e.fetchOpts.DefaultHeaders != nil {
		cp.DefaultHeaders = e.fetchOpts.DefaultHeaders.Clone()
	}
	return cp
}

// Factory returns e's [*ExtractorFactory].
//
// PHP equivalent: Embed\Embed::getExtractorFactory().
func (e *Embed) Factory() *ExtractorFactory {
	return e.factory
}

// SetSettings replaces the settings on e's [ExtractorFactory].
//
// PHP equivalent: Embed\Embed::setSettings().
func (e *Embed) SetSettings(settings map[string]any) {
	e.factory.SetSettings(settings)
}

// Get fetches rawURL and returns an [*Extractor] populated with its metadata.
//
// If the page declares no oEmbed data and includes a `<meta http-equiv="refresh">`
// redirect, Get follows it at most once through the same SSRF policy (returning
// the original extractor if the refresh target is blocked).
//
// PHP equivalent: Embed\Embed::get().
func (e *Embed) Get(ctx context.Context, rawURL string) (*Extractor, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	parsed, err := url.Parse(encodeURLSpaces(rawURL))
	if err != nil || parsed.Scheme == "" {
		if _, verr := e.fetchOpts.Policy.ValidateURL(rawURL); verr != nil {
			return nil, verr
		}
		return nil, &Error{Kind: ErrInvalidURL, Op: "get", URL: DiagnosticURL(rawURL), Message: "malformed URL", Err: diagnosticCause(err)}
	}

	normalized := e.factory.NormalizeURI(parsed)
	targetURL := normalized.String()

	resp, err := e.doRequest(ctx, HTTPRequest{
		Method: http.MethodGet,
		URL:    targetURL,
	})
	if err != nil {
		return nil, err
	}
	return e.extract(ctx, normalized, resp, true)
}

// GetMulti fetches multiple URLs concurrently (bounded by [WithMaxConcurrency])
// and returns the extractors and per-URL errors in the exact input order.
//
// PHP equivalent: Embed\Embed::getMulti().
func (e *Embed) GetMulti(ctx context.Context, urls ...string) ([]*Extractor, []error) {
	if ctx == nil {
		ctx = context.Background()
	}
	n := len(urls)
	extractors := make([]*Extractor, n)
	errs := make([]error, n)
	if n == 0 {
		return extractors, errs
	}

	sem := make(chan struct{}, e.maxConcurrency)
	var wg sync.WaitGroup
	for i, raw := range urls {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ex, err := e.Get(ctx, u)
			extractors[idx] = ex
			errs[idx] = err
		}(i, raw)
	}
	wg.Wait()
	return extractors, errs
}

// ExtractFromResponse runs the extraction pipeline directly on an already-fetched
// [*HTTPResponse] without issuing an initial network request. Secondary requests
// (oEmbed, provider APIs, meta-refresh) still use e's configured [HTTPClient].
func (e *Embed) ExtractFromResponse(ctx context.Context, requestURL string, resp *HTTPResponse) (*Extractor, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if resp == nil {
		return nil, &Error{Kind: ErrInvalidConfig, Op: "extract", Message: "response is nil"}
	}
	parsed, err := url.Parse(encodeURLSpaces(requestURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, &Error{Kind: ErrInvalidURL, Op: "extract", URL: DiagnosticURL(requestURL), Message: "malformed request URL", Err: diagnosticCause(err)}
	}
	normalized := e.factory.NormalizeURI(parsed)
	return e.extract(ctx, normalized, resp, false)
}

func (e *Embed) doRequest(ctx context.Context, req HTTPRequest) (*HTTPResponse, error) {
	if e.customClient {
		if _, _, err := e.fetchOpts.Policy.Validate(ctx, req.URL); err != nil {
			return nil, err
		}
	}
	return e.client.Do(ctx, req)
}

func (e *Embed) guardedClient() HTTPClient {
	if !e.customClient {
		return e.client
	}
	return HTTPClientFunc(func(ctx context.Context, req HTTPRequest) (*HTTPResponse, error) {
		return e.doRequest(ctx, req)
	})
}

func (e *Embed) extract(ctx context.Context, reqURI *url.URL, resp *HTTPResponse, followMetaRefresh bool) (*Extractor, error) {
	effectiveURI := reqURI
	if resp != nil {
		if cl := resp.Headers.Get("Content-Location"); cl != "" {
			if parsed, err := url.Parse(encodeURLSpaces(cl)); err == nil && parsed.Scheme != "" && parsed.Host != "" {
				effectiveURI = parsed
			}
		} else if resp.FinalURL != "" {
			if parsed, err := url.Parse(encodeURLSpaces(resp.FinalURL)); err == nil && parsed.Scheme != "" && parsed.Host != "" {
				effectiveURI = parsed
			}
		}
	}

	ex := e.factory.CreateExtractor(ctx, effectiveURI, reqURI, resp, e.guardedClient(), e.limits)
	if !followMetaRefresh || !mustMetaRedirect(ex) {
		return ex, nil
	}

	redirectURI := ex.Redirect()
	if redirectURI == nil {
		return ex, nil
	}

	nextResp, err := e.doRequest(ctx, HTTPRequest{
		Method: http.MethodGet,
		URL:    redirectURI.String(),
	})
	if err != nil {
		if errors.Is(err, ErrBlockedURL) {
			return ex, nil
		}
		return nil, err
	}
	return e.extract(ctx, redirectURI, nextResp, false)
}

func mustMetaRedirect(ex *Extractor) bool {
	if len(ex.OEmbed().All()) > 0 {
		return false
	}
	return ex.Redirect() != nil
}
