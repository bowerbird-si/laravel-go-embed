// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"time"
)

// DetectorFunc computes a custom detector value for an [Extractor].
//
// PHP equivalent: Embed\Detectors\Detector::detect().
type DetectorFunc func(*Extractor) any

type detectorHooks struct {
	authorName    func(*Extractor) string
	authorURL     func(*Extractor) *url.URL
	cms           func(*Extractor) string
	code          func(*Extractor) *EmbedCode
	description   func(*Extractor) string
	favicon       func(*Extractor) *url.URL
	feeds         func(*Extractor) []*url.URL
	icon          func(*Extractor) *url.URL
	image         func(*Extractor) *url.URL
	keywords      func(*Extractor) []string
	language      func(*Extractor) string
	languages     func(*Extractor) map[string]*url.URL
	license       func(*Extractor) string
	providerName  func(*Extractor) string
	providerURL   func(*Extractor) *url.URL
	publishedTime func(*Extractor) *time.Time
	redirect      func(*Extractor) *url.URL
	title         func(*Extractor) string
	url           func(*Extractor) *url.URL
}

// Extractor holds the fetched page state and lazily computes all 19 standard
// metadata properties plus any registered custom detectors.
//
// Each detector caches its computed value on first access, matching embed/embed.
//
// PHP equivalent: Embed\Extractor.
type Extractor struct {
	ctx        context.Context
	uri        *url.URL
	requestURI *url.URL
	response   *HTTPResponse
	client     HTTPClient
	limits     Limits

	document   *Document
	oembed     *OEmbed
	linkedData *LinkedData
	metas      *Metas
	api        *ProviderAPI

	settings        map[string]any
	hooks           detectorHooks
	customDetectors map[string]DetectorFunc
	customCache     map[string]any

	// Per-detector lazy memoization flags and cached values.
	hasAuthorName    bool
	authorName       string
	hasAuthorURL     bool
	authorURL        *url.URL
	hasCMS           bool
	cms              string
	hasCode          bool
	code             *EmbedCode
	hasDescription   bool
	description      string
	hasFavicon       bool
	favicon          *url.URL
	hasFeeds         bool
	feeds            []*url.URL
	hasIcon          bool
	icon             *url.URL
	hasImage         bool
	image            *url.URL
	hasKeywords      bool
	keywords         []string
	hasLanguage      bool
	language         string
	hasLanguages     bool
	languages        map[string]*url.URL
	hasLicense       bool
	license          string
	hasProviderName  bool
	providerName     string
	hasProviderURL   bool
	providerURL      *url.URL
	hasPublishedTime bool
	publishedTime    *time.Time
	hasRedirect      bool
	redirect         *url.URL
	hasTitle         bool
	title            string
	hasURL           bool
	urlVal           *url.URL
}

func newExtractor(ctx context.Context, uri, requestURI *url.URL, resp *HTTPResponse, client HTTPClient, limits Limits, settings map[string]any) *Extractor {
	e := &Extractor{
		ctx:             ctx,
		uri:             cloneURL(uri),
		requestURI:      cloneURL(requestURI),
		response:        resp,
		client:          client,
		limits:          limits.withDefaults(),
		settings:        cloneSettings(settings),
		customDetectors: make(map[string]DetectorFunc),
		customCache:     make(map[string]any),
	}
	e.oembed = newOEmbed(e)
	e.linkedData = newLinkedData(e)
	e.metas = newMetas(e)
	return e
}

// Document returns the lazily parsed HTML [Document] for the response body.
//
// PHP equivalent: Embed\Extractor::getDocument().
func (e *Extractor) Document() *Document {
	if e.document == nil {
		var body []byte
		var ct string
		if e.response != nil {
			body = e.response.Body
			ct = e.response.Headers.Get("Content-Type")
		}
		e.document = newDocument(e, body, ct, e.limits)
	}
	return e.document
}

// OEmbed returns the page's [OEmbed] helper.
//
// PHP equivalent: Embed\Extractor::getOEmbed().
func (e *Extractor) OEmbed() *OEmbed {
	return e.oembed
}

