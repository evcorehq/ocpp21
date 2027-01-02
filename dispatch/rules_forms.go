package dispatch

import (
	"bytes"
	"encoding/asn1"
	"encoding/base64"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// currencyCode is the form of a currency code of ISO 4217.
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// networkCode is the form of a preferred cellular network: a mobile country
// code of three digits and a mobile network code of two or three. The data type
// allows an empty text, which names no network (Datatypes, section 2.6).
var networkCode = regexp.MustCompile(`^([0-9]{5,6})?$`)

// languageTag is the form of a language tag (RFC 5646, section 2.1). It checks
// the subtags and their order, and not whether a language or a region exists,
// because those lists change.
var languageTag = regexp.MustCompile(`(?i)^(` +
	// The language, with its extended language subtags.
	`([a-z]{2,3}(-[a-z]{3}){0,3}|[a-z]{4,8})` +
	// The script and the region.
	`(-[a-z]{4})?(-([a-z]{2}|[0-9]{3}))?` +
	// The variants, the extensions and the private use.
	`(-([a-z0-9]{5,8}|[0-9][a-z0-9]{3}))*` +
	`(-[0-9a-wyz](-[a-z0-9]{2,8})+)*(-x(-[a-z0-9]{1,8})+)?` +
	`|x(-[a-z0-9]{1,8})+` +
	// The old tags that fit in no other form, up to 8 characters.
	`|i-(ami|bnn|hak|lux|mingo|navajo|pwn|tao|tay|tsu))$`,
)

// urnCharacter is a character of a URN, or an escaped one.
const urnCharacter = `([a-z0-9._~!$&'()*+,;=:@-]|%[0-9a-f]{2})`

// urn is the form of a URN (RFC 8141, section 2).
var urn = regexp.MustCompile(
	`(?i)^urn:[a-z0-9][a-z0-9-]{0,30}[a-z0-9]:` +
		urnCharacter + `(` + urnCharacter + `|/)*` +
		`(\?[+=]` + urnCharacter + `(` + urnCharacter + `|[/?])*)*` +
		`(#(` + urnCharacter + `|[/?])*)?$`,
)

// authorityPart has the characters of the user and of the host of a URL.
// Package url reads their order, the port and the address in brackets.
const authorityPart = `[A-Za-z0-9._~!$&'()*+,;=:%\[\]-]*`

// urlCharacter is a character of a path, or an escaped one.
const urlCharacter = `([A-Za-z0-9._~!$&'()*+,;=:@-]|%[0-9A-Fa-f]{2})`

// urlForm is the form of a URL: a scheme, an authority, a path, a query and a
// fragment (RFC 3986, appendix A).
var urlForm = regexp.MustCompile(
	`^[A-Za-z][A-Za-z0-9+.-]*://(` + authorityPart + `@)?` + authorityPart +
		`(/(` + urlCharacter + `|/)*)?` +
		`(\?(` + urlCharacter + `|[/?])*)?` +
		`(#(` + urlCharacter + `|[/?])*)?$`,
)

// isURL reports whether text is a URL with a host (RFC 3986, section 3).
func isURL(text string) bool {
	address, err := url.Parse(text)

	return err == nil && hasHost(address) && urlForm.MatchString(text)
}

// hasHost reports whether the URL names a host. Only an address in brackets can
// have a colon. Package url also takes one without them, and reads its end as
// the port.
func hasHost(address *url.URL) bool {
	host := address.Hostname()

	return host != "" && (strings.HasPrefix(address.Host, "[") ||
		!strings.Contains(host, ":"))
}

// isWebSocketURL reports whether text is an OCPP-J endpoint URL, which "can be
// any URL with a "ws" or "wss" scheme" (Part 4, section 3.1.1). It has no
// fragment, which a WebSocket URL must not have (RFC 6455, section 3).
func isWebSocketURL(text string) bool {
	scheme, _, _ := strings.Cut(text, ":")

	return isURL(text) && !strings.Contains(text, "#") &&
		(strings.EqualFold(scheme, "ws") || strings.EqualFold(scheme, "wss"))
}

// hasForm reports whether text has the form. The forms take both cases, and
// then Go also takes two letters outside ASCII for an s and a k. So it refuses
// every character outside ASCII first.
func hasForm(form *regexp.Regexp, text string) bool {
	isOutside := func(character rune) bool {
		return character > unicode.MaxASCII
	}

	return !strings.ContainsFunc(text, isOutside) && form.MatchString(text)
}

// isBase64 reports whether text is base64 encoded.
func isBase64(text string) bool {
	_, err := base64.StdEncoding.DecodeString(text)

	return err == nil
}

// ocspResponse is the OCSPResponse of RFC 6960, section 4.2.1.
type ocspResponse struct {
	Status asn1.Enumerated
	Bytes  ocspBytes `asn1:"explicit,optional,tag:0"`
}

// ocspBytes is the responseBytes of an OCSPResponse.
type ocspBytes struct {
	ResponseType asn1.ObjectIdentifier
	Response     []byte
}

// successful is the status of an OCSPResponse that has the status of a
// certificate.
const successful asn1.Enumerated = 0

// ocspStatus returns the status of the OCSPResponse in text, which is DER and
// then base64 encoded. It returns false for a text that is none. It does not
// verify the response, because the Charging Station does.
func ocspStatus(text string) (asn1.Enumerated, bool) {
	der, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return successful, false
	}

	var response ocspResponse

	_, err = asn1.Unmarshal(der, &response)
	if err != nil {
		return successful, false
	}

	// Unmarshal ignores more fields and bytes. DER has only one form for a
	// value, so without them the same bytes come back.
	again, err := asn1.Marshal(response)

	return response.Status, err == nil && bytes.Equal(again, der) &&
		isOCSPStatus(response)
}

// isOCSPStatus reports whether the status is one of RFC 6960, section 4.2.1,
// and whether only a successful response has responseBytes.
func isOCSPStatus(response ocspResponse) bool {
	// 4 is not used.
	const malformed, internal, later, signature, unauthorized = 1, 2, 3, 5, 6

	hasBytes := len(response.Bytes.ResponseType) != none

	switch response.Status {
	case successful:
		return hasBytes
	case malformed, internal, later, signature, unauthorized:
		return !hasBytes
	default:
		return false
	}
}
