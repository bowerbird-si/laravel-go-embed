package embed_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-embed"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(embed.Version != "")
	// Output: true
}
