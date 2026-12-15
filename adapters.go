// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ProviderAPI holds lazily fetched JSON data for provider adapters that consult
// a site-specific JSON API (Archive, Gist, ImageShack, Kick, Twitter, Wikipedia).
//
// PHP equivalent: Embed\HttpApiTrait + provider Api classes.
type ProviderAPI struct {
	extractor *Extractor
	loaded    bool
	endpoint  *url.URL
	data      map[string]any
	fetcher   func(*ProviderAPI) map[string]any
}

// Endpoint returns the provider API endpoint URL (triggering fetch if needed).
func (a *ProviderAPI) Endpoint() *url.URL {
	_ = a.All()
	return a.endpoint
}

// All returns the fetched JSON object (fetching once lazily).
func (a *ProviderAPI) All() map[string]any {
	if a == nil {
		return nil
	}
	if !a.loaded {
		a.loaded = true
		if a.fetcher != nil {
			a.data = a.fetcher(a)
		}
	}
	return a.data
}

// Get looks up nested keys in the API JSON payload.
func (a *ProviderAPI) Get(keys ...string) any {
	return mapPathGet(a.All(), keys...)
}

// Str returns a cleaned string from the API payload.
func (a *ProviderAPI) Str(keys ...string) string {
	return anyToCleanString(a.Get(keys...), false)
}

// HTML returns an HTML-preserving cleaned string from the API payload.
func (a *ProviderAPI) HTML(keys ...string) string {
	return anyToCleanString(a.Get(keys...), true)
}

// URL resolves a URL field from the API payload.
func (a *ProviderAPI) URL(keys ...string) *url.URL {
	raw := anyToRawURL(a.Get(keys...))
	if raw == "" || a == nil || a.extractor == nil {
		return nil
	}
	u, err := a.extractor.ResolveURI(raw)
	if err != nil {
		return nil
	}
	return u
}

// Time parses a timestamp field from the API payload.
func (a *ProviderAPI) Time(keys ...string) *time.Time {
	s := a.Str(keys...)
	if s == "" {
		return nil
	}
	return parseFlexibleTime(s)
}

func (a *ProviderAPI) fetchJSON(u *url.URL, extraHeaders http.Header) map[string]any {
	val := a.fetchJSONAny(u, extraHeaders)
	if m, ok := val.(map[string]any); ok {
		return m
	}
	return nil
}

func (a *ProviderAPI) fetchJSONAny(u *url.URL, extraHeaders http.Header) any {
	if u == nil || a.extractor == nil || a.extractor.client == nil {
		return nil
	}
	ctx := a.extractor.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := a.extractor.client.Do(ctx, HTTPRequest{
		Method:  http.MethodGet,
		URL:     u.String(),
		Headers: extraHeaders,
	})
	if err != nil {
		if errors.Is(err, ErrBlockedURL) {
			return nil
		}
		return nil
	}
	if resp == nil || len(resp.Body) == 0 {
		return nil
	}
	limits := a.extractor.limits.withDefaults()
	if len(resp.Body) > limits.MaxJSONBytes {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(resp.Body, &decoded); err != nil {
		return nil
	}
	return decoded
}

// AdapterConfig defines a host-specific provider adapter hook for [ExtractorFactory].
type AdapterConfig struct {
	// NormalizeURI optionally rewrites a URL before it is requested (for example,
	// NetEase moving `#/song?id=1` from the fragment to the path and query).
	NormalizeURI func(*url.URL) *url.URL
	// Configure customises an [Extractor] instance (detector overrides, custom oEmbed, API).
	Configure func(*Extractor)
}

// defaultAdapters returns all 26 host mappings covering the 24 provider
// adapters in embed/embed v4.8.1's ExtractorFactory.
func defaultAdapters() []adapterEntry {
	youtube := adapterYoutube()
	vimeo := adapterVimeo()
	twitter := adapterTwitter()
	youku := adapterYouku()
	return []adapterEntry{
		{host: "slides.com", config: adapterSlides()},
		{host: "pinterest.com", config: adapterPinterest()},
		{host: "flickr.com", config: adapterFlickr()},
		{host: "snipplr.com", config: adapterSnipplr()},
		{host: "play.cadenaser.com", config: adapterCadenaSer()},
		{host: "ideone.com", config: adapterIdeone()},
		{host: "gist.github.com", config: adapterGist()},
		{host: "github.com", config: adapterGithub()},
		{host: "wikipedia.org", config: adapterWikipedia()},
		{host: "archive.org", config: adapterArchive()},
		{host: "facebook.com", config: adapterFacebook()},
		{host: "instagram.com", config: adapterInstagram()},
		{host: "imageshack.com", config: adapterImageShack()},
		{host: "youtube.com", config: youtube},
		{host: "vimeo.com", config: vimeo},
		{host: "twitch.tv", config: adapterTwitch()},
		{host: "kick.com", config: adapterKick()},
		{host: "bandcamp.com", config: adapterBandcamp()},
		{host: "twitter.com", config: twitter},
		{host: "x.com", config: twitter},
		{host: "bilibili.com", config: adapterBilibili()},
		{host: "youku.com", config: youku},
		{host: "tudou.com", config: youku},
		{host: "music.163.com", config: adapterNetEase()},
		{host: "v.qq.com", config: adapterTencentVideo()},
		{host: "drive.google.com", config: adapterGoogleDrive()},
	}
}

// --- 1. Archive (archive.org) ---

func adapterArchive() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					if e.uri == nil {
						return nil
					}
					cp := *e.uri
					cp.RawQuery = "output=json"
					a.endpoint = &cp
					return a.fetchJSON(a.endpoint, nil)
				},
			}
			e.api = api
			e.hooks.title = func(ex *Extractor) string {
				if s := api.Str("metadata", "title"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectTitle(ex)
			}
			e.hooks.description = func(ex *Extractor) string {
				if s := api.Str("metadata", "extract"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectDescription(ex)
			}
			e.hooks.authorName = func(ex *Extractor) string {
				if s := api.Str("metadata", "creator"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectAuthorName(ex)
			}
			e.hooks.providerName = func(_ *Extractor) string {
				return "Internet Archive"
			}
			e.hooks.publishedTime = func(ex *Extractor) *time.Time {
				for _, field := range []string{"publicdate", "addeddate", "date"} {
					if t := api.Time("metadata", field); t != nil {
						return t
					}
				}
				return defaultDetectPublishedTime(ex)
			}
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if ex.uri == nil || !MatchPath("/details/*", ex.uri.Path) {
					return nil
				}
				src := *ex.uri
				src.Path = strings.Replace(src.Path, "/details/", "/embed/", 1)
				src.RawPath = ""
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: &src},
					{Name: "width", Value: 640},
					{Name: "height", Value: 480},
					{Name: "style", Value: "border:none"},
					{Name: "frameborder", Value: 0},
					{Name: "allowTransparency", Value: "true"},
				}, "")
				return NewEmbedCode(markup, intPtr(640), intPtr(480))
			}
		},
	}
}

