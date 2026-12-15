# Getting started

Install `laravel-go-embed`, extract link-preview metadata with the standalone Go core, and register the Laravel for Go adapter in your application.

## Prerequisites

- Go 1.27 or newer
- For framework integration: Laravel for Go (`go.laravel.com` v0.3.0)

## Install

```sh
go get github.com/bowerbird-si/laravel-go-embed
```

## Standalone usage

Create an extractor with `embed.New()` and call `Get` with a `context.Context` and URL, or pass a pre-fetched response to `ExtractFromResponse`:

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-embed"
)

func main() {
	e, err := embed.New()
	if err != nil {
		panic(err)
	}

	page := `<!DOCTYPE html><html lang="en"><head>
		<meta property="og:title" content="Example Article">
		<meta property="og:description" content="Link preview metadata in Go.">
		<meta property="og:image" content="/cover.png">
	</head><body></body></html>`

	info, err := e.ExtractFromResponse(context.Background(), "https://example.com/posts/hello", &embed.HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:       []byte(page),
		FinalURL:   "https://example.com/posts/hello",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(info.Title())
	fmt.Println(info.Description())
	fmt.Println(info.Image())
}
```

When fetching live URLs with `e.Get(ctx, rawURL)`, the default `SafeHTTPClient` blocks loopback, RFC 1918 private, link-local, CGNAT, zoned IPv6, and non-HTTP(S) targets, pins resolved DNS addresses against DNS rebinding, and enforces timeouts and body-size caps automatically.

## Laravel for Go setup

Register `laravelembed.New()` in `laravel.Options.Packages` to load `EMBED_*` environment variables and wire outgoing requests through `go.laravel.com/httpclient`:

```go
opts := laravel.Options{
	Packages: []laravel.Package{
		laravelembed.New(func(cfg *laravelembed.Config) {
			cfg.TwitchParent = "example.com"
		}),
	},
	Routes: laravel.Routes{
		Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/preview", func(r *web.Request) *web.Response {
				info, err := laravelembed.Get(r, r.URL.Query().Get("url"))
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(info.Title())
			})
		},
	},
}
```

In tests, `go.laravel.com/httpclienttest` intercepts requests made through `laravelembed` while static URL policy checks (loopback literals, private IPs, `file://`, credentials in URLs) remain active.

## Next

- Read [Extractors and providers](extractors-and-providers.md) for the full list of detectors and provider adapters.
- Follow end-to-end patterns in the [Cookbook](cookbook.md).
- Review [Security](security.md) before rendering `EmbedCode.HTML` in a browser.
