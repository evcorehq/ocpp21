//go:build !functional && !integration

package dispatch

import "testing"

// runForms checks each text with matches. The value is the right result.
func runForms(
	t *testing.T, matches func(text string) bool, texts map[string]bool,
) {
	t.Helper()

	for text, want := range texts {
		t.Run(text, func(t *testing.T) {
			t.Parallel()

			got := matches(text)
			if got != want {
				t.Fatalf("%q: got %t, want %t", text, got, want)
			}
		})
	}
}

// TestHasForm_languageTag covers the tags of RFC 5646 (C01.FR.17).
func TestHasForm_languageTag(t *testing.T) {
	t.Parallel()

	runForms(t, func(text string) bool {
		return hasForm(languageTag, text)
	}, map[string]bool{
		"en":              true,
		"zh-Hant-TW":      true,
		"es-419":          true,
		"de-CH-1996":      true,
		"en-u-ca-gregory": true,
		"x-evcore":        true,
		"EN-us":           true,
		"i-navajo":        true,
		"":                false,
		"en_US":           false,
		"e":               false,
		"en-US-US":        false,
		"en-12":           false,
		"i-foo":           false,
		"\u017fk":         false,
		"\u212ao":         false,
	})
}

// TestHasForm_urn covers the priceAlgorithm (Datatypes, section 2.1).
func TestHasForm_urn(t *testing.T) {
	t.Parallel()

	runForms(t, func(text string) bool {
		return hasForm(urn, text)
	}, map[string]bool{
		"urn:example:power": true,
		"urn:iso:std:iso:15118:-20:PriceAlgorithm:1-Power": true,
		"URN:EXAMPLE:a": true,
		"1-Power":       false,
		"urn:ab:a b":    false,
		"urn:a-:x":      false,
		"urn:ab:\u212a": false,
	})
}

// TestIsBase64 covers the values in base64, such as a firmware signature
// (Datatypes, section 2.48).
func TestIsBase64(t *testing.T) {
	t.Parallel()

	runForms(t, isBase64, map[string]bool{
		"c2ln": true,
		"eA==": true,
		"eA":   false,
		"!!":   false,
	})
}

// TestOCSPStatus covers the OCSPResponse of RFC 6960 (M06.FR.08 and
// M06.FR.09).
func TestOCSPStatus(t *testing.T) {
	t.Parallel()

	runForms(t, func(text string) bool {
		_, isResponse := ocspStatus(text)

		return isResponse
	}, map[string]bool{
		"MA8KAQCgCjAIBgMqAwQEAQA=": true,
		"MAMKAQE=":                 true,
		"MAMKAQY=":                 true,
		"MAMKAQQ=":                 false,
		"MAMKAQA=":                 false,
		"MAgKAQEwAwIBAQ==":         false,
		"eA==":                     false,
		"!!":                       false,
	})
}