// --- 2. Bandcamp (bandcamp.com) ---

func adapterBandcamp() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.providerName = func(_ *Extractor) string {
				return "Bandcamp"
			}
		},
	}
}

// --- 3. Bilibili (bilibili.com) ---

var (
	reBilibiliBV       = regexp.MustCompile(`^/video/(BV[0-9A-Za-z]{10})(?:/|$)`)
	reBilibiliAV       = regexp.MustCompile(`(?i)^/video/av(\d+)(?:/|$)`)
	reBilibiliTemplate = regexp.MustCompile(`\{\$\d+\}|\bundefined\b`)
	bilibiliErrTitles  = []string{"出错啦", "视频去哪了呢"}
)

func bilibiliIsErrorPage(e *Extractor) bool {
	doc := e.Document()
	if doc == nil {
		return false
	}
	title := doc.Select(".//head/title", nil).Str("")
	if title == "" {
		return false
	}
	for _, errTitle := range bilibiliErrTitles {
		if strings.Contains(title, errTitle) {
			return true
		}
	}
	return false
}

func bilibiliParseVideoPath(p string) [][2]string {
	if m := reBilibiliBV.FindStringSubmatch(p); len(m) == 2 {
		return [][2]string{{"bvid", m[1]}}
	}
	if m := reBilibiliAV.FindStringSubmatch(p); len(m) == 2 {
		return [][2]string{{"aid", m[1]}}
	}
	return nil
}

func adapterBilibili() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if ex.uri != nil {
					if params := bilibiliParseVideoPath(ex.uri.Path); params != nil {
						q := buildOrderedQuery(append(params, [2]string{"autoplay", "0"}))
						markup := RenderHTML("iframe", []Attr{
							{Name: "src", Value: "https://player.bilibili.com/player.html?" + q},
							{Name: "frameborder", Value: 0},
							{Name: "allowfullscreen", Value: "true"},
							{Name: "scrolling", Value: "no"},
							{Name: "width", Value: 640},
							{Name: "height", Value: 360},
						}, "")
						return NewEmbedCode(markup, intPtr(640), intPtr(360))
					}
				}
				return defaultDetectCode(ex)
			}
			e.hooks.title = func(ex *Extractor) string {
				if bilibiliIsErrorPage(ex) {
					return ""
				}
				return defaultDetectTitle(ex)
			}
			e.hooks.description = func(ex *Extractor) string {
				if bilibiliIsErrorPage(ex) {
					return ""
				}
				desc := defaultDetectDescription(ex)
				if desc != "" && reBilibiliTemplate.MatchString(desc) {
					return ""
				}
				return desc
			}
			e.hooks.image = func(ex *Extractor) *url.URL {
				if bilibiliIsErrorPage(ex) {
					return nil
				}
				return defaultDetectImage(ex)
			}
		},
	}
}

// --- 4. CadenaSer (play.cadenaser.com) ---

func adapterCadenaSer() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil || !MatchPath("/audio/*", ex.uri.Path) {
					return nil
				}
				src := *ex.uri
				src.Path = CleanPath("/widget/" + ex.uri.Path)
				src.RawPath = ""
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: &src},
					{Name: "frameborder", Value: 0},
					{Name: "width", Value: "100%"},
					{Name: "height", Value: "360"},
					{Name: "allowTransparency", Value: "true"},
				}, "")
				return NewEmbedCode(markup, nil, intPtr(360))
			}
		},
	}
}

// --- 5. Facebook (facebook.com) ---

const (
	facebookOEmbedPage  = "https://graph.facebook.com/v25.0/oembed_page"
	facebookOEmbedPost  = "https://graph.facebook.com/v25.0/oembed_post"
	facebookOEmbedVideo = "https://graph.facebook.com/v25.0/oembed_video"
)

func facebookEndpointByPath(p string) string {
	if strings.HasPrefix(p, "/video.php") ||
		strings.Contains(p, "/videos/") ||
		strings.Contains(p, "/reel/") {
		return facebookOEmbedVideo
	}
	if strings.HasPrefix(p, "/photo.php") ||
		strings.Contains(p, "/photos/") ||
		strings.HasPrefix(p, "/permalink.php") ||
		strings.HasPrefix(p, "/media/") ||
		strings.HasPrefix(p, "/questions/") ||
		strings.HasPrefix(p, "/notes/") ||
		strings.Contains(p, "/posts/") ||
		strings.Contains(p, "/activity/") {
		return facebookOEmbedPost
	}
	return facebookOEmbedPage
}

