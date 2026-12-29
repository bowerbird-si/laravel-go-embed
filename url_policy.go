// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

// HostResolver resolves a hostname to IP addresses. [*net.Resolver] implements it.
type HostResolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// ResolverFunc adapts a plain function into a [HostResolver].
type ResolverFunc func(ctx context.Context, network, host string) ([]netip.Addr, error)

// LookupNetIP invokes f.
func (f ResolverFunc) LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error) {
	return f(ctx, network, host)
}

// URLPolicy decides whether an absolute http(s) URL may be requested.
//
// Values are immutable; each builder method returns a new copy. By default,
// only http and https schemes are allowed, embedded credentials and control
// characters are rejected, port 0 is rejected, and every resolved IP address
// (including IPv4/IPv6 literals and inet_aton spellings) must be globally public.
//
// PHP equivalent: Embed\Http\UrlPolicy.
type URLPolicy struct {
	allowPrivate bool
	allowedHosts []string
	allowedPorts []int // nil means any valid non-zero port
	resolver     HostResolver
	maxURLLength int
}

// DefaultURLPolicy returns the default SSRF-safe [URLPolicy] blocking all
// non-public IP addresses.
//
// PHP equivalent: Embed\Http\UrlPolicy::default().
func DefaultURLPolicy() URLPolicy {
	return URLPolicy{
		allowPrivate: false,
		maxURLLength: DefaultLimits().MaxURLLength,
	}
}

// AllowPrivateNetworks returns a copy of p that allows non-public IP addresses
// (loopback, RFC 1918, link-local, ULA, CGNAT, etc.). Use only for trusted
// intranet environments or local tests.
//
// PHP equivalent: Embed\Http\UrlPolicy::allowPrivateNetworks().
func (p URLPolicy) AllowPrivateNetworks() URLPolicy {
	p.allowPrivate = true
	return p
}

// AllowsPrivateNetworks reports whether p permits non-public IP addresses.
func (p URLPolicy) AllowsPrivateNetworks() bool {
	return p.allowPrivate
}

// WithAllowedHosts returns a copy of p allowing the given hostnames or IP
// literals to resolve to non-public addresses. Wildcard entries of the form
// `*.corp` match any subdomain ending in `.corp`.
//
// PHP equivalent: Embed\Http\UrlPolicy::withAllowedHosts().
func (p URLPolicy) WithAllowedHosts(hosts ...string) URLPolicy {
	p.allowedHosts = slices.Clone(hosts)
	return p
}

// AllowedHosts returns a copy of the configured host allowlist.
func (p URLPolicy) AllowedHosts() []string {
	return slices.Clone(p.allowedHosts)
}

// WithAllowedPorts returns a copy of p restricting the effective port (80 for
// http and 443 for https when omitted). An empty slice blocks all ports.
//
// PHP equivalent: Embed\Http\UrlPolicy::withAllowedPorts().
func (p URLPolicy) WithAllowedPorts(ports ...int) URLPolicy {
	if ports == nil {
		p.allowedPorts = []int{}
		return p
	}
	p.allowedPorts = slices.Clone(ports)
	return p
}

// AllowedPorts returns a copy of the configured port allowlist, or nil if no
// port restriction is set.
func (p URLPolicy) AllowedPorts() []int {
	if p.allowedPorts == nil {
		return nil
	}
	return slices.Clone(p.allowedPorts)
}

// WithResolver returns a copy of p using resolver for DNS lookups.
//
// PHP equivalent: Embed\Http\UrlPolicy::withResolver().
func (p URLPolicy) WithResolver(resolver HostResolver) URLPolicy {
	p.resolver = resolver
	return p
}

// Resolver returns the configured [HostResolver] (or [net.DefaultResolver] when unset).
func (p URLPolicy) Resolver() HostResolver {
	if p.resolver != nil {
		return p.resolver
	}
	return net.DefaultResolver
}

// WithMaxURLLength returns a copy of p with a custom maximum URL length cap.
func (p URLPolicy) WithMaxURLLength(maxLen int) URLPolicy {
	p.maxURLLength = maxLen
	return p
}

