// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"fmt"
	"html"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	reSchemePrefix = regexp.MustCompile(`^(\w+):`)
	reMultiSlash   = regexp.MustCompile(`/{2,}`)
	reJSessionID   = regexp.MustCompile(`(?i)^(.*)(;jsessionid=.*)$`)
	reUnicodeSpace = regexp.MustCompile(`\s+`)
)

// Clean normalises an extracted text or HTML string.
//
// When allowHTML is false, HTML entities are decoded, non-tag '<' characters
// (before a digit, whitespace, '=', or end of string) are preserved, HTML tags
// and comments are stripped, and runs of Unicode whitespace are collapsed to a
// single space. Returns the empty string when no non-whitespace text remains.
//
// PHP equivalent: Embed\clean().
func Clean(value string, allowHTML bool) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if !allowHTML {
		value = html.UnescapeString(value)
		value = stripHTMLTags(value)
	}
	value = reUnicodeSpace.ReplaceAllString(value, " ")
	return strings.TrimSpace(value)
}

// stripHTMLTags mimics PHP's strip_tags() after protecting '<' followed by a
// digit, whitespace, '=', or end-of-string (matching embed/embed issue #372).
func stripHTMLTags(s string) string {
	const sentinel = '\uE000'
	var protected strings.Builder
	protected.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '<' {
			if i+1 >= len(s) {
				protected.WriteRune(sentinel)
				i++
				continue
			}
			r, _ := utf8.DecodeRuneInString(s[i+1:])
			if (r >= '0' && r <= '9') || r == '=' || unicode.IsSpace(r) {
				protected.WriteRune(sentinel)
				i++
				continue
			}
		}
		protected.WriteByte(s[i])
		i++
	}
	in := protected.String()

	var out strings.Builder
	out.Grow(len(in))
	inTag := false
	inComment := false
	var quote byte
	for i := 0; i < len(in); i++ {
		c := in[i]
		if inComment {
			if c == '-' && i+2 < len(in) && in[i+1] == '-' && in[i+2] == '>' {
				inComment = false
				i += 2
			}
			continue
		}
		if inTag {
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				continue
			}
			if c == '"' || c == '\'' {
				quote = c
				continue
			}
			if c == '>' {
				inTag = false
			}
			continue
		}
		if c == '<' {
			if strings.HasPrefix(in[i:], "<!--") {
				inComment = true
				i += 3
				continue
			}
			inTag = true
			quote = 0
			continue
		}
		out.WriteByte(c)
	}

	return strings.ReplaceAll(out.String(), string(sentinel), "<")
}

// Attr represents an ordered HTML attribute name/value pair for [RenderHTML].
//
// Supported value types mirror PHP's Embed\html():
//   - nil or bool(false): attribute is omitted
//   - bool(true): boolean attribute written as ` name`
//   - string, int, int64, float64, fmt.Stringer: escaped as ` name="value"`
type Attr struct {
	Name  string
	Value any
}

// RenderHTML builds an HTML element string with ordered, HTML-escaped attributes.
// For `img`, it emits a self-closing tag (`<img ... />`), matching PHP's Embed\html().
//
// PHP equivalent: Embed\html().
func RenderHTML(tagName string, attrs []Attr, content string) string {
	var b strings.Builder
	b.WriteByte('<')
	b.WriteString(tagName)

	for _, a := range attrs {
		if a.Value == nil {
			continue
		}
		switch v := a.Value.(type) {
		case bool:
			if v {
				b.WriteByte(' ')
				b.WriteString(a.Name)
			}
			continue
		case *int:
			if v == nil {
				continue
			}
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(strconv.Itoa(*v))
			b.WriteByte('"')
		case int:
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(strconv.Itoa(v))
			b.WriteByte('"')
		case int64:
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(strconv.FormatInt(v, 10))
			b.WriteByte('"')
		case string:
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(htmlEscapeAttr(v))
			b.WriteByte('"')
		case *url.URL:
			if v == nil {
				continue
			}
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(htmlEscapeAttr(v.String()))
			b.WriteByte('"')
		case fmt.Stringer:
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`="`)
			b.WriteString(htmlEscapeAttr(v.String()))
			b.WriteByte('"')
		default:
			b.WriteByte(' ')
			b.WriteString(a.Name)
			b.WriteString(`=""`)
		}
	}

	if tagName == "img" {
		b.WriteString(" />")
		return b.String()
	}

	b.WriteByte('>')
	b.WriteString(content)
	b.WriteString("</")
	b.WriteString(tagName)
	b.WriteByte('>')
	return b.String()
}