func adapterFacebook() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.oembed.detectEndpoint = func(o *OEmbed) *url.URL {
				u := e.uri
				if u == nil {
					return nil
				}
				if strings.Contains(u.Path, "login") {
					if next := u.Query().Get("next"); next != "" && next != "0" {
						if parsed, err := url.Parse(next); err == nil {
							u = parsed
						}
					}
				}
				params := o.QueryParameters(u.String())
				if tok, ok := e.Setting("facebook:token").(string); ok {
					params = mergeOrderedQuery(params, [][2]string{{"access_token", tok}})
				}
				ep, err := url.Parse(facebookEndpointByPath(u.Path))
				if err != nil {
					return nil
				}
				ep.RawQuery = buildOrderedQuery(params)
				return ep
			}
			// Facebook ignores og:title and twitter:title, matching embed/embed.
			e.hooks.title = func(ex *Extractor) string {
				if s := ex.OEmbed().Str("title"); s != "" {
					return s
				}
				if doc := ex.Document(); doc != nil {
					return doc.Select(".//head/title", nil).Str("")
				}
				return ""
			}
		},
	}
}

// --- 6. Flickr (flickr.com) ---

func adapterFlickr() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil || !MatchPath("/photos/*", ex.uri.Path) {
					return nil
				}
				src := *ex.uri
				src.Path = CleanPath(ex.uri.Path + "/player")
				src.RawPath = ""
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: &src},
					{Name: "width", Value: 640},
					{Name: "height", Value: 425},
					{Name: "style", Value: "border:none"},
					{Name: "frameborder", Value: 0},
					{Name: "allowTransparency", Value: "true"},
				}, "")
				return NewEmbedCode(markup, intPtr(640), intPtr(425))
			}
		},
	}
}

// --- 7. Gist (gist.github.com) ---

func adapterGist() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					if e.uri == nil {
						return nil
					}
					cp := *e.uri
					cp.Path = cp.Path + ".json"
					cp.RawPath = ""
					a.endpoint = &cp
					return a.fetchJSON(a.endpoint, nil)
				},
			}
			e.api = api
			e.hooks.authorName = func(ex *Extractor) string {
				if s := api.Str("owner"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectAuthorName(ex)
			}
			e.hooks.authorURL = func(ex *Extractor) *url.URL {
				owner := api.Str("owner")
				if owner != "" && owner != "0" {
					if u, err := url.Parse("https://github.com/" + owner); err == nil {
						return u
					}
				}
				return defaultDetectAuthorURL(ex)
			}
			e.hooks.publishedTime = func(ex *Extractor) *time.Time {
				if t := api.Time("created_at"); t != nil {
					return t
				}
				return defaultDetectPublishedTime(ex)
			}
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				code := api.HTML("div")
				stylesheet := api.Str("stylesheet")
				if code != "" && stylesheet != "" {
					link := RenderHTML("link", []Attr{
						{Name: "rel", Value: "stylesheet"},
						{Name: "href", Value: stylesheet},
					}, "")
					return NewEmbedCode(link+code, nil, nil)
				}
				return nil
			}
		},
	}
}

// --- 8. Github (github.com) ---

func adapterGithub() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil || !MatchPath("/*/*/blob/*", ex.uri.Path) {
					return nil
				}
				dirs := strings.Split(ex.uri.Path, "/")
				if len(dirs) < 6 {
					return nil
				}
				username := dirs[1]
				repo := dirs[2]
				ref := dirs[4]
				file := strings.Join(dirs[5:], "/")
				ext := pathExtension(file)
				switch ext {
				case "geojson":
					return NewEmbedCode(RenderHTML("script", []Attr{
						{Name: "src", Value: "https://embed.githubusercontent.com/view/geojson/" + username + "/" + repo + "/" + ref + "/" + file},
					}, ""), nil, nil)
				case "stl":
					return NewEmbedCode(RenderHTML("script", []Attr{
						{Name: "src", Value: "https://embed.githubusercontent.com/view/3d/" + username + "/" + repo + "/" + ref + "/" + file},
					}, ""), nil, nil)
				}
				return nil
			}
		},
	}
}

// --- 9. GoogleDrive (drive.google.com) ---

var (
	reDriveFilePath = regexp.MustCompile(`^/file(?:/u/\d+)?/d/([A-Za-z0-9_-]{10,})(?:/|$)`)
	reDriveFileID   = regexp.MustCompile(`^[A-Za-z0-9_-]{10,}$`)
)

func parseGoogleDriveFileID(u *url.URL) string {
	if u == nil {
		return ""
	}
	if m := reDriveFilePath.FindStringSubmatch(u.Path); len(m) == 2 {
		return m[1]
	}
	if u.Path != "/open" {
		return ""
	}
	id := u.Query().Get("id")
	if reDriveFileID.MatchString(id) {
		return id
	}
	return ""
}

func adapterGoogleDrive() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.response != nil && ex.response.StatusCode >= 400 {
					return nil
				}
				id := parseGoogleDriveFileID(ex.uri)
				if id == "" {
					id = parseGoogleDriveFileID(ex.requestURI)
				}
				if id == "" {
					return nil
				}
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: "https://drive.google.com/file/d/" + url.PathEscape(id) + "/preview"},
					{Name: "width", Value: 640},
					{Name: "height", Value: 480},
					{Name: "allow", Value: "autoplay"},
					{Name: "frameborder", Value: 0},
					{Name: "allowfullscreen", Value: "true"},
				}, "")
				return NewEmbedCode(markup, intPtr(640), intPtr(480))
			}
		},
	}
}

// --- 10. Ideone (ideone.com) ---

