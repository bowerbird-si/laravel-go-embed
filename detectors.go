// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

// CMS constants returned by [Extractor.CMS].
//
// PHP equivalent: Embed\Detectors\Cms constants.
const (
	CMSBlogspot  = "blogspot"
	CMSWordPress = "wordpress"
	CMSMediaWiki = "mediawiki"
	CMSOpennemas = "opennemas"
)

var (
	reMastodonBlockquote = regexp.MustCompile(`(?i)<blockquote\b[^>]*\bclass="[^"]*\bmastodon-embed\b[^"]*"[^>]*>`)
	reDataEmbedURL       = regexp.MustCompile(`(?i)\bdata-embed-url="([^"]+)"`)
	reWWWPrefix          = regexp.MustCompile(`(?i)^www\d*\.`)
	rePathDate           = regexp.MustCompile(`/(19|20)\d{2}/[0-1]?\d/[0-3]?\d/`)
	reMetaRefreshURL     = regexp.MustCompile(`(?i)url=(.+)$`)
)

var hlsContentTypes = []string{
	"application/x-mpegurl",
	"application/vnd.apple.mpegurl",
}

var feedLinkTypes = []string{
	"application/atom+xml",
	"application/json",
	"application/rdf+xml",
	"application/rss+xml",
	"application/xml",
	"text/xml",
}

// defaultDetectors holds the 19 standard detector implementations matching
// embed/embed's src/Detectors/*.php.

func defaultDetectAuthorName(e *Extractor) string {
	if s := e.OEmbed().Str("author_name"); strings.TrimSpace(s) != "" {
		return s
	}
	return e.Metas().Str(
		"article:author",
		"book:author",
		"sailthru.author",
		"lp.article:author",
		"twitter:creator",
		"dcterms.creator",
		"author",
	)
}

func defaultDetectAuthorURL(e *Extractor) *url.URL {
	if u := e.OEmbed().URL("author_url"); u != nil {
		return u
	}
	user := e.Metas().Str("twitter:creator")
	if user == "" {
		return nil
	}
	u, err := url.Parse("https://twitter.com/" + strings.TrimLeft(user, "@"))
	if err != nil {
		return nil
	}
	return u
}

func defaultDetectCMS(e *Extractor) string {
	if e.uri != nil {
		host := strings.ToLower(e.uri.Hostname())
		if strings.Contains(host, ".blogspot.com") {
			return CMSBlogspot
		}
		if strings.Contains(host, ".wordpress.com") {
			return CMSWordPress
		}
	}
	doc := e.Document()
	if doc == nil {
		return ""
	}
	for _, gen := range doc.Select(".//meta", map[string]string{"name": "generator"}).StrAll("content") {
		low := strings.ToLower(gen)
		switch {
		case low == "blogger":
			return CMSBlogspot
		case strings.HasPrefix(low, "mediawiki"):
			return CMSMediaWiki
		case strings.HasPrefix(low, "wordpress"):
			return CMSWordPress
		case strings.HasPrefix(low, "opennemas"):
			return CMSOpennemas
		}
	}
	return ""
}

func defaultDetectCode(e *Extractor) *EmbedCode {
	if c := detectCodeFromOEmbed(e); c != nil {
		return c
	}
	if c := detectCodeFromOpenGraph(e); c != nil {
		return c
	}
	if c := detectCodeFromTwitter(e); c != nil {
		return c
	}
	return detectCodeFromContentType(e)
}

func detectCodeFromOEmbed(e *Extractor) *EmbedCode {
	oe := e.OEmbed()
	rawHTML := oe.HTML("html")
	if rawHTML == "" {
		return detectCodeFromOEmbedPhoto(e)
	}
	if v, ok := e.Setting("mastodon:iframe").(bool); ok && v {
		if iframe := detectMastodonIframe(e, rawHTML, oe.Int("width")); iframe != nil {
			return iframe
		}
	}
	return NewEmbedCode(rawHTML, oe.Int("width"), oe.Int("height"))
}

func detectMastodonIframe(e *Extractor, rawHTML string, width *int) *EmbedCode {
	tag := reMastodonBlockquote.FindString(rawHTML)
	if tag == "" {
		return nil
	}
	m := reDataEmbedURL.FindStringSubmatch(tag)
	if len(m) < 2 {
		return nil
	}
	src := html.UnescapeString(m[1])
	u, err := url.Parse(src)
	if err != nil {
		return nil
	}
	if !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || e.uri == nil {
		return nil
	}
	if !strings.EqualFold(u.Hostname(), e.uri.Hostname()) {
		return nil
	}
	if !strings.HasSuffix(u.Path, "/embed") {
		return nil
	}

	w := 400
	if width != nil && *width > 0 {
		w = *width
	}
	markup := RenderHTML("iframe", []Attr{
		{Name: "src", Value: src},
		{Name: "class", Value: "mastodon-embed"},
		{Name: "style", Value: "max-width: 100%; border: 0"},
		{Name: "width", Value: w},
		{Name: "sandbox", Value: "allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox"},
		{Name: "allowfullscreen", Value: "allowfullscreen"},
		{Name: "loading", Value: "lazy"},
	}, "")
	return NewEmbedCode(markup, intPtr(w), nil)
}

