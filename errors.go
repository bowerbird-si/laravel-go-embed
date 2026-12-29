// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
)

// Sentinel errors returned by [Embed], [URLPolicy], [SafeHTTPClient], and
// parsers in this package. Use [errors.Is] to match error categories and
// [errors.As] to inspect [*Error].
var (
	// ErrBlockedURL reports a URL or redirect target rejected by [URLPolicy]
	// (scheme, host, port, private/non-public IP, or invalid redirect).
	//
	// PHP equivalent: Embed\Http\BlockedRequestException.
	ErrBlockedURL = errors.New("embed: blocked URL")

	// ErrRedirectLimit reports too many HTTP redirects while fetching a URL.
	ErrRedirectLimit = errors.New("embed: redirect limit exceeded")

	// ErrFetchFailed reports a network, DNS, TLS, or HTTP transport failure.
	//
	// PHP equivalent: Embed\Http\NetworkException and Embed\Http\RequestException.
	ErrFetchFailed = errors.New("embed: fetch failed")

	// ErrLimitExceeded reports that a response, document, JSON payload, XML
	// payload, or nesting depth exceeded configured [Limits].
	ErrLimitExceeded = errors.New("embed: limit exceeded")

	// ErrInvalidConfig reports invalid client, policy, limit, or adapter configuration.
	ErrInvalidConfig = errors.New("embed: invalid configuration")

	// ErrInvalidURL reports a malformed or non-HTTP(S) URL.
	ErrInvalidURL = errors.New("embed: invalid URL")

	// ErrUnknownDetector reports a lookup for a custom detector name that is not registered.
	//
	// PHP equivalent: DomainException from Extractor::__get().
	ErrUnknownDetector = errors.New("embed: unknown detector")

	// ErrJSONLD reports invalid JSON-LD input or a refused remote/local JSON-LD context.
	//
	// PHP equivalent: Embed\JsonLd\JsonLdException.
	ErrJSONLD = errors.New("embed: JSON-LD error")
)

// BlockReason identifies why [URLPolicy] rejected a request.
//
// PHP equivalent: Embed\Http\BlockedRequestException::getReason().
type BlockReason string

const (
	// BlockReasonScheme indicates a URL scheme other than http or https.
	BlockReasonScheme BlockReason = "scheme"
	// BlockReasonHost indicates a missing, malformed, credentialed, or disallowed host.
	BlockReasonHost BlockReason = "host"
	// BlockReasonNonPublicAddress indicates a host or IP literal resolving to a non-public address.
	BlockReasonNonPublicAddress BlockReason = "non_public_address"
	// BlockReasonPort indicates port 0 or a port outside the configured allowlist.
	BlockReasonPort BlockReason = "port"
	// BlockReasonRedirect indicates an invalid or forbidden HTTP redirect target.
	BlockReasonRedirect BlockReason = "redirect"
)

// Error is a structured error returned by operations in this package.
// Its [Error.Kind] matches one of the package sentinel errors via [errors.Is].
type Error struct {
	// Kind is the sentinel error categorising this failure.
	Kind error
	// Reason provides the machine-readable block reason when Kind is [ErrBlockedURL].
	Reason BlockReason
	// Op is the short operation name (for example "validate", "fetch", "oembed", "jsonld").
	Op string
	// URL is the credential-redacted URL associated with the failure, if any.
	URL string
	// StatusCode is the HTTP status code when relevant.
	StatusCode int
	// Message describes the failure in plain text.
	Message string
	// Err is the underlying cause, if any.
	Err error
}

// Error formats the structured error for logging and diagnostics.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	msg := e.Message
	if msg == "" && e.Err != nil {
		msg = e.Err.Error()
	}
	if msg == "" && e.Kind != nil {
		msg = e.Kind.Error()
	}
	if e.Op != "" {
		if e.URL != "" {
			return fmt.Sprintf("embed: %s %s: %s", e.Op, DiagnosticURL(e.URL), msg)
		}
		return fmt.Sprintf("embed: %s: %s", e.Op, msg)
	}
	if e.URL != "" {
		return fmt.Sprintf("embed: %s: %s", DiagnosticURL(e.URL), msg)
	}
	return fmt.Sprintf("embed: %s", msg)
}

// Unwrap returns the underlying cause so [errors.Is] and [errors.As] work.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is reports whether target matches e.Kind.
func (e *Error) Is(target error) bool {
	if e == nil || target == nil {
		return false
	}
	return e.Kind == target
}

// DiagnosticURL returns the request origin and path for diagnostics, or an empty string for invalid URLs.
func DiagnosticURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	u.User = nil
	u.RawQuery, u.Fragment, u.RawFragment = "", "", ""
	u.ForceQuery = false
	return u.String()
}

// diagnosticCause returns the part of err that is safe to show. Transport errors can include the
// original request in arbitrary nested messages, so only causes that never hold a URL are kept.
func diagnosticCause(err error) error {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, io.ErrUnexpectedEOF, io.EOF} {
		if errors.Is(err, cause) {
			return cause
		}
	}
	if cert, ok := errors.AsType[*tls.CertificateVerificationError](err); ok {
		return cert
	}
	if record, ok := errors.AsType[tls.RecordHeaderError](err); ok {
		return record
	}
	if op, ok := errors.AsType[*net.OpError](err); ok {
		return op
	}
	return nil
}

// NewFetchError creates a request diagnostic shared by the standalone and Laravel clients.
// It names the network or TLS cause, and leaves the query and fragment of the URL out.
func NewFetchError(raw string, err error) *Error {
	e := &Error{Kind: ErrFetchFailed, Op: "fetch", URL: DiagnosticURL(raw), Message: "request failed", Err: diagnosticCause(err)}
	if e.Err != nil {
		e.Message += ": " + e.Err.Error()
	}
	return e
}
