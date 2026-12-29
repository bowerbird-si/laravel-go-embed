# Troubleshooting

Common failure modes when fetching or extracting link previews, what causes each one, and how to resolve it.

## `embed.ErrBlockedURL` on a local or staging URL

- **Symptom:** `Get` returns an error matching `errors.Is(err, embed.ErrBlockedURL)` with `Reason == embed.BlockReasonNonPublicAddress`.
- **Cause:** `DefaultURLPolicy()` blocks loopback (`127.0.0.1`, `::1`, `localhost`), RFC 1918 private networks (`10/8`, `172.16/12`, `192.168/16`), link-local (`169.254/16`, `fe80::/10`), CGNAT (`100.64/10`), ULA (`fc00::/7`), zoned IPv6, and dual-homed DNS answers containing any non-public IP.
- **Fix:** For specific trusted internal hosts, allowlist only those hosts with `embed.WithAllowedHosts("staging.corp.example")` (or `EMBED_ALLOWED_HOSTS`). For local test servers, enable `embed.WithAllowPrivateNetworks(true)` in tests only.

## `embed.ErrRedirectLimit` on a valid URL

- **Symptom:** `Get` returns `embed.ErrRedirectLimit` ("stopped after 10 redirects").
- **Cause:** The target site redirected more times than `MaxRedirects` (default 10), or entered a redirect loop (for example, cookie-gated login loops).
- **Fix:** Inspect the redirect chain. If legitimate hops exceed 10, raise `embed.WithMaxRedirects(n)` (up to the hard cap of 50) or `EMBED_MAX_REDIRECTS`.

## `embed.ErrLimitExceeded` on large or compressed responses

- **Symptom:** `Get` returns `embed.ErrLimitExceeded` ("response body exceeds maximum ... bytes" or "decompressed response body exceeds maximum ... bytes").
- **Cause:** Either the raw HTTP response or the decompressed `gzip`/`deflate` payload exceeded `Limits.MaxResponseBytes` (default 5,000,000 bytes).
- **Fix:** Increase `embed.WithMaxResponseBytes(...)` (or `EMBED_MAX_RESPONSE_BYTES`) only if you intentionally parse larger pages, keeping an upper cap to protect memory.

## `info.Response().Body` is empty for an image or video URL

- **Symptom:** Fetching a `.png`, `.jpg`, `.mp4`, or `.mp3` URL succeeds with HTTP 200 and an empty `Body`, while `info.Code()` and `info.Image()` are populated.
- **Cause:** `SafeHTTPClient` and `laravelembed` skip downloading binary response bodies (`IsBinaryContentType`) to avoid transferring megabytes of media when only metadata is needed.
- **Fix:** This is expected behaviour matching `embed/embed`. Use `info.Code()` (for `<img />`, `<video controls>`, `<audio controls>`) and `info.Image()` directly.

## Twitch clip URLs return `info.Code() == nil`

- **Symptom:** `https://clips.twitch.tv/...` or `https://www.twitch.tv/<channel>/clip/...` returns `nil` from `info.Code()`.
- **Cause:** Twitch's clip iframe player requires a `parent` hostname parameter.
- **Fix:** Configure `embed.WithSetting("twitch:parent", "your-app.example.com")` (or `EMBED_TWITCH_PARENT` in `laravelembed`).

## JSON-LD `@context` fields return empty

- **Symptom:** A page has `<script type="application/ld+json">`, but `info.LinkedData().Get(...)` returns `nil`.
- **Cause:** `JSONLDDocumentLoader` never fetches remote contexts over the network or from disk. Only `schema.org`, `www.schema.org`, and `schema.googleapis.com` context URLs (plus inline JSON contexts) resolve.
- **Fix:** Inspect raw JSON-LD objects via `info.LinkedData().GetAll()` if you need fields from a non-Schema.org vocabulary.

## Offline tests in Laravel for Go

- **Symptom:** Integration tests should not make real DNS or HTTP requests.
- **Cause:** Unmocked calls dial the network through `NewSafeTransport`.
- **Fix:** Wrap your test app with `httpclienttest.New(app).PreventStrayRequests().Respond(...)`. `laravelembed` routes through `go.laravel.com/httpclient`, so fakes intercept requests without requiring real DNS while static SSRF checks remain active.
