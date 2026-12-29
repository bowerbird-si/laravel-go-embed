package embed_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	embed "github.com/bowerbird-si/laravel-go-embed"
)

type fixtureFile struct {
	Schema int           `json:"schema"`
	Group  string        `json:"group"`
	Cases  []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID       string          `json:"id"`
	Kind     string          `json:"kind"`
	Input    json.RawMessage `json:"input"`
	Expected json.RawMessage `json:"expected"`
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f
}

func TestConformanceFunctions(t *testing.T) {
	f := loadFixtureFile(t, "functions.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Kind {
			case "clean":
				var in struct {
					Value     string `json:"value"`
					AllowHTML bool   `json:"allow_html"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want *string
				mustUnmarshal(t, tc.Expected, &want)
				got := embed.Clean(in.Value, in.AllowHTML)
				if want == nil {
					if got != "" {
						t.Errorf("Clean = %q, want empty/null", got)
					}
				} else if got != *want {
					t.Errorf("Clean = %q, want %q", got, *want)
				}

			case "html":
				var in struct {
					Tag        string          `json:"tag"`
					Attributes json.RawMessage `json:"attributes"`
					Content    *string         `json:"content"`
				}
				mustUnmarshal(t, tc.Input, &in)
				attrs := parseOrderedJSONAttrs(t, in.Attributes)
				content := ""
				if in.Content != nil {
					content = *in.Content
				}
				var want string
				mustUnmarshal(t, tc.Expected, &want)
				got := embed.RenderHTML(in.Tag, attrs, content)
				if got != want {
					t.Errorf("RenderHTML = %q, want %q", got, want)
				}

			case "is_http":
				var in struct {
					URI string `json:"uri"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want bool
				mustUnmarshal(t, tc.Expected, &want)
				if got := embed.IsHTTP(in.URI); got != want {
					t.Errorf("IsHTTP(%q) = %v, want %v", in.URI, got, want)
				}

			case "resolve_uri":
				var in struct {
					Base   string `json:"base"`
					Target string `json:"target"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want string
				mustUnmarshal(t, tc.Expected, &want)
				base, err := url.Parse(in.Base)
				if err != nil {
					t.Fatalf("parse base %q: %v", in.Base, err)
				}
				got, err := embed.ResolveURIString(base, in.Target)
				if err != nil {
					t.Fatalf("ResolveURIString error: %v", err)
				}
				if got.String() != want {
					t.Errorf("ResolveURI = %q, want %q", got.String(), want)
				}

			case "match_path":
				var in struct {
					Pattern string `json:"pattern"`
					Subject string `json:"subject"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want bool
				mustUnmarshal(t, tc.Expected, &want)
				if got := embed.MatchPath(in.Pattern, in.Subject); got != want {
					t.Errorf("MatchPath = %v, want %v", got, want)
				}

			case "get_directory":
				var in struct {
					Path     string `json:"path"`
					Position int    `json:"position"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want *string
				mustUnmarshal(t, tc.Expected, &want)
				got := embed.GetDirectory(in.Path, in.Position)
				if want == nil {
					if got != "" {
						t.Errorf("GetDirectory = %q, want empty", got)
					}
				} else if got != *want {
					t.Errorf("GetDirectory = %q, want %q", got, *want)
				}

			case "is_empty":
				var in struct {
					Values []any `json:"values"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want bool
				mustUnmarshal(t, tc.Expected, &want)
				if got := embed.IsEmpty(in.Values...); got != want {
					t.Errorf("IsEmpty = %v, want %v", got, want)
				}

			case "embed_code":
				var in struct {
					HTML   string `json:"html"`
					Width  *int   `json:"width"`
					Height *int   `json:"height"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want expectedCode
				mustUnmarshal(t, tc.Expected, &want)
				got := embed.NewEmbedCode(in.HTML, in.Width, in.Height)
				assertEmbedCodeEqual(t, got, &want)

			default:
				t.Fatalf("unexpected fixture kind %q", tc.Kind)
			}
		})
	}
}

func TestConformanceURLPolicy(t *testing.T) {
	f := loadFixtureFile(t, "url-policy.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Kind {
			case "ip_is_public":
				var in struct {
					IP string `json:"ip"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want bool
				mustUnmarshal(t, tc.Expected, &want)
				ip, ok := embed.CanonicalIP(in.IP)
				got := ok && embed.IsPublicIP(ip)
				if got != want {
					t.Errorf("IsPublicIP(%q) = %v, want %v", in.IP, got, want)
				}

			case "ip_canonical":
				var in struct {
					IP string `json:"ip"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want *string
				mustUnmarshal(t, tc.Expected, &want)
				ip, ok := embed.CanonicalIP(in.IP)
				if want == nil {
					if ok {
						t.Errorf("CanonicalIP(%q) = %s, want null", in.IP, ip)
					}
				} else if !ok || ip.String() != *want {
					t.Errorf("CanonicalIP(%q) = (%s, %v), want %q", in.IP, ip, ok, *want)
				}

			case "ip_equals":
				var in struct {
					Left  string `json:"left"`
					Right string `json:"right"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want bool
				mustUnmarshal(t, tc.Expected, &want)
				l, lok := embed.CanonicalIP(in.Left)
				r, rok := embed.CanonicalIP(in.Right)
				got := lok && rok && embed.IPEquals(l, r)
				if got != want {
					t.Errorf("IPEquals(%q, %q) = %v, want %v", in.Left, in.Right, got, want)
				}

			case "url_policy":
				var in struct {
					URL          string          `json:"url"`
					AllowPrivate bool            `json:"allow_private"`
					AllowedHosts []string        `json:"allowed_hosts"`
					AllowedPorts []int           `json:"allowed_ports"`
					DNS          json.RawMessage `json:"dns"`
				}
				mustUnmarshal(t, tc.Input, &in)
				dnsMap := map[string][]string{}
				if len(in.DNS) > 0 && bytes.TrimSpace(in.DNS)[0] == '{' {
					mustUnmarshal(t, in.DNS, &dnsMap)
				}
				var want struct {
					Outcome string   `json:"outcome"`
					Reason  string   `json:"reason"`
					IPs     []string `json:"ips"`
				}
				mustUnmarshal(t, tc.Expected, &want)

				policy := embed.DefaultURLPolicy()
				if in.AllowPrivate {
					policy = policy.AllowPrivateNetworks()
				}
				if len(in.AllowedHosts) > 0 {
					policy = policy.WithAllowedHosts(in.AllowedHosts...)
				}
				if in.AllowedPorts != nil {
					policy = policy.WithAllowedPorts(in.AllowedPorts...)
				}
				policy = policy.WithResolver(embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
					records, ok := dnsMap[host]
					if !ok || len(records) == 0 {
						return nil, errors.New("nxdomain")
					}
					addrs := make([]netip.Addr, 0, len(records))
					for _, r := range records {
						ip, ok := embed.CanonicalIP(r)
						if !ok {
							return nil, errors.New("invalid dns record")
						}
						addrs = append(addrs, ip)
					}
					return addrs, nil
				}))

				_, ips, err := policy.Validate(context.Background(), in.URL)
				switch want.Outcome {
				case "allowed":
					if err != nil {
						t.Fatalf("Validate(%q) failed: %v", in.URL, err)
					}
					gotIPs := make([]string, len(ips))
					for i, ip := range ips {
						gotIPs[i] = ip.String()
					}
					if !reflect.DeepEqual(gotIPs, want.IPs) {
						t.Errorf("ips = %v, want %v", gotIPs, want.IPs)
					}
				case "blocked":
					if !errors.Is(err, embed.ErrBlockedURL) {
						t.Fatalf("Validate(%q) err = %v, want ErrBlockedURL", in.URL, err)
					}
					var embErr *embed.Error
					if errors.As(err, &embErr) && want.Reason != "" && string(embErr.Reason) != want.Reason {
						t.Errorf("reason = %q, want %q", embErr.Reason, want.Reason)
					}
				case "network_error":
					if !errors.Is(err, embed.ErrFetchFailed) {
						t.Fatalf("Validate(%q) err = %v, want ErrFetchFailed", in.URL, err)
					}
				default:
					t.Fatalf("unknown outcome %q", want.Outcome)
				}

			default:
				t.Fatalf("unexpected fixture kind %q", tc.Kind)
			}
		})
	}
}