func adapterIdeone() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil {
					return nil
				}
				parts := strings.Split(ex.uri.Path, "/")
				id := ""
				if len(parts) > 1 {
					id = parts[1]
				}
				if id == "" || id == "0" {
					return nil
				}
				return NewEmbedCode(RenderHTML("script", []Attr{
					{Name: "src", Value: "https://ideone.com/e.js/" + id},
				}, ""), nil, nil)
			}
		},
	}
}

// --- 11. ImageShack (imageshack.com) ---

func adapterImageShack() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					u := e.uri
					if u == nil || !MatchPath("/i/*", u.Path) {
						u = e.requestURI
						if u == nil || !MatchPath("/i/*", u.Path) {
							return nil
						}
					}
					id := GetDirectory(u.Path, 1)
					if id == "" || id == "0" {
						return nil
					}
					ep, err := url.Parse("https://api.imageshack.com/v2/images/" + id)
					if err != nil {
						return nil
					}
					a.endpoint = ep
					data := a.fetchJSON(ep, nil)
					if res, ok := data["result"].(map[string]any); ok {
						return res
					}
					return nil
				},
			}
			e.api = api
			e.hooks.authorName = func(ex *Extractor) string {
				if s := api.Str("owner", "username"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectAuthorName(ex)
			}
			e.hooks.authorURL = func(ex *Extractor) *url.URL {
				owner := api.Str("owner", "username")
				if owner != "" && owner != "0" {
					if u, err := url.Parse("https://imageshack.com/" + owner); err == nil {
						return u
					}
				}
				return defaultDetectAuthorURL(ex)
			}
			e.hooks.description = func(ex *Extractor) string {
				if s := api.Str("description"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectDescription(ex)
			}
			e.hooks.image = func(ex *Extractor) *url.URL {
				if u := api.URL("direct_link"); u != nil {
					return u
				}
				return defaultDetectImage(ex)
			}
			e.hooks.providerName = func(_ *Extractor) string {
				return "ImageShack"
			}
			e.hooks.publishedTime = func(ex *Extractor) *time.Time {
				if t := api.Time("creation_date"); t != nil {
					return t
				}
				return defaultDetectPublishedTime(ex)
			}
			e.hooks.title = func(ex *Extractor) string {
				if s := api.Str("title"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectTitle(ex)
			}
		},
	}
}

// --- 12. Instagram (instagram.com) ---

const instagramOEmbedEndpoint = "https://graph.facebook.com/v25.0/instagram_oembed"

func adapterInstagram() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.oembed.detectEndpoint = func(o *OEmbed) *url.URL {
				u := e.uri
				if u == nil {
					return nil
				}
				if strings.Contains(u.Path, "login") && e.requestURI != nil {
					u = e.requestURI
				}
				params := o.QueryParameters(u.String())
				if tok, ok := e.Setting("instagram:token").(string); ok {
					params = mergeOrderedQuery(params, [][2]string{{"access_token", tok}})
				}
				ep, err := url.Parse(instagramOEmbedEndpoint)
				if err != nil {
					return nil
				}
				ep.RawQuery = buildOrderedQuery(params)
				return ep
			}
		},
	}
}

// --- 13. Kick (kick.com) ---

var (
	reKickVideoPath   = regexp.MustCompile(`(?i)^/([\w-]+)/videos/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/?$`)
	reKickChannelPath = regexp.MustCompile(`^/([\w-]+)/?$`)
	kickReservedPaths = []string{
		"browse", "categories", "category", "following", "search",
		"dashboard", "settings", "privacy-policy", "terms-of-service", "community-guidelines",
	}
)

func kickParseVideoPath(p string) (channel, uuid string, ok bool) {
	if m := reKickVideoPath.FindStringSubmatch(p); len(m) == 3 {
		return m[1], strings.ToLower(m[2]), true
	}
	return "", "", false
}

func kickParseChannelPath(p string) string {
	if m := reKickChannelPath.FindStringSubmatch(p); len(m) == 2 {
		if !slices.Contains(kickReservedPaths, strings.ToLower(m[1])) {
			return m[1]
		}
	}
	return ""
}

func adapterKick() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					if e.uri == nil {
						return nil
					}
					channel, uuid, ok := kickParseVideoPath(e.uri.Path)
					if !ok {
						return nil
					}
					ep, err := url.Parse("https://kick.com/api/v1/video/" + uuid)
					if err != nil {
						return nil
					}
					a.endpoint = ep
					data := a.fetchJSON(ep, nil)
					if data == nil {
						data = make(map[string]any)
					}
					listURL, err := url.Parse("https://kick.com/api/v2/channels/" + url.PathEscape(channel) + "/videos")
					if err == nil {
						if listVal, ok := a.fetchJSONAny(listURL, nil).([]any); ok {
							for _, item := range listVal {
								obj, ok := item.(map[string]any)
								if !ok {
									continue
								}
								vid, ok := obj["video"].(map[string]any)
								if !ok {
									continue
								}
								if vidUUID, ok := vid["uuid"].(string); ok && vidUUID == uuid {
									data["list_item"] = obj
									break
								}
							}
						}
					}
					return data
				},
			}
			e.api = api
			e.hooks.authorName = func(ex *Extractor) string {
				if s := api.Str("livestream", "channel", "user", "username"); s != "" {
					return s
				}
				return defaultDetectAuthorName(ex)
			}
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if ex.uri == nil {
					return nil
				}
				channel := kickParseChannelPath(ex.uri.Path)
				if channel == "" {
					return nil
				}
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: "https://player.kick.com/" + url.PathEscape(channel)},
					{Name: "frameborder", Value: 0},
					{Name: "allowfullscreen", Value: "true"},
					{Name: "scrolling", Value: "no"},
					{Name: "width", Value: 640},
					{Name: "height", Value: 360},
				}, "")
				return NewEmbedCode(markup, intPtr(640), intPtr(360))
			}
			e.hooks.image = func(ex *Extractor) *url.URL {
				if u := api.URL("list_item", "thumbnail", "src"); u != nil {
					return u
				}
				if u := api.URL("livestream", "thumbnail"); u != nil {
					return u
				}
				return defaultDetectImage(ex)
			}
			e.hooks.title = func(ex *Extractor) string {
				if s := api.Str("livestream", "session_title"); s != "" {
					return s
				}
				if s := api.Str("list_item", "session_title"); s != "" {
					return s
				}
				return defaultDetectTitle(ex)
			}
		},
	}
}

