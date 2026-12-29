package embed_test

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bowerbird-si/laravel-go-embed"
)

func TestIPClassificationAndCanonicalForms(t *testing.T) {
	blocked := []string{
		"0.0.0.0", "0.1.2.3",
		"10.0.0.1", "10.255.255.255",
		"100.64.0.1", "100.127.255.254",
		"127.0.0.1", "127.255.255.254",
		"169.254.169.254", "169.254.0.1",
		"172.16.0.1", "172.31.255.254",
		"192.0.0.1", "192.0.2.1", "192.88.99.1",
		"192.168.1.1",
		"198.18.0.1", "198.19.255.254",
		"198.51.100.1", "203.0.113.1",
		"224.0.0.1", "240.0.0.1", "255.255.255.255",
		// Alternative inet_aton spellings
		"0x7f000001", "0177.0.0.1", "127.1", "2130706433", "0xa9fea9fe",
		// IPv6 non-public & transition prefixes
		"::", "::1", "[::1]",
		"fc00::1", "fd12:3456::1",
		"fe80::1", "fe80::1%eth0", "2606:2800:220:1:248:1893:25c8:1946%eth0",
		"fec0::1", "ff02::1",
		"2001:db8::1", "100::1", "2001::1",
		"64:ff9b::127.0.0.1", "64:ff9b:1::1",
		"2002:7f00:0001::1",
		"::ffff:127.0.0.1", "::ffff:7f00:1", "::ffff:169.254.169.254",
		"::127.0.0.1",
	}
	for _, raw := range blocked {
		ip, ok := embed.CanonicalIP(raw)
		if !ok {
			t.Errorf("CanonicalIP(%q) = false, want true", raw)
			continue
		}
		if !embed.IsBlockedIP(ip) {
			t.Errorf("IsBlockedIP(%q -> %s) = false, want true", raw, ip)
		}
		if embed.IsPublicIP(ip) {
			t.Errorf("IsPublicIP(%q -> %s) = true, want false", raw, ip)
		}
	}

	public := []string{
		"64:ff9b::1.1.1.1", "2002:0101:0101::1",
		"1.1.1.1", "8.8.8.8", "93.184.216.34",
		"2606:2800:220:1:248:1893:25c8:1946",
		"2001:4860:4860::8888",
	}
	for _, raw := range public {
		ip, ok := embed.CanonicalIP(raw)
		if !ok {
			t.Errorf("CanonicalIP(%q) = false, want true", raw)
			continue
		}
		if embed.IsBlockedIP(ip) {
			t.Errorf("IsBlockedIP(%q -> %s) = true, want false", raw, ip)
		}
	}

	a, _ := embed.CanonicalIP("127.0.0.1")
	b, _ := embed.CanonicalIP("::ffff:127.0.0.1")
	if !embed.IPEquals(a, b) {
		t.Error("IPEquals should treat IPv4 and IPv4-mapped IPv6 as equal")
	}
}

