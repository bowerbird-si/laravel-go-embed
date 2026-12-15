package embed_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-embed"
)

func offlineEmbed(t *testing.T, routes map[string]embed.HTTPResponse, opts ...embed.Option) *embed.Embed {
	t.Helper()
	client := embed.HTTPClientFunc(func(_ context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
		u, err := url.Parse(req.URL)
		if err != nil {
			return nil, err
		}
		// Match full URL first, then host+path, then path only.
		if resp, ok := routes[req.URL]; ok {
			cp := resp
			if cp.FinalURL == "" {
				cp.FinalURL = req.URL
			}
			return &cp, nil
		}
		if resp, ok := routes[u.Hostname()+u.Path]; ok {
			cp := resp
			if cp.FinalURL == "" {
				cp.FinalURL = req.URL
			}
			return &cp, nil
		}
		if resp, ok := routes[u.Path]; ok {
			cp := resp
			if cp.FinalURL == "" {
				cp.FinalURL = req.URL
			}
			return &cp, nil
		}
		return &embed.HTTPResponse{
			StatusCode: 404,
			Headers:    http.Header{"Content-Type": {"text/html"}},
			FinalURL:   req.URL,
		}, nil
	})
	resolver := embed.ResolverFunc(func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	})
	baseOpts := append([]embed.Option{
		embed.WithHTTPClient(client),
		embed.WithHostResolver(resolver),
	}, opts...)
	e, err := embed.New(baseOpts...)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func htmlResp(body string) embed.HTTPResponse {
	return embed.HTTPResponse{
		StatusCode: 200,
		Headers:    http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:       []byte(body),
	}
}

func jsonResp(v any) embed.HTTPResponse {
	b, _ := json.Marshal(v)
	return embed.HTTPResponse{
		StatusCode: 200,
		Headers:    http.Header{"Content-Type": {"application/json"}},
		Body:       b,
	}
}

func TestDefaultDetectorsFullPage(t *testing.T) {
	page := `<!DOCTYPE html>
<html lang="en-US">
<head>
  <meta charset="utf-8">
  <title>Fallback Title</title>
  <meta property="og:title" content="Article Title &lt;250A">
  <meta property="og:description" content="Summary <b>here</b>">
  <meta property="og:site_name" content="Example Press">
  <meta property="og:website" content="https://example.test/">
  <meta property="og:image" content="/img/hero  banner.jpg">
  <meta name="author" content="Jane Van Placeholder">
  <meta name="twitter:creator" content="@janeplaceholder">
  <meta name="keywords" content="Go, Laravel, go, 0, truncated...">
  <meta name="generator" content="WordPress 6.8">
  <meta name="copyright" content="CC-BY-4.0">
  <meta property="article:published_time" content="2026-05-19T10:20:35Z">
  <link rel="shortcut icon" href="/assets/fav.ico">
  <link rel="apple-touch-icon" href="/assets/touch.png">
  <link rel="alternate" type="application/rss+xml" href="/feed.xml">
  <link rel="alternate" type="application/atom+xml" href="/atom.xml">
  <link rel="alternate" hreflang="fr" href="/fr/article">
  <link rel="alternate" hreflang="es" href="/es/article">
  <script type="application/ld+json">{"@context":"https://schema.org/","@type":"Article","keywords":"SchemaTag"}</script>
</head>
<body></body>
</html>`

	e := offlineEmbed(t, map[string]embed.HTTPResponse{
		"example.test/post": htmlResp(page),
	})
	info, err := e.Get(context.Background(), "https://example.test/post")
	if err != nil {
		t.Fatal(err)
	}

	if got := info.Title(); got != "Article Title <250A" {
		t.Errorf("Title = %q", got)
	}
	if got := info.Description(); got != "Summary here" {
		t.Errorf("Description = %q", got)
	}
	if got := info.AuthorName(); got != "@janeplaceholder" {
		t.Errorf("AuthorName = %q, want @janeplaceholder (twitter:creator precedes author)", got)
	}
	if got := info.AuthorURL(); got == nil || got.String() != "https://twitter.com/janeplaceholder" {
		t.Errorf("AuthorURL = %v", got)
	}
	if got := info.CMS(); got != embed.CMSWordPress {
		t.Errorf("CMS = %q, want wordpress", got)
	}
	if got := info.ProviderName(); got != "Example Press" {
		t.Errorf("ProviderName = %q", got)
	}
	if got := info.ProviderURL(); got == nil || got.String() != "https://example.test/" {
		t.Errorf("ProviderURL = %v", got)
	}
	if got := info.Image(); got == nil || got.String() != "https://example.test/img/hero%20%20banner.jpg" {
		t.Errorf("Image = %v", got)
	}
	if got := info.Favicon(); got == nil || got.String() != "https://example.test/assets/fav.ico" {
		t.Errorf("Favicon = %v", got)
	}
	if got := info.Icon(); got == nil || got.String() != "https://example.test/assets/touch.png" {
		t.Errorf("Icon = %v", got)
	}
	if got := info.Feeds(); len(got) != 2 || got[0].String() != "https://example.test/atom.xml" || got[1].String() != "https://example.test/feed.xml" {
		t.Errorf("Feeds = %v", got)
	}
	if got := info.Language(); got != "en-US" {
		t.Errorf("Language = %q", got)
	}
	if langs := info.Languages(); len(langs) != 2 || langs["fr"].String() != "https://example.test/fr/article" {
		t.Errorf("Languages = %v", langs)
	}
	if got := info.License(); got != "CC-BY-4.0" {
		t.Errorf("License = %q", got)
	}
	if got := info.PublishedTime(); got == nil || got.Format("2006-01-02 15:04:05") != "2026-05-19 10:20:35" {
		t.Errorf("PublishedTime = %v", got)
	}
	kw := info.Keywords()
	wantKW := []string{"go", "laravel", "schematag"}
	if strings.Join(kw, ",") != strings.Join(wantKW, ",") {
		t.Errorf("Keywords = %v, want %v", kw, wantKW)
	}
	if got := info.URL(); got == nil || got.String() != "https://example.test/post" {
		t.Errorf("URL = %v", got)
	}
}

