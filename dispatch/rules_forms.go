package dispatch

import (
	"encoding/asn1"
	"encoding/base64"
	"regexp"
)

// currencyCode is the form of a currency code of ISO 4217.
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// languageTag is the form of a language tag (RFC 5646, section 2.1): subtags of
// letters and digits with a hyphen between them. It checks no more, because the
// list of the languages and regions changes.
var languageTag = regexp.MustCompile(
	`(?i)^([a-z]{2,8}(-([a-z0-9]-)?[a-z0-9]{2,8})*(-x(-[a-z0-9]{1,8})+)?` +
		`|[ix](-[a-z0-9]{1,8})+)$`,
)

// urn is the form of a URN (RFC 8141, section 2).
var urn = regexp.MustCompile(`(?i)^urn:[a-z0-9][a-z0-9-]{1,31}:.`)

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

// isOCSPResponse reports whether text is one OCSPResponse, DER and then base64
// encoded. The Charging Station verifies its content.
func isOCSPResponse(text string) bool {
	der, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return false
	}

	var response ocspResponse

	rest, err := asn1.Unmarshal(der, &response)

	return err == nil && len(rest) == none
}
