// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import "math"

// EmbedCode holds embeddable HTML markup and optional dimensions for a page.
//
// Ratio is the aspect-ratio percentage `(Height / Width) * 100` rounded to
// three decimal places when both Width and Height are non-nil and non-zero,
// matching embed/embed's EmbedCode.
//
// PHP equivalent: Embed\EmbedCode.
type EmbedCode struct {
	HTML   string   `json:"html"`
	Width  *int     `json:"width"`
	Height *int     `json:"height"`
	Ratio  *float64 `json:"ratio"`
}

// NewEmbedCode constructs an [*EmbedCode] and computes Ratio when both width
// and height are non-nil and non-zero.
//
// PHP equivalent: new Embed\EmbedCode().
func NewEmbedCode(html string, width, height *int) *EmbedCode {
	code := &EmbedCode{
		HTML:   html,
		Width:  copyIntPtr(width),
		Height: copyIntPtr(height),
	}
	if width != nil && *width != 0 && height != nil && *height != 0 {
		r := math.Round((float64(*height)/float64(*width))*100*1000) / 1000
		code.Ratio = &r
	}
	return code
}

// String returns the embed HTML markup.
//
// PHP equivalent: Embed\EmbedCode::__toString().
func (c *EmbedCode) String() string {
	if c == nil {
		return ""
	}
	return c.HTML
}

func intPtr(v int) *int {
	return &v
}

func copyIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