func TestURLPolicyValidation(t *testing.T) {
	ctx := context.Background()
	publicResolver := embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
		switch host {
		case "public.example.test":
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		case "dual.example.test":
			return []netip.Addr{netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("10.0.0.1")}, nil
		case "internal.corp":
			return []netip.Addr{netip.MustParseAddr("10.1.2.3")}, nil
		default:
			return nil, errors.New("nxdomain")
		}
	})

	policy := embed.DefaultURLPolicy().WithResolver(publicResolver)

	blockedCases := []struct {
		url    string
		reason embed.BlockReason
	}{
		{"file:///etc/passwd", embed.BlockReasonScheme},
		{"ftp://public.example.test/a", embed.BlockReasonScheme},
		{"gopher://public.example.test/", embed.BlockReasonScheme},
		{"http://user:pass@public.example.test/", embed.BlockReasonHost},
		{"http://public.example.test\\@127.0.0.1/", embed.BlockReasonHost},
		{"http://public.example.test:0/", embed.BlockReasonPort},
		{"http://127.0.0.1/", embed.BlockReasonNonPublicAddress},
		{"http://0x7f000001/", embed.BlockReasonNonPublicAddress},
		{"http://[::ffff:169.254.169.254]/", embed.BlockReasonNonPublicAddress},
		{"http://[fe80::1%25eth0]/", embed.BlockReasonNonPublicAddress},
		{"http://localhost/", embed.BlockReasonNonPublicAddress},
		{"http://sub.localhost/", embed.BlockReasonNonPublicAddress},
		{"http://dual.example.test/", embed.BlockReasonNonPublicAddress},
		{"http://internal.corp/", embed.BlockReasonNonPublicAddress},
	}
	for _, tc := range blockedCases {
		_, _, err := policy.Validate(ctx, tc.url)
		if !errors.Is(err, embed.ErrBlockedURL) {
			t.Errorf("Validate(%q) error = %v, want ErrBlockedURL", tc.url, err)
			continue
		}
		var embErr *embed.Error
		if errors.As(err, &embErr) && embErr.Reason != tc.reason {
			t.Errorf("Validate(%q) reason = %q, want %q", tc.url, embErr.Reason, tc.reason)
		}
	}

	// Port allowlist
	portPolicy := policy.WithAllowedPorts(80, 443)
	if _, _, err := portPolicy.Validate(ctx, "https://public.example.test/"); err != nil {
		t.Errorf("allowed port 443 failed: %v", err)
	}
	if _, _, err := portPolicy.Validate(ctx, "https://public.example.test:8443/"); !errors.Is(err, embed.ErrBlockedURL) {
		t.Errorf("disallowed port 8443 error = %v, want ErrBlockedURL", err)
	}

	// Host allowlist
	corpPolicy := policy.WithAllowedHosts("*.corp")
	if _, _, err := corpPolicy.Validate(ctx, "https://internal.corp/"); err != nil {
		t.Errorf("allowlisted *.corp failed: %v", err)
	}
}

func TestSafeTransportBlocksLoopbackAndPinsResolvedIP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, "<html><head><title>Pinned</title></head></html>")
	}))
	defer srv.Close()

	// Default policy must block loopback server.
	eDefault, err := embed.New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eDefault.Get(context.Background(), srv.URL); !errors.Is(err, embed.ErrBlockedURL) {
		t.Fatalf("default Embed.Get(loopback) = %v, want ErrBlockedURL", err)
	}

	// Verify DNS pinning: resolver is called once per dial (not re-resolved by OS).
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	resolver := embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
		n := calls.Add(1)
		if n == 1 {
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		}
		// Any second lookup would fail.
		return nil, errors.New("unexpected second DNS lookup")
	})

	eAllowed, err := embed.New(
		embed.WithAllowPrivateNetworks(true),
		embed.WithHostResolver(resolver),
	)
	if err != nil {
		t.Fatal(err)
	}
	info, err := eAllowed.Get(context.Background(), "http://rebind.example.test:"+u.Port()+"/page")
	if err != nil {
		t.Fatalf("pinned fetch failed: %v", err)
	}
	if info.Title() != "Pinned" {
		t.Errorf("Title = %q, want Pinned", info.Title())
	}
	if calls.Load() != 1 {
		t.Errorf("resolver calls = %d, want 1", calls.Load())
	}
}