func detectCodeFromOEmbedPhoto(e *Extractor) *EmbedCode {
	oe := e.OEmbed()
	if oe.Str("type") != "photo" {
		return nil
	}
	imgURL := oe.URL("url")
	if imgURL == nil {
		return nil
	}
	w := oe.Int("width")
	h := oe.Int("height")
	var alt any
	if t := oe.Str("title"); t != "" {
		alt = t
	}
	markup := RenderHTML("img", []Attr{
		{Name: "src", Value: imgURL},
		{Name: "alt", Value: alt},
		{Name: "width", Value: w},
		{Name: "height", Value: h},
	}, "")
	return NewEmbedCode(markup, w, h)
}

func detectCodeFromOpenGraph(e *Extractor) *EmbedCode {
	metas := e.Metas()
	vidURL := metas.URL("og:video:secure_url", "og:video:url", "og:video")
	if vidURL == nil {
		return nil
	}

	typ := pathExtension(vidURL.Path)
	if typ == "" {
		typ = metas.Str("og:video_type")
	}

	declaredType := strings.ToLower(metas.Str("og:video:type"))
	if strings.EqualFold(typ, "m3u8") || slices.Contains(hlsContentTypes, declaredType) {
		return nil
	}

	w := metas.Int("twitter:player:width")
	h := metas.Int("twitter:player:height")

	var markup string
	switch strings.ToLower(typ) {
	case "swf", "application/x-shockwave-flash":
		return nil
	case "application/x-mpegurl", "application/vnd.apple.mpegurl":
		return nil
	case "mp4", "ogg", "ogv", "webm", "application/mp4", "video/mp4", "video/ogg", "video/ogv", "video/webm":
		markup = RenderHTML("video", []Attr{
			{Name: "src", Value: vidURL},
			{Name: "width", Value: w},
			{Name: "height", Value: h},
		}, "")
	default:
		markup = RenderHTML("iframe", []Attr{
			{Name: "src", Value: vidURL},
			{Name: "frameborder", Value: 0},
			{Name: "width", Value: w},
			{Name: "height", Value: h},
			{Name: "allowTransparency", Value: "true"},
		}, "")
	}
	return NewEmbedCode(markup, w, h)
}

func detectCodeFromTwitter(e *Extractor) *EmbedCode {
	metas := e.Metas()
	playerURL := metas.URL("twitter:player")
	if playerURL == nil {
		return nil
	}
	w := metas.Int("twitter:player:width")
	h := metas.Int("twitter:player:height")
	markup := RenderHTML("iframe", []Attr{
		{Name: "src", Value: playerURL},
		{Name: "frameborder", Value: 0},
		{Name: "width", Value: w},
		{Name: "height", Value: h},
		{Name: "allowTransparency", Value: "true"},
	}, "")
	return NewEmbedCode(markup, w, h)
}

func detectCodeFromContentType(e *Extractor) *EmbedCode {
	if e.response == nil {
		return nil
	}
	ct := e.response.Headers.Get("Content-Type")
	if ct == "" {
		return nil
	}
	low := strings.ToLower(ct)
	isBinary := !strings.Contains(low, "text") && !strings.Contains(low, "html") && !strings.Contains(low, "json")
	if !isBinary {
		return nil
	}
	target := e.uri
	if target == nil {
		return nil
	}

	var markup string
	switch {
	case strings.HasPrefix(ct, "video/") || ct == "application/mp4":
		markup = RenderHTML("video", []Attr{
			{Name: "src", Value: target},
			{Name: "controls", Value: true},
		}, "")
	case strings.HasPrefix(ct, "audio/"):
		markup = RenderHTML("audio", []Attr{
			{Name: "src", Value: target},
			{Name: "controls", Value: true},
		}, "")
	case strings.HasPrefix(ct, "image/"):
		markup = RenderHTML("img", []Attr{
			{Name: "src", Value: target},
		}, "")
	default:
		return nil
	}
	return NewEmbedCode(markup, nil, nil)
}

func defaultDetectDescription(e *Extractor) string {
	if s := e.OEmbed().Str("description"); strings.TrimSpace(s) != "" {
		return s
	}
	if s := e.Metas().Str(
		"og:description",
		"twitter:description",
		"lp:description",
		"description",
		"article:description",
		"dcterms.description",
		"sailthru.description",
		"excerpt",
		"article.summary",
	); strings.TrimSpace(s) != "" {
		return s
	}
	return e.LinkedData().Str("description")
}

