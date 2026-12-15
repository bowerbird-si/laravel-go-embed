package laravelembed

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"

	embed "github.com/bowerbird-si/laravel-go-embed"
)

// MaxConfigTimeout bounds EMBED_TIMEOUT, EMBED_CONNECT_TIMEOUT, and
// EMBED_TLS_HANDSHAKE_TIMEOUT.
const MaxConfigTimeout = 10 * time.Minute

// Config holds Laravel for Go embed settings. [New] loads EMBED_* environment
// variables first, then applies any configure callbacks in order.
type Config struct {
	// Timeout is the total wall-clock timeout for each HTTP fetch
	// (EMBED_TIMEOUT, default 10s).
	Timeout time.Duration

	// ConnectTimeout is the TCP dial timeout
	// (EMBED_CONNECT_TIMEOUT, default 10s).
	ConnectTimeout time.Duration

	// TLSHandshakeTimeout bounds the TLS handshake
	// (EMBED_TLS_HANDSHAKE_TIMEOUT, default 5s).
	TLSHandshakeTimeout time.Duration

	// MaxRedirects caps HTTP redirects followed per fetch
	// (EMBED_MAX_REDIRECTS, default 10, max 50).
	MaxRedirects int

	// UserAgent sets the outgoing HTTP User-Agent header
	// (EMBED_USER_AGENT, default embed.DefaultUserAgent).
	UserAgent string

	// DefaultHeaders merges extra headers onto every outgoing HTTP request.
	DefaultHeaders http.Header

	// AllowPrivateNetworks allows fetching loopback, private, and link-local
	// hosts (EMBED_ALLOW_PRIVATE_NETWORKS, default false). Leave false in
	// production unless fetching explicitly trusted internal URLs.
	AllowPrivateNetworks bool

	// AllowedHosts lists hosts or `*.suffix` patterns permitted to resolve to
	// non-public addresses (EMBED_ALLOWED_HOSTS, comma-separated).
	AllowedHosts []string

	// AllowedPorts restricts effective HTTP(S) ports (80/443 when omitted).
	// Nil allows any non-zero port (EMBED_ALLOWED_PORTS, comma-separated).
	AllowedPorts []int

	// MaxConcurrency bounds concurrent fetches in [GetMulti]
	// (EMBED_MAX_CONCURRENCY, default 8).
	MaxConcurrency int

	// MastodonIframe enables converting Mastodon oEmbed blockquotes to
	// sandboxed same-host iframes (EMBED_MASTODON_IFRAME, default false).
	MastodonIframe bool

	// TwitchParent sets the required `parent` domain for Twitch iframe embeds
	// (EMBED_TWITCH_PARENT).
	TwitchParent string

	// FacebookToken sets the optional Graph API access token for Facebook
	// oEmbed requests (EMBED_FACEBOOK_TOKEN). Redacted from logs/String().
	FacebookToken string

	// InstagramToken sets the optional Graph API access token for Instagram
	// oEmbed requests (EMBED_INSTAGRAM_TOKEN). Redacted from logs/String().
	InstagramToken string

	// TwitterToken sets the optional Bearer token for Twitter API v2 lookups
	// (EMBED_TWITTER_TOKEN). Redacted from logs/String().
	TwitterToken string

	// OEmbedQueryParameters appends extra query parameters to oEmbed requests.
	OEmbedQueryParameters map[string]string

	// Settings merges arbitrary extra provider/detector settings.
	Settings map[string]any

	// Limits overrides HTML/JSON/XML/HTTP safety bounds. Zero fields fall back
	// to [embed.DefaultLimits].
	Limits embed.Limits

	// HostResolver overrides DNS resolution used by the SSRF-safe transport.
	HostResolver embed.HostResolver

	// HTTPClient overrides the default Laravel HTTP client adapter.
	HTTPClient embed.HTTPClient

	// EmbedOptions appends extra core [embed.Option] values.
	EmbedOptions []embed.Option
}

// DefaultConfig returns secure defaults matching the core [embed] package.
func DefaultConfig() Config {
	limits := embed.DefaultLimits()
	fetchOpts := embed.DefaultFetchOptions()
	return Config{
		Timeout:              fetchOpts.Timeout,
		ConnectTimeout:       fetchOpts.ConnectTimeout,
		TLSHandshakeTimeout:  fetchOpts.TLSHandshakeTimeout,
		MaxRedirects:         limits.MaxRedirects,
		UserAgent:            fetchOpts.UserAgent,
		AllowPrivateNetworks: false,
		MaxConcurrency:       8,
		Limits:               limits,
	}
}

// Validate checks every field in c and fails closed on invalid configuration.
func (c Config) Validate() error {
	if c.Timeout <= 0 || c.Timeout > MaxConfigTimeout {
		return invalidConfig("timeout must be > 0 and <= %s", MaxConfigTimeout)
	}
	if c.ConnectTimeout <= 0 || c.ConnectTimeout > MaxConfigTimeout {
		return invalidConfig("connect_timeout must be > 0 and <= %s", MaxConfigTimeout)
	}
	if c.TLSHandshakeTimeout <= 0 || c.TLSHandshakeTimeout > MaxConfigTimeout {
		return invalidConfig("tls_handshake_timeout must be > 0 and <= %s", MaxConfigTimeout)
	}
	if c.MaxRedirects < 0 || c.MaxRedirects > embed.MaxAllowedRedirects {
		return invalidConfig("max_redirects must be between 0 and %d", embed.MaxAllowedRedirects)
	}
	if strings.ContainsAny(c.UserAgent, "\r\n") {
		return invalidConfig("user_agent must not contain CR or LF characters")
	}
	if c.MaxConcurrency <= 0 || c.MaxConcurrency > 128 {
		return invalidConfig("max_concurrency must be between 1 and 128")
	}
	for _, p := range c.AllowedPorts {
		if p <= 0 || p > 65535 {
			return invalidConfig("allowed_ports entry %d must be between 1 and 65535", p)
		}
	}
	if err := c.Limits.Validate(); err != nil {
		return err
	}
	return nil
}

