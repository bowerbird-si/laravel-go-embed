// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"bytes"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"
)

var reCharset = regexp.MustCompile(`(?i)charset=(?:"|')?([^\s;"'>]+)`)

// Document wraps a parsed HTML DOM tree and provides case-insensitive element
// queries matching embed/embed's Document and QueryResult APIs.
//
// PHP equivalent: Embed\Document.
type Document struct {
	extractor *Extractor
	root      *html.Node
	limits    Limits
}

// newDocument parses raw HTML bytes into a bounded [Document], honouring
// Content-Type and HTML charset declarations and preserving line breaks at <br>.
func newDocument(extractor *Extractor, body []byte, contentType string, limits Limits) *Document {
	limits = limits.withDefaults()
	doc := &Document{
		extractor: extractor,
		limits:    limits,
	}
	if len(body) == 0 {
		return doc
	}
	if len(body) > limits.MaxHTMLBytes {
		body = body[:limits.MaxHTMLBytes]
	}

	decoded := decodeHTMLBytes(body, contentType)
	// Match embed/embed Document::__construct() preserving newlines before <br>.
	decoded = strings.ReplaceAll(decoded, "<br>", "\n<br>")
	decoded = strings.ReplaceAll(decoded, "<br ", "\n<br ")

	parsed, err := parseBoundedHTML(decoded, limits)
	if err != nil {
		return doc
	}
	doc.root = parsed
	return doc
}

func decodeHTMLBytes(body []byte, contentType string) string {
	var enc encoding.Encoding
	if m := reCharset.FindStringSubmatch(contentType); len(m) > 1 {
		cs := strings.Trim(m[1], ",")
		if cs != "" && cs != "0" {
			if e, err := htmlindex.Get(cs); err == nil {
				enc = e
			}
		}
	}
	if enc == nil {
		sniffLen := min(len(body), 8192)
		if m := reCharset.FindStringSubmatch(string(body[:sniffLen])); len(m) > 1 {
			cs := strings.Trim(m[1], ",")
			if cs != "" && cs != "0" {
				if e, err := htmlindex.Get(cs); err == nil {
					enc = e
				}
			}
		}
	}
	if enc != nil {
		if decoded, err := enc.NewDecoder().Bytes(body); err == nil {
			return string(decoded)
		}
	}
	return string(body)
}

func parseBoundedHTML(input string, limits Limits) (*html.Node, error) {
	// Pre-flight token count check so adversarial documents cannot exhaust memory.
	z := html.NewTokenizer(strings.NewReader(input))
	nodes := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		nodes++
		if nodes > limits.MaxHTMLNodes {
			return nil, &Error{
				Kind:    ErrLimitExceeded,
				Op:      "html-parse",
				Message: "HTML document exceeds maximum node limit",
			}
		}
	}
	root, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return nil, err
	}
	return root, nil
}

// Root returns the underlying parsed [*html.Node] tree (or nil for an empty document).
func (d *Document) Root() *html.Node {
	if d == nil {
		return nil
	}
	return d.root
}

// String renders the document back to HTML.
//
// PHP equivalent: Embed\Document::__toString().
func (d *Document) String() string {
	if d == nil || d.root == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := html.Render(&buf, d.root); err != nil {
		return ""
	}
	return buf.String()
}

// Select finds elements matching tagName (or "*" for any element) and optional
// case-insensitive attribute name/value filters.
//
// Supported query forms match embed/embed's internal Document::select() calls:
//   - "meta", ".//meta", "//meta"
//   - "link", ".//link", ".//link[@hreflang]"
//   - "script", ".//script"
//   - "/html", "html"
//   - ".//head/title", "head/title"
//
// PHP equivalent: Embed\Document::select().
func (d *Document) Select(query string, attrs map[string]string) *QueryResult {
	if d == nil || d.root == nil {
		return &QueryResult{extractor: d.extractor}
	}

	q := strings.TrimSpace(query)
	var nodes []*html.Node

	switch {
	case q == "/html" || q == "html":
		nodes = d.findElementsByTag("html", "", attrs)
	case q == ".//head/title" || q == "//head/title" || q == "head/title":
		nodes = d.findElementsByTag("title", "head", attrs)
	case q == ".//link[@hreflang]" || q == "//link[@hreflang]":
		raw := d.findElementsByTag("link", "", attrs)
		for _, n := range raw {
			if _, ok := getNodeAttr(n, "hreflang"); ok {
				nodes = append(nodes, n)
			}
		}
	default:
		tag := strings.TrimPrefix(q, ".//")
		tag = strings.TrimPrefix(tag, "//")
		tag = strings.TrimPrefix(tag, "/")
		parent := ""
		if idx := strings.LastIndexByte(tag, '/'); idx >= 0 {
			parent = strings.ToLower(tag[:idx])
			tag = tag[idx+1:]
		}
		tag = strings.ToLower(tag)
		nodes = d.findElementsByTag(tag, parent, attrs)
	}

	return &QueryResult{
		extractor: d.extractor,
		nodes:     nodes,
	}
}

