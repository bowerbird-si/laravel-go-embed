package embed_test

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	embed "github.com/bowerbird-si/laravel-go-embed"
)

func TestCookbookRecipes(t *testing.T) {
	ctx := context.Background()

	// Recipe 2: Batch-extract multiple URLs concurrently.
	t.Run("batch-get-multi", func(t *testing.T) {
		e := offlineEmbed(t, map[string]embed.HTTPResponse{
			"example.com/posts/1": htmlResp(`<!doctype html><html><head><title>Post One</title></head></html>`),
			"example.com/posts/2": htmlResp(`<!doctype html><html><head><title>Post Two</title></head></html>`),
		}, embed.WithMaxConcurrency(4))

		infos, errs := e.GetMulti(ctx,
			"https://example.com/posts/1",
			"https://example.com/posts/2",
			"http://127.0.0.1/blocked",
		)
		if errs[0] != nil || infos[0].Title() != "Post One" {
			t.Fatalf("url[0] = (%v, %v)", infos[0], errs[0])
		}
		if errs[1] != nil || infos[1].Title() != "Post Two" {
			t.Fatalf("url[1] = (%v, %v)", infos[1], errs[1])
		}
		if !errors.Is(errs[2], embed.ErrBlockedURL) {
			t.Fatalf("url[2] err = %v, want ErrBlockedURL", errs[2])
		}
	})

	// Recipe 3: Twitch, Mastodon, and oEmbed query parameters.
	t.Run("twitch-mastodon-settings", func(t *testing.T) {
		e := offlineEmbed(t, map[string]embed.HTTPResponse{
			"clips.twitch.tv/ExampleClipSlug": htmlResp(`<!doctype html><html><head><title>Clip</title></head></html>`),
		},
			embed.WithSetting("twitch:parent", "app.example.com"),
			embed.WithSetting("mastodon:iframe", true),
			embed.WithSetting("oembed:query_parameters", map[string]string{"maxwidth": "640"}),
		)
		clip, err := e.Get(ctx, "https://clips.twitch.tv/ExampleClipSlug")
		if err != nil {
			t.Fatal(err)
		}
		if clip.Code() == nil || !strings.Contains(clip.Code().HTML, "parent=app.example.com") {
			t.Fatalf("unexpected clip code: %+v", clip.Code())
		}
	})

	// Recipe 4: Custom adapter and custom detector.
	t.Run("custom-adapter-and-detector", func(t *testing.T) {
		e := offlineEmbed(t, map[string]embed.HTTPResponse{
			"sub.docs.example.com/guide": htmlResp(`<!doctype html><html><head><title>Quickstart</title></head></html>`),
		})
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
			t.Fatal(err)
		}
		headline, err := info.Custom("headline")
		if err != nil || headline != "Example Docs: Quickstart" {
			t.Fatalf("Custom(headline) = (%v, %v)", headline, err)
		}
	})

	// Recipe 5: Allow a trusted internal host while blocking other private networks.
	t.Run("intranet-allowlist", func(t *testing.T) {
		resolver := embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
			if host == "wiki.corp.example" || host == "secret.internal.example" {
				return []netip.Addr{netip.MustParseAddr("10.10.0.5")}, nil
			}
			return nil, errors.New("nxdomain")
		})
		client := embed.HTTPClientFunc(func(_ context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
			return &embed.HTTPResponse{
				StatusCode: http.StatusOK,
				Headers:    http.Header{"Content-Type": {"text/html"}},
				Body:       []byte(`<html><head><title>Handbook</title></head></html>`),
				FinalURL:   req.URL,
			}, nil
		})
		policy := embed.DefaultURLPolicy().
			WithAllowedHosts("*.corp.example").
			WithAllowedPorts(80, 443).
			WithResolver(resolver)

		e, err := embed.New(embed.WithURLPolicy(policy), embed.WithHTTPClient(client))
		if err != nil {
			t.Fatal(err)
		}
		info, err := e.Get(ctx, "https://wiki.corp.example/handbook")
		if err != nil || info.Title() != "Handbook" {
			t.Fatalf("allowlisted host failed: (%v, %v)", info, err)
		}
		if _, err := e.Get(ctx, "https://secret.internal.example/admin"); !errors.Is(err, embed.ErrBlockedURL) {
			t.Fatalf("non-allowlisted private host err = %v, want ErrBlockedURL", err)
		}
	})
}