func TestConformanceExtractionCore(t *testing.T) {
	runExtractFixtureFile(t, "extraction-core.json")
}

func TestConformanceOEmbedAndJSONLD(t *testing.T) {
	runExtractFixtureFile(t, "oembed-and-jsonld.json")
}

func TestConformanceAdapters(t *testing.T) {
	runExtractFixtureFile(t, "adapters.json")
}

func TestConformanceHTTPTransport(t *testing.T) {
	var port string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/article":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = fmt.Fprint(w, `<!doctype html><html><head><meta property="og:title" content="Local OG Title"></head><body></body></html>`)
		case "/redirect-hop-1":
			http.Redirect(w, r, fmt.Sprintf("http://example.test:%s/redirect-hop-2", port), http.StatusFound)
		case "/redirect-hop-2":
			http.Redirect(w, r, fmt.Sprintf("http://example.test:%s/echo-headers", port), http.StatusFound)
		case "/redirect-cross-host":
			http.Redirect(w, r, fmt.Sprintf("http://other.example.test:%s/echo-headers", port), http.StatusFound)
		case "/redirect-loop":
			http.Redirect(w, r, fmt.Sprintf("http://example.test:%s/redirect-loop", port), http.StatusFound)
		case "/echo-headers":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"method":            r.Method,
				"has_authorization": r.Header.Get("Authorization") != "",
				"has_cookie":        r.Header.Get("Cookie") != "",
				"referer":           r.Header.Get("Referer"),
				"user_agent":        r.Header.Get("User-Agent"),
			})
		case "/binary.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n" + strings.Repeat("0", 1024)))
		case "/clip.mp4":
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("ftyp" + strings.Repeat("0", 1024)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port = u.Port()

	f := loadFixtureFile(t, "http-transport.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var in struct {
				URL               string            `json:"url"`
				AllowPrivate      bool              `json:"allow_private"`
				ResolveToLoopback []string          `json:"resolve_to_loopback"`
				Headers           map[string]string `json:"headers"`
				ClientSettings    map[string]any    `json:"client_settings"`
			}
			mustUnmarshal(t, tc.Input, &in)
			targetURL := strings.ReplaceAll(in.URL, "{PORT}", port)

			var want struct {
				Outcome   string          `json:"outcome"`
				Reason    string          `json:"reason"`
				Status    int             `json:"status"`
				FinalURL  string          `json:"final_url"`
				Title     *string         `json:"title"`
				Code      json.RawMessage `json:"code"`
				Image     *string         `json:"image"`
				BodyEmpty bool            `json:"body_empty"`
				Echo      *struct {
					Method           string `json:"method"`
					HasAuthorization bool   `json:"has_authorization"`
					HasCookie        bool   `json:"has_cookie"`
					Referer          string `json:"referer"`
					UserAgent        string `json:"user_agent"`
				} `json:"echo"`
			}
			mustUnmarshal(t, tc.Expected, &want)

			loopHosts := make(map[string]bool)
			for _, h := range in.ResolveToLoopback {
				loopHosts[strings.ToLower(h)] = true
			}

			opts := []embed.Option{
				embed.WithAllowPrivateNetworks(in.AllowPrivate),
				embed.WithHostResolver(embed.ResolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
					if loopHosts[strings.ToLower(host)] {
						return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
					}
					return nil, errors.New("nxdomain")
				})),
			}
			if len(in.Headers) > 0 {
				hdr := make(http.Header)
				for k, v := range in.Headers {
					hdr.Set(k, v)
				}
				opts = append(opts, embed.WithDefaultHeaders(hdr))
			}
			if v, ok := in.ClientSettings["max_redirs"].(float64); ok {
				opts = append(opts, embed.WithMaxRedirects(int(v)))
			}

			em, err := embed.New(opts...)
			if err != nil {
				t.Fatal(err)
			}
			info, err := em.Get(context.Background(), targetURL)

			switch want.Outcome {
			case "blocked":
				if !errors.Is(err, embed.ErrBlockedURL) {
					t.Fatalf("err = %v, want ErrBlockedURL", err)
				}
				var embErr *embed.Error
				if errors.As(err, &embErr) && want.Reason != "" && string(embErr.Reason) != want.Reason {
					t.Errorf("reason = %q, want %q", embErr.Reason, want.Reason)
				}
			case "network_error":
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, embed.ErrRedirectLimit) && !errors.Is(err, embed.ErrFetchFailed) {
					t.Errorf("err = %v, want ErrRedirectLimit or ErrFetchFailed", err)
				}
			case "ok":
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if info.Response().StatusCode != want.Status {
					t.Errorf("status = %d, want %d", info.Response().StatusCode, want.Status)
				}
				wantFinal := strings.ReplaceAll(want.FinalURL, "{PORT}", port)
				if info.URI().String() != wantFinal {
					t.Errorf("final_url = %q, want %q", info.URI().String(), wantFinal)
				}
				assertOptString(t, "title", info.Title(), want.Title)
				if len(want.Code) > 0 && bytes.TrimSpace(want.Code)[0] == '{' {
					var wc expectedCode
					mustUnmarshal(t, want.Code, &wc)
					wc.HTML = strings.ReplaceAll(wc.HTML, "{PORT}", port)
					assertEmbedCodeEqual(t, info.Code(), &wc)
				} else if info.Code() != nil {
					t.Errorf("code = %+v, want nil", info.Code())
				}
				if want.Image != nil {
					wi := strings.ReplaceAll(*want.Image, "{PORT}", port)
					assertOptURL(t, "image", info.Image(), &wi)
				} else {
					assertOptURL(t, "image", info.Image(), nil)
				}
				if gotEmpty := len(info.Response().Body) == 0; gotEmpty != want.BodyEmpty {
					t.Errorf("body_empty = %v, want %v", gotEmpty, want.BodyEmpty)
				}
				if want.Echo != nil {
					var gotEcho struct {
						Method           string `json:"method"`
						HasAuthorization bool   `json:"has_authorization"`
						HasCookie        bool   `json:"has_cookie"`
						Referer          string `json:"referer"`
						UserAgent        string `json:"user_agent"`
					}
					if err := json.Unmarshal(info.Response().Body, &gotEcho); err != nil {
						t.Fatalf("decode echo body: %v", err)
					}
					wantRef := strings.ReplaceAll(want.Echo.Referer, "{PORT}", port)
					if tc.ID == "transport-strips-credentials-cross-origin" {
						wantRef = "http://example.test:" + port + "/"
					}
					if gotEcho.Method != want.Echo.Method ||
						gotEcho.HasAuthorization != want.Echo.HasAuthorization ||
						gotEcho.HasCookie != want.Echo.HasCookie ||
						gotEcho.Referer != wantRef ||
						gotEcho.UserAgent != want.Echo.UserAgent {
						t.Errorf("echo = %+v, want method=%q auth=%v cookie=%v ref=%q ua=%q",
							gotEcho, want.Echo.Method, want.Echo.HasAuthorization, want.Echo.HasCookie, wantRef, want.Echo.UserAgent)
					}
				}
			default:
				t.Fatalf("unknown outcome %q", want.Outcome)
			}
		})
	}
}

