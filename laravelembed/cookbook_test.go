package laravelembed_test

import (
	"errors"
	"net/http"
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

func TestCookbookPreviewEndpoint(t *testing.T) {
	t.Parallel()

	type previewPayload struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Image        string `json:"image,omitempty"`
		ProviderName string `json:"provider_name"`
		EmbedHTML    string `json:"embed_html,omitempty"`
	}

	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelembed.New(func(cfg *laravelembed.Config) {
				cfg.Timeout = 8 * time.Second
			}),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/api/preview", func(r *web.Request) *web.Response {
					target := r.URL.Query().Get("url")
					info, err := laravelembed.Get(r, target)
					if err != nil {
						if errors.Is(err, embed.ErrBlockedURL) {
							return web.JSON(map[string]string{"error": "URL not allowed"}).WithStatus(http.StatusForbidden)
						}
						return web.JSON(map[string]string{"error": "Unable to fetch preview"}).WithStatus(http.StatusBadGateway)
					}
					payload := previewPayload{
						Title:        info.Title(),
						Description:  info.Description(),
						ProviderName: info.ProviderName(),
					}
					if img := info.Image(); img != nil {
						payload.Image = img.String()
					}
					if code := info.Code(); code != nil {
						payload.EmbedHTML = code.HTML
					}
					return web.JSON(payload)
				})
			},
		},
	})

	httpclienttest.New(app).PreventStrayRequests().
		Respond("https://example.com/story", httpclienttest.Text(
			`<!doctype html><html><head><meta property="og:title" content="Story"><meta property="og:description" content="Summary"><meta property="og:image" content="/hero.jpg"><meta property="og:site_name" content="Example News"></head></html>`,
		).WithHeader("Content-Type", "text/html; charset=utf-8"))

	app.Get("/api/preview?url=https://example.com/story").
		AssertOK().
		AssertSee(`"title":"Story"`).
		AssertSee(`"image":"https://example.com/hero.jpg"`)

	app.Get("/api/preview?url=http://127.0.0.1/secret").
		AssertStatus(http.StatusForbidden).
		AssertSee(`"error":"URL not allowed"`)
}