// LinkedData returns the page's JSON-LD [LinkedData] helper.
//
// PHP equivalent: Embed\Extractor::getLinkedData().
func (e *Extractor) LinkedData() *LinkedData {
	return e.linkedData
}

// Metas returns the page's HTML `<meta>` [Metas] helper.
//
// PHP equivalent: Embed\Extractor::getMetas().
func (e *Extractor) Metas() *Metas {
	return e.metas
}

// API returns the provider-specific JSON [ProviderAPI] when the matched adapter
// uses one (Archive, Gist, ImageShack, Kick, Twitter, Wikipedia), or nil.
func (e *Extractor) API() *ProviderAPI {
	return e.api
}

// URI returns the final resolved page URL after redirects.
//
// PHP equivalent: Embed\Extractor::getUri().
func (e *Extractor) URI() *url.URL {
	return cloneURL(e.uri)
}

// RequestURI returns the initial requested URL before redirects.
//
// PHP equivalent: Embed\Extractor::getRequest()->getUri().
func (e *Extractor) RequestURI() *url.URL {
	return cloneURL(e.requestURI)
}

// Response returns the underlying [*HTTPResponse].
//
// PHP equivalent: Embed\Extractor::getResponse().
func (e *Extractor) Response() *HTTPResponse {
	return e.response
}

// Settings returns a shallow copy of the extractor's settings map.
//
// PHP equivalent: Embed\Extractor::getSettings().
func (e *Extractor) Settings() map[string]any {
	return cloneSettings(e.settings)
}

// Setting returns the setting value for key, or nil if unset.
//
// PHP equivalent: Embed\Extractor::getSetting().
func (e *Extractor) Setting(key string) any {
	if e.settings == nil {
		return nil
	}
	return e.settings[key]
}

// SetSettings replaces the extractor's settings map.
//
// PHP equivalent: Embed\Extractor::setSettings().
func (e *Extractor) SetSettings(settings map[string]any) {
	e.settings = cloneSettings(settings)
}

// ResolveURI resolves a relative or absolute HTTP(S) URI string against the
// extracted page URI. Non-HTTP(S) schemes return [ErrInvalidURL].
//
// PHP equivalent: Embed\Extractor::resolveUri().
func (e *Extractor) ResolveURI(raw string) (*url.URL, error) {
	return ResolveURIString(e.uri, raw)
}

// AddDetector registers a custom named detector on this extractor.
//
// PHP equivalent: Embed\Extractor::addDetector().
func (e *Extractor) AddDetector(name string, fn DetectorFunc) {
	if e.customDetectors == nil {
		e.customDetectors = make(map[string]DetectorFunc)
	}
	e.customDetectors[name] = fn
	delete(e.customCache, name)
}

// Custom invokes and caches a registered custom detector by name, or returns
// [ErrUnknownDetector] when name is not registered.
//
// PHP equivalent: Embed\Extractor::__get($name) for custom detectors.
func (e *Extractor) Custom(name string) (any, error) {
	if val, ok := e.customCache[name]; ok {
		return val, nil
	}
	fn, ok := e.customDetectors[name]
	if !ok || fn == nil {
		return nil, &Error{
			Kind:    ErrUnknownDetector,
			Op:      "detector",
			Message: `invalid key "` + name + `": no detector found for this value`,
		}
	}
	val := fn(e)
	e.customCache[name] = val
	return val, nil
}

// AuthorName returns the detected author name, or "".
//
// PHP equivalent: $info->authorName.
func (e *Extractor) AuthorName() string {
	if !e.hasAuthorName {
		e.hasAuthorName = true
		if e.hooks.authorName != nil {
			e.authorName = e.hooks.authorName(e)
		} else {
			e.authorName = defaultDetectAuthorName(e)
		}
	}
	return e.authorName
}

// AuthorURL returns the detected author profile URL, or nil.
//
// PHP equivalent: $info->authorUrl.
func (e *Extractor) AuthorURL() *url.URL {
	if !e.hasAuthorURL {
		e.hasAuthorURL = true
		if e.hooks.authorURL != nil {
			e.authorURL = e.hooks.authorURL(e)
		} else {
			e.authorURL = defaultDetectAuthorURL(e)
		}
	}
	return cloneURL(e.authorURL)
}

