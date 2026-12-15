// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"net/url"
	"strings"
	"time"
)

// Metas extracts and queries HTML `<meta>` tags (keyed by lowercased `name`,
// fallback `property`, fallback `itemprop`).
//
// PHP equivalent: Embed\Metas.
type Metas struct {
	extractor *Extractor
	loaded    bool
	data      map[string][]string
}

func newMetas(extractor *Extractor) *Metas {
	return &Metas{extractor: extractor}
}

// All returns all extracted `<meta>` values keyed by lowercased tag name/property/itemprop.
//
// PHP equivalent: Embed\Metas::all().
func (m *Metas) All() map[string][]string {
	if !m.loaded {
		m.loaded = true
		m.data = m.fetchData()
	}
	return m.data
}

func (m *Metas) fetchData() map[string][]string {
	data := make(map[string][]string)
	doc := m.extractor.Document()
	if doc == nil {
		return data
	}
	for _, node := range doc.Select(".//meta", nil).Nodes() {
		key, _ := getNodeAttr(node, "name")
		if key == "" {
			key, _ = getNodeAttr(node, "property")
		}
		if key == "" {
			key, _ = getNodeAttr(node, "itemprop")
		}
		val, _ := getNodeAttr(node, "content")
		if val != "" && key != "" {
			k := strings.ToLower(key)
			data[k] = append(data[k], val)
		}
	}
	return data
}

// Get returns the slice of raw values for the first matching key in keys.
//
// PHP equivalent: Embed\Metas::get().
func (m *Metas) Get(keys ...string) []string {
	data := m.All()
	for _, key := range keys {
		if vals := data[strings.ToLower(key)]; len(vals) > 0 {
			return vals
		}
	}
	return nil
}

// Str returns the first cleaned non-empty string value for the first matching key.
//
// PHP equivalent: Embed\Metas::str().
func (m *Metas) Str(keys ...string) string {
	vals := m.Get(keys...)
	if len(vals) == 0 {
		return ""
	}
	return Clean(vals[0], false)
}

// StrAll returns all cleaned non-empty string values for the first matching key.
//
// PHP equivalent: Embed\Metas::strAll().
func (m *Metas) StrAll(keys ...string) []string {
	vals := m.Get(keys...)
	if len(vals) == 0 {
		return nil
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if c := Clean(v, false); c != "" {
			out = append(out, c)
		}
	}
	return out
}

// HTML returns the first whitespace-normalised value preserving HTML markup.
//
// PHP equivalent: Embed\Metas::html().
func (m *Metas) HTML(keys ...string) string {
	vals := m.Get(keys...)
	if len(vals) == 0 {
		return ""
	}
	return Clean(vals[0], true)
}

// Int returns the integer value of the first matching key, or nil.
//
// PHP equivalent: Embed\Metas::int().
func (m *Metas) Int(keys ...string) *int {
	vals := m.Get(keys...)
	if len(vals) == 0 {
		return nil
	}
	return parseNumericInt(vals[0])
}

// URL resolves the first matching key as an HTTP(S) URL against the page URI.
// Inner spaces are preserved and encoded, matching embed/embed's ApiTrait::url().
//
// PHP equivalent: Embed\Metas::url().
func (m *Metas) URL(keys ...string) *url.URL {
	vals := m.Get(keys...)
	if len(vals) == 0 {
		return nil
	}
	raw := cleanRawURL(vals[0])
	if raw == "" {
		return nil
	}
	u, err := m.extractor.ResolveURI(raw)
	if err != nil {
		return nil
	}
	return u
}

// Time parses the first matching key as a timestamp, or returns nil.
//
// PHP equivalent: Embed\Metas::time().
func (m *Metas) Time(keys ...string) *time.Time {
	s := m.Str(keys...)
	if s == "" {
		return nil
	}
	return parseFlexibleTime(s)
}
