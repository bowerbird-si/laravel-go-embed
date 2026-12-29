// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import "fmt"

const (
	// MaxAllowedRedirects is the hard ceiling enforced on redirect counts,
	// matching embed/embed's CurlDispatcher redirect cap.
	MaxAllowedRedirects = 50
)

// Limits bounds untrusted HTTP, HTML, JSON-LD, JSON, and XML inputs to protect
// memory and CPU.
type Limits struct {
	// MaxResponseBytes caps both raw wire bytes and decompressed body bytes for
	// any single HTTP response. Default: 5,000,000 bytes.
	MaxResponseBytes int64
	// MaxRedirects caps HTTP redirect hops followed per request. Default: 10.
	MaxRedirects int
	// MaxURLLength caps URLs accepted for fetching or URI resolution. Default: 8,192 bytes.
	MaxURLLength int
	// MaxHTMLBytes caps HTML input parsed into a [Document]. Default: 5 MiB.
	MaxHTMLBytes int
	// MaxHTMLNodes caps total HTML nodes parsed into a [Document]. Default: 100,000.
	MaxHTMLNodes int
	// MaxHTMLDepth caps HTML tree traversal depth. Default: 256.
	MaxHTMLDepth int
	// MaxJSONBytes caps JSON/JSON-LD payloads decoded from pages or APIs. Default: 2 MiB.
	MaxJSONBytes int
	// MaxJSONDepth caps nesting depth during JSON-LD expansion. Default: 64.
	MaxJSONDepth int
	// MaxJSONLDBlocks caps <script type="application/ld+json"> blocks processed per page. Default: 64.
	MaxJSONLDBlocks int
	// MaxJSONLDNodes caps flattened nodes produced during JSON-LD expansion. Default: 4,096.
	MaxJSONLDNodes int
	// MaxXMLBytes caps oEmbed XML response payloads. Default: 1 MiB.
	MaxXMLBytes int
	// MaxXMLElements caps elements decoded from an oEmbed XML response. Default: 10,000.
	MaxXMLElements int
}

// DefaultLimits returns conservative security defaults for untrusted web pages.
func DefaultLimits() Limits {
	return Limits{
		MaxResponseBytes: 5_000_000,
		MaxRedirects:     10,
		MaxURLLength:     8192,
		MaxHTMLBytes:     5 << 20,
		MaxHTMLNodes:     100000,
		MaxHTMLDepth:     256,
		MaxJSONBytes:     2 << 20,
		MaxJSONDepth:     64,
		MaxJSONLDBlocks:  64,
		MaxJSONLDNodes:   4096,
		MaxXMLBytes:      1 << 20,
		MaxXMLElements:   10000,
	}
}

// Validate checks that every configured limit is non-negative and within sane bounds.
func (l Limits) Validate() error {
	if l.MaxResponseBytes < 0 {
		return &Error{Kind: ErrInvalidConfig, Op: "limits", Message: fmt.Sprintf("MaxResponseBytes must be >= 0 (got %d)", l.MaxResponseBytes)}
	}
	if l.MaxRedirects < 0 || l.MaxRedirects > MaxAllowedRedirects {
		return &Error{Kind: ErrInvalidConfig, Op: "limits", Message: fmt.Sprintf("MaxRedirects must be between 0 and %d (got %d)", MaxAllowedRedirects, l.MaxRedirects)}
	}
	for _, pair := range []struct {
		name string
		val  int
	}{
		{"MaxURLLength", l.MaxURLLength},
		{"MaxHTMLBytes", l.MaxHTMLBytes},
		{"MaxHTMLNodes", l.MaxHTMLNodes},
		{"MaxHTMLDepth", l.MaxHTMLDepth},
		{"MaxJSONBytes", l.MaxJSONBytes},
		{"MaxJSONDepth", l.MaxJSONDepth},
		{"MaxJSONLDBlocks", l.MaxJSONLDBlocks},
		{"MaxJSONLDNodes", l.MaxJSONLDNodes},
		{"MaxXMLBytes", l.MaxXMLBytes},
		{"MaxXMLElements", l.MaxXMLElements},
	} {
		if pair.val < 0 {
			return &Error{Kind: ErrInvalidConfig, Op: "limits", Message: fmt.Sprintf("%s must be >= 0 (got %d)", pair.name, pair.val)}
		}
	}
	return nil
}

// withDefaults returns a copy of l where any non-positive field is replaced by [DefaultLimits].
func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	if l.MaxResponseBytes <= 0 {
		l.MaxResponseBytes = d.MaxResponseBytes
	}
	if l.MaxRedirects <= 0 {
		l.MaxRedirects = d.MaxRedirects
	}
	if l.MaxRedirects > MaxAllowedRedirects {
		l.MaxRedirects = MaxAllowedRedirects
	}
	if l.MaxURLLength <= 0 {
		l.MaxURLLength = d.MaxURLLength
	}
	if l.MaxHTMLBytes <= 0 {
		l.MaxHTMLBytes = d.MaxHTMLBytes
	}
	if l.MaxHTMLNodes <= 0 {
		l.MaxHTMLNodes = d.MaxHTMLNodes
	}
	if l.MaxHTMLDepth <= 0 {
		l.MaxHTMLDepth = d.MaxHTMLDepth
	}
	if l.MaxJSONBytes <= 0 {
		l.MaxJSONBytes = d.MaxJSONBytes
	}
	if l.MaxJSONDepth <= 0 {
		l.MaxJSONDepth = d.MaxJSONDepth
	}
	if l.MaxJSONLDBlocks <= 0 {
		l.MaxJSONLDBlocks = d.MaxJSONLDBlocks
	}
	if l.MaxJSONLDNodes <= 0 {
		l.MaxJSONLDNodes = d.MaxJSONLDNodes
	}
	if l.MaxXMLBytes <= 0 {
		l.MaxXMLBytes = d.MaxXMLBytes
	}
	if l.MaxXMLElements <= 0 {
		l.MaxXMLElements = d.MaxXMLElements
	}
	return l
}
