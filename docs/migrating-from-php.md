# Migrating from PHP

Side-by-side mapping from `embed/embed` v4.8.1 in PHP to `laravel-go-embed` in Go, covering extractors, URL policies, settings, and Go-idiomatic differences.

## Side-by-side example

PHP (`embed/embed` v4.8.1):

```php
use Embed\Embed;

$embed = new Embed();
$embed->setSettings([
    'twitch:parent' => 'example.com',
    'mastodon:iframe' => true,
]);

$info = $embed->get('https://example.com/article');

echo $info->title;
echo $info->description;
echo (string) $info->image;
echo $info->code?->html;
```

Go (`laravel-go-embed`):

```go
e, err := embed.New(
	embed.WithSetting("twitch:parent", "example.com"),
	embed.WithSetting("mastodon:iframe", true),
)
if err != nil {
	return err
}

info, err := e.Get(ctx, "https://example.com/article")
if err != nil {
	return err
}

fmt.Println(info.Title())
fmt.Println(info.Description())
if img := info.Image(); img != nil {
	fmt.Println(img.String())
}
if code := info.Code(); code != nil {
	fmt.Println(code.HTML)
}
```

## API mapping

| PHP (`embed/embed` v4.8.1) | Go (`laravel-go-embed`) |
| --- | --- |
| `new Embed()` | `embed.New()` |
| `$embed->get($url)` | `e.Get(ctx, url)` |
| `$embed->getMulti(...$urls)` | `e.GetMulti(ctx, urls...)` |
| `$embed->setSettings($settings)` | `embed.WithSettings(settings)` or `e.SetSettings(settings)` |
| `$embed->getExtractorFactory()` | `e.Factory()` |
| `$factory->addAdapter($host, $class)` | `e.Factory().AddAdapter(host, embed.AdapterConfig{...})` |
| `$factory->removeAdapter($host)` | `e.Factory().RemoveAdapter(host)` |
| `$factory->addDetector($name, $class)` | `e.Factory().AddDetector(name, fn)` |
| `$info->title`, `$info->description`, `$info->url` | `info.Title()`, `info.Description()`, `info.URL()` |
| `$info->code` (`EmbedCode`) | `info.Code()` (`*embed.EmbedCode`: `HTML`, `Width`, `Height`, `Ratio`) |
| `$info->image`, `$info->favicon`, `$info->icon` | `info.Image()`, `info.Favicon()`, `info.Icon()` |
| `$info->authorName`, `$info->authorUrl` | `info.AuthorName()`, `info.AuthorURL()` |
| `$info->providerName`, `$info->providerUrl` | `info.ProviderName()`, `info.ProviderURL()` |
| `$info->feeds`, `$info->keywords` | `info.Feeds()`, `info.Keywords()` |
| `$info->language`, `$info->languages` | `info.Language()`, `info.Languages()` |
| `$info->license`, `$info->cms`, `$info->publishedTime`, `$info->redirect` | `info.License()`, `info.CMS()`, `info.PublishedTime()`, `info.Redirect()` |
| `$info->getDocument()`, `$info->getMetas()`, `$info->getOEmbed()`, `$info->getLinkedData()` | `info.Document()`, `info.Metas()`, `info.OEmbed()`, `info.LinkedData()` |
| `$doc->selectCss($sel)`, `$doc->removeCss($sel)` | `doc.SelectCSS(sel)`, `doc.RemoveCSS(sel)` |
| `UrlPolicy::default()->allowPrivateNetworks()` | `embed.DefaultURLPolicy().AllowPrivateNetworks()` |
| `$policy->withAllowedHosts('*.corp')` | `policy.WithAllowedHosts("*.corp")` |
| `$policy->withAllowedPorts([80, 443])` | `policy.WithAllowedPorts(80, 443)` |
| `$policy->withResolver($fn)` | `policy.WithResolver(embed.ResolverFunc(...))` |
| `BlockedRequestException` | `errors.Is(err, embed.ErrBlockedURL)` (`embErr.Reason`) |
| `NetworkException` | `errors.Is(err, embed.ErrFetchFailed)` or `embed.ErrRedirectLimit` |
| `Embed\clean()`, `Embed\html()`, `Embed\resolveUri()`, `Embed\isHttp()` | `embed.Clean()`, `embed.RenderHTML()`, `embed.ResolveURI()`, `embed.IsHTTP()` |

## Go-idiomatic differences

- **Explicit context and errors:** `Get` and `GetMulti` accept `context.Context` and return typed errors instead of throwing exceptions. `GetMulti` returns parallel `([]*Extractor, []error)` slices so partial failures do not discard sibling results.
- **Scoped credentials:** setting `twitter:token` attaches the `Authorization: Bearer ...` header only to the `api.twitter.com` request and never mutates shared crawler default headers.
- **Strict transport isolation:** `NewSafeTransport` sets `Proxy: nil` so ambient `HTTP_PROXY` / `HTTPS_PROXY` environment variables cannot route requests around IP validation.
- `http.default_headers_and_referer` — PHP sends the previous URL. Automatic Referer headers omit fragments, use only the origin across origins and are omitted on HTTPS to HTTP redirects. Explicit values are preserved.
- `http.ip_classifier` — The classifier also checks the embedded IPv4 address in the IPv4-translated prefix ::ffff:0:0:0/96.
- `http.url_policy` — The default request URL limit is 8,192 bytes.
- **Document queries** (`document.html_parsing`). Go uses x/net/html. SVG CDATA decodes entity references, and a newline after an ignored caption tag inside pre is dropped. Direct text queries can differ from PHP on these inputs.
- **Response size** (`http.ssrf_redirect_and_pinning`). PHP stops appending chunks after passing its threshold. The default client returns `ErrLimitExceeded` above 5,000,000 bytes so callers never parse a partial preview.