func defaultDetectFavicon(e *Extractor) *url.URL {
	if doc := e.Document(); doc != nil {
		if u := doc.Link("shortcut icon", nil); u != nil {
			return u
		}
		if u := doc.Link("icon", nil); u != nil {
			return u
		}
	}
	if e.uri == nil {
		return nil
	}
	cp := *e.uri
	cp.Path = "/favicon.ico"
	cp.RawPath = ""
	cp.RawQuery = ""
	return &cp
}

func defaultDetectFeeds(e *Extractor) []*url.URL {
	doc := e.Document()
	if doc == nil {
		return nil
	}
	var feeds []*url.URL
	for _, t := range feedLinkTypes {
		if u := doc.Link("alternate", map[string]string{"type": t}); u != nil {
			feeds = append(feeds, u)
		}
	}
	return feeds
}

func defaultDetectIcon(e *Extractor) *url.URL {
	doc := e.Document()
	if doc == nil {
		return nil
	}
	if u := doc.Link("apple-touch-icon-precomposed", nil); u != nil {
		return u
	}
	if u := doc.Link("apple-touch-icon", nil); u != nil {
		return u
	}
	for _, size := range []string{"144x144", "96x96", "48x48"} {
		if u := doc.Link("icon", map[string]string{"sizes": size}); u != nil {
			return u
		}
	}
	return nil
}

func defaultDetectImage(e *Extractor) *url.URL {
	oe := e.OEmbed()
	if u := oe.URL("image"); u != nil {
		return u
	}
	if u := oe.URL("thumbnail"); u != nil {
		return u
	}
	if u := oe.URL("thumbnail_url"); u != nil {
		return u
	}
	if u := e.Metas().URL("og:image", "og:image:url", "og:image:secure_url", "twitter:image", "twitter:image:src", "lp:image"); u != nil {
		return u
	}
	if doc := e.Document(); doc != nil {
		if u := doc.Link("image_src", nil); u != nil {
			return u
		}
	}
	if u := e.LinkedData().URL("image.url"); u != nil {
		return u
	}
	if e.response != nil {
		ct := e.response.Headers.Get("Content-Type")
		if strings.HasPrefix(ct, "image/") && e.uri != nil {
			cp := *e.uri
			return &cp
		}
	}
	return nil
}

func defaultDetectKeywords(e *Extractor) []string {
	metas := e.Metas()
	ld := e.LinkedData()

	var raw []string
	metaKeys := []string{
		"keywords",
		"og:video:tag",
		"og:article:tag",
		"og:book:tag",
		"lp.article:section",
		"dcterms.subject",
	}
	for _, k := range metaKeys {
		if vals := metas.StrAll(k); len(vals) > 0 {
			raw = append(raw, splitKeywords(vals)...)
		}
	}
	if vals := ld.StrAll("keywords"); len(vals) > 0 {
		raw = append(raw, splitKeywords(vals)...)
	}

	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, tag := range raw {
		low := strings.ToLower(tag)
		if low == "" || low == "0" {
			continue
		}
		if _, dup := seen[low]; dup {
			continue
		}
		seen[low] = struct{}{}
		out = append(out, low)
	}
	return out
}