func TestSafeHTTPClientRedirectSSRFAndCredentialScrubbing(t *testing.T) {
	var seenAuth, seenCookie, seenReferer string
	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		seenCookie = r.Header.Get("Cookie")
		seenReferer = r.Header.Get("Referer")
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "<html><head><title>Final</title></head></html>")
	}))
	defer targetSrv.Close()

	// Cross-origin redirect: origin1 -> targetSrv (different port = different origin).
	origin1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cross":
			http.Redirect(w, r, targetSrv.URL+"/land", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/bad-scheme":
			w.Header().Set("Location", "file:///etc/passwd")
			w.WriteHeader(http.StatusFound)
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprint(w, "<html><head><title>OK</title></head></html>")
		}
	}))
	defer origin1.Close()

	opts := embed.DefaultFetchOptions()
	opts.Policy = embed.DefaultURLPolicy().AllowPrivateNetworks()
	opts.MaxRedirects = 3
	client := embed.NewSafeHTTPClient(opts)

	// Cross-origin redirect must strip Authorization and Cookie and keep explicit Referer.
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer secret-token")
	headers.Set("Cookie", "sid=secret")
	headers.Set("Referer", "https://trusted.example.test/")
	resp, err := client.Do(context.Background(), embed.HTTPRequest{
		Method:  http.MethodGet,
		URL:     origin1.URL + "/cross",
		Headers: headers,
	})
	if err != nil {
		t.Fatalf("cross redirect failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if seenAuth != "" {
		t.Errorf("Authorization leaked across origins: %q", seenAuth)
	}
	if seenCookie != "" {
		t.Errorf("Cookie leaked across origins: %q", seenCookie)
	}
	if seenReferer != "https://trusted.example.test/" {
		t.Errorf("explicit Referer = %q, want https://trusted.example.test/", seenReferer)
	}

	// Redirect loop must return ErrRedirectLimit.
	if _, err := client.Do(context.Background(), embed.HTTPRequest{
		Method: http.MethodGet,
		URL:    origin1.URL + "/loop",
	}); !errors.Is(err, embed.ErrRedirectLimit) {
		t.Errorf("loop error = %v, want ErrRedirectLimit", err)
	}

	// Redirect to file:// must return ErrBlockedURL.
	if _, err := client.Do(context.Background(), embed.HTTPRequest{
		Method: http.MethodGet,
		URL:    origin1.URL + "/bad-scheme",
	}); !errors.Is(err, embed.ErrBlockedURL) {
		t.Errorf("bad-scheme redirect error = %v, want ErrBlockedURL", err)
	}
}

func TestReadBoundedHTTPBodyDecompressionBombs(t *testing.T) {
	payload := bytes.Repeat([]byte("A"), 4096)

	// Gzip bomb exceeding 1024-byte cap.
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write(payload)
	_ = gw.Close()
	if _, err := embed.ReadBoundedHTTPBody(&gzBuf, "gzip", 1024); !errors.Is(err, embed.ErrLimitExceeded) {
		t.Errorf("gzip bomb error = %v, want ErrLimitExceeded", err)
	}

	// Zlib deflate bomb exceeding 1024-byte cap.
	var zBuf bytes.Buffer
	zw := zlib.NewWriter(&zBuf)
	_, _ = zw.Write(payload)
	_ = zw.Close()
	if _, err := embed.ReadBoundedHTTPBody(&zBuf, "deflate", 1024); !errors.Is(err, embed.ErrLimitExceeded) {
		t.Errorf("zlib deflate bomb error = %v, want ErrLimitExceeded", err)
	}

	// Raw deflate bomb exceeding 1024-byte cap.
	var fBuf bytes.Buffer
	fw, _ := flate.NewWriter(&fBuf, flate.DefaultCompression)
	_, _ = fw.Write(payload)
	_ = fw.Close()
	if _, err := embed.ReadBoundedHTTPBody(&fBuf, "deflate", 1024); !errors.Is(err, embed.ErrLimitExceeded) {
		t.Errorf("raw deflate bomb error = %v, want ErrLimitExceeded", err)
	}

	// Valid small gzip payload succeeds.
	var okBuf bytes.Buffer
	gw2 := gzip.NewWriter(&okBuf)
	_, _ = gw2.Write([]byte("hello embed"))
	_ = gw2.Close()
	got, err := embed.ReadBoundedHTTPBody(&okBuf, "gzip", 1024)
	if err != nil {
		t.Fatalf("valid gzip failed: %v", err)
	}
	if string(got) != "hello embed" {
		t.Errorf("got %q, want %q", got, "hello embed")
	}
}

