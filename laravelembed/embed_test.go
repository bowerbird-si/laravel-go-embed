package laravelembed_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	embed "github.com/bowerbird-si/laravel-go-embed"
	"github.com/bowerbird-si/laravel-go-embed/laravelembed"
)

func TestGetAndGetMultiWithLaravelHTTPTest(t *testing.T) {
	t.Parallel()

	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelembed.New(func(cfg *laravelembed.Config) {
				cfg.TwitchParent = "example.com"
				cfg.MastodonIframe = true
			}),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/preview", func(r *web.Request) *web.Response {
					info, err := laravelembed.Get(r, r.URL.Query().Get("url"))
					if err != nil {
						status := http.StatusBadGateway
						if errors.Is(err, embed.ErrBlockedURL) {
							status = http.StatusForbidden
						}
						return web.Text(err.Error()).WithStatus(status)
					}
					return web.Text(info.Title() + "|" + info.ProviderName())
				})
				route.Get("/multi", func(r *web.Request) *web.Response {
					infos, errs := laravelembed.GetMulti(r, "https://example.com/a", "https://example.com/b")
					if errs[0] != nil || errs[1] != nil {
						return web.Text("err").WithStatus(http.StatusBadGateway)
					}
					return web.Text(infos[0].Title() + "," + infos[1].Title())
				})
			},
		},
	})

	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond("https://example.com/a", httpclienttest.Text(
			`<!doctype html><html><head><meta property="og:title" content="Alpha"><meta property="og:site_name" content="Example"></head></html>`,
		).WithHeader("Content-Type", "text/html; charset=utf-8")).
		Respond("https://example.com/b", httpclienttest.Text(
			`<!doctype html><html><head><title>Beta</title></head></html>`,
		).WithHeader("Content-Type", "text/html; charset=utf-8"))

	app.Get("/preview?url=https://example.com/a").
		AssertOK().
		AssertSee("Alpha|Example")

	app.Get("/multi").
		AssertOK().
		AssertSee("Alpha,Beta")

	// SSRF blocked even under httpclienttest.
	app.Get("/preview?url=http://127.0.0.1/secret").
		AssertStatus(http.StatusForbidden)
	app.Get("/preview?url=http://169.254.169.254/latest/meta-data/").
		AssertStatus(http.StatusForbidden)

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://example.com/a"
	})
}

func TestEnvConfigurationAndTokenRedaction(t *testing.T) {
	t.Setenv("EMBED_TIMEOUT", "15s")
	t.Setenv("EMBED_MAX_REDIRECTS", "4")
	t.Setenv("EMBED_ALLOW_PRIVATE_NETWORKS", "true")
	t.Setenv("EMBED_ALLOWED_HOSTS", "internal.corp, *.lab.test")
	t.Setenv("EMBED_ALLOWED_PORTS", "80, 443, 8080")
	t.Setenv("EMBED_MASTODON_IFRAME", "true")
	t.Setenv("EMBED_TWITCH_PARENT", "app.example.com")
	t.Setenv("EMBED_FACEBOOK_TOKEN", "fb-super-secret")
	t.Setenv("EMBED_INSTAGRAM_TOKEN", "ig-super-secret")
	t.Setenv("EMBED_TWITTER_TOKEN", "tw-super-secret")

	var loaded laravelembed.Config
	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelembed.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/cfg", func(r *web.Request) *web.Response {
					loaded = laravelembed.ConfigFrom(r)
					return web.Text("ok")
				})
			},
		},
	})
	app.Get("/cfg").AssertOK()

	if loaded.Timeout != 15*time.Second {
		t.Errorf("Timeout = %s, want 15s", loaded.Timeout)
	}
	if loaded.MaxRedirects != 4 {
		t.Errorf("MaxRedirects = %d, want 4", loaded.MaxRedirects)
	}
	if !loaded.AllowPrivateNetworks {
		t.Error("AllowPrivateNetworks should be true")
	}
	if len(loaded.AllowedHosts) != 2 || loaded.AllowedHosts[0] != "internal.corp" || loaded.AllowedHosts[1] != "*.lab.test" {
		t.Errorf("AllowedHosts = %v", loaded.AllowedHosts)
	}
	if len(loaded.AllowedPorts) != 3 || loaded.AllowedPorts[2] != 8080 {
		t.Errorf("AllowedPorts = %v", loaded.AllowedPorts)
	}
	if !loaded.MastodonIframe || loaded.TwitchParent != "app.example.com" {
		t.Errorf("settings mismatch: mastodon=%v twitch=%q", loaded.MastodonIframe, loaded.TwitchParent)
	}

	// Tokens must never appear in String(), GoString(), or LogValue().
	rendered := loaded.String() + "|" + loaded.GoString() + "|" + loaded.LogValue().String()
	for _, secret := range []string{"fb-super-secret", "ig-super-secret", "tw-super-secret"} {
		if strings.Contains(rendered, secret) {
			t.Errorf("secret %q leaked into Config formatting: %s", secret, rendered)
		}
	}
}

func TestConfigValidationFailsClosed(t *testing.T) {
	t.Parallel()

	bad := laravelembed.DefaultConfig()
	bad.Timeout = 0
	if !errors.Is(bad.Validate(), embed.ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig for zero timeout")
	}

	bad2 := laravelembed.DefaultConfig()
	bad2.MaxRedirects = 99
	if !errors.Is(bad2.Validate(), embed.ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig for max_redirects > 50")
	}

	bad3 := laravelembed.DefaultConfig()
	bad3.UserAgent = "bad\r\nheader"
	if !errors.Is(bad3.Validate(), embed.ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig for CRLF User-Agent")
	}

	bad4 := laravelembed.DefaultConfig()
	bad4.AllowedPorts = []int{0}
	if !errors.Is(bad4.Validate(), embed.ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig for port 0")
	}
}

func TestRealLoopbackBlockedByDefaultAndAllowedWhenConfigured(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><head><title>Local</title></head></html>`))
	}))
	defer srv.Close()

	blockedApp := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelembed.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/go", func(r *web.Request) *web.Response {
					_, err := laravelembed.Get(r, srv.URL)
					if errors.Is(err, embed.ErrBlockedURL) {
						return web.Text("blocked").WithStatus(http.StatusForbidden)
					}
					return web.Text("unexpected").WithStatus(http.StatusInternalServerError)
				})
			},
		},
	})
	blockedApp.Get("/go").AssertStatus(http.StatusForbidden).AssertSee("blocked")

	allowedApp := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelembed.New(func(cfg *laravelembed.Config) {
				cfg.AllowPrivateNetworks = true
			}),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/go", func(r *web.Request) *web.Response {
					info, err := laravelembed.Get(r, srv.URL)
					if err != nil {
						return web.Text(err.Error()).WithStatus(http.StatusBadGateway)
					}
					return web.Text(info.Title())
				})
			},
		},
	})
	allowedApp.Get("/go").AssertOK().AssertSee("Local")
}
