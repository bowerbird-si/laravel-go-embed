# Threat model: laravel-go-embed

This package fetches untrusted URLs supplied by end users, parses untrusted HTML, JSON-LD, JSON, and XML responses, and optionally follows discovered oEmbed, meta-refresh, and provider API endpoints.

## Assets and trust boundaries

- **Untrusted inputs:** caller-supplied URLs, HTTP redirect `Location` headers, HTML documents, `<meta>` / `<link>` tags, `<meta http-equiv="refresh">` redirect targets, `<script type="application/ld+json">` blocks, oEmbed JSON/XML responses, and provider API JSON responses.
- **Trusted boundary:** the host application, its internal network (loopback, RFC 1918, link-local, cloud metadata services such as `169.254.169.254`, ULA, CGNAT, zoned IPv6), its CPU and memory budget, and any configured provider credentials (`facebook:token`, `instagram:token`, `twitter:token`).
- **Output boundary:** `EmbedCode.HTML` may contain third-party `<iframe ...>`, `<blockquote>`, or `<script>` markup returned by an oEmbed endpoint or constructed by a provider adapter. Applications rendering `EmbedCode.HTML` into a web page remain responsible for CSP, iframe sandboxing, or HTML sanitisation appropriate to their trust policy.

## Threats and mitigations

### 1. Server-Side Request Forgery (SSRF) and DNS rebinding

- **Threat:** An attacker submits an internal IP literal (IPv4, IPv6, IPv4-mapped IPv6 `::ffff:127.0.0.1`, NAT64 `64:ff9b::/96`, 6to4 `2002::/16`, Teredo `2001::/32`, scoped/zoned IPv6 `fe80::1%eth0`, octal/hex/shortened `inet_aton` forms such as `0x7f000001` or `2130706433`), `localhost`, a hostname resolving to a non-public IP, a dual-homed hostname mixing public and private IPs, or a DNS-rebinding domain that flips from a public IP at check time to a private IP at dial time.
- **Mitigation:**
  - `URLPolicy` is deny-by-default for non-public networks (`AllowPrivate: false`).
  - Only `http` and `https` schemes are permitted. URLs containing backslashes, control characters, or embedded userinfo (`user:pass@host`) are rejected.
  - Non-public ranges (loopback, RFC 1918, link-local, CGNAT `100.64.0.0/10`, unspecified, multicast, reserved, documentation, benchmarking, ULA `fc00::/7`, deprecated site-local `fec0::/10`, Teredo and zoned IPv6) are blocked. For 6to4, well-known NAT64, IPv4-compatible, mapped and translated addresses the embedded IPv4 address determines the result.
  - Alternative `inet_aton` numeric spellings (hex, octal, 1–3 component dotted IPv4) are canonicalised and checked without DNS.
  - Internationalised hostnames are converted to ASCII (Punycode) via IDNA before DNS lookup and host allowlist checks.
  - **One-shot resolve + IP pinning:** `NewSafeTransport` resolves DNS once inside `DialContext`, rejects the entire lookup if *any* returned address is non-public (unless the host/IP matches an explicit allowlist or `AllowPrivate` is true), and dials the validated `netip.Addr` directly (`net.JoinHostPort(ip.String(), port)`), preventing TOCTOU DNS rebinding while keeping the original hostname for TLS SNI and certificate verification.
  - Implicit environment proxies (`HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`) are disabled on `NewSafeTransport` (`Proxy: nil`) so proxy forwarding cannot bypass IP validation.
  - Optional port allowlisting (`AllowedPorts`) restricts effective ports (default 80/443).

### 2. Redirect chains and secondary discovery requests

- **Threat:** A public URL redirects (HTTP 3xx or `<meta http-equiv="refresh">`) to an internal address, non-HTTP scheme (`file://`, `gopher://`), or infinite redirect loop; or a public page links an internal oEmbed endpoint (`<link rel="alternate" type="application/json+oembed" href="http://169.254.169.254/...">`).
- **Mitigation:**
  - Every HTTP redirect hop is re-validated against `URLPolicy` (scheme, host, port, IP/DNS) and capped by `MaxRedirects` (default 10; bounded upper cap 50).
  - `<meta http-equiv="refresh">` redirects are followed at most once and go through the exact same SSRF-checked client; blocked targets silently keep the original extraction result (matching `embed/embed`).
  - All secondary requests (oEmbed discovery, provider oEmbed endpoints, Archive/Gist/ImageShack/Kick/Twitter/Wikipedia APIs) run through the same SSRF-checked client and `URLPolicy`.