// ValidateURL checks static URL rules (length, control characters, backslashes,
// scheme, userinfo, host syntax, zoned IPv6, port allowlist, and IP literal
// classification) without performing DNS lookup.
func (p URLPolicy) ValidateURL(rawURL string) (*url.URL, error) {
	if rawURL == "" {
		return nil, &Error{Kind: ErrBlockedURL, Reason: BlockReasonScheme, Op: "validate", Message: "empty URL"}
	}
	maxLen := p.maxURLLength
	if maxLen <= 0 {
		maxLen = DefaultLimits().MaxURLLength
	}
	if len(rawURL) > maxLen {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			Message: fmt.Sprintf("URL exceeds maximum length of %d bytes", maxLen),
		}
	}
	for i := 0; i < len(rawURL); i++ {
		if rawURL[i] < 0x20 || rawURL[i] == 0x7f {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonHost,
				Op:      "validate",
				Message: "URL contains control characters",
			}
		}
	}
	if strings.ContainsRune(rawURL, '\\') {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL host is not allowed.",
		}
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "malformed URL",
			Err:     diagnosticCause(err),
		}
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonScheme,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL scheme is not allowed.",
		}
	}

	if u.User != nil {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL host is not allowed.",
		}
	}

	host, ok := cleanPolicyHost(u.Hostname())
	if !ok {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL host is not allowed.",
		}
	}

	port, err := parseEffectivePort(u, scheme)
	if err != nil {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonPort,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL port is not allowed.",
			Err:     diagnosticCause(err),
		}
	}
	if p.allowedPorts != nil && !slices.Contains(p.allowedPorts, port) {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonPort,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL port is not allowed.",
		}
	}

	// Reject scoped/zoned IPv6 literals when private networks are blocked.
	if !p.allowPrivate && strings.ContainsRune(host, '%') {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonNonPublicAddress,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL resolves to a non-public address.",
		}
	}

	if ip, isIP := CanonicalIP(host); isIP {
		if !p.allowPrivate && !p.HostAllowed(host) && !p.HostAllowed(ip.String()) && IsBlockedIP(ip) {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonNonPublicAddress,
				Op:      "validate",
				URL:     DiagnosticURL(rawURL),
				Message: "The URL resolves to a non-public address.",
			}
		}
		return u, nil
	}

	// Validate IDNA conversion eagerly so invalid internationalised labels fail
	// before any network attempt.
	ascii, err := toASCIIHost(host)
	if err != nil {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "validate",
			URL:     DiagnosticURL(rawURL),
			Message: "The URL host is not allowed.",
			Err:     diagnosticCause(err),
		}
	}

	// Reject localhost / *.localhost statically unless allowPrivate or explicitly allowed.
	if !p.allowPrivate && !p.HostAllowed(host) && !p.HostAllowed(ascii) {
		lower := strings.ToLower(ascii)
		if lower == "localhost" || strings.HasSuffix(lower, ".localhost") {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonNonPublicAddress,
				Op:      "validate",
				URL:     DiagnosticURL(rawURL),
				Message: "The URL resolves to a non-public address.",
			}
		}
	}

	return u, nil
}

// Validate checks rawURL against static rules AND resolves DNS to verify that
// every resolved IP address is permitted. Returns the parsed URL and the list
// of validated IP addresses suitable for direct IP pinning.
//
// PHP equivalent: Embed\Http\UrlPolicy::validate().
func (p URLPolicy) Validate(ctx context.Context, rawURL string) (*url.URL, []netip.Addr, error) {
	u, err := p.ValidateURL(rawURL)
	if err != nil {
		return nil, nil, err
	}
	ips, err := p.ResolveHost(ctx, u.Hostname())
	if err != nil {
		var e *Error
		if err != nil && e == nil {
			if embErr, ok := err.(*Error); ok && embErr.URL == "" {
				embErr.URL = DiagnosticURL(rawURL)
			}
		}
		return nil, nil, err
	}
	return u, ips, nil
}