// CMS returns the detected CMS name (blogspot, wordpress, mediawiki, opennemas), or "".
//
// PHP equivalent: $info->cms.
func (e *Extractor) CMS() string {
	if !e.hasCMS {
		e.hasCMS = true
		if e.hooks.cms != nil {
			e.cms = e.hooks.cms(e)
		} else {
			e.cms = defaultDetectCMS(e)
		}
	}
	return e.cms
}

// Code returns the detected [*EmbedCode], or nil.
//
// PHP equivalent: $info->code.
func (e *Extractor) Code() *EmbedCode {
	if !e.hasCode {
		e.hasCode = true
		if e.hooks.code != nil {
			e.code = e.hooks.code(e)
		} else {
			e.code = defaultDetectCode(e)
		}
	}
	if e.code == nil {
		return nil
	}
	return NewEmbedCode(e.code.HTML, e.code.Width, e.code.Height)
}

// Description returns the detected page description, or "".
//
// PHP equivalent: $info->description.
func (e *Extractor) Description() string {
	if !e.hasDescription {
		e.hasDescription = true
		if e.hooks.description != nil {
			e.description = e.hooks.description(e)
		} else {
			e.description = defaultDetectDescription(e)
		}
	}
	return e.description
}

// Favicon returns the detected favicon URL (defaulting to `/favicon.ico` on the page origin).
//
// PHP equivalent: $info->favicon.
func (e *Extractor) Favicon() *url.URL {
	if !e.hasFavicon {
		e.hasFavicon = true
		if e.hooks.favicon != nil {
			e.favicon = e.hooks.favicon(e)
		} else {
			e.favicon = defaultDetectFavicon(e)
		}
	}
	return cloneURL(e.favicon)
}

// Feeds returns the detected RSS/Atom/JSON feed URLs.
//
// PHP equivalent: $info->feeds.
func (e *Extractor) Feeds() []*url.URL {
	if !e.hasFeeds {
		e.hasFeeds = true
		if e.hooks.feeds != nil {
			e.feeds = e.hooks.feeds(e)
		} else {
			e.feeds = defaultDetectFeeds(e)
		}
	}
	out := make([]*url.URL, len(e.feeds))
	for i, u := range e.feeds {
		out[i] = cloneURL(u)
	}
	return out
}

// Icon returns the detected Apple touch or high-resolution icon URL, or nil.
//
// PHP equivalent: $info->icon.
func (e *Extractor) Icon() *url.URL {
	if !e.hasIcon {
		e.hasIcon = true
		if e.hooks.icon != nil {
			e.icon = e.hooks.icon(e)
		} else {
			e.icon = defaultDetectIcon(e)
		}
	}
	return cloneURL(e.icon)
}

// Image returns the detected preview image URL, or nil.
//
// PHP equivalent: $info->image.
func (e *Extractor) Image() *url.URL {
	if !e.hasImage {
		e.hasImage = true
		if e.hooks.image != nil {
			e.image = e.hooks.image(e)
		} else {
			e.image = defaultDetectImage(e)
		}
	}
	return cloneURL(e.image)
}

// Keywords returns the deduplicated, lowercased keywords/tags for the page.
//
// PHP equivalent: $info->keywords.
func (e *Extractor) Keywords() []string {
	if !e.hasKeywords {
		e.hasKeywords = true
		if e.hooks.keywords != nil {
			e.keywords = e.hooks.keywords(e)
		} else {
			e.keywords = defaultDetectKeywords(e)
		}
	}
	return slices.Clone(e.keywords)
}

// Language returns the detected page language code, or "".
//
// PHP equivalent: $info->language.
func (e *Extractor) Language() string {
	if !e.hasLanguage {
		e.hasLanguage = true
		if e.hooks.language != nil {
			e.language = e.hooks.language(e)
		} else {
			e.language = defaultDetectLanguage(e)
		}
	}
	return e.language
}

// Languages returns alternate language URLs keyed by `hreflang`.
//
// PHP equivalent: $info->languages.
func (e *Extractor) Languages() map[string]*url.URL {
	if !e.hasLanguages {
		e.hasLanguages = true
		if e.hooks.languages != nil {
			e.languages = e.hooks.languages(e)
		} else {
			e.languages = defaultDetectLanguages(e)
		}
	}
	if len(e.languages) == 0 {
		return map[string]*url.URL{}
	}
	out := make(map[string]*url.URL, len(e.languages))
	for k, v := range e.languages {
		out[k] = cloneURL(v)
	}
	return out
}

