# Extractors and providers

Learn how the 19 default metadata detectors resolve priority across oEmbed, OpenGraph, Twitter Cards, HTML meta tags, and JSON-LD, and how the 24 provider adapters specialise site handling.

## How extraction works

Each call to `Embed.Get` or `Embed.ExtractFromResponse` returns an `*embed.Extractor`. Detectors are evaluated lazily on first access and cached on the `Extractor`:

1. **URI normalisation:** before the HTTP request is sent, `ExtractorFactory.NormalizeURI` lets the host's adapter rewrite the URL (for example, NetEase moves `#/song?id=...` from the URL fragment into the path and query).
2. **Fetch and meta-refresh:** `Embed.Get` fetches the page through the SSRF-safe client. If the page has no oEmbed payload and declares `<meta http-equiv="refresh" content="...; url=...">`, `Embed.Get` follows that target at most once through the same `URLPolicy` (keeping the original extractor if the target is blocked).
3. **Structured sources:** each `Extractor` exposes four lower-level helpers:
   - `info.Document()` — bounded HTML5 DOM tree (`Select`, `SelectCSS`, `Link`, `Remove`, `RemoveCSS`).
   - `info.Metas()` — case-insensitive `<meta>` lookup keyed by `name`, fallback `property`, fallback `itemprop`.
   - `info.OEmbed()` — discovers JSON or XML oEmbed `<link rel="alternate">` endpoints, falls back to the 392-endpoint bundled oEmbed provider registry, merges `oembed:query_parameters`, and parses JSON or strict XML.
   - `info.LinkedData()` — decodes `<script type="application/ld+json">` blocks, prefers the node whose `mainEntityOfPage` matches the page URI, and expands Schema.org contexts strictly offline.

## Default detectors

| Method | Return type | Priority order |
| --- | --- | --- |
| `Title()` | `string` | oEmbed `title` -> `og:title`, `twitter:title`, `lp:title`, `dcterms.title`, `article:title`, `headline`, `article.headline`, `parsely-title` -> `<head><title>` |
| `Description()` | `string` | oEmbed `description` -> `og:description`, `twitter:description`, `lp:description`, `description`, `article:description`, `dcterms.description`, `sailthru.description`, `excerpt`, `article.summary` -> JSON-LD `description` |
| `URL()` | `*url.URL` | oEmbed `url` -> oEmbed `web_page` -> final response URI |
| `Code()` | `*EmbedCode` | oEmbed `html` (with optional `mastodon:iframe`) -> oEmbed `type="photo"` `<img>` -> OpenGraph video (`<video>` or `<iframe>`, ignoring Flash and HLS `.m3u8`) -> `twitter:player` -> binary `Content-Type` (`video/`, `audio/`, `image/`) |
| `Image()` | `*url.URL` | oEmbed `image`/`thumbnail`/`thumbnail_url` -> `og:image`, `og:image:url`, `og:image:secure_url`, `twitter:image`, `twitter:image:src`, `lp:image` -> `<link rel="image_src">` -> JSON-LD `image.url` -> `Content-Type: image/*` |
| `AuthorName()` | `string` | oEmbed `author_name` -> `article:author`, `book:author`, `sailthru.author`, `lp.article:author`, `twitter:creator`, `dcterms.creator`, `author` |
| `AuthorURL()` | `*url.URL` | oEmbed `author_url` -> `https://twitter.com/<twitter:creator>` |
| `ProviderName()` | `string` | oEmbed `provider_name` -> `og:site_name`, `dcterms.publisher`, `publisher`, `article:publisher` -> `application-name`, `apple-mobile-web-app-title` -> domain fallback using public suffix |
| `ProviderURL()` | `*url.URL` | oEmbed `provider_url` -> `og:website` -> page origin (`scheme://host[:port]`) |
| `Favicon()` | `*url.URL` | `<link rel="shortcut icon">` -> `<link rel="icon">` -> `/favicon.ico` on page origin |
| `Icon()` | `*url.URL` | `apple-touch-icon-precomposed` -> `apple-touch-icon` -> `icon` with `sizes` `144x144`, `96x96`, `48x48` |
| `Feeds()` | `[]*url.URL` | `<link rel="alternate">` for Atom, JSON, RDF, RSS, `application/xml`, `text/xml` |
| `Keywords()` | `[]string` | Comma-split, trimmed, lowercased, deduplicated tags from `keywords`, `og:*:tag`, `lp.article:section`, `dcterms.subject`, and JSON-LD `keywords` |
| `Language()` | `string` | `<html lang>`, `<html xml:lang>` -> `language`, `lang`, `og:locale`, `dc:language` -> `http-equiv="content-language"` -> JSON-LD `inLanguage` |
| `Languages()` | `map[string]*url.URL` | All `<link hreflang="..." href="...">` resolved to absolute URLs |
| `License()` | `string` | oEmbed `license_url` -> `<meta name="copyright">` |
| `CMS()` | `string` | Host (`.blogspot.com`, `.wordpress.com`) or `<meta name="generator">` (`blogger`, `mediawiki`, `wordpress`, `opennemas`) |
| `PublishedTime()` | `*time.Time` | oEmbed `pubdate` -> primary date metas -> JSON-LD `pagePublished`/`datePublished` -> `/YYYY/MM/DD/` URL path -> secondary date metas |
| `Redirect()` | `*url.URL` | `<meta http-equiv="refresh">` target URL |

