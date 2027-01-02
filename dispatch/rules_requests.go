package dispatch

import (
	"slices"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/getchargingprofiles"
	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/setvariables"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	"github.com/evcorehq/ocpp21messages/updatefirmware"
	types "github.com/evcorehq/ocpp21types"
)

// clearingRules are the rules for which charging profiles the CSMS clears.
func clearingRules() []rule[clearchargingprofile.Request] {
	return []rule[clearchargingprofile.Request]{
		{
			func(request clearchargingprofile.Request) bool {
				hasId := request.ChargingProfileId() != nil
				criteria := request.ChargingProfileCriteria()

				return hasId == (criteria != nil) ||
					(!hasId && isEmpty(*criteria))
			},
			"must have either chargingProfileId, or chargingProfileCriteria " +
				"with evseId, chargingProfilePurpose or stackLevel (K10.FR.02)",
		},
		{
			func(request clearchargingprofile.Request) bool {
				criteria := request.ChargingProfileCriteria()

				return criteria != nil &&
					isStationOnly(criteria.ChargingProfilePurpose())
			},
			"chargingProfilePurpose: must not be " +
				"ChargingStationExternalConstraints or LocalGeneration " +
				"(K10.FR.06)",
		},
	}
}

// isEmpty reports whether the criteria have none of the fields that K10.FR.02
// names.
func isEmpty(criteria types.ClearChargingProfileType) bool {
	return criteria.EvseId() == nil &&
		criteria.ChargingProfilePurpose() == nil &&
		criteria.StackLevel() == nil
}

// isStationOnly reports whether the CSMS must not clear the profiles with the
// purpose.
func isStationOnly(purpose *types.ChargingProfilePurposeEnumType) bool {
	return purpose != nil &&
		(*purpose == purposeConstraints || *purpose == purposeGeneration)
}

// profileQueryRules are the rules for which charging profiles the CSMS gets.
func profileQueryRules() []rule[getchargingprofiles.Request] {
	return []rule[getchargingprofiles.Request]{{
		func(request getchargingprofiles.Request) bool {
			criterion := request.ChargingProfile()

			return len(criterion.ChargingProfileId()) == none &&
				len(criterion.ChargingLimitSource()) == none &&
				criterion.ChargingProfilePurpose() == nil &&
				criterion.StackLevel() == nil
		},
		"chargingProfile: must have chargingProfileId, or stackLevel, " +
			"chargingLimitSource or chargingProfilePurpose (K09.FR.03)",
	}}
}

// customerRules are the rules for how the CSMS names a customer.
func customerRules() []rule[customerinformation.Request] {
	return []rule[customerinformation.Request]{
		{
			func(request customerinformation.Request) bool {
				return references(request) == none
			},
			"must have idToken, customerCertificate or customerIdentifier " +
				"(N09.FR.04 and N10.FR.08)",
		},
		{
			func(request customerinformation.Request) bool {
				return references(request) > single
			},
			"must have only one of idToken, customerCertificate and " +
				"customerIdentifier (N09.FR.09)",
		},
	}
}

// references returns how many references to a customer the request has.
func references(request customerinformation.Request) int {
	return count(
		request.IdToken() != nil,
		request.CustomerCertificate() != nil,
		request.CustomerIdentifier() != nil,
	)
}

// count returns how many of the conditions hold.
func count(conditions ...bool) int {
	total := none

	for _, holds := range conditions {
		if holds {
			total++
		}
	}

	return total
}

// uploadRules are the rules for the URL of a log upload. The last two are about
// uploads over HTTP (N01.FR.18).
func uploadRules() []rule[getlog.Request] {
	return []rule[getlog.Request]{
		{
			func(request getlog.Request) bool {
				return !isURI(request.Log().RemoteLocation().Value())
			},
			"log.remoteLocation: must be a URL (Datatypes, section 2.65)",
		},
		{
			func(request getlog.Request) bool {
				location := request.Log().RemoteLocation().Value()

				return isHTTP(location) && strings.Contains(location, "#")
			},
			"log.remoteLocation: must not have a fragment (N01.FR.27)",
		},
		{
			func(request getlog.Request) bool {
				location := request.Log().RemoteLocation().Value()
				_, query, _ := strings.Cut(location, "?")

				return isHTTP(location) && strings.HasSuffix(query, "/")
			},
			"log.remoteLocation: must not have a query that ends with a " +
				"slash (N01.FR.28)",
		},
	}
}

// isHTTP reports whether the scheme of the URL is http or https.
func isHTTP(location string) bool {
	scheme, _, _ := strings.Cut(location, ":")

	return strings.EqualFold(scheme, "http") ||
		strings.EqualFold(scheme, "https")
}

// localListRules are the rules for the Local Authorization List.
func localListRules() []rule[sendlocallist.Request] {
	return append(infoRules(listedInfos), rule[sendlocallist.Request]{
		func(request sendlocallist.Request) bool {
			return request.VersionNumber().Value() <= none
		},
		"versionNumber: must be greater than 0 (D01.FR.18)",
	})
}

// listedInfos returns the idTokenInfo of each entry of the list that has one.
func listedInfos(request sendlocallist.Request) []types.IdTokenInfoType {
	entries := request.LocalAuthorizationList()
	infos := make([]types.IdTokenInfoType, none, len(entries))

	for _, entry := range entries {
		infos = append(infos, oneOrNone(entry.IdTokenInfo())...)
	}

	return infos
}