// --- 14. NetEase (music.163.com) ---

var (
	reNetEaseFragment = regexp.MustCompile(`^/(?:m/)?(song|album|playlist|mv)\?(.*)$`)
	reNetEaseDigits   = regexp.MustCompile(`^\d+$`)
	reNetEaseAuthor   = regexp.MustCompile(`由\s*(.+?)\s*演唱`)
	netEaseTypes      = map[string]int{
		"song":     2,
		"album":    1,
		"playlist": 0,
	}
)

func netEaseNormalizeURI(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	m := reNetEaseFragment.FindStringSubmatch(u.Fragment)
	if len(m) != 3 {
		return u
	}
	cp := *u
	cp.Path = "/" + m[1]
	cp.RawPath = ""
	cp.RawQuery = m[2]
	cp.Fragment = ""
	cp.RawFragment = ""
	return &cp
}

func netEaseParseURI(u *url.URL) (playerType int, id string, ok bool) {
	if u == nil {
		return 0, "", false
	}
	key := strings.Trim(u.Path, "/")
	typ, exists := netEaseTypes[key]
	if !exists {
		return 0, "", false
	}
	id = u.Query().Get("id")
	if !reNetEaseDigits.MatchString(id) {
		return 0, "", false
	}
	return typ, id, true
}

func adapterNetEase() AdapterConfig {
	return AdapterConfig{
		NormalizeURI: netEaseNormalizeURI,
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if typ, id, ok := netEaseParseURI(ex.uri); ok {
					q := buildOrderedQuery([][2]string{
						{"type", strconv.Itoa(typ)},
						{"id", id},
						{"auto", "0"},
						{"height", "66"},
					})
					markup := RenderHTML("iframe", []Attr{
						{Name: "src", Value: "https://music.163.com/outchain/player?" + q},
						{Name: "frameborder", Value: 0},
						{Name: "scrolling", Value: "no"},
						{Name: "width", Value: 330},
						{Name: "height", Value: 86},
					}, "")
					return NewEmbedCode(markup, intPtr(330), intPtr(86))
				}
				return defaultDetectCode(ex)
			}
			e.hooks.authorName = func(ex *Extractor) string {
				if s := defaultDetectAuthorName(ex); s != "" {
					return s
				}
				desc := ex.Metas().Str("description", "og:description")
				if m := reNetEaseAuthor.FindStringSubmatch(desc); len(m) == 2 {
					return m[1]
				}
				return ""
			}
		},
	}
}

// --- 15. Pinterest (pinterest.com) ---

func adapterPinterest() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil || !MatchPath("/pin/*", ex.uri.Path) {
					return nil
				}
				markup := RenderHTML("a", []Attr{
					{Name: "data-pin-do", Value: "embedPin"},
					{Name: "href", Value: ex.uri},
				}, "") + RenderHTML("script", []Attr{
					{Name: "async", Value: true},
					{Name: "defer", Value: true},
					{Name: "src", Value: "//assets.pinterest.com/js/pinit.js"},
				}, "")
				return NewEmbedCode(markup, intPtr(236), intPtr(442))
			}
		},
	}
}

// --- 16. Slides (slides.com) ---

func adapterSlides() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil {
					return nil
				}
				src := *ex.uri
				src.Path = CleanPath(ex.uri.Path + "/embed")
				src.RawPath = ""
				markup := RenderHTML("iframe", []Attr{
					{Name: "src", Value: &src},
					{Name: "width", Value: 576},
					{Name: "height", Value: 420},
					{Name: "style", Value: "border:none"},
					{Name: "frameborder", Value: 0},
					{Name: "allowTransparency", Value: "true"},
				}, "")
				return NewEmbedCode(markup, intPtr(576), intPtr(420))
			}
		},
	}
}

// --- 17. Snipplr (snipplr.com) ---

func adapterSnipplr() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil || !MatchPath("/view/*", ex.uri.Path) {
					return nil
				}
				parts := strings.Split(ex.uri.Path, "/")
				if len(parts) < 3 || parts[2] == "" {
					return nil
				}
				id := parts[2]
				markup := RenderHTML("div", []Attr{
					{Name: "id", Value: "snipplr_embed_" + id},
					{Name: "class", Value: "snipplr_embed"},
				}, `<a target="blank" href="https://snipplr.com/view/`+htmlEscapeAttr(id)+`">View this snippet</a> on Snipplr`) +
					RenderHTML("script", []Attr{
						{Name: "type", Value: "text/javascript"},
						{Name: "src", Value: "https://snipplr.com/js/embed.js"},
					}, "") +
					RenderHTML("script", []Attr{
						{Name: "type", Value: "text/javascript"},
						{Name: "src", Value: "https://snipplr.com/json/" + id},
					}, "")
				return NewEmbedCode(markup, nil, nil)
			}
		},
	}
}

// --- 18. TencentVideo (v.qq.com) ---