// htmlEscapeAttr matches PHP's htmlspecialchars($s, ENT_QUOTES|ENT_SUBSTITUTE|ENT_HTML401)
// (in PHP 8.1+ default is ENT_QUOTES|ENT_SUBSTITUTE|ENT_HTML401; PHP 7.4 default is ENT_COMPAT,
// escaping &, ", <, >; note single quote in htmlspecialchars PHP 8 is &#039; while Go's
// html.EscapeString uses &#39;). Match PHP 8's htmlspecialchars output cleanly.
func htmlEscapeAttr(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// IsHTTP reports whether raw has no explicit scheme or uses the http or https scheme.
//
// PHP equivalent: Embed\isHttp().
func IsHTTP(raw string) bool {
	if m := reSchemePrefix.FindStringSubmatch(raw); m != nil {
		scheme := strings.ToLower(m[1])
		return scheme == "http" || scheme == "https"
	}
	return true
}

// ResolveURI resolves ref against base using embed/embed's resolution rules:
// relative paths resolve against base's path, missing host inherits base's host
// and port, missing scheme inherits base's scheme, the resulting path is
// cleaned via [CleanPath], and any fragment is stripped.
//
// PHP equivalent: Embed\resolveUri().
func ResolveURI(base, ref *url.URL) *url.URL {
	if ref == nil {
		return nil
	}
	out := *ref
	if base != nil {
		basePath := base.Path
		out.Path = ResolvePath(basePath, out.Path)
		out.RawPath = ""
		if out.Host == "" {
			out.Host = base.Host
		}
		if out.Scheme == "" {
			out.Scheme = base.Scheme
		}
	}
	out.Path = CleanPath(out.Path)
	out.RawPath = ""
	out.Fragment = ""
	out.RawFragment = ""
	return &out
}

// ResolveURIString validates that raw uses http, https, or a relative reference,
// encodes unescaped spaces (matching PSR-7 URI creation), and resolves it against base.
//
// PHP equivalent: Embed\Extractor::resolveUri().
func ResolveURIString(base *url.URL, raw string) (*url.URL, error) {
	if !IsHTTP(raw) {
		return nil, &Error{
			Kind:    ErrInvalidURL,
			Op:      "resolve-uri",
			URL:     DiagnosticURL(raw),
			Message: "URI string must use http or https scheme",
		}
	}
	// Preserve inner spaces as %20 like PSR-7 UriFactory (embed/embed issue #485).
	encoded := encodeURLSpaces(raw)
	parsed, err := url.Parse(encoded)
	if err != nil {
		return nil, &Error{
			Kind:    ErrInvalidURL,
			Op:      "resolve-uri",
			URL:     DiagnosticURL(raw),
			Message: "malformed URI",
			Err:     diagnosticCause(err),
		}
	}
	return ResolveURI(base, parsed), nil
}

// encodeURLSpaces percent-encodes raw ASCII space characters while preserving
// existing percent-escapes and URL structure.
func encodeURLSpaces(raw string) string {
	if !strings.ContainsRune(raw, ' ') {
		return raw
	}
	return strings.ReplaceAll(raw, " ", "%20")
}

// ResolvePath resolves a relative path against a base path, collapsing '.' and '..'.
//
// PHP equivalent: Embed\resolvePath().
func ResolvePath(base, p string) string {
	if p == "" {
		return ""
	}
	if p[0] == '/' {
		return p
	}
	if !strings.HasSuffix(base, "/") {
		if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
			base = base[:idx]
		} else {
			base = ""
		}
	}
	combined := base + "/" + p
	parts := strings.Split(combined, "/")
	absolutes := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			if len(absolutes) > 0 {
				absolutes = absolutes[:len(absolutes)-1]
			}
			continue
		}
		absolutes = append(absolutes, part)
	}
	return "/" + strings.Join(absolutes, "/")
}

// CleanPath collapses consecutive slashes, strips `;jsessionid=...` suffixes, and
// returns "/" for an empty path.
//
// PHP equivalent: Embed\cleanPath().
func CleanPath(p string) string {
	if p == "" {
		return "/"
	}
	p = reMultiSlash.ReplaceAllString(p, "/")
	if strings.Contains(strings.ToLower(p), ";jsessionid=") {
		p = reJSessionID.ReplaceAllString(p, "$1")
	}
	if p == "" {
		return "/"
	}
	return p
}