### 3. Cross-origin credential leakage

- **Threat:** Request headers (`Authorization`, `Proxy-Authorization`, `Cookie`) leak to a third-party origin after a cross-origin redirect, or a provider token (`twitter:token`) pollutes subsequent requests on a shared crawler.
- **Mitigation:**
  - Once any redirect crosses an origin boundary (scheme, host, or port), `Authorization`, `Proxy-Authorization`, and `Cookie` headers are permanently stripped on that hop and every subsequent hop in the chain.
  - Per-request credentials (such as `twitter:token`) are attached only to the single API request targeting `https://api.twitter.com/2/tweets/...` and never mutate shared default headers.
  - Provider tokens are never included in `String()`, `GoString()`, or `slog.LogValue()` representations of configuration types.

### 4. Resource exhaustion (DoS, decompression bombs, deep nesting)

- **Threat:** Slowloris / hanging servers, multi-gigabyte responses, gzip/deflate decompression bombs, binary file downloads, deeply nested HTML or JSON-LD documents, or huge `<script type="application/ld+json">` payloads.
- **Mitigation:**
  - Strict timeouts: connect timeout (default 10s), TLS handshake timeout (default 5s), and total request deadline across redirects (default 10s), respecting caller `context.Context`.
  - Binary responses (`Content-Type` not matching `text`, `html`, `json`, or `xml`) abort body downloads immediately without reading the body (matching `embed/embed`'s binary guard while still allowing content-type-based `image/` / `video/` / `audio/` embed detection).
  - Hard byte caps on both raw wire bytes and decompressed body bytes (`MaxResponseBytes`, default 5,000,000 bytes), enforced via `io.LimitReader` with `DisableCompression: true` on the transport and bounded gzip/deflate decoding.
  - Bounded HTML parsing (`MaxHTMLBytes`, `MaxHTMLNodes`), bounded JSON/JSON-LD decoding (`MaxJSONBytes`, `MaxJSONDepth`, `MaxJSONLDNodes`), and bounded oEmbed XML parsing (`MaxXMLBytes`).

### 5. JSON-LD remote context SSRF and local file read

- **Threat:** A malicious `<script type="application/ld+json">` specifies `"@context": "http://169.254.169.254/..."` or `"file:///etc/passwd"`.
- **Mitigation:**
  - The JSON-LD `DocumentLoader` **never** accesses the network or filesystem.
  - Only bundled `schema.org` / `www.schema.org` / `schema.googleapis.com` context URLs (on default HTTP/HTTPS ports with no userinfo and matching allowed paths) resolve to the built-in `http://schema.org/` vocabulary; every other remote or local context is refused cleanly without failing the rest of page extraction.

### 6. XML entity expansion (XXE / quadratic blowup) in oEmbed XML

- **Threat:** A malicious oEmbed XML response includes `<!DOCTYPE ... [<!ENTITY ...>]>` to trigger XXE or billion-laughs expansion.
- **Mitigation:**
  - Go's `encoding/xml` does not resolve external entities or expand custom DTD entities by default, and the oEmbed XML parser explicitly rejects/strips `<!DOCTYPE` declarations and bounds input bytes and element counts.

### 7. HTML injection in generated embed markup and Mastodon iframes

- **Threat:** Unescaped attributes in adapter-generated HTML (`<iframe>`, `<img>`, `<video>`, `<audio>`, `<script>`) or untrusted `data-embed-url` in Mastodon's `mastodon:iframe` mode.
- **Mitigation:**
  - All attribute values generated by `html(...)` are HTML-escaped (`html.EscapeString`).
  - `mastodon:iframe` strictly verifies that `data-embed-url` uses `https`, has the exact same host (case-insensitive) as the extracted page URI, and ends in `/embed`.
  - Generated embed URLs validate IDs strictly (e.g., numeric IDs, strict UUIDs, alphanumeric video/file IDs) and URL-encode path/query parameters.
