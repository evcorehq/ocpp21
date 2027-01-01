package dispatch

import (
	"strings"

	"github.com/evcorehq/ocpp21messages/unpublishfirmware"
)

// unpublishRules are the rules for a firmware that a Local Controller stops
// publishing.
func unpublishRules() []rule[unpublishfirmware.Request] {
	return []rule[unpublishfirmware.Request]{{
		func(request unpublishfirmware.Request) bool {
			return !isMD5(request.Checksum().Value())
		},
		"checksum: must have 32 hexadecimal digits (Messages, section " +
			"1.87.1)",
	}}
}

// The form of an MD5 checksum: "a hexadecimal string of length 32".
const (
	md5Length = 32
	hexDigits = "0123456789abcdefABCDEF"
)

// isMD5 reports whether text has the form of an MD5 checksum. The case of its
// letters does not count. Only the Local Controller can compare it with the
// firmware (L03.FR.07).
func isMD5(text string) bool {
	return len(text) == md5Length && strings.Trim(text, hexDigits) == ""
}