// String formats non-sensitive configuration fields for diagnostics.
// Provider API tokens are always redacted.
func (c Config) String() string {
	return fmt.Sprintf(
		"laravelembed.Config{Timeout:%s, ConnectTimeout:%s, MaxRedirects:%d, AllowPrivateNetworks:%t, MaxConcurrency:%d, MastodonIframe:%t, HasFacebookToken:%t, HasInstagramToken:%t, HasTwitterToken:%t}",
		c.Timeout, c.ConnectTimeout, c.MaxRedirects, c.AllowPrivateNetworks,
		c.MaxConcurrency, c.MastodonIframe,
		c.FacebookToken != "", c.InstagramToken != "", c.TwitterToken != "",
	)
}

// GoString formats non-sensitive configuration fields.
func (c Config) GoString() string { return c.String() }

// LogValue formats non-sensitive configuration fields for log/slog.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// readFrom loads EMBED_* variables from env, recording parse errors on env so
// application startup fails closed on malformed values.
func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	c.Timeout = env.Value("EMBED_TIMEOUT", c.Timeout, parseEnvTimeout)
	c.ConnectTimeout = env.Value("EMBED_CONNECT_TIMEOUT", c.ConnectTimeout, parseEnvTimeout)
	c.TLSHandshakeTimeout = env.Value("EMBED_TLS_HANDSHAKE_TIMEOUT", c.TLSHandshakeTimeout, parseEnvTimeout)
	c.MaxRedirects = env.Int("EMBED_MAX_REDIRECTS", c.MaxRedirects)
	if ua, ok := env.Lookup("EMBED_USER_AGENT"); ok {
		c.UserAgent = ua
	}
	c.AllowPrivateNetworks = env.Value("EMBED_ALLOW_PRIVATE_NETWORKS", c.AllowPrivateNetworks, parseEnvBool)
	if rawHosts, ok := env.Lookup("EMBED_ALLOWED_HOSTS"); ok && strings.TrimSpace(rawHosts) != "" {
		var hosts []string
		for _, h := range strings.Split(rawHosts, ",") {
			if trimmed := strings.TrimSpace(h); trimmed != "" {
				hosts = append(hosts, trimmed)
			}
		}
		c.AllowedHosts = hosts
	}
	c.AllowedPorts = env.Value("EMBED_ALLOWED_PORTS", c.AllowedPorts, parseEnvPorts)
	c.MaxConcurrency = env.Int("EMBED_MAX_CONCURRENCY", c.MaxConcurrency)
	c.MastodonIframe = env.Value("EMBED_MASTODON_IFRAME", c.MastodonIframe, parseEnvBool)
	c.TwitchParent = env.String("EMBED_TWITCH_PARENT", c.TwitchParent)
	c.FacebookToken = env.String("EMBED_FACEBOOK_TOKEN", c.FacebookToken)
	c.InstagramToken = env.String("EMBED_INSTAGRAM_TOKEN", c.InstagramToken)
	c.TwitterToken = env.String("EMBED_TWITTER_TOKEN", c.TwitterToken)
	c.Limits.MaxResponseBytes = env.Value("EMBED_MAX_RESPONSE_BYTES", c.Limits.MaxResponseBytes, parsePositiveInt64)
}

func invalidConfig(format string, args ...any) error {
	return &embed.Error{
		Kind:    embed.ErrInvalidConfig,
		Op:      "config",
		Message: fmt.Sprintf(format, args...),
	}
}

func parseEnvBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, errors.New("isn't a boolean ('true'/'false'/'1'/'0'/'on'/'off'/'yes'/'no')")
	}
}

func parseEnvTimeout(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, errors.New("isn't a positive number of seconds or Go duration")
	}
	if isAllDigits(trimmed) {
		const maxSecs = int64(MaxConfigTimeout / time.Second)
		secs, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil || secs <= 0 || secs > maxSecs {
			return 0, fmt.Errorf("isn't a positive timeout up to %s", MaxConfigTimeout)
		}
		return time.Duration(secs) * time.Second, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil || d <= 0 || d > MaxConfigTimeout {
		return 0, fmt.Errorf("isn't a positive timeout up to %s", MaxConfigTimeout)
	}
	return d, nil
}

func parseEnvPorts(raw string) ([]int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	ports := make([]int, 0, len(parts))
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 || v > 65535 {
			return nil, fmt.Errorf("port %q must be an integer between 1 and 65535", s)
		}
		ports = append(ports, v)
	}
	return ports, nil
}

func parsePositiveInt64(raw string) (int64, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || v <= 0 {
		return 0, errors.New("isn't a positive integer")
	}
	return v, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