func TestOEmbedPhotoXMLAndMastodonIframe(t *testing.T) {
	// oEmbed photo without html builds <img ... />
	ePhoto := offlineEmbed(t, map[string]embed.HTTPResponse{
		"public.example.test/gifs/cat": htmlResp(`<html><head><link rel="alternate" type="application/json+oembed" href="https://public.example.test/oembed?url=cat"></head></html>`),
		"public.example.test/oembed": jsonResp(map[string]any{
			"type":   "photo",
			"title":  `Funny "cat" GIF`,
			"url":    "https://media.example.test/cat.gif",
			"width":  480,
			"height": 270,
		}),
	})
	info, err := ePhoto.Get(context.Background(), "https://public.example.test/gifs/cat")
	if err != nil {
		t.Fatal(err)
	}
	if info.Code() == nil || info.Code().HTML != `<img src="https://media.example.test/cat.gif" alt="Funny &quot;cat&quot; GIF" width="480" height="270" />` {
		t.Errorf("photo code = %+v", info.Code())
	}

	// oEmbed XML with DOCTYPE stripped + CDATA
	xmlBody := `<!DOCTYPE oembed [<!ENTITY xxe "bad">]><oembed><type>rich</type><title>XML Title</title><html><![CDATA[<iframe src="https://example.test/p"></iframe>]]></html><width>400</width><height>200</height></oembed>`
	eXML := offlineEmbed(t, map[string]embed.HTTPResponse{
		"public.example.test/xml": htmlResp(`<html><head><link rel="alternate" type="application/xml+oembed" href="https://public.example.test/oembed.xml?url=x"></head></html>`),
		"public.example.test/oembed.xml": {
			StatusCode: 200,
			Headers:    http.Header{"Content-Type": {"application/xml"}},
			Body:       []byte(xmlBody),
		},
	})
	xmlInfo, err := eXML.Get(context.Background(), "https://public.example.test/xml")
	if err != nil {
		t.Fatal(err)
	}
	if xmlInfo.Title() != "XML Title" || xmlInfo.Code() == nil || xmlInfo.Code().HTML != `<iframe src="https://example.test/p"></iframe>` {
		t.Errorf("XML oEmbed failed: title=%q code=%+v", xmlInfo.Title(), xmlInfo.Code())
	}

	// Mastodon iframe setting
	mastodonRoutes := map[string]embed.HTTPResponse{
		"social.example.test/@a/1": htmlResp(`<html><head><link rel="alternate" type="application/json+oembed" href="https://social.example.test/api/oembed?url=p"></head></html>`),
		"social.example.test/api/oembed": jsonResp(map[string]any{
			"type":  "rich",
			"width": 400,
			"html":  `<blockquote class="mastodon-embed" data-embed-url="https://social.example.test/@a/1/embed">post</blockquote>`,
		}),
	}
	eMast := offlineEmbed(t, mastodonRoutes, embed.WithSetting("mastodon:iframe", true))
	mInfo, err := eMast.Get(context.Background(), "https://social.example.test/@a/1")
	if err != nil {
		t.Fatal(err)
	}
	wantMast := `<iframe src="https://social.example.test/@a/1/embed" class="mastodon-embed" style="max-width: 100%; border: 0" width="400" sandbox="allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox" allowfullscreen="allowfullscreen" loading="lazy"></iframe>`
	if mInfo.Code() == nil || mInfo.Code().HTML != wantMast {
		t.Errorf("mastodon iframe = %+v, want %q", mInfo.Code(), wantMast)
	}
}