// MatchPath performs a case-insensitive wildcard match where '*' matches any
// sequence of characters.
//
// PHP equivalent: Embed\matchPath().
func MatchPath(pattern, subject string) bool {
	return matchWildcardFold(pattern, subject)
}

// matchWildcardFold matches subject against a '*'-wildcard pattern case-insensitively
// in O(n*m) worst-case (linear in practice) without regex allocation.
func matchWildcardFold(pattern, subject string) bool {
	p := strings.ToLower(pattern)
	s := strings.ToLower(subject)

	pi, si := 0, 0
	starIdx := -1
	matchIdx := 0

	for si < len(s) {
		if pi < len(p) && p[pi] == s[si] {
			pi++
			si++
		} else if pi < len(p) && p[pi] == '*' {
			starIdx = pi
			matchIdx = si
			pi++
		} else if starIdx != -1 {
			pi = starIdx + 1
			matchIdx++
			si = matchIdx
		} else {
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// GetDirectory returns the 0-indexed path segment after the leading slash, or ""
// if position is out of bounds. For example, GetDirectory("/wiki/Go", 1) returns "Go".
//
// PHP equivalent: Embed\getDirectory().
func GetDirectory(p string, position int) string {
	if position < 0 {
		return ""
	}
	dirs := strings.Split(p, "/")
	idx := position + 1
	if idx < 0 || idx >= len(dirs) {
		return ""
	}
	return dirs[idx]
}

// IsEmpty reports whether at least one supplied value is empty according to
// embed/embed's rules (nil, "", "0", "undefined", false, 0, 0.0, or empty slice/map).
//
// PHP equivalent: Embed\isEmpty().
func IsEmpty(values ...any) bool {
	for _, v := range values {
		switch x := v.(type) {
		case nil:
			return true
		case string:
			if x == "" || x == "0" || x == "undefined" {
				return true
			}
		case bool:
			if !x {
				return true
			}
		case int:
			if x == 0 {
				return true
			}
		case int64:
			if x == 0 {
				return true
			}
		case float64:
			if x == 0.0 {
				return true
			}
		case []string:
			if len(x) == 0 {
				return true
			}
		case []any:
			if len(x) == 0 {
				return true
			}
		case map[string]any:
			if len(x) == 0 {
				return true
			}
		}
	}
	return false
}

// RemoveURLCredentials strips any userinfo (user:pass@) from rawURL so errors
// and logs never leak embedded credentials.
func RemoveURLCredentials(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.User == nil {
		return rawURL
	}
	u.User = nil
	return u.String()
}

// pathExtension returns the lowercase file extension without leading dot,
// matching PHP's pathinfo($path, PATHINFO_EXTENSION).
func pathExtension(p string) string {
	ext := path.Ext(p)
	if ext == "" || ext == "." {
		return ""
	}
	return ext[1:]
}

// ucfirst uppercases the first byte/rune of an ASCII or UTF-8 string, matching PHP ucfirst().
func ucfirst(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// parseFlexibleTime parses common ISO-8601, RFC3339, RFC1123, RFC822, SQL,
// date-only, and Unix timestamp formats, returning nil if parsing fails or if
// the resulting Unix timestamp is <= 0 (matching embed/embed's ApiTrait::time()).
func parseFlexibleTime(raw string) *time.Time {
	s := Clean(raw, false)
	if s == "" {
		return nil
	}
	if isAllASCIIDigits(s) {
		sec, err := strconv.ParseInt(s, 10, 64)
		if err == nil && sec > 0 {
			t := time.Unix(sec, 0).UTC()
			return &t
		}
		return nil
	}

	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999-0700",
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05-0700",
		"2006-01-02 15:04:05 MST",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC850,
		time.ANSIC,
		time.UnixDate,
		time.RubyDate,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
		"2 Jan 2006 15:04:05 -0700",
		"2 Jan 2006 15:04:05 MST",
		"January 2, 2006",
		"Jan 2, 2006",
		"2 January 2006",
		"2 Jan 2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			if t.Unix() > 0 {
				return &t
			}
			return nil
		}
	}
	return nil
}

func isAllASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// cleanRawURL removes tabs, CR, and LF and trims spaces while keeping inner
// spaces intact (matching embed/embed's ApiTrait::rawUrl()).
func cleanRawURL(raw string) string {
	s := strings.NewReplacer("\t", "", "\r", "", "\n", "").Replace(raw)
	return strings.TrimSpace(s)
}