func TestOEmbedAndMetaRefreshSSRFBlockedSilently(t *testing.T) {
	var hitLocal atomic.Bool
	secretSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitLocal.Store(true)
		_, _ = fmt.Fprint(w, `{"title":"SECRET"}`)
	}))
	defer secretSrv.Close()

	// Fake client serves public page pointing oEmbed and meta-refresh at loopback.
	pageHTML := fmt.Sprintf(
		`<!DOCTYPE html><html><head><title>Safe Page</title>`+
			`<link rel="alternate" type="application/json+oembed" href="%s/oembed">`+
			`<meta http-equiv="refresh" content="0; url=%s/redirect">`+
			`</head><body></body></html>`,
		secretSrv.URL, secretSrv.URL,
	)

	fakeClient := embed.HTTPClientFunc(func(_ context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
		return &embed.HTTPResponse{
			StatusCode: 200,
			Headers:    http.Header{"Content-Type": {"text/html; charset=utf-8"}},
			Body:       []byte(pageHTML),
			FinalURL:   req.URL,
		}, nil
	})
	resolver := embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
		if host == "public.example.test" {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		}
		return nil, errors.New("nxdomain")
	})

	e, err := embed.New(
		embed.WithHTTPClient(fakeClient),
		embed.WithHostResolver(resolver),
	)
	if err != nil {
		t.Fatal(err)
	}
	info, err := e.Get(context.Background(), "https://public.example.test/article")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if info.Title() != "Safe Page" {
		t.Errorf("Title = %q, want Safe Page", info.Title())
	}
	if hitLocal.Load() {
		t.Error("loopback server was contacted via oEmbed or meta-refresh SSRF!")
	}
}

func TestJSONLDRemoteContextNeverTouchesNetworkOrDisk(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "secret.jsonld")
	if err := os.WriteFile(tmpFile, []byte("SENTINEL-DO-NOT-LOAD"), 0o600); err != nil {
		t.Fatal(err)
	}

	loader := embed.JSONLDDocumentLoader{}
	refused := []string{
		tmpFile,
		"file://" + tmpFile,
		"http://127.0.0.1/context.jsonld",
		"http://169.254.169.254/latest/meta-data/",
		"https://example.test/context.jsonld",
		"https://schema.org/Person",
		"https://schema.org.evil.example/docs/jsonldcontext.jsonld",
	}
	for _, target := range refused {
		_, err := loader.LoadDocument(target)
		if !errors.Is(err, embed.ErrJSONLD) {
			t.Errorf("LoadDocument(%q) err = %v, want ErrJSONLD", target, err)
		}
		if err != nil && strings.Contains(err.Error(), "SENTINEL-DO-NOT-LOAD") {
			t.Errorf("LoadDocument(%q) leaked file content!", target)
		}
	}

	schemaURLs := []string{
		"http://schema.org",
		"https://schema.org",
		"http://schema.org/",
		"https://schema.org/",
		"http://www.schema.org",
		"https://www.schema.org/",
		"http://schema.googleapis.com/",
		"https://schema.googleapis.com",
		"https://SCHEMA.ORG/docs/jsonldcontext.json",
		"https://schema.org/docs/jsonldcontext.jsonld",
		"http://www.schema.org/docs/jsonldcontext.jsonld/",
		"https://schema.googleapis.com/docs/jsonldcontext.jsonld",
		"https://schema.org/docs/jsonldcontext.json.jsonld",
		"https://schema.org/.jsonld",
		"https://schema.org/docs/jsonldcontext.jsonld?hl=en#vocab",
	}
	for _, u := range schemaURLs {
		doc, err := loader.LoadDocument(u)
		if err != nil {
			t.Errorf("LoadDocument(%q) failed: %v", u, err)
			continue
		}
		if doc == nil {
			t.Errorf("LoadDocument(%q) returned nil", u)
		}
	}
}

