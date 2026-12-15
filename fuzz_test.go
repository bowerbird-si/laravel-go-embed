package embed_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/bowerbird-si/laravel-go-embed"
)

func FuzzExtractHTML(f *testing.F) {
	f.Add([]byte(`<!DOCTYPE html><html lang="en"><head><title>Hello</title><meta property="og:title" content="OG"><meta property="og:image" content="/a.png"><script type="application/ld+json">{"@context":"https://schema.org","@type":"Article","datePublished":"2026-01-01"}</script></head><body></body></html>`), "text/html; charset=utf-8")
	f.Add([]byte(`<html><head><meta http-equiv="refresh" content="0; url=https://example.test/next"><link rel="icon" href="/fav.ico"></head></html>`), "text/html")
	f.Add([]byte(`<<<not valid html>>>`), "text/html; charset=iso-8859-1")

	e, err := embed.New(embed.WithHTTPClient(embed.HTTPClientFunc(func(context.Context, embed.HTTPRequest) (*embed.HTTPResponse, error) {
		return &embed.HTTPResponse{StatusCode: 404}, nil
	})))
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, body []byte, ct string) {
		info, err := e.ExtractFromResponse(context.Background(), "https://example.test/fuzz", &embed.HTTPResponse{
			StatusCode: 200,
			Headers:    http.Header{"Content-Type": {ct}},
			Body:       body,
			FinalURL:   "https://example.test/fuzz",
		})
		if err != nil {
			return
		}
		_ = info.Title()
		_ = info.Description()
		_ = info.AuthorName()
		_ = info.AuthorURL()
		_ = info.CMS()
		_ = info.Code()
		_ = info.Favicon()
		_ = info.Feeds()
		_ = info.Icon()
		_ = info.Image()
		_ = info.Keywords()
		_ = info.Language()
		_ = info.Languages()
		_ = info.License()
		_ = info.ProviderName()
		_ = info.ProviderURL()
		_ = info.PublishedTime()
		_ = info.Redirect()
		_ = info.URL()
	})
}

func FuzzExpandJSONLD(f *testing.F) {
	f.Add([]byte(`{"@context":"https://schema.org/","@type":"Article","headline":"Title","image":{"@type":"ImageObject","url":"https://example.test/a.jpg"}}`))
	f.Add([]byte(`{"@context":["https://schema.org",{"@language":"en"}],"@graph":[{"@id":"https://example.test/1","name":"A"}]}`))
	f.Add([]byte(`{"@context":"http://127.0.0.1/evil","@type":"Article"}`))

	limits := embed.DefaultLimits()
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64*1024 {
			return
		}
		var decoded any
		if err := json.Unmarshal(data, &decoded); err != nil {
			return
		}
		_, _ = embed.ExpandJSONLD(decoded, limits)
	})
}

func FuzzValidateURL(f *testing.F) {
	f.Add("https://example.com/path?a=1")
	f.Add("http://127.0.0.1/admin")
	f.Add("http://0x7f000001/")
	f.Add("http://[::ffff:169.254.169.254]/")
	f.Add("http://[fe80::1%25eth0]/")
	f.Add("file:///etc/passwd")
	f.Add("http://user:pass@example.com/")

	policy := embed.DefaultURLPolicy()
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = policy.ValidateURL(raw)
		_, _ = embed.CanonicalIP(raw)
	})
}

func FuzzCleanAndResolveURI(f *testing.F) {
	f.Add("<b>Title</b> =&lt;250A", "https://example.test/a/b", "../c;jsessionid=1")
	f.Add("<!-- comment -->&amp; hello", "http://h.example.test:8080/dir/", "//cdn.example.test/x y.png")

	f.Fuzz(func(t *testing.T, text, baseStr, refStr string) {
		_ = embed.Clean(text, false)
		_ = embed.Clean(text, true)
		if base, err := url.Parse(baseStr); err == nil {
			_, _ = embed.ResolveURIString(base, refStr)
		}
	})
}
