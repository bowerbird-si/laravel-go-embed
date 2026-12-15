package laravelembed_test

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-embed/laravelembed"
)

func ExampleNew() {
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelembed.New(func(cfg *laravelembed.Config) {
				cfg.TwitchParent = "example.com"
			}),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/preview", func(r *web.Request) *web.Response {
					info, err := laravelembed.Get(r, r.URL.Query().Get("url"))
					if err != nil {
						return web.Fail(err)
					}
					return web.Text(info.Title())
				})
			},
		},
	}
}
