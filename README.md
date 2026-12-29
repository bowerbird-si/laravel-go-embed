# laravel-go-embed

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-embed/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-embed/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-embed) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-embed/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20139%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`embed/embed`](https://github.com/php-embed/Embed): link-preview and metadata extraction from OpenGraph, Twitter Cards, oEmbed, JSON-LD, HTML meta tags, and provider adapters.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** 0.1.0 (alpha).

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-embed
```

```go
package embed_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-embed"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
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
	// Output:
	// Example Article
	// Link preview metadata in Go.
	// https://example.com/cover.png
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [embed/embed](https://github.com/php-embed/Embed) 4.8.1 (commit `84d02e32b3fa`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 61 | 56 | 5 | 0 | 139 | 2026-12-29 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-embed/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- `http.default_headers_and_referer` — PHP sends the previous URL. Automatic Referer headers omit fragments, use only the origin across origins and are omitted on HTTPS to HTTP redirects. Explicit values are preserved.
- `http.ip_classifier` — The classifier also checks the embedded IPv4 address in the IPv4-translated prefix ::ffff:0:0:0/96.
- `http.url_policy` — The default request URL limit is 8,192 bytes.
- **Document queries** (`document.html_parsing`). Go uses x/net/html. SVG CDATA decodes entity references, and a newline after an ignored caption tag inside pre is dropped. Direct text queries can differ from PHP on these inputs.
- **Response size** (`http.ssrf_redirect_and_pinning`). PHP stops appending chunks after passing its threshold. The default client returns `ErrLimitExceeded` above 5,000,000 bytes so callers never parse a partial preview.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-embed/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-embed` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
50 tests · 139 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-embed`](https://github.com/bowerbird-si/laravel-rust-embed): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [embed/embed](https://github.com/php-embed/Embed). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
