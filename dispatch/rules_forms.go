package dispatch

import (
	"bytes"
	"encoding/asn1"
	"encoding/base64"
	"net/netip"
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

// The characters of a URL, each one plain or escaped (RFC 3986, section 2).
const (
	zoneCharacter = `([A-Za-z0-9._~-]|%[0-9A-Fa-f]{2})`
	hostCharacter = `([A-Za-z0-9._~!$&'()*+,;=-]|%[0-9A-Fa-f]{2})`
	userCharacter = `(` + hostCharacter + `|:)`
	pathCharacter = `(` + hostCharacter + `|[:@/])`
)

// urlForm is the form of a URL with a host: a scheme, an authority, a path, a
// query and a fragment (RFC 3986, appendix A). Its group address is the IPv6
// address of the host, which can have a zone (RFC 6874, section 2).
var urlForm = regexp.MustCompile(
	`^[A-Za-z][A-Za-z0-9+.-]*://(` + userCharacter + `*@)?` +
		`(` + hostCharacter + `+` +
		`|\[(?P<address>[0-9A-Fa-f:.]+)(%25` + zoneCharacter + `+)?\]` +
		`|\[[Vv][0-9A-Fa-f]+\.[A-Za-z0-9._~!$&'()*+,;=:-]+\])(:[0-9]*)?` +
		`(/` + pathCharacter + `*)?(\?(` + pathCharacter + `|\?)*)?` +
		`(#(` + pathCharacter + `|\?)*)?$`,
)

// isURL reports whether text is a URL with a host (RFC 3986, section 3).
func isURL(text string) bool {
	parts := urlForm.FindStringSubmatch(text)
	if parts == nil {
		return false
	}

	address := parts[urlForm.SubexpIndex("address")]

	return address == "" || isIPv6(address)
}

// isIPv6 reports whether text is an IPv6 address.
func isIPv6(text string) bool {
	address, err := netip.ParseAddr(text)

	return err == nil && address.Is6()
}

// webSocketForm is the form of a URL with the scheme ws or wss. It has no place
// for a user or a fragment (RFC 6455, section 3).
var webSocketForm = regexp.MustCompile(`(?i)^wss?://[^/?#@]+([/?][^#]*)?$`)

// isWebSocketURL reports whether text is an OCPP-J endpoint URL, which "can be
// any URL with a "ws" or "wss" scheme" (Part 4, section 3.1.1).
func isWebSocketURL(text string) bool {
	return isURL(text) && webSocketForm.MatchString(text)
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
