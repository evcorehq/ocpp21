package dispatch

import (
	"strings"

	"github.com/evcorehq/ocpp21messages/publishfirmware"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
)

// publishRules are the rules for a firmware that a Local Controller publishes.
func publishRules() []rule[publishfirmware.Request] {
	return []rule[publishfirmware.Request]{
		{
			func(request publishfirmware.Request) bool {
				return !isURI(request.Location().Value())
			},
			"location: must be a URI (Messages, section 1.60.1)",
		},
		{
			func(request publishfirmware.Request) bool {
				return !isMD5(request.Checksum().Value())
			},
			"checksum: must have 32 hexadecimal digits (Messages, section " +
				"1.60.1)",
		},
	}
}

// networkRules are the rules for a network profile of the Charging Station.
func networkRules() []rule[setnetworkprofile.Request] {
	return []rule[setnetworkprofile.Request]{
		{
			func(request setnetworkprofile.Request) bool {
				return !isURL(request.ConnectionData().OcppCsmsUrl().Value())
			},
			"connectionData.ocppCsmsUrl: must be a URL with a host " +
				"(Datatypes, section 2.71)",
		},
		{
			func(request setnetworkprofile.Request) bool {
				return !isWebSocket(
					request.ConnectionData().OcppCsmsUrl().Value(),
				)
			},
			"connectionData.ocppCsmsUrl: must have the scheme ws or wss " +
				"(Part 4, section 3.1.1)",
		},
	}
}

// schemeCharacters are the characters of a URI scheme (RFC 3986, section 3.1),
// and schemeLetters the ones that it can begin with.
const (
	schemeLetters    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	schemeCharacters = schemeLetters + "0123456789+-."
)

// isURI reports whether text begins with the scheme of a URI and a colon. It
// checks no more, because the Charging Station reads the rest: an operator can
// have a server whose path or password is not escaped as RFC 3986 asks.
func isURI(text string) bool {
	scheme, _, found := strings.Cut(text, ":")

	return found && strings.TrimLeft(scheme, schemeLetters) != scheme &&
		strings.Trim(scheme, schemeCharacters) == ""
}

// isURL reports whether text is a URI that names a host, such as
// "https://example.com/a". It reads as little of the rest as isURI.
func isURL(text string) bool {
	_, rest, found := strings.Cut(text, "://")
	authority := rest

	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		authority = rest[:end]
	}

	host := authority[strings.LastIndex(authority, "@")+1:]

	return found && isURI(text) && host != "" && host[0] != ':'
}

// isWebSocket reports whether text has the scheme of a WebSocket: "This OCPP-J
// endpoint URL can be any URL with a "ws" or "wss" scheme" (Part 4, section
// 3.1.1). Upper-case letters count too (RFC 3986, section 3.1).
func isWebSocket(text string) bool {
	scheme, _, _ := strings.Cut(text, ":")

	return strings.EqualFold(scheme, "ws") || strings.EqualFold(scheme, "wss")
}