func TestCodeOpenGraphHLSAndBinaryContentType(t *testing.T) {
	// HLS .m3u8 and application/x-mpegURL rejected
	eHLS := offlineEmbed(t, map[string]embed.HTTPResponse{
		"example.test/m3u8": htmlResp(`<html><head><meta property="og:video" content="https://media.example.test/stream.m3u8"></head></html>`),
		"example.test/hls":  htmlResp(`<html><head><meta property="og:video" content="https://media.example.test/stream"><meta property="og:video:type" content="application/x-mpegURL"></head></html>`),
		"example.test/mp4":  htmlResp(`<html><head><meta property="og:video" content="https://media.example.test/v.mp4"><meta name="twitter:player:width" content="640"><meta name="twitter:player:height" content="360"></head></html>`),
		"cdn.example.test/301/hug.jpeg": {
			StatusCode: 200,
			Headers:    http.Header{"Content-Type": {"image/jpeg"}, "Content-Location": {"https://cdn.example.test/hug.jpeg"}},
		},
	})
	if info, _ := eHLS.Get(context.Background(), "https://example.test/m3u8"); info.Code() != nil {
		t.Errorf("expected nil code for .m3u8, got %+v", info.Code())
	}
	if info, _ := eHLS.Get(context.Background(), "https://example.test/hls"); info.Code() != nil {
		t.Errorf("expected nil code for HLS og:video:type, got %+v", info.Code())
	}
	if info, _ := eHLS.Get(context.Background(), "https://example.test/mp4"); info.Code() == nil || info.Code().HTML != `<video src="https://media.example.test/v.mp4" width="640" height="360"></video>` {
		t.Errorf("mp4 code = %+v", info.Code())
	}
	imgInfo, err := eHLS.Get(context.Background(), "https://cdn.example.test/301/hug.jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if imgInfo.Code() == nil || imgInfo.Code().HTML != `<img src="https://cdn.example.test/hug.jpeg" />` {
		t.Errorf("binary image code = %+v", imgInfo.Code())
	}
	if imgInfo.Image() == nil || imgInfo.Image().String() != "https://cdn.example.test/hug.jpeg" {
		t.Errorf("binary image url = %v", imgInfo.Image())
	}
}

func TestProviderNameFallbackAndPublicSuffix(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://www.gov.pt/", "Gov"},
		{"https://eportugal.gov.pt/", "Eportugal"},
		{"https://www.example.com/", "Example"},
		{"https://www.example.co.uk/", "Example"},
	}
	for _, tc := range cases {
		u, _ := url.Parse(tc.url)
		e := offlineEmbed(t, map[string]embed.HTTPResponse{
			u.Hostname() + "/": htmlResp(`<html><head><title>T</title></head></html>`),
		})
		info, err := e.Get(context.Background(), tc.url)
		if err != nil {
			t.Fatal(err)
		}
		if info.ProviderName() != tc.want {
			t.Errorf("ProviderName(%s) = %q, want %q", tc.url, info.ProviderName(), tc.want)
		}
	}
}