// Link selects the first `<link>` element whose `rel` attribute matches rel
// (case-insensitively) plus any optional extra attribute filters, returning
// its resolved `href` URL.
//
// PHP equivalent: Embed\Document::link().
func (d *Document) Link(rel string, extra map[string]string) *url.URL {
	attrs := make(map[string]string, len(extra)+1)
	for k, v := range extra {
		attrs[k] = v
	}
	attrs["rel"] = rel
	return d.Select(".//link", attrs).URL("href")
}

// Remove deletes all nodes matching query from the parsed DOM tree.
//
// PHP equivalent: Embed\Document::remove().
func (d *Document) Remove(query string, attrs map[string]string) {
	res := d.Select(query, attrs)
	for _, n := range res.nodes {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
	}
}

// SelectCSS selects elements matching a CSS selector (supporting tag names,
// `#id`, `.class`, `[attr]`, `[attr=val]`, compound selectors, descendant (` `)
// and direct child (`>`) combinators, and comma-separated selector lists).
//
// PHP equivalent: Embed\Document::selectCss().
func (d *Document) SelectCSS(selector string) *QueryResult {
	if d == nil || d.root == nil {
		return &QueryResult{extractor: d.extractor}
	}
	groups := parseCSSSelectorList(selector)
	if len(groups) == 0 {
		return &QueryResult{extractor: d.extractor}
	}

	maxDepth := d.limits.MaxHTMLDepth
	if maxDepth <= 0 {
		maxDepth = DefaultLimits().MaxHTMLDepth
	}
	var matched []*html.Node
	var walk func(n *html.Node, depth int)
	walk = func(n *html.Node, depth int) {
		if n == nil || depth > maxDepth {
			return
		}
		if n.Type == html.ElementNode {
			for _, chain := range groups {
				if matchesCSSChain(n, chain) {
					matched = append(matched, n)
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, depth+1)
		}
	}
	walk(d.root, 0)
	return &QueryResult{
		extractor: d.extractor,
		nodes:     matched,
	}
}

// RemoveCSS deletes all elements matching a CSS selector from the parsed DOM tree.
//
// PHP equivalent: Embed\Document::removeCss().
func (d *Document) RemoveCSS(selector string) {
	res := d.SelectCSS(selector)
	for _, n := range res.nodes {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
	}
}

type cssAttrFilter struct {
	name   string
	hasVal bool
	val    string
}

type cssSimpleSelector struct {
	tag     string // "" or "*" matches any tag
	id      string
	classes []string
	attrs   []cssAttrFilter
}

type cssChainStep struct {
	sel        cssSimpleSelector
	directOnly bool // true if combined via '>'
}

func parseCSSSelectorList(raw string) [][]cssChainStep {
	parts := strings.Split(raw, ",")
	var out [][]cssChainStep
	for _, part := range parts {
		if chain := parseCSSChain(part); len(chain) > 0 {
			out = append(out, chain)
		}
	}
	return out
}

func parseCSSChain(raw string) []cssChainStep {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	// Tokenize respecting [...] brackets.
	var tokens []string
	var cur strings.Builder
	inBracket := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '[' {
			inBracket = true
			cur.WriteByte(c)
			continue
		}
		if c == ']' {
			inBracket = false
			cur.WriteByte(c)
			continue
		}
		if !inBracket && (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			continue
		}
		if !inBracket && c == '>' {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			tokens = append(tokens, ">")
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}

	var chain []cssChainStep
	directNext := false
	for _, tok := range tokens {
		if tok == ">" {
			directNext = true
			continue
		}
		sel := parseCSSSimple(tok)
		chain = append(chain, cssChainStep{sel: sel, directOnly: directNext})
		directNext = false
	}
	return chain
}

func parseCSSSimple(tok string) cssSimpleSelector {
	var sel cssSimpleSelector
	i := 0
	for i < len(tok) {
		switch tok[i] {
		case '#':
			i++
			start := i
			for i < len(tok) && tok[i] != '.' && tok[i] != '#' && tok[i] != '[' {
				i++
			}
			sel.id = tok[start:i]
		case '.':
			i++
			start := i
			for i < len(tok) && tok[i] != '.' && tok[i] != '#' && tok[i] != '[' {
				i++
			}
			if cls := tok[start:i]; cls != "" {
				sel.classes = append(sel.classes, cls)
			}
		case '[':
			i++
			start := i
			for i < len(tok) && tok[i] != ']' {
				i++
			}
			inside := strings.TrimSpace(tok[start:i])
			if i < len(tok) && tok[i] == ']' {
				i++
			}
			if eq := strings.IndexByte(inside, '='); eq >= 0 {
				name := strings.TrimSpace(inside[:eq])
				val := strings.Trim(strings.TrimSpace(inside[eq+1:]), `"'`)
				sel.attrs = append(sel.attrs, cssAttrFilter{name: name, hasVal: true, val: val})
			} else if inside != "" {
				sel.attrs = append(sel.attrs, cssAttrFilter{name: inside})
			}
		default:
			start := i
			for i < len(tok) && tok[i] != '.' && tok[i] != '#' && tok[i] != '[' {
				i++
			}
			sel.tag = strings.ToLower(tok[start:i])
		}
	}
	return sel
}

func matchesCSSSimple(n *html.Node, sel cssSimpleSelector) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	if sel.tag != "" && sel.tag != "*" && !strings.EqualFold(n.Data, sel.tag) {
		return false
	}
	if sel.id != "" {
		id, ok := getNodeAttr(n, "id")
		if !ok || id != sel.id {
			return false
		}
	}
	if len(sel.classes) > 0 {
		rawClass, ok := getNodeAttr(n, "class")
		if !ok {
			return false
		}
		nodeClasses := strings.Fields(rawClass)
		for _, want := range sel.classes {
			found := false
			for _, got := range nodeClasses {
				if got == want {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	for _, af := range sel.attrs {
		val, ok := getNodeAttr(n, af.name)
		if !ok {
			return false
		}
		if af.hasVal && !strings.EqualFold(val, af.val) {
			return false
		}
	}
	return true
}

func matchesCSSChain(n *html.Node, chain []cssChainStep) bool {
	if len(chain) == 0 {
		return false
	}
	last := chain[len(chain)-1]
	if !matchesCSSSimple(n, last.sel) {
		return false
	}
	if len(chain) == 1 {
		return true
	}
	if last.directOnly {
		return n.Parent != nil && matchesCSSChain(n.Parent, chain[:len(chain)-1])
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && matchesCSSChain(p, chain[:len(chain)-1]) {
			return true
		}
	}
	return false
}

func (d *Document) findElementsByTag(tag, requiredParent string, attrs map[string]string) []*html.Node {
	var out []*html.Node
	maxDepth := d.limits.MaxHTMLDepth
	if maxDepth <= 0 {
		maxDepth = DefaultLimits().MaxHTMLDepth
	}
	var walk func(n *html.Node, depth int)
	walk = func(n *html.Node, depth int) {
		if n == nil || depth > maxDepth {
			return
		}
		if n.Type == html.ElementNode && (tag == "*" || strings.EqualFold(n.Data, tag)) {
			parentOK := requiredParent == "" || (n.Parent != nil && n.Parent.Type == html.ElementNode && strings.EqualFold(n.Parent.Data, requiredParent))
			if parentOK && nodeMatchesAttrs(n, attrs) {
				out = append(out, n)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, depth+1)
		}
	}
	walk(d.root, 0)
	return out
}

func nodeMatchesAttrs(n *html.Node, attrs map[string]string) bool {
	if len(attrs) == 0 {
		return true
	}
	for wantKey, wantVal := range attrs {
		got, ok := getNodeAttr(n, wantKey)
		if !ok || !strings.EqualFold(got, wantVal) {
			return false
		}
	}
	return true
}

// getNodeAttr returns an element's attribute value by name (handling namespaced
// attributes such as `xml:lang` just like embed/embed's QueryResult::getAttribute).
func getNodeAttr(n *html.Node, name string) (string, bool) {
	if n == nil {
		return "", false
	}
	want := strings.ToLower(name)
	for _, a := range n.Attr {
		full := a.Key
		if a.Namespace != "" {
			full = a.Namespace + ":" + a.Key
		}
		if strings.ToLower(full) == want {
			return a.Val, true
		}
	}
	return "", false
}

// nodeText extracts the concatenated text content of n, matching DOMNode::$nodeValue.
func nodeText(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// QueryResult holds a sequence of matched DOM nodes and provides typed
// accessors matching embed/embed's QueryResult.
//
// PHP equivalent: Embed\QueryResult.
type QueryResult struct {
	extractor *Extractor
	nodes     []*html.Node
}

// Node returns the first matched element node, or nil if none matched.
//
// PHP equivalent: Embed\QueryResult::node().
func (q *QueryResult) Node() *html.Node {
	if q == nil || len(q.nodes) == 0 {
		return nil
	}
	return q.nodes[0]
}

// Nodes returns all matched nodes.
//
// PHP equivalent: Embed\QueryResult::nodes().
func (q *QueryResult) Nodes() []*html.Node {
	if q == nil {
		return nil
	}
	return q.nodes
}

// Filter keeps only nodes for which fn returns true and returns q.
//
// PHP equivalent: Embed\QueryResult::filter().
func (q *QueryResult) Filter(fn func(*html.Node) bool) *QueryResult {
	if q == nil {
		return nil
	}
	filtered := make([]*html.Node, 0, len(q.nodes))
	for _, n := range q.nodes {
		if fn(n) {
			filtered = append(filtered, n)
		}
	}
	q.nodes = filtered
	return q
}

// Get returns the raw text content (when attr is "") or the raw attribute value
// of the first matched node.
//
// PHP equivalent: Embed\QueryResult::get().
func (q *QueryResult) Get(attr string) (string, bool) {
	n := q.Node()
	if n == nil {
		return "", false
	}
	if attr != "" {
		return getNodeAttr(n, attr)
	}
	return nodeText(n), true
}

// GetAll returns all non-empty raw attribute values or text contents across all
// matched nodes.
//
// PHP equivalent: Embed\QueryResult::getAll().
func (q *QueryResult) GetAll(attr string) []string {
	if q == nil {
		return nil
	}
	var out []string
	for _, n := range q.nodes {
		var val string
		var ok bool
		if attr != "" {
			val, ok = getNodeAttr(n, attr)
		} else {
			val, ok = nodeText(n), true
		}
		if ok && val != "" {
			out = append(out, val)
		}
	}
	return out
}

// Str returns the cleaned string value of the first matched node (or attribute).
//
// PHP equivalent: Embed\QueryResult::str().
func (q *QueryResult) Str(attr string) string {
	raw, ok := q.Get(attr)
	if !ok {
		return ""
	}
	return Clean(raw, false)
}

// StrAll returns all non-empty cleaned string values across matched nodes.
//
// PHP equivalent: Embed\QueryResult::strAll().
func (q *QueryResult) StrAll(attr string) []string {
	raw := q.GetAll(attr)
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if cleaned := Clean(v, false); cleaned != "" {
			out = append(out, cleaned)
		}
	}
	return out
}

// Int returns the parsed integer value of the first matched node (or attribute).
//
// PHP equivalent: Embed\QueryResult::int().
func (q *QueryResult) Int(attr string) *int {
	raw, ok := q.Get(attr)
	if !ok {
		return nil
	}
	return parseNumericInt(raw)
}

// URL resolves the first matched node's text or attribute value as an HTTP(S) URL.
//
// PHP equivalent: Embed\QueryResult::url().
func (q *QueryResult) URL(attr string) *url.URL {
	raw, ok := q.Get(attr)
	if !ok || raw == "" || q.extractor == nil {
		return nil
	}
	u, err := q.extractor.ResolveURI(raw)
	if err != nil {
		return nil
	}
	return u
}

func parseNumericInt(raw string) *int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if v, err := strconv.Atoi(s); err == nil {
		return &v
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		v := int(f)
		return &v
	}
	return nil
}
