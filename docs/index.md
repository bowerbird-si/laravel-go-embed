# laravel-go-embed

Go port of [`embed/embed`](https://github.com/php-embed/Embed) 4.8.1 for extracting link previews and page metadata from OpenGraph, Twitter Cards, oEmbed, JSON-LD, HTML meta tags, and provider adapters.

The module splits into two packages:

- `github.com/bowerbird-si/laravel-go-embed` (`embed`): framework-free core extractor, HTML/DOM parser, offline JSON-LD expander, oEmbed client with 392 bundled provider endpoints, 19 default detectors, 24 provider adapters, and an SSRF-safe HTTP transport depending only on the Go standard library, `golang.org/x/net`, and `golang.org/x/text`.
- `github.com/bowerbird-si/laravel-go-embed/laravelembed`: Laravel for Go package wiring extraction through `go.laravel.com/httpclient`, request-scoped helpers, and startup configuration through `EMBED_*` environment variables.

## Reading order

| If you want to... | Read |
| --- | --- |
| Install the module and extract your first link preview | [Getting started](getting-started.md) |
| Understand detector precedence, provider adapters, and DOM queries | [Extractors and providers](extractors-and-providers.md) |
| Ship concrete link-preview workflows end to end | [Cookbook](cookbook.md) |
| Look up options, limits, environment variables, and error sentinels | [Configuration and errors](configuration.md) |
| Move PHP `embed/embed` code to Go and check every mapping | [Migrating from PHP](migrating-from-php.md) |
| Diagnose common SSRF, redirect, oEmbed, or provider failures | [Troubleshooting](troubleshooting.md) |
| Review trust boundaries, SSRF blocking, DNS pinning, and embed HTML safety | [Security](security.md) |

Community package, not affiliated with Laravel.