// License returns the detected license URL or copyright notice, or "".
//
// PHP equivalent: $info->license.
func (e *Extractor) License() string {
	if !e.hasLicense {
		e.hasLicense = true
		if e.hooks.license != nil {
			e.license = e.hooks.license(e)
		} else {
			e.license = defaultDetectLicense(e)
		}
	}
	return e.license
}

// ProviderName returns the detected site or provider name.
//
// PHP equivalent: $info->providerName.
func (e *Extractor) ProviderName() string {
	if !e.hasProviderName {
		e.hasProviderName = true
		if fn, ok := e.customDetectors["providerName"]; ok && fn != nil {
			if s, ok := fn(e).(string); ok {
				e.providerName = s
				return e.providerName
			}
		}
		if e.hooks.providerName != nil {
			e.providerName = e.hooks.providerName(e)
		} else {
			e.providerName = defaultDetectProviderName(e)
		}
	}
	return e.providerName
}

// ProviderURL returns the detected provider root URL.
//
// PHP equivalent: $info->providerUrl.
func (e *Extractor) ProviderURL() *url.URL {
	if !e.hasProviderURL {
		e.hasProviderURL = true
		if e.hooks.providerURL != nil {
			e.providerURL = e.hooks.providerURL(e)
		} else {
			e.providerURL = defaultDetectProviderURL(e)
		}
	}
	return cloneURL(e.providerURL)
}

// PublishedTime returns the detected publication timestamp, or nil.
//
// PHP equivalent: $info->publishedTime.
func (e *Extractor) PublishedTime() *time.Time {
	if !e.hasPublishedTime {
		e.hasPublishedTime = true
		if e.hooks.publishedTime != nil {
			e.publishedTime = e.hooks.publishedTime(e)
		} else {
			e.publishedTime = defaultDetectPublishedTime(e)
		}
	}
	if e.publishedTime == nil {
		return nil
	}
	t := *e.publishedTime
	return &t
}

// Redirect returns a `<meta http-equiv="refresh">` redirect target URL, or nil.
//
// PHP equivalent: $info->redirect.
func (e *Extractor) Redirect() *url.URL {
	if !e.hasRedirect {
		e.hasRedirect = true
		if e.hooks.redirect != nil {
			e.redirect = e.hooks.redirect(e)
		} else {
			e.redirect = defaultDetectRedirect(e)
		}
	}
	return cloneURL(e.redirect)
}

// Title returns the detected page title, or "".
//
// PHP equivalent: $info->title.
func (e *Extractor) Title() string {
	if !e.hasTitle {
		e.hasTitle = true
		if e.hooks.title != nil {
			e.title = e.hooks.title(e)
		} else {
			e.title = defaultDetectTitle(e)
		}
	}
	return e.title
}

// URL returns the canonical URL (preferring oEmbed `url`/`web_page`, then the final page URI).
//
// PHP equivalent: $info->url.
func (e *Extractor) URL() *url.URL {
	if !e.hasURL {
		e.hasURL = true
		if e.hooks.url != nil {
			e.urlVal = e.hooks.url(e)
		} else {
			e.urlVal = defaultDetectURL(e)
		}
	}
	return cloneURL(e.urlVal)
}

type adapterEntry struct {
	host   string
	config AdapterConfig
}

// ExtractorFactory maps hostnames to provider [AdapterConfig] definitions and
// constructs configured [*Extractor] instances.
//
// PHP equivalent: Embed\ExtractorFactory.
type ExtractorFactory struct {
	adapters        []adapterEntry
	defaultAdapter  *AdapterConfig
	customDetectors map[string]DetectorFunc
	settings        map[string]any
}

// NewExtractorFactory returns an [*ExtractorFactory] pre-populated with all 24
// built-in provider adapters (26 host mappings) from embed/embed v4.8.1.
//
// PHP equivalent: new Embed\ExtractorFactory($settings).
func NewExtractorFactory(settings map[string]any) *ExtractorFactory {
	return &ExtractorFactory{
		adapters:        defaultAdapters(),
		customDetectors: make(map[string]DetectorFunc),
		settings:        cloneSettings(settings),
	}
}