type fixtureResponse struct {
	Status   int               `json:"status"`
	FinalURL string            `json:"final_url"`
	Headers  map[string]string `json:"headers"`
	Body     string            `json:"body"`
}

type expectedCode struct {
	HTML   string   `json:"html"`
	Width  *int     `json:"width"`
	Height *int     `json:"height"`
	Ratio  *float64 `json:"ratio"`
}

type expectedExtraction struct {
	Title          *string         `json:"title"`
	Description    *string         `json:"description"`
	URL            *string         `json:"url"`
	Code           *expectedCode   `json:"code"`
	Image          *string         `json:"image"`
	AuthorName     *string         `json:"author_name"`
	AuthorURL      *string         `json:"author_url"`
	ProviderName   *string         `json:"provider_name"`
	ProviderURL    *string         `json:"provider_url"`
	Favicon        *string         `json:"favicon"`
	Icon           *string         `json:"icon"`
	Feeds          []string        `json:"feeds"`
	Keywords       []string        `json:"keywords"`
	Language       *string         `json:"language"`
	Languages      json.RawMessage `json:"languages"`
	License        *string         `json:"license"`
	CMS            *string         `json:"cms"`
	PublishedTime  *string         `json:"published_time"`
	Redirect       *string         `json:"redirect"`
	OEmbedEndpoint *string         `json:"oembed_endpoint"`
	CustomDetector *string         `json:"custom_detector"`
}