func TestTwitterTokenNotLeakedToOtherRequests(t *testing.T) {
	var seenPageAuth, seenOEmbedAuth, seenAPIAuth string
	client := embed.HTTPClientFunc(func(_ context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
		u, _ := url.Parse(req.URL)
		switch u.Hostname() {
		case "api.twitter.com":
			seenAPIAuth = req.Headers.Get("Authorization")
			return &embed.HTTPResponse{
				StatusCode: 200,
				Headers:    http.Header{"Content-Type": {"application/json"}},
				Body:       []byte(`{"data":{"text":"Hello tweet","created_at":"2026-01-02T03:04:05Z"},"includes":{"users":[{"name":"Jane Van Placeholder","username":"jane"}]}}`),
				FinalURL:   req.URL,
			}, nil
		case "publish.twitter.com":
			seenOEmbedAuth = req.Headers.Get("Authorization")
			return &embed.HTTPResponse{
				StatusCode: 200,
				Headers:    http.Header{"Content-Type": {"application/json"}},
				Body:       []byte(`{"type":"rich","html":"<blockquote>t</blockquote>"}`),
				FinalURL:   req.URL,
			}, nil
		default:
			seenPageAuth = req.Headers.Get("Authorization")
			return &embed.HTTPResponse{
				StatusCode: 200,
				Headers:    http.Header{"Content-Type": {"text/html"}},
				Body:       []byte(`<html><head><title>X</title></head></html>`),
				FinalURL:   req.URL,
			}, nil
		}
	})
	resolver := embed.ResolverFunc(func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	})

	e, err := embed.New(
		embed.WithHTTPClient(client),
		embed.WithHostResolver(resolver),
		embed.WithSetting("twitter:token", "tok-123"),
	)
	if err != nil {
		t.Fatal(err)
	}
	info, err := e.Get(context.Background(), "https://twitter.com/jane/status/12345")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title() != "Tweet by Jane Van Placeholder" {
		t.Errorf("Title = %q", info.Title())
	}
	_ = info.Code()
	if seenAPIAuth != "Bearer tok-123" {
		t.Errorf("API Authorization = %q, want Bearer tok-123", seenAPIAuth)
	}
	if seenPageAuth != "" {
		t.Errorf("page request leaked Authorization: %q", seenPageAuth)
	}
	if seenOEmbedAuth != "" {
		t.Errorf("oEmbed request leaked Authorization: %q", seenOEmbedAuth)
	}
}

func TestResponseSizeBoundaries(t *testing.T) {
	if n := embed.DefaultLimits().MaxResponseBytes; n != 5_000_000 {
		t.Fatalf("default size = %d", n)
	}
	for _, limit := range []int64{4, math.MaxInt64} {
		got, err := embed.ReadBoundedHTTPBody(strings.NewReader("page"), "", limit)
		if err != nil || string(got) != "page" {
			t.Errorf("limit %d: %q, %v", limit, got, err)
		}
	}
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := embed.ReadBoundedHTTPBody(&buf, "gzip", int64(buf.Len()-1)); !errors.Is(err, embed.ErrLimitExceeded) {
		t.Fatalf("encoded size error = %v", err)
	}
}

func TestRedirectReferer(t *testing.T) {
	prev, _ := http.NewRequest(http.MethodGet, "https://example.com/start", nil)
	next, _ := http.NewRequest(http.MethodGet, "http://example.com/end", nil)
	next.Header.Set("Referer", prev.URL.String())
	check := embed.NewSafeCheckRedirect(embed.DefaultFetchOptions(), prev.URL.String(), false, false)
	if err := check(next, []*http.Request{prev}); err != nil {
		t.Fatal(err)
	}
	if got := next.Header.Get("Referer"); got != "" {
		t.Fatalf("Referer = %q", got)
	}
}

func TestPartialLimits(t *testing.T) {
	for _, v := range []int{0, -1} {
		limits := embed.Limits{MaxResponseBytes: 1234, MaxRedirects: v, MaxURLLength: v, MaxHTMLBytes: v, MaxHTMLNodes: v, MaxHTMLDepth: v, MaxJSONBytes: v, MaxJSONDepth: v, MaxJSONLDBlocks: v, MaxJSONLDNodes: v, MaxXMLBytes: v, MaxXMLElements: v}
		em, err := embed.New(embed.WithLimits(limits))
		if err != nil {
			t.Fatal(err)
		}
		want := embed.DefaultLimits()
		want.MaxResponseBytes = 1234
		if got := em.Limits(); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
		em, err = embed.New(embed.WithLimits(embed.Limits{MaxResponseBytes: int64(v)}))
		if err != nil {
			t.Fatal(err)
		}
		if got := em.Limits(); got != embed.DefaultLimits() {
			t.Errorf("unexpected limits %+v", got)
		}
	}
}