## Provider adapters

`NewExtractorFactory` registers all 24 provider adapters (26 host mappings, matching exact hosts and subdomains):

| Host(s) | Specialised behaviour |
| --- | --- |
| `youtube.com` | Injects `start`/`t` and `end` timestamps into embed iframes, upgrades `hqdefault.jpg` to `maxresdefault.jpg` when present on the page, and synthesises `/channel/*` Atom feeds |
| `vimeo.com` | Strips resize suffixes from `i.vimeocdn.com` thumbnail paths to return full-size images |
| `twitter.com`, `x.com` | Queries `publish.twitter.com/oembed` using the requested status URL even after login/migration redirects, falls back to `Tweet by <author>`, and supports Twitter API v2 via `twitter:token` |
| `facebook.com` | Routes to Graph API v25.0 `oembed_video`, `oembed_post`, or `oembed_page`, unwraps `/login?next=...`, uses `facebook:token`, and skips `og:title`/`twitter:title` |
| `instagram.com` | Routes to Graph API v25.0 `instagram_oembed`, falls back to the initial URL on `/login` redirects, and uses `instagram:token` |
| `twitch.tv` | Generates iframe players (video, clip, channel) when `twitch:parent` is set, or the Twitch JS player for videos and channels without a parent |
| `kick.com` | Generates channel iframes (excluding reserved paths) and queries public v1/v2 VOD APIs for title, author, and thumbnail |
| `github.com` | Builds embeddable script widgets for `/*/*/blob/*` `.geojson` and `.stl` files |
| `gist.github.com` | Queries `<uri>.json` for owner, author URL, `created_at`, and stylesheet + div embed markup |
| `wikipedia.org` | Queries `/w/api.php` extracts API on `/wiki/*` pages for title and plain extract description |
| `archive.org` | Queries `?output=json`, fixes provider name to `Internet Archive`, and builds `/details/*` -> `/embed/*` iframes |
| `flickr.com` | Falls back to `/photos/*/player` iframes |
| `pinterest.com` | Falls back to `embedPin` anchor + `pinit.js` script on `/pin/*` |
| `slides.com` | Falls back to `/embed` iframes |
| `bandcamp.com` | Sets provider name to `Bandcamp` |
| `drive.google.com` | Builds `/file/d/<id>/preview` iframes for `/file/.../d/<id>` and `/open?id=<id>` when HTTP status < 400 |
| `play.cadenaser.com` | Falls back to `/widget/audio/*` iframes |
| `ideone.com` | Falls back to `https://ideone.com/e.js/<id>` script embeds |
| `snipplr.com` | Falls back to Snipplr embed div and scripts on `/view/<id>` |
| `imageshack.com` | Queries `api.imageshack.com/v2/images/<id>` for metadata and `direct_link` image |
| `bilibili.com` | Builds `player.bilibili.com` iframes for `BV...` and `av...` paths and suppresses error pages and placeholder templates |
| `youku.com`, `tudou.com` | Builds `player.youku.com/embed/<id>` iframes for `/v_show/id_<id>.html` |
| `music.163.com` | Normalises `#/song|album|playlist|mv?...` fragments, builds outchain player iframes, and extracts Chinese artist names from descriptions |
| `v.qq.com` | Builds Tencent Video player iframes for `/x/cover/...` and `/x/page/...` URLs |

## Extending with custom adapters and detectors

Use `e.Factory()` to register custom host adapters or named detectors:

```go
e.Factory().AddAdapter("videos.example.com", embed.AdapterConfig{
	Configure: func(ex *embed.Extractor) {
		ex.AddDetector("providerName", func(_ *embed.Extractor) any {
			return "Example Video"
		})
	},
})
e.Factory().AddDetector("summary", func(ex *embed.Extractor) any {
	return ex.Title() + " — " + ex.ProviderName()
})
```

Retrieve a custom detector value via `val, err := info.Custom("summary")`. Requesting an unregistered name returns `embed.ErrUnknownDetector`.
