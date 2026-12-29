# Security

Trust boundaries, SSRF and DNS-rebinding defenses, parsing limits, and application responsibilities when fetching untrusted URLs and rendering link previews.

For vulnerability reporting and supported versions, see [SECURITY.md](../SECURITY.md). For the internal threat analysis, see [the threat model](../design/threat-model.md).

## Trust boundaries

`laravel-go-embed` treats every caller-supplied URL, HTTP redirect target, HTML page, `<meta>` / `<link>` tag, `<script type="application/ld+json">` block, oEmbed payload, and provider API response as untrusted input.

## What the package enforces by default

- The default URL limit is 8,192 bytes. Use `WithLimits` to change `MaxURLLength`. A caller supplying a transport to `NewSafeHTTPClientWithTransport` must pin connections to the validated addresses.
- The classifier checks the embedded IPv4 address in mapped, compatible, translated, NAT64 (`64:ff9b::/96`) and 6to4 addresses. It rejects Teredo (`2001::/32`) and local-use NAT64 (`64:ff9b:1::/48`) as whole ranges.
- PHP sends the previous URL. Automatic Referer headers omit fragments, use only the origin across origins and are omitted on HTTPS to HTTP redirects. Explicit values are preserved.
- **SSRF blocking (`URLPolicy`):** only `http` and `https` schemes are allowed. URLs containing embedded credentials (`user:pass@host`), backslashes, control characters, port `0`, `localhost` / `*.localhost`, or non-public IP addresses (loopback, RFC 1918, link-local including `169.254.169.254`, CGNAT `100.64.0.0/10`, ULA `fc00::/7`, multicast, unspecified, reserved, Teredo, zoned IPv6 such as `fe80::1%eth0`, and alternative `inet_aton` hex/octal/shortened forms) are rejected with `embed.ErrBlockedURL`.
- **DNS-rebinding protection (IP pinning):** `NewSafeTransport` resolves DNS once inside `DialContext`, rejects the entire lookup if any returned IP is non-public, disables ambient environment proxies (`Proxy: nil`), and dials the validated IP directly while preserving the original hostname for TLS SNI and certificate verification.
- **Per-hop redirect and discovery checks:** every HTTP 3xx redirect hop, `<meta http-equiv="refresh">` hop (capped at 1), oEmbed endpoint fetch, and provider API request passes through the same `URLPolicy`. Redirects are capped at 10 hops by default (hard ceiling 50).
- **Cross-origin credential scrubbing:** once any redirect crosses an origin boundary (scheme, host, or port), `Authorization`, `Proxy-Authorization`, and `Cookie` headers are permanently stripped on that hop and all subsequent hops. Provider tokens (`twitter:token`) are attached only to their targeted API request and redacted from `laravelembed.Config.String()` and `slog.LogValue()`.
- **Offline-only JSON-LD expansion:** `JSONLDDocumentLoader` never touches the network or filesystem. Only bundled `schema.org` context URLs and inline JSON objects are expanded; all other remote URLs and file paths are refused.
- **Strict oEmbed XML parsing:** oEmbed XML strips simple leading `<!DOCTYPE>` declarations and uses Go's strict `encoding/xml` decoder so custom DTD entities cannot expand.
- **Resource bounds:** timeouts (`Timeout`, `ConnectTimeout`, `TLSHandshakeTimeout`), binary body skipping, capped raw + decompressed `gzip`/`deflate` reading (`MaxResponseBytes`, default 5,000,000 bytes), and HTML/JSON/XML node and depth caps (`Limits`) prevent memory and CPU exhaustion.

## What your application must still do

- **Sanitise or sandbox `EmbedCode.HTML` before rendering:** `info.Code().HTML` returns third-party HTML markup (`<iframe>`, `<blockquote>`, `<script>`) from oEmbed endpoints or provider templates. Do not inject `EmbedCode.HTML` unescaped into a privileged origin without an allowlist of trusted embed providers, iframe `sandbox` attributes, an HTML sanitiser, or a strict Content Security Policy (CSP).
- **Rate-limit preview endpoints:** enforce per-user and per-IP rate limits and cache extracted previews so callers cannot use your server as a proxy or amplification vector.
- **Keep `AllowPrivateNetworks` disabled in production:** use narrow `WithAllowedHosts` / `WithAllowedPorts` rules if internal hosts must be reachable.
- **Validate display URLs:** `info.Image()`, `info.Favicon()`, `info.URL()`, and `info.AuthorURL()` are guaranteed to use `http` or `https`, but your application should still apply appropriate `rel="noopener noreferrer"` and referrer policies when linking or proxying images.
