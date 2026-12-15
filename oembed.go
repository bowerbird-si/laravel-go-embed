// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

var reXMLDoctype = regexp.MustCompile(`(?is)^\s*<!DOCTYPE[^>]*>`)

// OEmbed discovers, fetches (through the SSRF-safe HTTP client), and parses
// JSON or XML oEmbed metadata for an extracted page.
//
// PHP equivalent: Embed\OEmbed.
type OEmbed struct {
	extractor       *Extractor
	loaded          bool
	endpoint        *url.URL
	data            map[string]any
	defaults        map[string]any
	detectEndpoint  func(*OEmbed) *url.URL
	postFetchAdjust func(*OEmbed, map[string]any) map[string]any
}

func newOEmbed(extractor *Extractor) *OEmbed {
	return &OEmbed{
		extractor: extractor,
		defaults:  make(map[string]any),
	}
}

// Endpoint returns the discovered oEmbed endpoint URL (triggering discovery if
// not yet performed), or nil if none was found.
//
// PHP equivalent: Embed\OEmbed::getEndpoint().
func (o *OEmbed) Endpoint() *url.URL {
	_ = o.All()
	return o.endpoint
}

// All returns the full decoded oEmbed payload map (fetching once lazily).
//
// PHP equivalent: Embed\OEmbed::all().
func (o *OEmbed) All() map[string]any {
	if !o.loaded {
		o.loaded = true
		o.data = o.fetchData()
	}
	return o.data
}

// QueryParameters builds the ordered oEmbed query parameters for targetURL,
// merging any `oembed:query_parameters` setting configured on the extractor.
//
// PHP equivalent: Embed\OEmbed::getOembedQueryParameters().
func (o *OEmbed) QueryParameters(targetURL string) [][2]string {
	pairs := [][2]string{
		{"url", targetURL},
		{"format", "json"},
	}
	extra := o.additionalQueryParameters()
	return mergeOrderedQuery(pairs, extra)
}

func (o *OEmbed) additionalQueryParameters() [][2]string {
	raw := o.extractor.Setting("oembed:query_parameters")
	if raw == nil {
		return nil
	}
	switch m := raw.(type) {
	case map[string]string:
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([][2]string, 0, len(keys))
		for _, k := range keys {
			out = append(out, [2]string{k, m[k]})
		}
		return out
	case map[string]any:
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([][2]string, 0, len(keys))
		for _, k := range keys {
			out = append(out, [2]string{k, fmtScalar(m[k])})
		}
		return out
	default:
		return nil
	}
}

func (o *OEmbed) fetchData() map[string]any {
	if o.detectEndpoint != nil {
		o.endpoint = o.detectEndpoint(o)
	} else {
		o.endpoint = o.defaultDetectEndpoint()
	}
	if o.endpoint == nil {
		return nil
	}
	if o.extractor.client == nil {
		return nil
	}

	ctx := o.extractor.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	resp, err := o.extractor.client.Do(ctx, HTTPRequest{
		Method: http.MethodGet,
		URL:    o.endpoint.String(),
	})
	if err != nil {
		// Blocked or unreachable oEmbed endpoints degrade gracefully to empty data,
		// matching embed/embed's BlockedRequestException handling.
		if errors.Is(err, ErrBlockedURL) {
			return nil
		}
		return nil
	}
	if resp == nil || len(resp.Body) == 0 {
		return nil
	}

	var data map[string]any
	if isOEmbedXML(o.endpoint) {
		data = o.extractXML(resp.Body)
	} else {
		data = o.extractJSON(resp.Body)
	}

	if o.postFetchAdjust != nil {
		data = o.postFetchAdjust(o, data)
	}
	return data
}

func (o *OEmbed) defaultDetectEndpoint() *url.URL {
	doc := o.extractor.Document()
	types := []string{
		"application/json+oembed",
		"text/json+oembed",
		"application/xml+oembed",
		"text/xml+oembed",
	}

	var endpoint *url.URL
	if doc != nil {
		for _, t := range types {
			if ep := doc.Link("alternate", map[string]string{"type": t}); ep != nil {
				endpoint = ep
				break
			}
		}
	}

	if endpoint == nil {
		return o.detectEndpointFromProviders()
	}

	extra := o.additionalQueryParameters()
	if len(extra) > 0 {
		existing := parseOrderedQuery(endpoint.RawQuery)
		merged := mergeOrderedQuery(existing, extra)
		cp := *endpoint
		cp.RawQuery = buildOrderedQuery(merged)
		endpoint = &cp
	} else if endpoint.RawQuery != "" {
		// Normalise query via parse+rebuild just like PHP parse_str + http_build_query.
		existing := parseOrderedQuery(endpoint.RawQuery)
		cp := *endpoint
		cp.RawQuery = buildOrderedQuery(existing)
		endpoint = &cp
	}
	return endpoint
}

func (o *OEmbed) detectEndpointFromProviders() *url.URL {
	if o.extractor.uri != nil {
		if ep := o.detectEndpointFromURL(o.extractor.uri.String()); ep != nil {
			return ep
		}
	}
	if o.extractor.requestURI != nil {
		initial := o.extractor.requestURI.String()
		current := ""
		if o.extractor.uri != nil {
			current = o.extractor.uri.String()
		}
		if initial != "" && initial != current {
			if ep := o.detectEndpointFromURL(initial); ep != nil {
				o.defaults["url"] = initial
				return ep
			}
		}
	}
	return nil
}

