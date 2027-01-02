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
	return []rule[setnetworkprofile.Request]{{
		func(request setnetworkprofile.Request) bool {
			return !isWebSocketURL(
				request.ConnectionData().OcppCsmsUrl().Value(),
			)
		},
		"connectionData.ocppCsmsUrl: must be a URL with scheme ws or wss, a " +
			"host, no user and no fragment (Datatypes, section 2.71; " +
			"Part 4, section 3.1.1)",
	}, {
		func(request setnetworkprofile.Request) bool {
			identity := request.ConnectionData().Identity()

			return identity != nil && !isIdentity(identity.Value())
		},
		"connectionData.identity: must have at most 48 characters of " +
			"identifierString and no colon (Part 4, section 3.1.1)",
	}, {
		hasUnknownNetwork,
		"connectionData.apn.preferredNetwork: must be a mobile country code " +
			"and a mobile network code, such as 20404 (Datatypes, section " +
			"2.6)",
	}}
}

// hasUnknownNetwork reports whether the request names a preferred cellular
// network in a form that is no mobile country code and mobile network code.
func hasUnknownNetwork(request setnetworkprofile.Request) bool {
	apn := request.ConnectionData().Apn()
	if apn == nil || apn.PreferredNetwork() == nil {
		return false
	}

	return !networkCode.MatchString(apn.PreferredNetwork().Value())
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
