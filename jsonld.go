// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reSchemeIRI  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)
	reCompactPre = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*$`)
)

var jsonLDKeywords = map[string]struct{}{
	"@base":      {},
	"@container": {},
	"@context":   {},
	"@direction": {},
	"@graph":     {},
	"@id":        {},
	"@import":    {},
	"@included":  {},
	"@index":     {},
	"@json":      {},
	"@language":  {},
	"@list":      {},
	"@nest":      {},
	"@none":      {},
	"@prefix":    {},
	"@propagate": {},
	"@protected": {},
	"@reverse":   {},
	"@set":       {},
	"@type":      {},
	"@value":     {},
	"@version":   {},
	"@vocab":     {},
}

var schemaOrgHosts = map[string]struct{}{
	"schema.org":            {},
	"www.schema.org":        {},
	"schema.googleapis.com": {},
}

// JSONLDDocumentLoader resolves JSON-LD `@context` references without ever
// touching the network or the local filesystem.
//
// Bundled schema.org context URLs resolve to `{"@context":{"@vocab":"http://schema.org/"}}`.
// Inline JSON objects/arrays are parsed directly. Every other remote URL or
// filesystem path returns [ErrJSONLD].
//
// PHP equivalent: Embed\JsonLd\DocumentLoader.
type JSONLDDocumentLoader struct{}

// LoadDocument resolves ctxRef strictly offline.
//
// PHP equivalent: Embed\JsonLd\DocumentLoader::loadDocument().
func (JSONLDDocumentLoader) LoadDocument(ctxRef string) (any, error) {
	trimmed := strings.TrimSpace(ctxRef)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var doc any
		if err := json.Unmarshal([]byte(trimmed), &doc); err != nil {
			return nil, &Error{
				Kind:    ErrJSONLD,
				Op:      "jsonld-load",
				Message: "invalid inline JSON-LD context",
				Err:     err,
			}
		}
		return doc, nil
	}

	if isSchemaOrgContextURL(trimmed) {
		return map[string]any{
			"@context": map[string]any{
				"@vocab": "http://schema.org/",
			},
		}, nil
	}

	return nil, &Error{
		Kind:    ErrJSONLD,
		Op:      "jsonld-load",
		Message: "remote JSON-LD documents are not loaded",
	}
}

func isSchemaOrgContextURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	if u.User != nil {
		return false
	}
	if rawPort := u.Port(); rawPort != "" {
		defaultPort := "80"
		if scheme == "https" {
			defaultPort = "443"
		}
		if rawPort != defaultPort {
			return false
		}
	}
	host := strings.ToLower(u.Hostname())
	if _, ok := schemaOrgHosts[host]; !ok {
		return false
	}
	return isSchemaContextPath(u.Path)
}

func isSchemaContextPath(p string) bool {
	norm := strings.ToLower(strings.TrimRight(p, "/"))
	if isBundledSchemaPath(norm) {
		return true
	}
	if !strings.HasSuffix(norm, ".jsonld") {
		return false
	}
	without := strings.TrimRight(strings.TrimSuffix(norm, ".jsonld"), "/")
	return isBundledSchemaPath(without)
}

func isBundledSchemaPath(p string) bool {
	return p == "" || p == "/docs/jsonldcontext.json" || p == "/docs/jsonldcontext.jsonld"
}

type jsonLDTerm struct {
	id  string
	typ string
}

type jsonLDContext struct {
	vocab    string
	language string
	terms    map[string]jsonLDTerm
}

func emptyJSONLDContext() jsonLDContext {
	return jsonLDContext{
		terms: make(map[string]jsonLDTerm),
	}
}

func (c jsonLDContext) clone() jsonLDContext {
	terms := make(map[string]jsonLDTerm, len(c.terms))
	for k, v := range c.terms {
		terms[k] = v
	}
	return jsonLDContext{
		vocab:    c.vocab,
		language: c.language,
		terms:    terms,
	}
}

// ExpandJSONLD expands compact JSON-LD data into a flattened list of expanded
// schema.org nodes, matching embed/embed's Embed\JsonLd\Expander::expand().
//
// Expansion depth and node count are bounded by limits.
func ExpandJSONLD(data any, limits Limits) ([]map[string]any, error) {
	limits = limits.withDefaults()
	exp := &jsonLDExpander{
		maxDepth: limits.MaxJSONDepth,
		maxNodes: limits.MaxJSONLDNodes,
	}
	expanded, err := exp.expandElement(data, emptyJSONLDContext(), 0)
	if err != nil {
		return nil, err
	}
	var nodes []map[string]any
	exp.walkNodes(expanded, &nodes, 0)
	return nodes, nil
}

type jsonLDExpander struct {
	maxDepth int
	maxNodes int
}

func (e *jsonLDExpander) expandElement(elem any, ctx jsonLDContext, depth int) (any, error) {
	if depth > e.maxDepth {
		return nil, &Error{Kind: ErrLimitExceeded, Op: "jsonld-expand", Message: "JSON-LD nesting depth exceeded"}
	}
	if elem == nil {
		return nil, nil
	}

	switch v := elem.(type) {
	case string, float64, int, int64, bool:
		return valueObject(v, ctx), nil
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			exp, err := e.expandElement(item, ctx, depth+1)
			if err != nil {
				return nil, err
			}
			if exp != nil {
				out = append(out, exp)
			}
		}
		return out, nil
	case map[string]any:
		if rawCtx, hasCtx := v["@context"]; hasCtx {
			var err error
			ctx, err = e.processContext(rawCtx, ctx, depth+1)
			if err != nil {
				return nil, err
			}
		}
		if _, hasVal := v["@value"]; hasVal {
			return expandValueObject(v, ctx), nil
		}
		if listVal, hasList := v["@list"]; hasList {
			return e.expandElement(listVal, ctx, depth+1)
		}
		if setVal, hasSet := v["@set"]; hasSet {
			return e.expandElement(setVal, ctx, depth+1)
		}

		node := make(map[string]any)
		if idStr, ok := v["@id"].(string); ok && idStr != "" {
			node["@id"] = expandIRI(idStr, ctx, false)
		}
		if rawType, ok := v["@type"]; ok {
			var types []any
			if s, isSlice := rawType.([]any); isSlice {
				types = s
			} else {
				types = []any{rawType}
			}
			var expandedTypes []string
			for _, t := range types {
				if ts, ok := t.(string); ok && ts != "" {
					expandedTypes = append(expandedTypes, expandIRI(ts, ctx, true))
				}
			}
			if len(expandedTypes) > 0 {
				node["@type"] = expandedTypes
			}
		}
		if rawGraph, ok := v["@graph"]; ok {
			switch rawGraph.(type) {
			case []any, map[string]any:
				g, err := e.expandElement(rawGraph, ctx, depth+1)
				if err != nil {
					return nil, err
				}
				node["@graph"] = asList(g)
			}
		}

		for key, val := range v {
			if key == "" {
				continue
			}
			if _, isKW := jsonLDKeywords[key]; isKW {
				continue
			}
			prop := expandIRI(key, ctx, true)
			if prop == "" {
				continue
			}
			if _, isKW := jsonLDKeywords[prop]; isKW {
				continue
			}
			termType := ""
			if term, ok := ctx.terms[key]; ok {
				termType = term.typ
			}
			expandedVals, err := e.expandPropertyValue(val, ctx, termType, depth+1)
			if err != nil {
				return nil, err
			}
			if len(expandedVals) == 0 {
				continue
			}
			node[prop] = expandedVals
		}
		return node, nil
	default:
		return nil, &Error{Kind: ErrJSONLD, Op: "jsonld-expand", Message: "invalid JSON-LD value"}
	}
}

func (e *jsonLDExpander) expandPropertyValue(val any, ctx jsonLDContext, termType string, depth int) ([]any, error) {
	if val == nil {
		return nil, nil
	}
	var items []any
	if s, ok := val.([]any); ok {
		items = s
	} else {
		items = []any{val}
	}

	out := make([]any, 0, len(items))
	for _, item := range items {
		if termType == "@id" {
			if str, ok := item.(string); ok && str != "" {
				out = append(out, map[string]any{"@id": expandIRI(str, ctx, false)})
				continue
			}
		}
		exp, err := e.expandElement(item, ctx, depth+1)
		if err != nil {
			return nil, err
		}
		if exp == nil {
			continue
		}
		if list, ok := exp.([]any); ok {
			out = append(out, list...)
			continue
		}
		out = append(out, exp)
	}
	return out, nil
}

func expandValueObject(elem map[string]any, ctx jsonLDContext) map[string]any {
	val := map[string]any{"@value": elem["@value"]}
	if lang, ok := elem["@language"].(string); ok {
		val["@language"] = lang
	} else if _, isStr := elem["@value"].(string); isStr && ctx.language != "" {
		val["@language"] = ctx.language
	}
	if typ, ok := elem["@type"].(string); ok {
		val["@type"] = expandIRI(typ, ctx, true)
	}
	return val
}

func valueObject(v any, ctx jsonLDContext) map[string]any {
	res := map[string]any{"@value": v}
	if _, isStr := v.(string); isStr && ctx.language != "" {
		res["@language"] = ctx.language
	}
	return res
}

func (e *jsonLDExpander) processContext(raw any, ctx jsonLDContext, depth int) (jsonLDContext, error) {
	if depth > e.maxDepth {
		return ctx, &Error{Kind: ErrLimitExceeded, Op: "jsonld-context", Message: "JSON-LD context depth exceeded"}
	}
	if raw == nil {
		return emptyJSONLDContext(), nil
	}

	switch c := raw.(type) {
	case string:
		doc, err := (JSONLDDocumentLoader{}).LoadDocument(c)
		if err != nil {
			return ctx, err
		}
		if obj, ok := doc.(map[string]any); ok {
			if inner, has := obj["@context"]; has {
				return e.processContext(inner, ctx, depth+1)
			}
		}
		return e.processContext(doc, ctx, depth+1)
	case []any:
		cur := ctx.clone()
		for _, item := range c {
			var err error
			cur, err = e.processContext(item, cur, depth+1)
			if err != nil {
				return cur, err
			}
		}
		return cur, nil
	case map[string]any:
		cur := ctx.clone()
		if rawVocab, has := c["@vocab"]; has {
			if rawVocab == nil || rawVocab == "" {
				cur.vocab = ""
			} else if vs, ok := rawVocab.(string); ok {
				cur.vocab = vs
			} else {
				return cur, &Error{Kind: ErrJSONLD, Op: "jsonld-context", Message: "invalid JSON-LD @vocab"}
			}
		}
		if rawLang, has := c["@language"]; has {
			if ls, ok := rawLang.(string); ok {
				cur.language = ls
			} else {
				cur.language = ""
			}
		}
		for term, def := range c {
			if term == "" {
				continue
			}
			if _, isKW := jsonLDKeywords[term]; isKW {
				continue
			}
			if defStr, ok := def.(string); ok && defStr != "" {
				cur.terms[term] = jsonLDTerm{
					id: expandIRI(defStr, cur, true),
				}
				continue
			}
			defMap, ok := def.(map[string]any)
			if !ok {
				continue
			}
			idVal := term
			if rawID, has := defMap["@id"]; has {
				if idStr, ok := rawID.(string); ok && idStr != "" {
					idVal = idStr
				} else {
					continue
				}
			}
			typVal := ""
			if ts, ok := defMap["@type"].(string); ok {
				typVal = ts
			}
			cur.terms[term] = jsonLDTerm{
				id:  expandIRI(idVal, cur, true),
				typ: typVal,
			}
		}
		return cur, nil
	default:
		return ctx, &Error{Kind: ErrJSONLD, Op: "jsonld-context", Message: "invalid JSON-LD context"}
	}
}

func expandIRI(value string, ctx jsonLDContext, relativeToVocab bool) string {
	if value == "" {
		return value
	}
	if _, isKW := jsonLDKeywords[value]; isKW {
		return value
	}
	if term, ok := ctx.terms[value]; ok {
		return term.id
	}
	if reSchemeIRI.MatchString(value) {
		return value
	}
	if colon := strings.IndexByte(value, ':'); colon >= 0 {
		prefix := value[:colon]
		suffix := value[colon+1:]
		if term, ok := ctx.terms[prefix]; ok && !strings.HasPrefix(suffix, "//") {
			return term.id + suffix
		}
		if reCompactPre.MatchString(prefix) {
			return value
		}
	}
	if relativeToVocab && ctx.vocab != "" {
		return ctx.vocab + value
	}
	return value
}

func (e *jsonLDExpander) walkNodes(expanded any, nodes *[]map[string]any, depth int) {
	if expanded == nil || depth > e.maxDepth || len(*nodes) >= e.maxNodes {
		return
	}
	switch v := expanded.(type) {
	case []any:
		for _, item := range v {
			if len(*nodes) >= e.maxNodes {
				return
			}
			e.walkNodes(item, nodes, depth+1)
		}
	case map[string]any:
		if _, hasVal := v["@value"]; hasVal {
			return
		}
		if rawGraph, hasGraph := v["@graph"]; hasGraph {
			hasOther := false
			for k := range v {
				if k != "@graph" && k != "@id" && k != "@type" {
					hasOther = true
					break
				}
			}
			if hasOther && len(*nodes) < e.maxNodes {
				*nodes = append(*nodes, v)
			}
			e.walkNodes(rawGraph, nodes, depth+1)
			return
		}
		*nodes = append(*nodes, v)
		for k, child := range v {
			if k == "@id" || k == "@type" {
				continue
			}
			if len(*nodes) >= e.maxNodes {
				return
			}
			e.walkNodes(child, nodes, depth+1)
		}
	}
}

func asList(v any) []any {
	if v == nil {
		return nil
	}
	if s, ok := v.([]any); ok {
		return s
	}
	return []any{v}
}

// LinkedData extracts and queries `<script type="application/ld+json">` Schema.org
// metadata from the HTML document without making any network or filesystem requests.
//
// PHP equivalent: Embed\LinkedData.
type LinkedData struct {
	extractor   *Extractor
	loaded      bool
	data        map[string]any
	allData     []map[string]any
	graphLoaded bool
	graph       []map[string]any
}

func newLinkedData(extractor *Extractor) *LinkedData {
	return &LinkedData{extractor: extractor}
}

// All returns the selected primary JSON-LD object (matching embed/embed's
// LinkedData::all(), preferring the node whose mainEntityOfPage matches the
// extracted URI, or the first valid JSON-LD object).
//
// PHP equivalent: Embed\LinkedData::all().
func (l *LinkedData) All() map[string]any {
	if !l.loaded {
		l.loaded = true
		l.data = l.fetchData()
	}
	return l.data
}

// GetAll returns every decoded JSON-LD object across all `<script type="application/ld+json">`
// blocks on the page.
//
// PHP equivalent: Embed\LinkedData::getAll().
func (l *LinkedData) GetAll() []map[string]any {
	_ = l.All()
	return l.allData
}

func (l *LinkedData) fetchData() map[string]any {
	l.allData = nil
	doc := l.extractor.Document()
	if doc == nil {
		return nil
	}
	limits := l.extractor.limits.withDefaults()
	scripts := doc.Select(".//script", map[string]string{"type": "application/ld+json"}).StrAll("")
	if len(scripts) == 0 {
		return nil
	}
	if len(scripts) > limits.MaxJSONLDBlocks {
		scripts = scripts[:limits.MaxJSONLDBlocks]
	}

	var primary map[string]any
	reqURI := ""
	if l.extractor.uri != nil {
		reqURI = l.extractor.uri.String()
	}

	for _, raw := range scripts {
		if len(raw) > limits.MaxJSONBytes {
			continue
		}
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			continue
		}
		var list []map[string]any
		switch d := decoded.(type) {
		case map[string]any:
			if len(d) > 0 {
				list = []map[string]any{d}
			}
		case []any:
			for _, elem := range d {
				if obj, ok := elem.(map[string]any); ok {
					list = append(list, obj)
				}
			}
		}
		for _, node := range list {
			if primary == nil {
				primary = node
			} else if meop, ok := node["mainEntityOfPage"]; ok {
				meopURL := ""
				switch m := meop.(type) {
				case string:
					meopURL = m
				case map[string]any:
					if id, ok := m["@id"].(string); ok {
						meopURL = id
					}
				}
				if meopURL != "" && meopURL == reqURI {
					primary = node
				}
			}
		}
		l.allData = append(l.allData, list...)
	}
	return primary
}

func (l *LinkedData) getGraph() []map[string]any {
	if l.graphLoaded {
		return l.graph
	}
	l.graphLoaded = true
	primary := l.All()
	if len(primary) == 0 {
		return nil
	}
	graph, err := ExpandJSONLD(primary, l.extractor.limits)
	if err != nil {
		l.graph = nil
		return nil
	}
	l.graph = graph
	return l.graph
}

// Get looks up dot-separated Schema.org property paths (for example "datePublished"
// or "image.url") across the expanded JSON-LD graph, returning the first non-empty value.
//
// PHP equivalent: Embed\LinkedData::get().
func (l *LinkedData) Get(keys ...string) any {
	graph := l.getGraph()
	if len(graph) == 0 {
		return nil
	}
	for _, key := range keys {
		subkeys := strings.Split(key, ".")
		for _, node := range graph {
			val := getLDValue(node, subkeys...)
			if !isEmptyLDValue(val) {
				return val
			}
		}
	}
	return nil
}

// Str returns the first cleaned string value for keys.
//
// PHP equivalent: Embed\LinkedData::str().
func (l *LinkedData) Str(keys ...string) string {
	return anyToCleanString(l.Get(keys...), false)
}

// StrAll returns all cleaned string values for keys.
//
// PHP equivalent: Embed\LinkedData::strAll().
func (l *LinkedData) StrAll(keys ...string) []string {
	return anyToCleanStrings(l.Get(keys...))
}

// HTML returns the first HTML-preserving cleaned string value for keys.
//
// PHP equivalent: Embed\LinkedData::html().
func (l *LinkedData) HTML(keys ...string) string {
	return anyToCleanString(l.Get(keys...), true)
}

// Int returns the integer value for keys, or nil.
//
// PHP equivalent: Embed\LinkedData::int().
func (l *LinkedData) Int(keys ...string) *int {
	return anyToInt(l.Get(keys...))
}

// URL resolves the first matching key as an HTTP(S) URL against the page URI.
//
// PHP equivalent: Embed\LinkedData::url().
func (l *LinkedData) URL(keys ...string) *url.URL {
	raw := anyToRawURL(l.Get(keys...))
	if raw == "" {
		return nil
	}
	u, err := l.extractor.ResolveURI(raw)
	if err != nil {
		return nil
	}
	return u
}

// Time parses the first matching key as a timestamp, or returns nil.
//
// PHP equivalent: Embed\LinkedData::time().
func (l *LinkedData) Time(keys ...string) *time.Time {
	s := l.Str(keys...)
	if s == "" {
		return nil
	}
	return parseFlexibleTime(s)
}

func getLDValue(node any, keys ...string) any {
	cur := node
	for _, key := range keys {
		if slice, ok := cur.([]any); ok {
			if len(slice) == 0 {
				return nil
			}
			cur = slice[0]
		}
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		if _, hasVal := obj["@value"]; hasVal {
			return nil
		}
		prop := "http://schema.org/" + key
		next, exists := obj[prop]
		if !exists {
			return nil
		}
		if slice, ok := next.([]any); ok && len(slice) == 1 {
			next = slice[0]
		}
		cur = next
	}
	return detectLDValue(cur)
}

func detectLDValue(val any) any {
	switch v := val.(type) {
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, detectLDValue(item))
		}
		return out
	case string, float64, int, int64, bool:
		return v
	case map[string]any:
		if inner, has := v["@value"]; has {
			switch inner.(type) {
			case string, float64, int, int64, bool:
				return inner
			default:
				return nil
			}
		}
		if id, ok := v["@id"].(string); ok {
			return id
		}
		return nil
	default:
		return nil
	}
}

func isEmptyLDValue(val any) bool {
	if val == nil {
		return true
	}
	switch v := val.(type) {
	case string:
		return v == ""
	case bool:
		return !v
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	default:
		return false
	}
}

// Shared conversion helpers used by LinkedData, OEmbed, and provider JSON APIs.

func anyToCleanString(val any, allowHTML bool) string {
	if slice, ok := val.([]any); ok {
		if len(slice) == 0 {
			return ""
		}
		val = slice[0]
	}
	if slice, ok := val.([]string); ok {
		if len(slice) == 0 {
			return ""
		}
		val = slice[0]
	}
	switch v := val.(type) {
	case string:
		return Clean(v, allowHTML)
	case int:
		return Clean(strconv.Itoa(v), allowHTML)
	case int64:
		return Clean(strconv.FormatInt(v, 10), allowHTML)
	case float64:
		return Clean(strconv.FormatFloat(v, 'f', -1, 64), allowHTML)
	case bool:
		if v {
			return "1"
		}
		return ""
	default:
		return ""
	}
}

func anyToCleanStrings(val any) []string {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case string:
		if c := Clean(v, false); c != "" {
			return []string{c}
		}
		return nil
	case []string:
		var out []string
		for _, item := range v {
			if c := Clean(item, false); c != "" {
				out = append(out, c)
			}
		}
		return out
	case []any:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				if c := Clean(s, false); c != "" {
					out = append(out, c)
				}
			}
		}
		return out
	default:
		return nil
	}
}

func anyToInt(val any) *int {
	if slice, ok := val.([]any); ok {
		if len(slice) == 0 {
			return nil
		}
		val = slice[0]
	}
	switch v := val.(type) {
	case int:
		x := v
		return &x
	case int64:
		x := int(v)
		return &x
	case float64:
		x := int(v)
		return &x
	case string:
		return parseNumericInt(v)
	default:
		return nil
	}
}

func anyToRawURL(val any) string {
	if slice, ok := val.([]any); ok {
		if len(slice) == 0 {
			return ""
		}
		val = slice[0]
	}
	if s, ok := val.(string); ok {
		return cleanRawURL(s)
	}
	return ""
}

func mapPathGet(root map[string]any, keys ...string) any {
	var cur any = root
	for _, k := range keys {
		switch m := cur.(type) {
		case map[string]any:
			next, ok := m[k]
			if !ok {
				return nil
			}
			cur = next
		case []any:
			idx, err := strconv.Atoi(k)
			if err != nil || idx < 0 || idx >= len(m) {
				return nil
			}
			cur = m[idx]
		default:
			return nil
		}
	}
	return cur
}

func fmtScalar(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "1"
		}
		return "0"
	default:
		return fmt.Sprint(x)
	}
}
