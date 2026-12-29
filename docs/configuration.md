# Configuration and errors

Reference for core `embed.Option` builders, safety `Limits`, `laravelembed.Config` environment variables, and sentinel errors.

## Core options (`embed`)

Pass options to `embed.New(opts...)`:

| Option | Default | Effect |
| --- | --- | --- |
| `WithTimeout(d)` | `10s` | Total wall-clock timeout per HTTP request including redirects |
| `WithConnectTimeout(d)` | `10s` | TCP connection dial timeout |
| `WithTLSHandshakeTimeout(d)` | `5s` | TLS handshake timeout |
| `WithMaxRedirects(n)` | `10` | Maximum HTTP redirect hops (`0` disables redirects; max `50`) |
| `WithMaxResponseBytes(n)` | `5,000,000 bytes` | Cap on both raw wire bytes and decompressed body bytes |
| `WithUserAgent(ua)` | Firefox 73 UA | Outgoing `User-Agent` header (matches `embed/embed`) |
| `WithDefaultHeaders(hdr)` | `Cache-Control: max-age=0` | Extra headers merged onto every outgoing request |
| `WithURLPolicy(policy)` | `DefaultURLPolicy()` | Complete SSRF / scheme / host / port / resolver policy |
| `WithAllowPrivateNetworks(bool)` | `false` | Permit loopback, RFC 1918, link-local, ULA, and CGNAT targets |
| `WithAllowedHosts(hosts...)` | none | Hosts or `*.suffix` patterns allowed to resolve to non-public IPs |
| `WithAllowedPorts(ports...)` | any non-zero port | Restrict effective HTTP(S) ports (80/443 when omitted) |
| `WithHostResolver(r)` | `net.DefaultResolver` | Custom `HostResolver` used for DNS lookup and IP pinning |
| `WithHTTPClient(c)` | `SafeHTTPClient` | Custom `HTTPClient` implementation |
| `WithLimits(limits)` | `DefaultLimits()` | Override individual bounds. Non-positive fields retain their defaults |
| `WithSettings(map)` / `WithSetting(k, v)` | empty | Adapter and detector settings (`twitch:parent`, `mastodon:iframe`, `oembed:query_parameters`, `facebook:token`, `instagram:token`, `twitter:token`) |
| `WithExtractorFactory(f)` | `NewExtractorFactory` | Custom `ExtractorFactory` with custom adapters or detectors |
| `WithMaxConcurrency(n)` | `8` | Worker cap for `Embed.GetMulti` |

## Safety limits (`embed.Limits`)

| Field | Default | Purpose |
| --- | --- | --- |
| `MaxResponseBytes` | `5,000,000 bytes` | Caps raw and decompressed HTTP response bodies |
| `MaxRedirects` | `10` | Caps HTTP redirects per request (ceiling `50`) |
| `MaxURLLength` | `8,192` | Maximum length of any fetched or resolved URL |
| `MaxHTMLBytes` | `5 MiB` | Maximum HTML bytes parsed into `Document` |
| `MaxHTMLNodes` | `100,000` | Maximum HTML tokens parsed per document |
| `MaxHTMLDepth` | `256` | Maximum DOM traversal depth |
| `MaxJSONBytes` | `2 MiB` | Maximum JSON/JSON-LD payload decoded |
| `MaxJSONDepth` | `64` | Maximum nesting depth during JSON-LD expansion |
| `MaxJSONLDBlocks` | `64` | Maximum `<script type="application/ld+json">` blocks inspected |
| `MaxJSONLDNodes` | `4,096` | Maximum expanded JSON-LD graph nodes collected |
| `MaxXMLBytes` | `1 MiB` | Maximum oEmbed XML payload size |
| `MaxXMLElements` | `10,000` | Maximum XML elements decoded in oEmbed XML |

## Laravel adapter environment variables (`laravelembed`)

`laravelembed.New()` reads these variables from `app.Env()` before applying configure callbacks. Invalid values fail application startup closed.

| Environment variable | Config field | Default | Notes |
| --- | --- | --- | --- |
| `EMBED_TIMEOUT` | `Timeout` | `10s` | Seconds or Go duration, up to `10m` |
| `EMBED_CONNECT_TIMEOUT` | `ConnectTimeout` | `10s` | Seconds or Go duration, up to `10m` |
| `EMBED_TLS_HANDSHAKE_TIMEOUT` | `TLSHandshakeTimeout` | `5s` | Seconds or Go duration, up to `10m` |
| `EMBED_MAX_REDIRECTS` | `MaxRedirects` | `10` | Integer `0..50` |
| `EMBED_USER_AGENT` | `UserAgent` | `embed.DefaultUserAgent` | Rejects CR/LF characters |
| `EMBED_ALLOW_PRIVATE_NETWORKS` | `AllowPrivateNetworks` | `false` | Boolean (`true`/`false`/`1`/`0`) |
| `EMBED_ALLOWED_HOSTS` | `AllowedHosts` | empty | Comma-separated hostnames or `*.suffix` patterns |
| `EMBED_ALLOWED_PORTS` | `AllowedPorts` | nil (any) | Comma-separated ports (`1..65535`) |
| `EMBED_MAX_RESPONSE_BYTES` | `Limits.MaxResponseBytes` | `5000000` | Positive byte count |
| `EMBED_MAX_CONCURRENCY` | `MaxConcurrency` | `8` | Integer `1..128` |
| `EMBED_MASTODON_IFRAME` | `MastodonIframe` | `false` | Enables Mastodon `mastodon:iframe` mode |
| `EMBED_TWITCH_PARENT` | `TwitchParent` | `""` | Sets `twitch:parent` |
| `EMBED_FACEBOOK_TOKEN` | `FacebookToken` | `""` | Sets `facebook:token` (redacted in logs) |
| `EMBED_INSTAGRAM_TOKEN` | `InstagramToken` | `""` | Sets `instagram:token` (redacted in logs) |
| `EMBED_TWITTER_TOKEN` | `TwitterToken` | `""` | Sets `twitter:token` (redacted in logs) |

## Sentinel errors and block reasons

All errors returned by this package wrap `*embed.Error` and match sentinel errors via `errors.Is`:

| Sentinel | Trigger |
| --- | --- |
| `embed.ErrBlockedURL` | URL or redirect rejected by `URLPolicy` (inspect `embErr.Reason`: `scheme`, `host`, `non_public_address`, `port`, `redirect`) |
| `embed.ErrRedirectLimit` | Redirect chain exceeded `MaxRedirects` |
| `embed.ErrFetchFailed` | DNS resolution failure, TCP/TLS dial error, timeout, or HTTP transport error |
| `embed.ErrLimitExceeded` | The raw or decoded HTTP body exceeded the configured size |
| `embed.ErrInvalidConfig` | Invalid option, limit, or `laravelembed.Config` value |
| `embed.ErrInvalidURL` | Malformed URL or non-HTTP(S) URI passed to `ResolveURI` |
| `embed.ErrUnknownDetector` | `Extractor.Custom(name)` called for an unregistered detector name |
| `embed.ErrJSONLD` | Malformed JSON-LD or refused remote/local JSON-LD `@context` |
