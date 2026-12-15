package laravelembed

import (
	"context"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"

	embed "github.com/bowerbird-si/laravel-go-embed"
)

// Package installs link-preview and metadata extraction into a Laravel for Go
// application. Its zero value installs [DefaultConfig]. Register builds fresh
// immutable state per application, so one Package value can be shared across
// parallel tests.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package]. Each configure callback runs after EMBED_*
// environment variables have been loaded:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravelembed.New(func(cfg *laravelembed.Config) {
//				cfg.TwitchParent = "example.com"
//			}),
//		},
//	}
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register validates configuration and installs the embed service into app.
// Returns an error on malformed EMBED_* environment variables or invalid
// configuration, stopping startup fail-closed.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelembed: package is nil; construct it with New")
	}

	cfg := DefaultConfig()
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return fmt.Errorf("laravelembed: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}

	svc, err := newService(cfg)
	if err != nil {
		return fmt.Errorf("laravelembed: %w", err)
	}

	app.Services(svc)
	return nil
}

type service struct {
	config Config
	embed  *embed.Embed
}

func newService(cfg Config) (*service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	limits := cfg.Limits
	if cfg.MaxRedirects >= 0 {
		limits.MaxRedirects = cfg.MaxRedirects
	}

	settings := make(map[string]any)
	for k, v := range cfg.Settings {
		settings[k] = v
	}
	if cfg.MastodonIframe {
		settings["mastodon:iframe"] = true
	}
	if cfg.TwitchParent != "" {
		settings["twitch:parent"] = cfg.TwitchParent
	}
	if cfg.FacebookToken != "" {
		settings["facebook:token"] = cfg.FacebookToken
	}
	if cfg.InstagramToken != "" {
		settings["instagram:token"] = cfg.InstagramToken
	}
	if cfg.TwitterToken != "" {
		settings["twitter:token"] = cfg.TwitterToken
	}
	if len(cfg.OEmbedQueryParameters) > 0 {
		params := make(map[string]string, len(cfg.OEmbedQueryParameters))
		for k, v := range cfg.OEmbedQueryParameters {
			params[k] = v
		}
		settings["oembed:query_parameters"] = params
	}

	baseOpts := []embed.Option{
		embed.WithLimits(limits),
		embed.WithTimeout(cfg.Timeout),
		embed.WithConnectTimeout(cfg.ConnectTimeout),
		embed.WithTLSHandshakeTimeout(cfg.TLSHandshakeTimeout),
		embed.WithMaxRedirects(cfg.MaxRedirects),
		embed.WithUserAgent(cfg.UserAgent),
		embed.WithAllowPrivateNetworks(cfg.AllowPrivateNetworks),
		embed.WithMaxConcurrency(cfg.MaxConcurrency),
		embed.WithSettings(settings),
	}
	if len(cfg.DefaultHeaders) > 0 {
		baseOpts = append(baseOpts, embed.WithDefaultHeaders(cfg.DefaultHeaders))
	}
	if len(cfg.AllowedHosts) > 0 {
		baseOpts = append(baseOpts, embed.WithAllowedHosts(cfg.AllowedHosts...))
	}
	if cfg.AllowedPorts != nil {
		baseOpts = append(baseOpts, embed.WithAllowedPorts(cfg.AllowedPorts...))
	}
	if cfg.HostResolver != nil {
		baseOpts = append(baseOpts, embed.WithHostResolver(cfg.HostResolver))
	}

	probeOpts := make([]embed.Option, 0, len(baseOpts)+len(cfg.EmbedOptions))
	probeOpts = append(probeOpts, baseOpts...)
	probeOpts = append(probeOpts, cfg.EmbedOptions...)

	probe, err := embed.New(probeOpts...)
	if err != nil {
		return nil, err
	}
	effectiveFetch := probe.FetchOptions()
	if cfg.MaxRedirects == 0 {
		effectiveFetch.MaxRedirects = 0
		effectiveFetch.DisableRedirects = true
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = newLaravelHTTPClient(effectiveFetch)
	}

	// Install the Laravel HTTP client BEFORE cfg.EmbedOptions so explicit
	// embed.WithHTTPClient(...) in EmbedOptions retains precedence.
	finalOpts := make([]embed.Option, 0, len(baseOpts)+len(cfg.EmbedOptions)+1)
	finalOpts = append(finalOpts, baseOpts...)
	finalOpts = append(finalOpts, embed.WithHTTPClient(httpClient))
	finalOpts = append(finalOpts, cfg.EmbedOptions...)

	em, err := embed.New(finalOpts...)
	if err != nil {
		return nil, err
	}

	return &service{
		config: cfg,
		embed:  em,
	}, nil
}

func serviceFrom(ctx context.Context) *service {
	return laravel.ServicesOf[*service](ctx)
}

// From returns the application's registered [*embed.Embed] extractor.
// Panics if ctx carries no application that registered [Package].
func From(ctx context.Context) *embed.Embed {
	return serviceFrom(ctx).embed
}

// ConfigFrom returns a copy of the application's validated [Config].
func ConfigFrom(ctx context.Context) Config {
	return serviceFrom(ctx).config
}

// Get fetches rawURL through the application's SSRF-safe Laravel HTTP client
// and returns an [*embed.Extractor] with its extracted metadata.
func Get(ctx context.Context, rawURL string) (*embed.Extractor, error) {
	return From(ctx).Get(ctx, rawURL)
}

// GetMulti fetches multiple URLs concurrently through the application's
// SSRF-safe Laravel HTTP client, preserving input order.
func GetMulti(ctx context.Context, urls ...string) ([]*embed.Extractor, []error) {
	return From(ctx).GetMulti(ctx, urls...)
}

// ExtractFromResponse runs the extraction pipeline against an already-fetched
// [*embed.HTTPResponse] using the application's extractor.
func ExtractFromResponse(ctx context.Context, requestURL string, resp *embed.HTTPResponse) (*embed.Extractor, error) {
	return From(ctx).ExtractFromResponse(ctx, requestURL, resp)
}
