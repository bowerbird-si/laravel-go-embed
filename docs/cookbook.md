# Cookbook

End-to-end recipes for common link-preview tasks in standalone Go and Laravel for Go applications. Every recipe on this page is compiled and tested in CI.

## Recipe 1: Build a link-preview JSON endpoint in Laravel for Go

**Goal:** expose an HTTP route that extracts metadata for a user-supplied URL, returns HTTP 403 when SSRF rules block the target, and tests cleanly with `httpclienttest`.

**Setup:** register `laravelembed.New()` in `laravel.Options.Packages`.

```go
type previewPayload struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Image        string `json:"image,omitempty"`
	ProviderName string `json:"provider_name"`
	EmbedHTML    string `json:"embed_html,omitempty"`
}

opts := laravel.Options{
	Packages: []laravel.Package{
		laravelembed.New(func(cfg *laravelembed.Config) {
			cfg.Timeout = 8 * time.Second
		}),
	},
	Routes: laravel.Routes{
		Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/api/preview", func(r *web.Request) *web.Response {
				target := r.URL.Query().Get("url")
				info, err := laravelembed.Get(r, target)
				if err != nil {
					if errors.Is(err, embed.ErrBlockedURL) {
						return web.JSON(map[string]string{"error": "URL not allowed"}).WithStatus(http.StatusForbidden)
					}
					return web.JSON(map[string]string{"error": "Unable to fetch preview"}).WithStatus(http.StatusBadGateway)
				}
				payload := previewPayload{
					Title:        info.Title(),
					Description:  info.Description(),
					ProviderName: info.ProviderName(),
				}
				if img := info.Image(); img != nil {
					payload.Image = img.String()
				}
				if code := info.Code(); code != nil {
					payload.EmbedHTML = code.HTML
				}
				return web.JSON(payload)
			})
		},
	},
}
```

**How it works and pitfalls:** `laravelembed.Get` routes requests through `go.laravel.com/httpclient` backed by `embed.NewSafeTransport`. Always check `errors.Is(err, embed.ErrBlockedURL)` so blocked private/loopback URLs return a client error (400/403) without echoing internal network details. Treat `EmbedHTML` as untrusted third-party HTML before injecting it into a page (see [Security](security.md)).

## Recipe 2: Batch-extract multiple URLs concurrently

**Goal:** fetch a list of URLs in parallel with a bounded worker pool while preserving input order and per-URL error handling.

```go
e, err := embed.New(
	embed.WithMaxConcurrency(4),
	embed.WithHTTPClient(client),
	embed.WithHostResolver(resolver),
)
if err != nil {
	return err
}

urls := []string{
	"https://example.com/posts/1",
	"https://example.com/posts/2",
	"http://127.0.0.1/blocked",
}
infos, errs := e.GetMulti(ctx, urls...)
for i, raw := range urls {
	if errs[i] != nil {
		fmt.Printf("%s -> error: %v\n", raw, errs[i])
		continue
	}
	fmt.Printf("%s -> %s\n", raw, infos[i].Title())
}
```

**How it works and pitfalls:** `GetMulti` limits in-flight requests to `MaxConcurrency` (default 8) and returns parallel slices `(infos, errs)` indexed identically to `urls`. One blocked or unreachable URL never cancels its siblings.

## Recipe 3: Configure Twitch, Mastodon, and YouTube embeds

**Goal:** turn Twitch clips and Mastodon posts into iframes and preserve YouTube `start`/`end` timestamps.

```go
e, err := embed.New(
	embed.WithSetting("twitch:parent", "app.example.com"),
	embed.WithSetting("mastodon:iframe", true),
	embed.WithSetting("oembed:query_parameters", map[string]string{"maxwidth": "640"}),
	embed.WithHTTPClient(client),
	embed.WithHostResolver(resolver),
)
if err != nil {
	return err
}

clip, err := e.Get(ctx, "https://clips.twitch.tv/ExampleClipSlug")
if err != nil {
	return err
}
fmt.Println(clip.Code().HTML)
```

**How it works and pitfalls:** Twitch clip iframes require `twitch:parent`; without it, `clip.Code()` returns `nil`. Mastodon's `mastodon:iframe` setting only builds a sandboxed iframe when `data-embed-url` uses `https`, matches the exact page host, and ends in `/embed`.

## Recipe 4: Register a custom adapter and detector

**Goal:** recognise an internal publishing domain and expose a custom computed property alongside the standard detectors.

```go
e, err := embed.New(embed.WithHTTPClient(client), embed.WithHostResolver(resolver))
if err != nil {
	return err
}

e.Factory().AddAdapter("docs.example.com", embed.AdapterConfig{
	Configure: func(ex *embed.Extractor) {
		ex.AddDetector("providerName", func(_ *embed.Extractor) any {
			return "Example Docs"
		})
	},
})
e.Factory().AddDetector("headline", func(ex *embed.Extractor) any {
	return ex.ProviderName() + ": " + ex.Title()
})

info, err := e.Get(ctx, "https://sub.docs.example.com/guide")
if err != nil {
	return err
}
headline, err := info.Custom("headline")
```

**How it works and pitfalls:** `AddAdapter` matches both exact hosts (`docs.example.com`) and any subdomain (`sub.docs.example.com`). Overriding `"providerName"` via `AddDetector` updates `info.ProviderName()` directly.

## Recipe 5: Allow a trusted internal host while blocking all other private networks

**Goal:** permit link previews for an internal `*.corp.example` host on ports 80 and 443 without disabling SSRF protection globally.

```go
policy := embed.DefaultURLPolicy().
	WithAllowedHosts("*.corp.example").
	WithAllowedPorts(80, 443).
	WithResolver(resolver)

e, err := embed.New(
	embed.WithURLPolicy(policy),
	embed.WithHTTPClient(client),
)
if err != nil {
	return err
}
```

**How it works and pitfalls:** `WithAllowedHosts("*.corp.example")` exempts subdomains such as `wiki.corp.example`, not the apex `corp.example`, and keeps loopback (`127.0.0.1`), cloud metadata (`169.254.169.254`), and every other non-public host blocked.