// AddAdapter registers or replaces an adapter for hostPattern (matching exact
// host or any subdomain `*.hostPattern`).
//
// PHP equivalent: Embed\ExtractorFactory::addAdapter().
func (f *ExtractorFactory) AddAdapter(hostPattern string, cfg AdapterConfig) {
	pat := strings.ToLower(strings.TrimSpace(hostPattern))
	for i := range f.adapters {
		if f.adapters[i].host == pat {
			f.adapters[i].config = cfg
			return
		}
	}
	f.adapters = append(f.adapters, adapterEntry{host: pat, config: cfg})
}

// RemoveAdapter removes any registered adapter for hostPattern.
//
// PHP equivalent: Embed\ExtractorFactory::removeAdapter().
func (f *ExtractorFactory) RemoveAdapter(hostPattern string) {
	pat := strings.ToLower(strings.TrimSpace(hostPattern))
	filtered := f.adapters[:0]
	for _, entry := range f.adapters {
		if entry.host != pat {
			filtered = append(filtered, entry)
		}
	}
	f.adapters = filtered
}

// AddDetector registers a custom detector function applied to every created [Extractor].
//
// PHP equivalent: Embed\ExtractorFactory::addDetector().
func (f *ExtractorFactory) AddDetector(name string, fn DetectorFunc) {
	if f.customDetectors == nil {
		f.customDetectors = make(map[string]DetectorFunc)
	}
	f.customDetectors[name] = fn
}

// SetDefault sets a fallback adapter configuration used when no host-specific
// adapter matches.
//
// PHP equivalent: Embed\ExtractorFactory::setDefault().
func (f *ExtractorFactory) SetDefault(cfg AdapterConfig) {
	cp := cfg
	f.defaultAdapter = &cp
}

// SetSettings replaces the factory's settings map.
//
// PHP equivalent: Embed\ExtractorFactory::setSettings().
func (f *ExtractorFactory) SetSettings(settings map[string]any) {
	f.settings = cloneSettings(settings)
}

// Settings returns a copy of the factory's settings map.
func (f *ExtractorFactory) Settings() map[string]any {
	return cloneSettings(f.settings)
}

// NormalizeURI runs the matching adapter's URI normaliser (for example NetEase
// fragment-to-path rewriting) before requesting u.
//
// PHP equivalent: Embed\ExtractorFactory::normalizeUri().
func (f *ExtractorFactory) NormalizeURI(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	if cfg := f.matchAdapter(u); cfg != nil && cfg.NormalizeURI != nil {
		return cfg.NormalizeURI(u)
	}
	return u
}

// CreateExtractor builds an [*Extractor] configured with the matching provider
// adapter and all factory settings and custom detectors.
//
// PHP equivalent: Embed\ExtractorFactory::createExtractor().
func (f *ExtractorFactory) CreateExtractor(ctx context.Context, uri, requestURI *url.URL, resp *HTTPResponse, client HTTPClient, limits Limits) *Extractor {
	ex := newExtractor(ctx, uri, requestURI, resp, client, limits, f.settings)
	for name, fn := range f.customDetectors {
		ex.AddDetector(name, fn)
	}
	if cfg := f.matchAdapter(uri); cfg != nil && cfg.Configure != nil {
		cfg.Configure(ex)
	}
	return ex
}

func (f *ExtractorFactory) matchAdapter(u *url.URL) *AdapterConfig {
	if u == nil {
		return f.defaultAdapter
	}
	host := strings.ToLower(u.Hostname())
	for i := range f.adapters {
		ah := f.adapters[i].host
		if host == ah || strings.HasSuffix(host, "."+ah) {
			return &f.adapters[i].config
		}
	}
	return f.defaultAdapter
}

func cloneURL(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	cp := *u
	if u.User != nil {
		user := *u.User
		cp.User = &user
	}
	return &cp
}

func cloneSettings(in map[string]any) map[string]any {
	if len(in) == 0 {
		return make(map[string]any)
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