func TestProviderAdapters(t *testing.T) {
	ctx := context.Background()

	// 1. YouTube: maxresdefault + start/end time + channel feed
	ytID := "dQw4w9WgXcQ"
	eYT := offlineEmbed(t, map[string]embed.HTTPResponse{
		"www.youtube.com/watch": htmlResp(`<html><head><meta property="og:image" content="https://i.ytimg.com/vi/` + ytID + `/maxresdefault.jpg"></head></html>`),
		"www.youtube.com/oembed": jsonResp(map[string]any{
			"type":          "video",
			"title":         "YT Video",
			"provider_name": "YouTube",
			"thumbnail_url": "https://i.ytimg.com/vi/" + ytID + "/hqdefault.jpg",
			"width":         200,
			"height":        113,
			"html":          `<iframe width="200" height="113" src="https://www.youtube.com/embed/` + ytID + `?feature=oembed" frameborder="0" allowfullscreen></iframe>`,
		}),
		"www.youtube.com/channel/UC123": htmlResp(`<html><head><title>Chan</title></head></html>`),
	})
	ytInfo, err := eYT.Get(ctx, "https://www.youtube.com/watch?v="+ytID+"&t=1m5s&end=90")
	if err != nil {
		t.Fatal(err)
	}
	if ytInfo.Image().String() != "https://i.ytimg.com/vi/"+ytID+"/maxresdefault.jpg" {
		t.Errorf("YouTube image = %v", ytInfo.Image())
	}
	if ytInfo.Code() == nil || !strings.Contains(ytInfo.Code().HTML, `src="https://www.youtube.com/embed/`+ytID+`?feature=oembed&start=65&end=90"`) {
		t.Errorf("YouTube code = %+v", ytInfo.Code())
	}
	chanInfo, _ := eYT.Get(ctx, "https://www.youtube.com/channel/UC123")
	if len(chanInfo.Feeds()) != 1 || chanInfo.Feeds()[0].String() != "https://www.youtube.com/feeds/videos.xml?channel_id=UC123" {
		t.Errorf("YouTube channel feed = %v", chanInfo.Feeds())
	}

	// 2. Vimeo full-size thumbnail
	eVimeo := offlineEmbed(t, map[string]embed.HTTPResponse{
		"vimeo.com/76979871": htmlResp(`<html><head></head></html>`),
		"vimeo.com/api/oembed.json": jsonResp(map[string]any{
			"type":          "video",
			"title":         "Vimeo",
			"thumbnail_url": "https://i.vimeocdn.com/video/452001751-abc-d_295x166?region=us",
		}),
	})
	vInfo, _ := eVimeo.Get(ctx, "https://vimeo.com/76979871")
	if vInfo.Image() == nil || vInfo.Image().String() != "https://i.vimeocdn.com/video/452001751-abc-d?region=us" {
		t.Errorf("Vimeo image = %v", vInfo.Image())
	}

	// 3. Google Drive preview iframe
	gdID := "1A2b3C4d5E6f7G8h9I0jKlMnOpQrStUvW"
	eGD := offlineEmbed(t, map[string]embed.HTTPResponse{
		"drive.google.com/file/d/" + gdID + "/view": htmlResp(`<html><head><title>doc</title></head></html>`),
	})
	gdInfo, _ := eGD.Get(ctx, "https://drive.google.com/file/d/"+gdID+"/view?usp=sharing")
	wantGD := `<iframe src="https://drive.google.com/file/d/` + gdID + `/preview" width="640" height="480" allow="autoplay" frameborder="0" allowfullscreen="true"></iframe>`
	if gdInfo.Code() == nil || gdInfo.Code().HTML != wantGD {
		t.Errorf("GoogleDrive code = %+v, want %q", gdInfo.Code(), wantGD)
	}

	// 4. Kick channel & VOD API
	uuid := "4aeefefc-cd67-413e-8107-14327b21f5a3"
	eKick := offlineEmbed(t, map[string]embed.HTTPResponse{
		"kick.com/streamer":                        htmlResp(`<html><head></head></html>`),
		"kick.com/streamer/videos/" + uuid:         htmlResp(`<html><head></head></html>`),
		"kick.com/api/v1/video/" + uuid:            jsonResp(map[string]any{"livestream": map[string]any{"session_title": "Live!", "channel": map[string]any{"user": map[string]any{"username": "Streamer"}}}}),
		"kick.com/api/v2/channels/streamer/videos": jsonResp([]any{map[string]any{"video": map[string]any{"uuid": uuid}, "thumbnail": map[string]any{"src": "https://images.kick.com/720.webp"}}}),
	})
	kcInfo, _ := eKick.Get(ctx, "https://kick.com/streamer")
	if kcInfo.Code() == nil || kcInfo.Code().HTML != `<iframe src="https://player.kick.com/streamer" frameborder="0" allowfullscreen="true" scrolling="no" width="640" height="360"></iframe>` {
		t.Errorf("Kick channel code = %+v", kcInfo.Code())
	}
	kvInfo, _ := eKick.Get(ctx, "https://kick.com/streamer/videos/"+uuid)
	if kvInfo.Title() != "Live!" || kvInfo.AuthorName() != "Streamer" || kvInfo.Image().String() != "https://images.kick.com/720.webp" || kvInfo.Code() != nil {
		t.Errorf("Kick VOD mismatch: title=%q author=%q img=%v code=%v", kvInfo.Title(), kvInfo.AuthorName(), kvInfo.Image(), kvInfo.Code())
	}

	// 5. Twitch video & clip with parent
	eTwitch := offlineEmbed(t, map[string]embed.HTTPResponse{
		"www.twitch.tv/videos/72749628": htmlResp(`<html><head></head></html>`),
		"clips.twitch.tv/MyClipSlug":    htmlResp(`<html><head></head></html>`),
	}, embed.WithSetting("twitch:parent", "example.com"))
	tvInfo, _ := eTwitch.Get(ctx, "https://www.twitch.tv/videos/72749628")
	if tvInfo.Code() == nil || !strings.Contains(tvInfo.Code().HTML, `src="https://player.twitch.tv/?autoplay=false&amp;video=v72749628&amp;parent=example.com"`) {
		t.Errorf("Twitch video code = %+v", tvInfo.Code())
	}
	tcInfo, _ := eTwitch.Get(ctx, "https://clips.twitch.tv/MyClipSlug")
	if tcInfo.Code() == nil || !strings.Contains(tcInfo.Code().HTML, `src="https://clips.twitch.tv/embed?clip=MyClipSlug&amp;parent=example.com&amp;autoplay=false"`) {
		t.Errorf("Twitch clip code = %+v", tcInfo.Code())
	}

	// 6. NetEase fragment normalization + author regex + player iframe
	eNE := offlineEmbed(t, map[string]embed.HTTPResponse{
		"music.163.com/song": htmlResp(`<html><head><meta name="description" content="歌曲由 测试歌手 演唱"></head></html>`),
	})
	neInfo, err := eNE.Get(ctx, "https://music.163.com/#/song?id=123456")
	if err != nil {
		t.Fatal(err)
	}
	if neInfo.AuthorName() != "测试歌手" {
		t.Errorf("NetEase AuthorName = %q", neInfo.AuthorName())
	}
	if neInfo.Code() == nil || !strings.Contains(neInfo.Code().HTML, `src="https://music.163.com/outchain/player?type=2&amp;id=123456&amp;auto=0&amp;height=66"`) {
		t.Errorf("NetEase code = %+v", neInfo.Code())
	}

	// 7. Bilibili, Youku, TencentVideo, Archive, Bandcamp, Wikipedia, Gist, Github, Flickr, Slides, Pinterest, Ideone, Snipplr, CadenaSer
	eMisc := offlineEmbed(t, map[string]embed.HTTPResponse{
		"www.bilibili.com/video/BV1xx411c7mD":           htmlResp(`<html><head><title>Bili</title></head></html>`),
		"v.youku.com/v_show/id_XMTIzNDU=.html":          htmlResp(`<html><head></head></html>`),
		"v.qq.com/x/page/a1b2c3d4e5f.html":              htmlResp(`<html><head></head></html>`),
		"archive.org/details/item1":                     htmlResp(`<html><head></head></html>`),
		"https://archive.org/details/item1?output=json": jsonResp(map[string]any{"metadata": map[string]any{"title": "Arch Title", "creator": "Arch Author"}}),
		"artist.bandcamp.com/album/a":                   htmlResp(`<html><head></head></html>`),
		"en.wikipedia.org/wiki/Go":                      htmlResp(`<html><head></head></html>`),
		"en.wikipedia.org/w/api.php":                    jsonResp(map[string]any{"query": map[string]any{"pages": map[string]any{"1": map[string]any{"title": "Go (lang)", "extract": "Go is a language."}}}}),
		"gist.github.com/user/abc":                      htmlResp(`<html><head></head></html>`),
		"gist.github.com/user/abc.json":                 jsonResp(map[string]any{"owner": "user", "stylesheet": "https://gist.github.com/s.css", "div": "<div>code</div>"}),
		"github.com/org/repo/blob/main/m.geojson":       htmlResp(`<html><head></head></html>`),
		"www.flickr.com/photos/user/123":                htmlResp(`<html><head></head></html>`),
		"slides.com/user/deck":                          htmlResp(`<html><head></head></html>`),
		"www.pinterest.com/pin/999/":                    htmlResp(`<html><head></head></html>`),
		"ideone.com/AbCdEf":                             htmlResp(`<html><head></head></html>`),
		"snipplr.com/view/42/demo":                      htmlResp(`<html><head></head></html>`),
		"play.cadenaser.com/audio/12345/":               htmlResp(`<html><head></head></html>`),
	})

	if i, _ := eMisc.Get(ctx, "https://www.bilibili.com/video/BV1xx411c7mD"); i.Code() == nil || !strings.Contains(i.Code().HTML, "bvid=BV1xx411c7mD") {
		t.Errorf("Bilibili failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://v.youku.com/v_show/id_XMTIzNDU=.html"); i.Code() == nil || !strings.Contains(i.Code().HTML, "player.youku.com/embed/") {
		t.Errorf("Youku failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://v.qq.com/x/page/a1b2c3d4e5f.html"); i.Code() == nil || !strings.Contains(i.Code().HTML, "vid=a1b2c3d4e5f") {
		t.Errorf("TencentVideo failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://archive.org/details/item1"); i.ProviderName() != "Internet Archive" || i.Title() != "Arch Title" || i.Code() == nil {
		t.Errorf("Archive failed: provider=%q title=%q code=%+v", i.ProviderName(), i.Title(), i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://artist.bandcamp.com/album/a"); i.ProviderName() != "Bandcamp" {
		t.Errorf("Bandcamp failed: %q", i.ProviderName())
	}
	if i, _ := eMisc.Get(ctx, "https://en.wikipedia.org/wiki/Go"); i.Title() != "Go (lang)" || i.Description() != "Go is a language." {
		t.Errorf("Wikipedia failed: title=%q desc=%q", i.Title(), i.Description())
	}
	if i, _ := eMisc.Get(ctx, "https://gist.github.com/user/abc"); i.AuthorName() != "user" || i.Code() == nil || !strings.Contains(i.Code().HTML, "s.css") {
		t.Errorf("Gist failed: author=%q code=%+v", i.AuthorName(), i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://github.com/org/repo/blob/main/m.geojson"); i.Code() == nil || !strings.Contains(i.Code().HTML, "embed.githubusercontent.com/view/geojson/") {
		t.Errorf("Github failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://www.flickr.com/photos/user/123"); i.Code() == nil || !strings.Contains(i.Code().HTML, "/player") {
		t.Errorf("Flickr failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://slides.com/user/deck"); i.Code() == nil || !strings.Contains(i.Code().HTML, "/embed") {
		t.Errorf("Slides failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://www.pinterest.com/pin/999/"); i.Code() == nil || !strings.Contains(i.Code().HTML, "pinit.js") {
		t.Errorf("Pinterest failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://ideone.com/AbCdEf"); i.Code() == nil || !strings.Contains(i.Code().HTML, "ideone.com/e.js/AbCdEf") {
		t.Errorf("Ideone failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://snipplr.com/view/42/demo"); i.Code() == nil || !strings.Contains(i.Code().HTML, "snipplr_embed_42") {
		t.Errorf("Snipplr failed: %+v", i.Code())
	}
	if i, _ := eMisc.Get(ctx, "https://play.cadenaser.com/audio/12345/"); i.Code() == nil || !strings.Contains(i.Code().HTML, "/widget/audio/12345/") {
		t.Errorf("CadenaSer failed: %+v", i.Code())
	}
}

func TestGetMultiAndCustomDetector(t *testing.T) {
	e := offlineEmbed(t, map[string]embed.HTTPResponse{
		"example.test/1": htmlResp(`<html><head><title>One</title></head></html>`),
		"example.test/2": htmlResp(`<html><head><title>Two</title></head></html>`),
	})
	e.Factory().AddDetector("upperTitle", func(ex *embed.Extractor) any {
		return strings.ToUpper(ex.Title())
	})

	infos, errs := e.GetMulti(context.Background(), "https://example.test/1", "https://example.test/2")
	if len(infos) != 2 || errs[0] != nil || errs[1] != nil {
		t.Fatalf("GetMulti failed: infos=%v errs=%v", infos, errs)
	}
	if infos[0].Title() != "One" || infos[1].Title() != "Two" {
		t.Errorf("GetMulti order mismatch: %q, %q", infos[0].Title(), infos[1].Title())
	}
	val, err := infos[0].Custom("upperTitle")
	if err != nil || val != "ONE" {
		t.Errorf("Custom(upperTitle) = %v, %v", val, err)
	}
	if _, err := infos[0].Custom("missing"); err == nil {
		t.Error("expected error for unknown detector")
	}
}