func TestResolvedAddressOrder(t *testing.T) {
	first, second := netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("1.1.1.1")
	policy := embed.DefaultURLPolicy().WithResolver(embed.ResolverFunc(func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{first, second, first}, nil
	}))
	ips, err := policy.ResolveHost(context.Background(), "news.example.com")
	if err != nil || len(ips) != 2 || ips[0] != first || ips[1] != second {
		t.Fatalf("addresses = %v, error = %v", ips, err)
	}
}

type exampleTransport struct{}

func (exampleTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.Canceled
}

func TestTransportPolicy(t *testing.T) {
	opts := embed.DefaultFetchOptions()
	opts.Policy = opts.Policy.WithResolver(embed.ResolverFunc(func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}))
	client := embed.NewSafeHTTPClientWithTransport(opts, exampleTransport{})
	_, err := client.Do(context.Background(), embed.HTTPRequest{URL: "https://example.com/"})
	if !errors.Is(err, embed.ErrBlockedURL) {
		t.Fatal("expected policy decision")
	}
}

func TestRequestDiagnostics(t *testing.T) {
	client := embed.NewSafeHTTPClientWithTransport(embed.DefaultFetchOptions(), exampleTransport{})
	_, err := client.Do(context.Background(), embed.HTTPRequest{URL: "https://8.8.8.8/?q=sample_marker#part"})
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost")
	}
	for _, raw := range []string{"https://user:sample_marker@example.com/", "https://example.com:bad/?q=sample_marker", "https://127.0.0.1/?q=sample_marker"} {
		_, e := embed.DefaultURLPolicy().ValidateURL(raw)
		checkDiagnostic(t, e)
	}
	checkDiagnostic(t, err)
}
func checkDiagnostic(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	for ; err != nil; err = errors.Unwrap(err) {
		if strings.Contains(fmt.Sprintf("%+v %#v", err, err), "sample_marker") {
			t.Error("unexpected request detail")
		}
	}
}

func TestAddressTable(t *testing.T) {
	data, err := os.ReadFile("testdata/addresses.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		addr, want, _ := strings.Cut(row, " ")
		if embed.IsPublicIP(netip.MustParseAddr(addr)) != (want == "true") {
			t.Error(addr)
		}
	}
}

func TestAutomaticReferer(t *testing.T) {
	prev, _ := http.NewRequest("GET", "https://example.com/path?q=one#part", nil)
	for dest, want := range map[string]string{"https://example.com/b": "https://example.com/path?q=one", "https://other.example.com/": "https://example.com/", "http://example.com/": ""} {
		next, _ := http.NewRequest("GET", dest, nil)
		check := embed.NewSafeCheckRedirect(embed.DefaultFetchOptions(), prev.URL.String(), false, false)
		if err := check(next, []*http.Request{prev}); err != nil {
			t.Fatal(err)
		}
		if got := next.Header.Get("Referer"); got != want {
			t.Errorf("%s: got %q", dest, got)
		}
	}
}

func TestRequestLength(t *testing.T) {
	prefix := "https://example.com/"
	raw := prefix + strings.Repeat("a", 8192-len(prefix))
	policy := embed.DefaultURLPolicy()
	if _, err := policy.ValidateURL(raw); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.ValidateURL(raw + "b"); err == nil {
		t.Fatal("expected length error")
	}
}

func TestRequestDeadline(t *testing.T) {
	raw := "https://user:sample_marker@example.com/path?q=sample_marker#part"
	err := embed.NewFetchError(raw, &url.Error{Op: "Get", URL: raw, Err: context.DeadlineExceeded})
	checkDiagnostic(t, err)
	if err.URL != "https://example.com/path" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("unexpected diagnostic")
	}
}

func TestRequestDiagnosticsNameTheCause(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	opts := embed.DefaultFetchOptions()
	opts.Policy = opts.Policy.AllowPrivateNetworks()
	_, err := embed.NewSafeHTTPClient(opts).Do(context.Background(), embed.HTTPRequest{URL: server.URL + "/page?q=sample_marker#part"})
	checkDiagnostic(t, err)
	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); !ok || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("certificate cause lost: %v", err)
	}
}
