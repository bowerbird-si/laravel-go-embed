package embed_test

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/bowerbird-si/laravel-go-embed"
)

func TestIsHTTP(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"https://example.com", true},
		{"http://example.com", true},
		{"HTTPS://EXAMPLE.COM/path", true},
		{"mailto:user@example.com", false},
		{"tel:+00000000000", false},
		{"data:text/plain,hello", false},
		{"javascript:alert(1)", false},
		{"./foo", true},
		{"/foo", true},
		{"../foo", true},
		{"example.com", true},
		{"//cdn.example.com/a.png", true},
	}
	for _, tc := range cases {
		if got := embed.IsHTTP(tc.raw); got != tc.want {
			t.Errorf("IsHTTP(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestResolveURIKeepsBasePortAndCleansPath(t *testing.T) {
	base, err := url.Parse("http://h.example.test:8080/a/b")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		ref  string
		want string
	}{
		{"/x", "http://h.example.test:8080/x"},
		{"c", "http://h.example.test:8080/a/c"},
		{"../d", "http://h.example.test:8080/d"},
		{"//cdn.example.test/favicon.ico", "http://cdn.example.test/favicon.ico"},
		{"https://other.example.test:9/z#frag", "https://other.example.test:9/z"},
		{"/a//b/page;jsessionid=ABC123", "http://h.example.test:8080/a/b/page"},
		{"https://www.example.test/user/pages/01.home/1024-576  logo.jpg", "https://www.example.test/user/pages/01.home/1024-576%20%20logo.jpg"},
	}
	for _, tc := range cases {
		got, err := embed.ResolveURIString(base, tc.ref)
		if err != nil {
			t.Fatalf("ResolveURIString(%q) unexpected error: %v", tc.ref, err)
		}
		if got.String() != tc.want {
			t.Errorf("ResolveURIString(%q) = %q, want %q", tc.ref, got.String(), tc.want)
		}
	}

	if _, err := embed.ResolveURIString(base, "javascript:alert(1)"); err == nil {
		t.Error("expected error for javascript: URI")
	}
}

func TestClean(t *testing.T) {
	cases := []struct {
		in        string
		allowHTML bool
		want      string
	}{
		{"Brytere =&lt;250A | Shop", false, "Brytere =<250A | Shop"},
		{"1 < 2 and 3 &lt;= 4", false, "1 < 2 and 3 <= 4"},
		{"<b>Bold</b> <img src=\"x\"/>text<!-- c -->", false, "Bold text"},
		{"&lt;script&gt;alert(1)&lt;/script&gt;Hi", false, "alert(1)Hi"},
		{"  Hello\n\t  world  ", false, "Hello world"},
		{"   ", false, ""},
		{"  <iframe src=\"x\"></iframe>  ", true, `<iframe src="x"></iframe>`},
	}
	for _, tc := range cases {
		if got := embed.Clean(tc.in, tc.allowHTML); got != tc.want {
			t.Errorf("Clean(%q, %v) = %q, want %q", tc.in, tc.allowHTML, got, tc.want)
		}
	}
}

func TestRenderHTML(t *testing.T) {
	gotImg := embed.RenderHTML("img", []embed.Attr{
		{Name: "src", Value: "https://media.example.test/cat.gif"},
		{Name: "alt", Value: `Funny "cat" & <dog>`},
		{Name: "width", Value: 480},
		{Name: "height", Value: nil},
	}, "")
	wantImg := `<img src="https://media.example.test/cat.gif" alt="Funny &quot;cat&quot; &amp; &lt;dog&gt;" width="480" />`
	if gotImg != wantImg {
		t.Errorf("RenderHTML(img) = %q, want %q", gotImg, wantImg)
	}

	gotVideo := embed.RenderHTML("video", []embed.Attr{
		{Name: "src", Value: "https://media.example.test/v.mp4"},
		{Name: "controls", Value: true},
		{Name: "muted", Value: false},
	}, "")
	wantVideo := `<video src="https://media.example.test/v.mp4" controls></video>`
	if gotVideo != wantVideo {
		t.Errorf("RenderHTML(video) = %q, want %q", gotVideo, wantVideo)
	}
}

func TestMatchPathGetDirectoryAndIsEmpty(t *testing.T) {
	if !embed.MatchPath("/details/*", "/DETAILS/abc") {
		t.Error("MatchPath should be case-insensitive")
	}
	if embed.MatchPath("/details/*", "/embed/abc") {
		t.Error("MatchPath should reject non-matching path")
	}
	if got := embed.GetDirectory("/wiki/Go_language", 1); got != "Go_language" {
		t.Errorf("GetDirectory = %q, want Go_language", got)
	}
	if got := embed.GetDirectory("/only", 5); got != "" {
		t.Errorf("GetDirectory out-of-bounds = %q, want empty", got)
	}
	if !embed.IsEmpty("ok", "undefined") {
		t.Error("IsEmpty should treat 'undefined' as empty")
	}
	if !embed.IsEmpty("0") {
		t.Error("IsEmpty should treat '0' as empty")
	}
	if embed.IsEmpty("en", "https://example.test") {
		t.Error("IsEmpty should return false for non-empty values")
	}
}

func TestEmbedCodeRatioAndJSON(t *testing.T) {
	w, h := 640, 360
	code := embed.NewEmbedCode(`<iframe src="https://example.test"></iframe>`, &w, &h)
	if code.Ratio == nil || *code.Ratio != 56.25 {
		t.Fatalf("Ratio = %v, want 56.25", code.Ratio)
	}
	raw, err := json.Marshal(code)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"html":"\u003ciframe src=\"https://example.test\"\u003e\u003c/iframe\u003e","width":640,"height":360,"ratio":56.25}`
	if string(raw) != want {
		t.Errorf("JSON = %s, want %s", raw, want)
	}
	if code.String() != `<iframe src="https://example.test"></iframe>` {
		t.Errorf("String() = %q", code.String())
	}
}