var (
	reTencentPath  = regexp.MustCompile(`(?i)^/x/(?:cover/[0-9a-z]+|page)/([0-9a-z]{11})\.html$`)
	reTencentCover = regexp.MustCompile(`(?i)^/x/cover/[0-9a-z]+\.html$`)
	reTencentVID   = regexp.MustCompile(`(?i)^[0-9a-z]{11}$`)
)

func parseTencentVideoID(u *url.URL) string {
	if u == nil {
		return ""
	}
	if m := reTencentPath.FindStringSubmatch(u.Path); len(m) == 2 {
		return m[1]
	}
	if !reTencentCover.MatchString(u.Path) {
		return ""
	}
	vid := u.Query().Get("vid")
	if reTencentVID.MatchString(vid) {
		return vid
	}
	return ""
}

func adapterTencentVideo() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if vid := parseTencentVideoID(ex.uri); vid != "" {
					markup := RenderHTML("iframe", []Attr{
						{Name: "src", Value: "https://v.qq.com/txp/iframe/player.html?vid=" + url.QueryEscape(vid)},
						{Name: "frameborder", Value: 0},
						{Name: "allowfullscreen", Value: "true"},
						{Name: "scrolling", Value: "no"},
						{Name: "width", Value: 640},
						{Name: "height", Value: 360},
					}, "")
					return NewEmbedCode(markup, intPtr(640), intPtr(360))
				}
				return defaultDetectCode(ex)
			}
		},
	}
}

// --- 19. Twitch (twitch.tv) ---

var (
	reTwitchVideo   = regexp.MustCompile(`^/videos/(\d+)$`)
	reTwitchClip    = regexp.MustCompile(`^/\w+/clip/([\w-]+)$`)
	reTwitchClipSub = regexp.MustCompile(`^/([\w-]+)$`)
	reTwitchChannel = regexp.MustCompile(`^/(\w+)$`)
)

func adapterTwitch() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if c := defaultDetectCode(ex); c != nil {
					return c
				}
				if ex.uri == nil {
					return nil
				}
				p := ex.uri.Path
				host := ex.uri.Hostname()
				parent, hasParent := ex.Setting("twitch:parent").(string)
				if !hasParent || parent == "" {
					hasParent = false
				}

				if m := reTwitchVideo.FindStringSubmatch(p); len(m) == 2 {
					id := m[1]
					var code string
					if hasParent {
						code = twitchIframeCode([][2]string{{"video", "v" + id}, {"parent", parent}})
					} else {
						code = twitchJSCode("video", id)
					}
					return NewEmbedCode(code, intPtr(620), intPtr(378))
				}

				var clipID string
				if m := reTwitchClip.FindStringSubmatch(p); len(m) == 2 {
					clipID = m[1]
				} else if host == "clips.twitch.tv" {
					if m := reTwitchClipSub.FindStringSubmatch(p); len(m) == 2 && m[1] != "embed" {
						clipID = m[1]
					}
				}
				if clipID != "" {
					if !hasParent {
						return nil
					}
					q := buildOrderedQuery([][2]string{
						{"clip", clipID},
						{"parent", parent},
						{"autoplay", "false"},
					})
					markup := RenderHTML("iframe", []Attr{
						{Name: "src", Value: "https://clips.twitch.tv/embed?" + q},
						{Name: "frameborder", Value: 0},
						{Name: "allowfullscreen", Value: "true"},
						{Name: "scrolling", Value: "no"},
						{Name: "height", Value: 378},
						{Name: "width", Value: 620},
					}, "")
					return NewEmbedCode(markup, intPtr(620), intPtr(378))
				}

				if m := reTwitchChannel.FindStringSubmatch(p); len(m) == 2 {
					id := m[1]
					var code string
					if hasParent {
						code = twitchIframeCode([][2]string{{"channel", id}, {"parent", parent}})
					} else {
						code = twitchJSCode("channel", id)
					}
					return NewEmbedCode(code, intPtr(620), intPtr(378))
				}

				return nil
			}
		},
	}
}

func twitchIframeCode(params [][2]string) string {
	all := make([][2]string, 0, len(params)+1)
	all = append(all, [2]string{"autoplay", "false"})
	all = append(all, params...)
	q := buildOrderedQuery(all)
	return RenderHTML("iframe", []Attr{
		{Name: "src", Value: "https://player.twitch.tv/?" + q},
		{Name: "frameborder", Value: 0},
		{Name: "allowfullscreen", Value: "true"},
		{Name: "scrolling", Value: "no"},
		{Name: "height", Value: 378},
		{Name: "width", Value: 620},
	}, "")
}

func twitchJSCode(key, value string) string {
	return `<div id="twitch-embed"></div>` + "\n" +
		`<script src="https://player.twitch.tv/js/embed/v1.js"></script>` + "\n" +
		`<script type="text/javascript">` + "\n" +
		`    new Twitch.Player("twitch-embed", { ` + key + `: "` + value + `" });` + "\n" +
		`</script>`
}

// --- 20. Twitter / X (twitter.com, x.com) ---

const twitterOEmbedEndpoint = "https://publish.twitter.com/oembed"

var (
	reTwitterHost   = regexp.MustCompile(`^(?:(?:www|mobile)\.)?(twitter|x)\.com$`)
	reTwitterStatus = regexp.MustCompile(`^/([^/]+)/status(?:es)?/(\d+)`)
)

func twitterStatusURI(e *Extractor) *url.URL {
	for _, u := range []*url.URL{e.requestURI, e.uri} {
		if u == nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		site := reTwitterHost.FindStringSubmatch(host)
		if len(site) != 2 {
			continue
		}
		m := reTwitterStatus.FindStringSubmatch(u.Path)
		if len(m) == 3 {
			parsed, err := url.Parse("https://" + site[1] + ".com/" + m[1] + "/status/" + m[2])
			if err == nil {
				return parsed
			}
		}
	}
	return nil
}

