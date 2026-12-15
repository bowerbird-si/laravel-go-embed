package embed_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-embed"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	e, err := embed.New()
	if err != nil {
		panic(err)
	}

	page := `<!DOCTYPE html><html lang="en"><head>
		<meta property="og:title" content="Example Article">
		<meta property="og:description" content="Link preview metadata in Go.">
		<meta property="og:image" content="/cover.png">
	</head><body></body></html>`

	info, err := e.ExtractFromResponse(context.Background(), "https://example.com/posts/hello", &embed.HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:       []byte(page),
		FinalURL:   "https://example.com/posts/hello",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(info.Title())
	fmt.Println(info.Description())
	fmt.Println(info.Image())
	// Output:
	// Example Article
	// Link preview metadata in Go.
	// https://example.com/cover.png
}