func (o *OEmbed) detectEndpointFromURL(targetURL string) *url.URL {
	epStr := matchOEmbedProvider(targetURL)
	if epStr == "" {
		return nil
	}
	u, err := url.Parse(epStr)
	if err != nil {
		return nil
	}
	u.RawQuery = buildOrderedQuery(o.QueryParameters(targetURL))
	return u
}

func isOEmbedXML(u *url.URL) bool {
	if u == nil {
		return false
	}
	if strings.EqualFold(pathExtension(u.Path), "xml") {
		return true
	}
	if strings.EqualFold(u.Query().Get("format"), "xml") {
		return true
	}
	return false
}

func (o *OEmbed) extractJSON(body []byte) map[string]any {
	limits := o.extractor.limits.withDefaults()
	if len(body) > limits.MaxJSONBytes {
		return nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil || decoded == nil {
		return nil
	}
	for k, v := range o.defaults {
		if _, exists := decoded[k]; !exists {
			decoded[k] = v
		}
	}
	return decoded
}

func (o *OEmbed) extractXML(body []byte) map[string]any {
	limits := o.extractor.limits.withDefaults()
	if len(body) > limits.MaxXMLBytes {
		return nil
	}
	// Strip leading simple DOCTYPE declaration; reject DTD internal subsets/entities.
	cleaned := reXMLDoctype.ReplaceAll(body, nil)
	dec := xml.NewDecoder(bytes.NewReader(cleaned))
	dec.Strict = true

	data := make(map[string]any)
	depth := 0
	elements := 0
	var currentName string
	var currentBuf strings.Builder

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			elements++
			if elements > limits.MaxXMLElements {
				return nil
			}
			depth++
			if depth == 2 {
				currentName = t.Name.Local
				currentBuf.Reset()
			}
		case xml.CharData:
			if depth == 2 && currentName != "" {
				currentBuf.Write(t)
			}
		case xml.EndElement:
			if depth == 2 && currentName != "" {
				val := strings.TrimSpace(currentBuf.String())
				if len(val) >= 12 && strings.EqualFold(val[:9], "<![CDATA[") && strings.HasSuffix(val, "]]>") {
					val = val[9 : len(val)-3]
				}
				data[currentName] = val
				currentName = ""
				currentBuf.Reset()
			}
			if depth > 0 {
				depth--
			}
		}
	}

	if len(data) == 0 {
		return nil
	}
	for k, v := range o.defaults {
		if _, exists := data[k]; !exists {
			data[k] = v
		}
	}
	return data
}

// Get traverses nested keys in the oEmbed payload.
//
// PHP equivalent: Embed\OEmbed::get().
func (o *OEmbed) Get(keys ...string) any {
	return mapPathGet(o.All(), keys...)
}

// Str returns a cleaned string value from the oEmbed payload.
//
// PHP equivalent: Embed\OEmbed::str().
func (o *OEmbed) Str(keys ...string) string {
	return anyToCleanString(o.Get(keys...), false)
}

// StrAll returns cleaned string values from the oEmbed payload.
//
// PHP equivalent: Embed\OEmbed::strAll().
func (o *OEmbed) StrAll(keys ...string) []string {
	return anyToCleanStrings(o.Get(keys...))
}

// HTML returns an HTML-preserving whitespace-normalised value from the oEmbed payload.
//
// PHP equivalent: Embed\OEmbed::html().
func (o *OEmbed) HTML(keys ...string) string {
	return anyToCleanString(o.Get(keys...), true)
}

// Int returns an integer value from the oEmbed payload, or nil.
//
// PHP equivalent: Embed\OEmbed::int().
func (o *OEmbed) Int(keys ...string) *int {
	return anyToInt(o.Get(keys...))
}

// URL resolves a URL value from the oEmbed payload against the page URI.
//
// PHP equivalent: Embed\OEmbed::url().
func (o *OEmbed) URL(keys ...string) *url.URL {
	raw := anyToRawURL(o.Get(keys...))
	if raw == "" {
		return nil
	}
	u, err := o.extractor.ResolveURI(raw)
	if err != nil {
		return nil
	}
	return u
}

// Time parses a timestamp value from the oEmbed payload, or nil.
//
// PHP equivalent: Embed\OEmbed::time().
func (o *OEmbed) Time(keys ...string) *time.Time {
	s := o.Str(keys...)
	if s == "" {
		return nil
	}
	return parseFlexibleTime(s)
}

// Ordered query helpers matching PHP http_build_query() parameter order.

func parseOrderedQuery(rawQuery string) [][2]string {
	if rawQuery == "" {
		return nil
	}
	parts := strings.Split(rawQuery, "&")
	out := make([][2]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		k, v, hasEq := strings.Cut(part, "=")
		dk, err := url.QueryUnescape(k)
		if err != nil {
			dk = k
		}
		dv := ""
		if hasEq {
			dv, err = url.QueryUnescape(v)
			if err != nil {
				dv = v
			}
		}
		out = append(out, [2]string{dk, dv})
	}
	return out
}

func mergeOrderedQuery(base, extra [][2]string) [][2]string {
	out := make([][2]string, len(base))
	copy(out, base)
	for _, pair := range extra {
		replaced := false
		for i := range out {
			if out[i][0] == pair[0] {
				out[i][1] = pair[1]
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, pair)
		}
	}
	return out
}

func buildOrderedQuery(pairs [][2]string) string {
	if len(pairs) == 0 {
		return ""
	}
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(p[0]))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(p[1]))
	}
	return b.String()
}