// streamRules are the rules for a monitor that sends a periodic event stream.
func streamRules() []rule[setvariablemonitoring.Request] {
	return []rule[setvariablemonitoring.Request]{{
		func(request setvariablemonitoring.Request) bool {
			return slices.ContainsFunc(request.SetMonitoringData(),
				func(data types.SetMonitoringDataType) bool {
					stream := data.PeriodicEventStream()

					return stream != nil && hasNoRate(*stream)
				})
		},
		"setMonitoringData.periodicEventStream: must have interval, values " +
			"or both (N11.FR.09)",
	}}
}

// streamRateRules are the rules for a new rate of a periodic event stream.
func streamRateRules() []rule[adjustperiodiceventstream.Request] {
	return []rule[adjustperiodiceventstream.Request]{{
		func(request adjustperiodiceventstream.Request) bool {
			return hasNoRate(request.Params())
		},
		"params: must have interval, values or both (N14.FR.01)",
	}}
}

// hasNoRate reports whether the parameters of a stream do not say how often it
// sends.
func hasNoRate(params types.PeriodicEventStreamParamsType) bool {
	return params.Interval() == nil && params.Values() == nil
}

// triggerRules are the rules for the message that the CSMS asks for.
func triggerRules() []rule[triggermessage.Request] {
	return []rule[triggermessage.Request]{
		{
			func(request triggermessage.Request) bool {
				evse := request.Evse()

				return request.RequestedMessage() ==
					types.MessageTriggerEnumTypeStatusNotification &&
					(evse == nil || evse.ConnectorId() == nil)
			},
			"evse.connectorId: must be set for StatusNotification (F06.FR.13)",
		},
		{
			func(request triggermessage.Request) bool {
				return request.RequestedMessage() ==
					types.MessageTriggerEnumTypeCustomTrigger &&
					request.CustomTrigger() == nil
			},
			"customTrigger: must be set for CustomTrigger (F06.FR.20)",
		},
	}
}

// firmwareRules are the rules for a secure firmware update (use case L01). One
// without a certificate and without a signature is not secure (L02).
func firmwareRules() []rule[updatefirmware.Request] {
	return []rule[updatefirmware.Request]{
		{
			func(request updatefirmware.Request) bool {
				return !isURI(request.Firmware().Location().Value())
			},
			"firmware.location: must be a URI (Datatypes, section 2.48)",
		},
		{
			func(request updatefirmware.Request) bool {
				firmware := request.Firmware()

				return hasText(firmware.Signature()) &&
					!hasText(firmware.SigningCertificate())
			},
			"firmware.signingCertificate: must be set with a signature " +
				"(L01.FR.11)",
		},
		{
			func(request updatefirmware.Request) bool {
				firmware := request.Firmware()

				return hasText(firmware.SigningCertificate()) &&
					!hasText(firmware.Signature())
			},
			"firmware.signature: must be set with a signingCertificate " +
				"(L01.FR.09)",
		},
		{
			func(request updatefirmware.Request) bool {
				certificate := request.Firmware().SigningCertificate()

				return certificate != nil && !isPEM(certificate.Value())
			},
			"firmware.signingCertificate: must be PEM encoded (A00.FR.507)",
		},
		{
			func(request updatefirmware.Request) bool {
				signature := request.Firmware().Signature()

				return signature != nil && !isBase64(signature.Value())
			},
			"firmware.signature: must be base64 encoded (Datatypes, section " +
				"2.48)",
		},
	}
}

// hasText reports whether an optional text is there and not empty.
func hasText[T interface{ Value() string }](text *T) bool {
	return text != nil && (*text).Value() != ""
}

// variableRules are the rules for the variables that the CSMS sets.
func variableRules() []rule[setvariables.Request] {
	return []rule[setvariables.Request]{{
		func(request setvariables.Request) bool {
			seen := make(map[string]bool)

			return slices.ContainsFunc(request.SetVariableData(),
				func(data types.SetVariableDataType) bool {
					key := keyOf(data)
					again := seen[key]
					seen[key] = true

					return again
				})
		},
		"setVariableData: must not have the same component, variable and " +
			"attributeType twice (B05.FR.13)",
	}, {
		setsForbiddenIdentity,
		"setVariableData: Identity must have at most 48 characters of " +
			"identifierString and no colon, and the one of SecurityCtrlr " +
			"must not be empty (Part 4, section 3.1.1)",
	}}
}

// keyOf returns a text that is the same for two entries with the same
// component, variable and attributeType. An identifierString is
// case-insensitive (section 2.1.4), and an absent attributeType is Actual.
func keyOf(data types.SetVariableDataType) string {
	component, variable := data.Component(), data.Variable()

	attribute := types.AttributeEnumTypeActual
	if given := data.AttributeType(); given != nil {
		attribute = *given
	}

	key := strings.Join([]string{
		strconv.Quote(component.Name().Value()),
		quoted(component.Instance()),
		placeOf(component.Evse()),
		strconv.Quote(variable.Name().Value()),
		quoted(variable.Instance()),
		attribute.String(),
	}, " ")

	return strings.ToLower(key)
}

// quoted returns the instance in quotes. No instance and an empty one are the
// same (B06.FR.15).
func quoted(instance *types.IdentifierString50) string {
	if instance == nil {
		return strconv.Quote("")
	}

	return strconv.Quote(instance.Value())
}

// placeOf returns the EVSE and the connector.
func placeOf(evse *types.EVSEType) string {
	if evse == nil {
		return ""
	}

	place := evse.Id().String()
	if connectorId := evse.ConnectorId(); connectorId != nil {
		place += "/" + connectorId.String()
	}

	return place
}