func adapterTwitter() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			// Per-request Authorization header for api.twitter.com only; never mutates shared headers.
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					tok, ok := e.Setting("twitter:token").(string)
					if !ok || tok == "" || e.uri == nil {
						return nil
					}
					id := GetDirectory(e.uri.Path, 2)
					if id == "" || id == "0" {
						return nil
					}
					ep, err := url.Parse("https://api.twitter.com/2/tweets/" + url.PathEscape(id) + "?expansions=author_id,attachments.media_keys&tweet.fields=created_at&media.fields=preview_image_url,url&user.fields=id,name")
					if err != nil {
						return nil
					}
					a.endpoint = ep
					headers := make(http.Header)
					headers.Set("Authorization", "Bearer "+tok)
					return a.fetchJSON(ep, headers)
				},
			}
			e.api = api

			var statusURL string
			e.oembed.detectEndpoint = func(o *OEmbed) *url.URL {
				st := twitterStatusURI(e)
				if st == nil {
					return o.defaultDetectEndpoint()
				}
				statusURL = st.String()
				ep, err := url.Parse(twitterOEmbedEndpoint)
				if err != nil {
					return nil
				}
				ep.RawQuery = buildOrderedQuery(o.QueryParameters(statusURL))
				return ep
			}
			e.oembed.postFetchAdjust = func(_ *OEmbed, data map[string]any) map[string]any {
				if len(data) > 0 && statusURL != "" {
					if _, exists := data["url"]; !exists {
						data["url"] = statusURL
					}
				}
				return data
			}

			e.hooks.authorName = func(ex *Extractor) string {
				if s := api.Str("includes", "users", "0", "name"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectAuthorName(ex)
			}
			e.hooks.authorURL = func(ex *Extractor) *url.URL {
				username := api.Str("includes", "users", "0", "username")
				if username != "" && username != "0" {
					if u, err := url.Parse("https://twitter.com/" + username); err == nil {
						return u
					}
				}
				return defaultDetectAuthorURL(ex)
			}
			e.hooks.description = func(ex *Extractor) string {
				if s := api.Str("data", "text"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectDescription(ex)
			}
			e.hooks.image = func(ex *Extractor) *url.URL {
				if u := api.URL("includes", "media", "0", "preview_image_url"); u != nil {
					return u
				}
				if u := api.URL("includes", "media", "0", "url"); u != nil {
					return u
				}
				return defaultDetectImage(ex)
			}
			e.hooks.providerName = func(_ *Extractor) string {
				return "Twitter"
			}
			e.hooks.publishedTime = func(ex *Extractor) *time.Time {
				if t := api.Time("data", "created_at"); t != nil {
					return t
				}
				return defaultDetectPublishedTime(ex)
			}
			e.hooks.title = func(ex *Extractor) string {
				if name := api.Str("includes", "users", "0", "name"); name != "" {
					return "Tweet by " + name
				}
				status := twitterStatusURI(ex)
				if status != nil && ex.uri != nil && !strings.HasPrefix(ex.uri.Path, status.Path) {
					if author := ex.OEmbed().Str("author_name"); author != "" {
						return "Tweet by " + author
					}
				}
				return defaultDetectTitle(ex)
			}
		},
	}
}

// --- 21. Vimeo (vimeo.com) ---

var reVimeoThumbSize = regexp.MustCompile(`(?i)^(/video/[^/_]+)_\d+(?:x\d+)?(\.[a-z]+)?$`)

func vimeoFullSizeImage(u *url.URL) *url.URL {
	if u == nil || u.Hostname() != "i.vimeocdn.com" {
		return u
	}
	m := reVimeoThumbSize.FindStringSubmatch(u.Path)
	if len(m) < 2 {
		return u
	}
	cp := *u
	cp.Path = m[1] + m[2]
	cp.RawPath = ""
	return &cp
}

func adapterVimeo() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.image = func(ex *Extractor) *url.URL {
				img := defaultDetectImage(ex)
				if img == nil {
					return nil
				}
				return vimeoFullSizeImage(img)
			}
		},
	}
}

// --- 22. Wikipedia (wikipedia.org) ---

func adapterWikipedia() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			api := &ProviderAPI{
				extractor: e,
				fetcher: func(a *ProviderAPI) map[string]any {
					if e.uri == nil || !MatchPath("/wiki/*", e.uri.Path) {
						return nil
					}
					titles := GetDirectory(e.uri.Path, 1)
					ep := *e.uri
					ep.Path = "/w/api.php"
					ep.RawPath = ""
					ep.RawQuery = buildOrderedQuery([][2]string{
						{"action", "query"},
						{"format", "json"},
						{"continue", ""},
						{"titles", titles},
						{"prop", "extracts"},
						{"exchars", "1000"},
					})
					a.endpoint = &ep
					data := a.fetchJSON(&ep, nil)
					query, ok := data["query"].(map[string]any)
					if !ok {
						return nil
					}
					pages, ok := query["pages"].(map[string]any)
					if !ok {
						return nil
					}
					// Deterministically pick first page key (usually only one page exists).
					keys := make([]string, 0, len(pages))
					for k := range pages {
						keys = append(keys, k)
					}
					slices.Sort(keys)
					for _, k := range keys {
						if pageObj, ok := pages[k].(map[string]any); ok {
							return pageObj
						}
					}
					return nil
				},
			}
			e.api = api
			e.hooks.title = func(ex *Extractor) string {
				if s := api.Str("title"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectTitle(ex)
			}
			e.hooks.description = func(ex *Extractor) string {
				if s := api.Str("extract"); strings.TrimSpace(s) != "" {
					return s
				}
				return defaultDetectDescription(ex)
			}
		},
	}
}