// ResolveHost resolves host (or parses an IP literal) and verifies that EVERY
// returned address is permitted by p. A single non-public address rejects the
// entire lookup unless p allows private networks or the host/IP is allowlisted.
func (p URLPolicy) ResolveHost(ctx context.Context, rawHost string) ([]netip.Addr, error) {
	host, ok := cleanPolicyHost(rawHost)
	if !ok {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "resolve",
			Message: "The URL host is not allowed.",
		}
	}

	if !p.allowPrivate && strings.ContainsRune(host, '%') {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonNonPublicAddress,
			Op:      "resolve",
			Message: "The URL resolves to a non-public address.",
		}
	}

	if ip, isIP := CanonicalIP(host); isIP {
		if !p.allowPrivate && !p.HostAllowed(host) && !p.HostAllowed(ip.String()) && IsBlockedIP(ip) {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonNonPublicAddress,
				Op:      "resolve",
				Message: "The URL resolves to a non-public address.",
			}
		}
		return []netip.Addr{ip.Unmap()}, nil
	}

	ascii, err := toASCIIHost(host)
	if err != nil {
		return nil, &Error{
			Kind:    ErrBlockedURL,
			Reason:  BlockReasonHost,
			Op:      "resolve",
			Message: "The URL host is not allowed.",
			Err:     diagnosticCause(err),
		}
	}

	hostExempt := p.allowPrivate || p.HostAllowed(host) || p.HostAllowed(ascii)
	if !hostExempt {
		lower := strings.ToLower(ascii)
		if lower == "localhost" || strings.HasSuffix(lower, ".localhost") {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonNonPublicAddress,
				Op:      "resolve",
				Message: "The URL resolves to a non-public address.",
			}
		}
	}

	ips, err := p.Resolver().LookupNetIP(ctx, "ip", ascii)
	if err != nil {
		return nil, &Error{
			Kind:    ErrFetchFailed,
			Op:      "dns",
			Message: fmt.Sprintf("Could not resolve host: %s", ascii),
			Err:     diagnosticCause(err),
		}
	}
	if len(ips) == 0 {
		return nil, &Error{
			Kind:    ErrFetchFailed,
			Op:      "dns",
			Message: fmt.Sprintf("Could not resolve host: %s", ascii),
		}
	}

	out := make([]netip.Addr, 0, len(ips))
	seen := make(map[netip.Addr]struct{}, len(ips))
	for _, ip := range ips {
		if !ip.IsValid() {
			return nil, &Error{
				Kind:    ErrFetchFailed,
				Op:      "dns",
				Message: fmt.Sprintf("Could not resolve host: %s", ascii),
			}
		}
		if !hostExempt && IsBlockedIP(ip) && !p.HostAllowed(ip.Unmap().String()) {
			return nil, &Error{
				Kind:    ErrBlockedURL,
				Reason:  BlockReasonNonPublicAddress,
				Op:      "resolve",
				Message: "The URL resolves to a non-public address.",
			}
		}
		unmapped := ip.Unmap()
		if _, exists := seen[unmapped]; !exists {
			seen[unmapped] = struct{}{}
			out = append(out, unmapped)
		}
	}
	return out, nil
}

// HostAllowed reports whether host matches any entry in p's host allowlist.
func (p URLPolicy) HostAllowed(host string) bool {
	h := strings.ToLower(strings.TrimRight(unwrapBrackets(host), "."))
	if h == "" {
		return false
	}
	for _, pat := range p.allowedHosts {
		pat = strings.ToLower(strings.TrimRight(unwrapBrackets(pat), "."))
		if pat == "" {
			continue
		}
		if len(pat) > 2 && strings.HasPrefix(pat, "*.") {
			suffix := pat[1:] // ".corp"
			if len(h) > len(suffix) && strings.HasSuffix(h, suffix) {
				return true
			}
			continue
		}
		if h == pat {
			return true
		}
	}
	return false
}

func cleanPolicyHost(host string) (string, bool) {
	host = unwrapBrackets(host)
	host = strings.TrimRight(host, ".")
	if host == "" {
		return "", false
	}
	for i := 0; i < len(host); i++ {
		c := host[i]
		if c <= 0x20 || c == 0x7f || c == '\\' || c == '@' || c == '[' || c == ']' {
			return "", false
		}
	}
	return host, true
}

func toASCIIHost(host string) (string, error) {
	isASCII := true
	for i := 0; i < len(host); i++ {
		if host[i] >= 0x80 {
			isASCII = false
			break
		}
	}
	if isASCII {
		return host, nil
	}
	ascii, err := idna.Lookup.ToASCII(host)
	if err != nil || ascii == "" {
		return "", fmt.Errorf("invalid IDNA host %q: %w", host, err)
	}
	return ascii, nil
}

func parseEffectivePort(u *url.URL, scheme string) (int, error) {
	if rawPort := u.Port(); rawPort != "" {
		n, err := strconv.Atoi(rawPort)
		if err != nil || n <= 0 || n > 65535 {
			return 0, fmt.Errorf("invalid port %q", rawPort)
		}
		return n, nil
	}
	if scheme == "https" {
		return 443, nil
	}
	return 80, nil
}