func splitKeywords(inputs []string) []string {
	var out []string
	for _, kw := range inputs {
		for _, part := range strings.Split(kw, ",") {
			p := strings.TrimSpace(part)
			if p == "" || p == "0" || strings.HasSuffix(p, "...") {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}

func defaultDetectLanguage(e *Extractor) string {
	doc := e.Document()
	if doc != nil {
		if s := doc.Select("/html", nil).Str("lang"); strings.TrimSpace(s) != "" {
			return s
		}
		if s := doc.Select("/html", nil).Str("xml:lang"); strings.TrimSpace(s) != "" {
			return s
		}
	}
	if s := e.Metas().Str("language", "lang", "og:locale", "dc:language"); strings.TrimSpace(s) != "" {
		return s
	}
	if doc != nil {
		if s := doc.Select(".//meta", map[string]string{"http-equiv": "content-language"}).Str("content"); strings.TrimSpace(s) != "" {
			return s
		}
	}
	return e.LinkedData().Str("inLanguage")
}

func defaultDetectLanguages(e *Extractor) map[string]*url.URL {
	doc := e.Document()
	if doc == nil {
		return nil
	}
	out := make(map[string]*url.URL)
	for _, node := range doc.Select(".//link[@hreflang]", nil).Nodes() {
		lang, _ := getNodeAttr(node, "hreflang")
		href, _ := getNodeAttr(node, "href")
		if IsEmpty(lang, href) {
			continue
		}
		if u, err := e.ResolveURI(href); err == nil && u != nil {
			out[lang] = u
		}
	}
	return out
}

func defaultDetectLicense(e *Extractor) string {
	if s := e.OEmbed().Str("license_url"); s != "" {
		return s
	}
	return e.Metas().Str("copyright")
}

func defaultDetectProviderName(e *Extractor) string {
	if s := e.OEmbed().Str("provider_name"); strings.TrimSpace(s) != "" {
		return s
	}
	if s := e.Metas().Str("og:site_name", "dcterms.publisher", "publisher", "article:publisher"); strings.TrimSpace(s) != "" {
		return s
	}
	if s := e.Metas().Str("application-name", "apple-mobile-web-app-title"); strings.TrimSpace(s) != "" {
		return s
	}
	return ucfirst(fallbackProviderName(e.uri))
}

func fallbackProviderName(u *url.URL) string {
	if u == nil {
		return ""
	}
	host := u.Hostname()
	host = reWWWPrefix.ReplaceAllString(host, "")
	parts := strings.Split(host, ".")
	// Reverse parts to match embed/embed ProviderName::fallback().
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	case 2:
		return parts[1]
	default:
		tld := strings.ToLower(parts[1] + "." + parts[0])
		if isTwoLabelPublicSuffix(tld) {
			return parts[2]
		}
		return parts[1]
	}
}

func isTwoLabelPublicSuffix(tld string) bool {
	suffix, _ := publicsuffix.PublicSuffix("x." + tld)
	return strings.EqualFold(suffix, tld)
}

func defaultDetectProviderURL(e *Extractor) *url.URL {
	if u := e.OEmbed().URL("provider_url"); u != nil {
		return u
	}
	if u := e.Metas().URL("og:website"); u != nil {
		return u
	}
	if e.uri == nil {
		return nil
	}
	cp := *e.uri
	cp.Path = ""
	cp.RawPath = ""
	cp.RawQuery = ""
	cp.Fragment = ""
	cp.RawFragment = ""
	return &cp
}

func defaultDetectPublishedTime(e *Extractor) *time.Time {
	if t := e.OEmbed().Time("pubdate"); t != nil {
		return t
	}
	if t := e.Metas().Time(
		"article:published_time",
		"created",
		"date",
		"datepublished",
		"music:release_date",
		"video:release_date",
		"newsrepublic:publish_date",
	); t != nil {
		return t
	}
	if t := e.LinkedData().Time("pagePublished", "datePublished"); t != nil {
		return t
	}
	if t := detectPublishedTimeFromPath(e.uri); t != nil {
		return t
	}
	return e.Metas().Time(
		"pagerender",
		"pub_date",
		"publication-date",
		"lp.article:published_time",
		"lp.article:modified_time",
		"publish-date",
		"rc.datecreation",
		"timestamp",
		"sailthru.date",
		"article:modified_time",
		"dcterms.date",
	)
}

func detectPublishedTimeFromPath(u *url.URL) *time.Time {
	if u == nil {
		return nil
	}
	match := rePathDate.FindString(u.Path)
	if match == "" {
		return nil
	}
	trimmed := strings.Trim(match, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 3 {
		return nil
	}
	y, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	d, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || m < 1 || m > 12 || d < 1 || d > 31 {
		return nil
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	// Reject overflow dates like 2020/02/31.
	if t.Year() != y || int(t.Month()) != m || t.Day() != d || t.Unix() <= 0 {
		return nil
	}
	return &t
}

func defaultDetectRedirect(e *Extractor) *url.URL {
	doc := e.Document()
	if doc == nil {
		return nil
	}
	val := doc.Select(".//meta", map[string]string{"http-equiv": "refresh"}).Str("content")
	if val == "" {
		return nil
	}
	m := reMetaRefreshURL.FindStringSubmatch(val)
	if len(m) < 2 {
		return nil
	}
	target := strings.Trim(m[1], `'"`)
	u, err := e.ResolveURI(target)
	if err != nil {
		return nil
	}
	return u
}

func defaultDetectTitle(e *Extractor) string {
	if s := e.OEmbed().Str("title"); strings.TrimSpace(s) != "" {
		return s
	}
	if s := e.Metas().Str(
		"og:title",
		"twitter:title",
		"lp:title",
		"dcterms.title",
		"article:title",
		"headline",
		"article.headline",
		"parsely-title",
	); strings.TrimSpace(s) != "" {
		return s
	}
	if doc := e.Document(); doc != nil {
		return doc.Select(".//head/title", nil).Str("")
	}
	return ""
}

func defaultDetectURL(e *Extractor) *url.URL {
	if u := e.OEmbed().URL("url"); u != nil {
		return u
	}
	if u := e.OEmbed().URL("web_page"); u != nil {
		return u
	}
	if e.uri == nil {
		return nil
	}
	cp := *e.uri
	return &cp
}