// --- 23. Youku / Tudou (youku.com, tudou.com) ---

var reYoukuPath = regexp.MustCompile(`^/v_show/id_([0-9A-Za-z=]+)\.html$`)

func adapterYouku() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				if ex.uri != nil {
					if m := reYoukuPath.FindStringSubmatch(ex.uri.Path); len(m) == 2 {
						markup := RenderHTML("iframe", []Attr{
							{Name: "src", Value: "https://player.youku.com/embed/" + rawURLEncode(m[1])},
							{Name: "frameborder", Value: 0},
							{Name: "allowfullscreen", Value: "true"},
							{Name: "scrolling", Value: "no"},
							{Name: "width", Value: 640},
							{Name: "height", Value: 360},
						}, "")
						return NewEmbedCode(markup, intPtr(640), intPtr(360))
					}
				}
				return defaultDetectCode(ex)
			}
		},
	}
}

// rawURLEncode percent-encodes every byte outside RFC 3986 unreserved characters
// (A-Z, a-z, 0-9, '-', '_', '.', '~'), matching PHP's rawurlencode().
func rawURLEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0F])
		}
	}
	return b.String()
}

// --- 24. YouTube (youtube.com) ---

var (
	reYoutubeDigits    = regexp.MustCompile(`^\d+$`)
	reYoutubeHMS       = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$`)
	reYoutubeEmbedSrc  = regexp.MustCompile(`(?i)(<iframe\b[^>]*?\bsrc=")(https://www\.youtube(?:-nocookie)?\.com/embed/[^"]*)(")`)
	reYoutubeHQDefault = regexp.MustCompile(`^/vi/([^/]+)/hqdefault\.jpg$`)
)

// parseYoutubeTime parses seconds ("90") or YouTube HMS durations ("1m30s", "1h2m3s").
func parseYoutubeTime(raw string) *int {
	if raw == "" {
		return nil
	}
	var secs int
	if reYoutubeDigits.MatchString(raw) {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return nil
		}
		secs = v
	} else if m := reYoutubeHMS.FindStringSubmatch(raw); len(m) == 4 {
		h, _ := strconv.Atoi(m[1])
		minVal, _ := strconv.Atoi(m[2])
		s, _ := strconv.Atoi(m[3])
		secs = h*3600 + minVal*60 + s
	} else {
		return nil
	}
	if secs <= 0 {
		return nil
	}
	return &secs
}

func youtubeDetectTime(e *Extractor, names ...string) *int {
	for _, u := range []*url.URL{e.requestURI, e.uri} {
		if u == nil {
			continue
		}
		q := u.Query()
		for _, name := range names {
			if val := q.Get(name); val != "" {
				if t := parseYoutubeTime(val); t != nil {
					return t
				}
			}
		}
	}
	return nil
}

func youtubeWithTimes(code *EmbedCode, times [][2]string) *EmbedCode {
	replaced := false
	updated := reYoutubeEmbedSrc.ReplaceAllStringFunc(code.HTML, func(full string) string {
		if replaced {
			return full
		}
		replaced = true
		m := reYoutubeEmbedSrc.FindStringSubmatch(full)
		if len(m) != 4 {
			return full
		}
		src := m[2]
		for _, pair := range times {
			name, val := pair[0], pair[1]
			reExisting := regexp.MustCompile(`[?&](?:amp;)?` + regexp.QuoteMeta(name) + `=`)
			if reExisting.MatchString(src) {
				continue
			}
			sep := "&"
			if !strings.ContainsRune(src, '?') {
				sep = "?"
			}
			src += sep + name + "=" + val
		}
		return m[1] + src + m[3]
	})
	if updated == code.HTML {
		return code
	}
	return NewEmbedCode(updated, code.Width, code.Height)
}

func adapterYoutube() AdapterConfig {
	return AdapterConfig{
		Configure: func(e *Extractor) {
			e.hooks.feeds = func(ex *Extractor) []*url.URL {
				if feeds := defaultDetectFeeds(ex); len(feeds) > 0 {
					return feeds
				}
				if ex.uri == nil || !MatchPath("/channel/*", ex.uri.Path) {
					return nil
				}
				id := GetDirectory(ex.uri.Path, 1)
				if id == "" {
					return nil
				}
				u, err := url.Parse("https://www.youtube.com/feeds/videos.xml?channel_id=" + id)
				if err != nil {
					return nil
				}
				return []*url.URL{u}
			}
			e.hooks.image = func(ex *Extractor) *url.URL {
				img := defaultDetectImage(ex)
				if img != nil && img.Hostname() == "i.ytimg.com" {
					if m := reYoutubeHQDefault.FindStringSubmatch(img.Path); len(m) == 2 {
						wantPath := "/vi/" + m[1] + "/maxresdefault.jpg"
						metas := ex.Metas()
						for _, key := range []string{"og:image", "twitter:image"} {
							if u := metas.URL(key); u != nil && u.Hostname() == "i.ytimg.com" && u.Path == wantPath {
								return u
							}
						}
					}
				}
				return img
			}
			e.hooks.code = func(ex *Extractor) *EmbedCode {
				code := defaultDetectCode(ex)
				if code == nil {
					return nil
				}
				var times [][2]string
				if s := youtubeDetectTime(ex, "start", "t"); s != nil {
					times = append(times, [2]string{"start", strconv.Itoa(*s)})
				}
				if end := youtubeDetectTime(ex, "end"); end != nil {
					times = append(times, [2]string{"end", strconv.Itoa(*end)})
				}
				if len(times) == 0 {
					return code
				}
				return youtubeWithTimes(code, times)
			}
		},
	}
}