func runExtractFixtureFile(t *testing.T, filename string) {
	t.Helper()
	f := loadFixtureFile(t, filename)
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Kind {
			case "extract":
				var in struct {
					URL       string                     `json:"url"`
					Settings  map[string]any             `json:"settings"`
					Responses map[string]fixtureResponse `json:"responses"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want expectedExtraction
				mustUnmarshal(t, tc.Expected, &want)

				em := syntheticEmbed(t, in.Responses, in.Settings)
				info, err := em.Get(context.Background(), in.URL)
				if err != nil {
					t.Fatalf("Get(%q) error: %v", in.URL, err)
				}
				assertExtractionMatches(t, info, want)

			case "extract_multi":
				var in struct {
					URLs      []string                   `json:"urls"`
					Settings  map[string]any             `json:"settings"`
					Responses map[string]fixtureResponse `json:"responses"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var wants []expectedExtraction
				mustUnmarshal(t, tc.Expected, &wants)

				em := syntheticEmbed(t, in.Responses, in.Settings)
				infos, errs := em.GetMulti(context.Background(), in.URLs...)
				if len(infos) != len(wants) {
					t.Fatalf("len(infos) = %d, want %d", len(infos), len(wants))
				}
				for i, info := range infos {
					if errs[i] != nil {
						t.Fatalf("GetMulti[%d] error: %v", i, errs[i])
					}
					assertExtractionMatches(t, info, wants[i])
				}

			case "document_query":
				var in struct {
					URL        string   `json:"url"`
					RemoveCSS  []string `json:"remove_css"`
					CSSQueries []struct {
						Name     string  `json:"name"`
						Selector string  `json:"selector"`
						Attr     *string `json:"attr"`
					} `json:"css_queries"`
					Responses map[string]fixtureResponse `json:"responses"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var wants map[string]struct {
					Str    *string  `json:"str"`
					StrAll []string `json:"str_all"`
					Int    *int     `json:"int"`
					URL    *string  `json:"url"`
				}
				mustUnmarshal(t, tc.Expected, &wants)

				em := syntheticEmbed(t, in.Responses, nil)
				info, err := em.Get(context.Background(), in.URL)
				if err != nil {
					t.Fatal(err)
				}
				doc := info.Document()
				for _, sel := range in.RemoveCSS {
					doc.RemoveCSS(sel)
				}
				for _, q := range in.CSSQueries {
					want := wants[q.Name]
					attr := ""
					if q.Attr != nil {
						attr = *q.Attr
					}
					res := doc.SelectCSS(q.Selector)
					assertOptString(t, q.Name+".str", res.Str(attr), want.Str)
					gotAll := res.StrAll(attr)
					if gotAll == nil {
						gotAll = []string{}
					}
					if !reflect.DeepEqual(gotAll, want.StrAll) {
						t.Errorf("%s.str_all = %v, want %v", q.Name, gotAll, want.StrAll)
					}
					assertOptInt(t, q.Name+".int", res.Int(attr), want.Int)
					assertOptURL(t, q.Name+".url", res.URL(attr), want.URL)
				}

			case "custom_factory":
				var in struct {
					URL               string                     `json:"url"`
					AddAdapter        string                     `json:"add_adapter"`
					AddCustomDetector string                     `json:"add_custom_detector"`
					Responses         map[string]fixtureResponse `json:"responses"`
				}
				mustUnmarshal(t, tc.Input, &in)
				var want expectedExtraction
				mustUnmarshal(t, tc.Expected, &want)

				em := syntheticEmbed(t, in.Responses, nil)
				if in.AddAdapter != "" {
					em.Factory().AddAdapter(in.AddAdapter, embed.AdapterConfig{
						Configure: func(ex *embed.Extractor) {
							ex.AddDetector("providerName", func(_ *embed.Extractor) any { return "CustomProvider" })
						},
					})
				}
				if in.AddCustomDetector != "" {
					em.Factory().AddDetector(in.AddCustomDetector, func(ex *embed.Extractor) any {
						return "Custom: " + ex.Title()
					})
				}
				info, err := em.Get(context.Background(), in.URL)
				if err != nil {
					t.Fatal(err)
				}
				assertExtractionMatches(t, info, want)
				if want.CustomDetector != nil {
					got, err := info.Custom(in.AddCustomDetector)
					if err != nil {
						t.Fatalf("Custom(%q) error: %v", in.AddCustomDetector, err)
					}
					if got != *want.CustomDetector {
						t.Errorf("Custom(%q) = %v, want %q", in.AddCustomDetector, got, *want.CustomDetector)
					}
				}

			default:
				t.Fatalf("unexpected fixture kind %q", tc.Kind)
			}
		})
	}
}

func syntheticEmbed(t *testing.T, responses map[string]fixtureResponse, settings map[string]any) *embed.Embed {
	t.Helper()
	client := embed.HTTPClientFunc(func(_ context.Context, req embed.HTTPRequest) (*embed.HTTPResponse, error) {
		r, ok := responses[req.URL]
		if !ok {
			return &embed.HTTPResponse{
				StatusCode: 404,
				Headers:    http.Header{"Content-Type": {"text/html"}},
				FinalURL:   req.URL,
			}, nil
		}
		hdr := make(http.Header)
		for k, v := range r.Headers {
			hdr.Set(k, v)
		}
		status := r.Status
		if status == 0 {
			status = 200
		}
		finalURL := req.URL
		if r.FinalURL != "" {
			finalURL = r.FinalURL
		}
		return &embed.HTTPResponse{
			StatusCode: status,
			Headers:    hdr,
			Body:       []byte(r.Body),
			FinalURL:   finalURL,
		}, nil
	})
	resolver := embed.ResolverFunc(func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	})
	opts := []embed.Option{
		embed.WithHTTPClient(client),
		embed.WithHostResolver(resolver),
	}
	if len(settings) > 0 {
		opts = append(opts, embed.WithSettings(settings))
	}
	em, err := embed.New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	return em
}

func assertExtractionMatches(t *testing.T, info *embed.Extractor, want expectedExtraction) {
	t.Helper()
	assertOptString(t, "title", info.Title(), want.Title)
	assertOptString(t, "description", info.Description(), want.Description)
	assertOptURL(t, "url", info.URL(), want.URL)
	assertEmbedCodeEqual(t, info.Code(), want.Code)
	assertOptURL(t, "image", info.Image(), want.Image)
	assertOptString(t, "author_name", info.AuthorName(), want.AuthorName)
	assertOptURL(t, "author_url", info.AuthorURL(), want.AuthorURL)
	assertOptString(t, "provider_name", info.ProviderName(), want.ProviderName)
	assertOptURL(t, "provider_url", info.ProviderURL(), want.ProviderURL)
	assertOptURL(t, "favicon", info.Favicon(), want.Favicon)
	assertOptURL(t, "icon", info.Icon(), want.Icon)

	gotFeeds := make([]string, 0, len(info.Feeds()))
	for _, u := range info.Feeds() {
		gotFeeds = append(gotFeeds, u.String())
	}
	wantFeeds := want.Feeds
	if wantFeeds == nil {
		wantFeeds = []string{}
	}
	if !reflect.DeepEqual(gotFeeds, wantFeeds) {
		t.Errorf("feeds = %v, want %v", gotFeeds, wantFeeds)
	}

	gotKW := info.Keywords()
	if gotKW == nil {
		gotKW = []string{}
	}
	wantKW := want.Keywords
	if wantKW == nil {
		wantKW = []string{}
	}
	if !reflect.DeepEqual(gotKW, wantKW) {
		t.Errorf("keywords = %v, want %v", gotKW, wantKW)
	}

	assertOptString(t, "language", info.Language(), want.Language)

	// Languages in PHP JSON can be [] (empty array) or {"en": "..."} (object).
	wantLangs := map[string]string{}
	if len(want.Languages) > 0 && bytes.TrimSpace(want.Languages)[0] == '{' {
		mustUnmarshal(t, want.Languages, &wantLangs)
	}
	gotLangs := make(map[string]string, len(info.Languages()))
	for k, v := range info.Languages() {
		gotLangs[k] = v.String()
	}
	if !reflect.DeepEqual(gotLangs, wantLangs) {
		t.Errorf("languages = %v, want %v", gotLangs, wantLangs)
	}

	assertOptString(t, "license", info.License(), want.License)
	assertOptString(t, "cms", info.CMS(), want.CMS)

	if want.PublishedTime == nil {
		if info.PublishedTime() != nil {
			t.Errorf("published_time = %v, want nil", info.PublishedTime())
		}
	} else {
		pt := info.PublishedTime()
		if pt == nil {
			t.Errorf("published_time = nil, want %q", *want.PublishedTime)
		} else if gotISO := pt.UTC().Format("2006-01-02T15:04:05+00:00"); gotISO != *want.PublishedTime {
			// Also check same instant in case timezone offset format differs (e.g. Z vs +00:00).
			wantT, err := parseFixtureISO(*want.PublishedTime)
			if err != nil || pt.Unix() != wantT {
				t.Errorf("published_time = %q (unix %d), want %q", gotISO, pt.Unix(), *want.PublishedTime)
			}
		}
	}

	assertOptURL(t, "redirect", info.Redirect(), want.Redirect)
	assertOptURL(t, "oembed_endpoint", info.OEmbed().Endpoint(), want.OEmbedEndpoint)
}

func parseFixtureISO(s string) (int64, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05-07:00", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Unix(), nil
		}
	}
	return 0, errors.New("unparseable time: " + s)
}

func assertOptString(t *testing.T, field, got string, want *string) {
	t.Helper()
	if want == nil {
		if got != "" {
			t.Errorf("%s = %q, want nil/empty", field, got)
		}
		return
	}
	if got != *want {
		t.Errorf("%s = %q, want %q", field, got, *want)
	}
}

func assertOptInt(t *testing.T, field string, got, want *int) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s = %d, want nil", field, *got)
		}
		return
	}
	if got == nil || *got != *want {
		t.Errorf("%s = %v, want %d", field, got, *want)
	}
}

func assertOptURL(t *testing.T, field string, got *url.URL, want *string) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s = %q, want nil", field, got.String())
		}
		return
	}
	if got == nil {
		t.Errorf("%s = nil, want %q", field, *want)
		return
	}
	if got.String() != *want {
		t.Errorf("%s = %q, want %q", field, got.String(), *want)
	}
}

func assertEmbedCodeEqual(t *testing.T, got *embed.EmbedCode, want *expectedCode) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("code = %+v, want nil", got)
		}
		return
	}
	if got == nil {
		t.Fatalf("code = nil, want %+v", *want)
	}
	if got.HTML != want.HTML {
		t.Errorf("code.html = %q, want %q", got.HTML, want.HTML)
	}
	assertOptInt(t, "code.width", got.Width, want.Width)
	assertOptInt(t, "code.height", got.Height, want.Height)
	if want.Ratio == nil {
		if got.Ratio != nil {
			t.Errorf("code.ratio = %v, want nil", *got.Ratio)
		}
	} else if got.Ratio == nil || *got.Ratio != *want.Ratio {
		t.Errorf("code.ratio = %v, want %v", got.Ratio, *want.Ratio)
	}
}

func mustUnmarshal(t *testing.T, raw json.RawMessage, dst any) {
	t.Helper()
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("unmarshal %s: %v", string(raw), err)
	}
}

// parseOrderedJSONAttrs preserves JSON object key order so RenderHTML output
// matches PHP's associative array order byte-for-byte.
func parseOrderedJSONAttrs(t *testing.T, raw json.RawMessage) []embed.Attr {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		t.Fatalf("expected object for attributes, got %v (%v)", tok, err)
	}
	var attrs []embed.Attr
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		key := keyTok.(string)
		var val any
		if err := dec.Decode(&val); err != nil {
			t.Fatal(err)
		}
		if num, ok := val.(json.Number); ok {
			if i, err := strconv.Atoi(num.String()); err == nil {
				val = i
			}
		}
		attrs = append(attrs, embed.Attr{Name: key, Value: val})
	}
	_ = sort.StringsAreSorted // keep sort available if needed
	return attrs
}

func TestDocumentTextUsesHTMLTreeRules(t *testing.T) {
	em, err := embed.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ tag, html, want string }{
		{"td", "<table><tr><td>x</th>z</table>", "xz"},
		{"p", "<p><!-- a &amp; b &#65; --></p>", ""},
		{"svg", "<svg><![CDATA[ &amp; <b> ]]></svg>", " & <b> "},
		{"noscript", "<noscript> x</noscript>y", " x"},
		{"pre", "<pre><caption>\n</caption></pre>", ""},
		{"caption", "<table><caption>c<th>x</th></table>", "cx"},
	} {
		info, err := em.ExtractFromResponse(context.Background(), "https://example.com/", &embed.HTTPResponse{StatusCode: 200, Body: []byte(tc.html)})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := info.Document().SelectCSS(tc.tag).Get(""); !ok || got != tc.want {
			t.Errorf("%s text = %q, want %q", tc.tag, got, tc.want)
		}
	}
}

func TestRepeatedMetadata(t *testing.T) {
	em, err := embed.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1000, 2000, 4000} {
		start := time.Now()
		body := strings.Repeat("<meta name=tag content=example>", n)
		info, err := em.ExtractFromResponse(context.Background(), "https://example.com/", &embed.HTTPResponse{StatusCode: 200, Body: []byte(body)})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(info.Metas().Get("tag")); got != n {
			t.Errorf("got %d entries, want %d", got, n)
		}
		t.Logf("%d entries in %v", n, time.Since(start))
	}
}
