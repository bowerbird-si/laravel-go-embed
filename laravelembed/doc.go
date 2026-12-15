// Package laravelembed integrates [github.com/bowerbird-si/laravel-go-embed]
// with Laravel for Go (go.laravel.com v0.3.0).
//
// Register [New] in [laravel.Options.Packages] to load EMBED_* environment
// configuration, bind an SSRF-safe [go.laravel.com/httpclient] transport that
// works seamlessly with [go.laravel.com/httpclienttest], and extract link
// previews from any request context via [Get], [GetMulti], or [From].
package laravelembed
