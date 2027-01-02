package dispatch

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
	types "github.com/evcorehq/ocpp21types"
)

// errInvalidAnswer is the fault of an answer of the Decider that breaks a rule
// that the spec gives to the CSMS. Such an answer counts as no answer.
var errInvalidAnswer = errors.New("the answer breaks the spec")

// answered is a request with the answer of the Decider.
type answered[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] struct {
	request  Q
	response R
}

// fitting returns asked with an error for an answer that breaks a rule.
func fitting[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	asked askFunc[Q, R],
	rules ...rule[answered[Q, R]],
) askFunc[Q, R] {
	return func(
		csms decider.Decider,
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		response, err := asked(csms, ctx, identity, request)
		if err != nil {
			return response, err
		}

		return response, faultsAs(errInvalidAnswer, answered[Q, R]{
			request: request, response: response,
		}, rules)
	}
}

// authorization is an AuthorizeRequest with its answer.
type authorization = answered[authorize.Request, authorize.Response]

// authorizeRules are the rules for the answer to an AuthorizeRequest.
func authorizeRules() []rule[authorization] {
	return append(slices.Concat(certificateRules(), shownRules()),
		rule[authorization]{
			func(done authorization) bool {
				info := done.response.IdTokenInfo()

				return info.Status() ==
					types.AuthorizationStatusEnumTypeNotAtThisLocation &&
					len(info.EvseId()) != none
			},
			"idTokenInfo.evseId: must be absent with status " +
				"NotAtThisLocation (C01.FR.22)",
		},
		rule[authorization]{
			func(done authorization) bool {
				tariff := done.response.Tariff()

				return tariff != nil && tariff.ValidFrom() != nil
			},
			"tariff.validFrom: must be absent (I08.FR.09)",
		},
	)
}

// shownRules are the rules for the texts of the answer, which the Charging
// Station shows.
func shownRules() []rule[authorization] {
	return slices.Concat(
		infoRules(func(done authorization) []types.IdTokenInfoType {
			return []types.IdTokenInfoType{done.response.IdTokenInfo()}
		}),
		tariffRules(func(done authorization) []types.TariffType {
			return oneOrNone(done.response.Tariff())
		}),
	)
}

// certificateRules are the rules for the certificateStatus of an answer.
func certificateRules() []rule[authorization] {
	return []rule[authorization]{
		{
			func(done authorization) bool {
				return hasCertificate(done.request) &&
					!isCertificateResult(done.response.CertificateStatus())
			},
			"certificateStatus: must give the result for the certificate " +
				"of the request (C07.FR.13 to C07.FR.17)",
		},
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeContractCancelled,
			isRefused,
			"must be Blocked, Expired, Invalid or Unknown with "+
				"certificateStatus ContractCancelled (C07.FR.13)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeAccepted,
			func(status types.AuthorizationStatusEnumType) bool {
				return !isRefused(status)
			},
			"must not be Blocked, Expired, Invalid or Unknown with "+
				"certificateStatus Accepted (C07.FR.14)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertificateExpired,
			isStatus(types.AuthorizationStatusEnumTypeExpired),
			"must be Expired with certificateStatus CertificateExpired "+
				"(C07.FR.15)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertificateRevoked,
			isStatus(types.AuthorizationStatusEnumTypeInvalid),
			"must be Invalid with certificateStatus CertificateRevoked "+
				"(C07.FR.16)",
		),
		statusRule(
			types.AuthorizeCertificateStatusEnumTypeCertChainError,
			isStatus(types.AuthorizationStatusEnumTypeInvalid),
			"must be Invalid with certificateStatus CertChainError "+
				"(C07.FR.17)",
		),
	}
}

// statusRule returns the rule for the idTokenInfo.status that goes with the
// result for the certificate of the request.
func statusRule(
	result types.AuthorizeCertificateStatusEnumType,
	fits func(status types.AuthorizationStatusEnumType) bool,
	text string,
) rule[authorization] {
	return rule[authorization]{
		func(done authorization) bool {
			given := done.response.CertificateStatus()

			return hasCertificate(done.request) &&
				given != nil && *given == result &&
				!fits(done.response.IdTokenInfo().Status())
		},
		"idTokenInfo.status: " + text,
	}
}

// hasCertificate reports whether the request has the contract certificate of
// the EV, or its hash data.
func hasCertificate(request authorize.Request) bool {
	return request.Certificate() != nil ||
		len(request.Iso15118CertificateHashData()) != none
}

// isCertificateResult reports whether the status is one that C07.FR.13 to
// C07.FR.17 name. The spec marks the other ones as not used.
func isCertificateResult(
	status *types.AuthorizeCertificateStatusEnumType,
) bool {
	return status != nil && *status !=
		types.AuthorizeCertificateStatusEnumTypeSignatureError &&
		*status !=
			types.AuthorizeCertificateStatusEnumTypeNoCertificateAvailable
}

// isRefused reports whether the status is one of those of C07.FR.13.
func isRefused(status types.AuthorizationStatusEnumType) bool {
	return slices.Contains([]types.AuthorizationStatusEnumType{
		types.AuthorizationStatusEnumTypeBlocked,
		types.AuthorizationStatusEnumTypeExpired,
		types.AuthorizationStatusEnumTypeInvalid,
		types.AuthorizationStatusEnumTypeUnknown,
	}, status)
}

// isStatus returns the check for one status.
func isStatus(
	want types.AuthorizationStatusEnumType,
) func(status types.AuthorizationStatusEnumType) bool {
	return func(status types.AuthorizationStatusEnumType) bool {
		return status == want
	}
}

// transactionAnswer is a TransactionEventRequest with its answer.
type transactionAnswer = answered[
	transactionevent.Request, transactionevent.Response,
]

// transactionRules are the rules for the answer to a TransactionEventRequest.
func transactionRules() []rule[transactionAnswer] {
	return slices.Concat(tokenRules(), updatedRules())
}

// updatedRules are the rules for the texts of the answer.
func updatedRules() []rule[transactionAnswer] {
	return slices.Concat(
		[]rule[transactionAnswer]{{
			func(done transactionAnswer) bool {
				return len(done.response.UpdatedPersonalMessageExtra()) !=
					none && done.response.UpdatedPersonalMessage() == nil
			},
			"updatedPersonalMessage: must have the text in the default " +
				"language when updatedPersonalMessageExtra has other " +
				"languages (I06.FR.02)",
		}},
		contentRules("updatedPersonalMessage", "Datatypes, section 2.66",
			func(done transactionAnswer) []types.MessageContentType {
				return append(
					done.response.UpdatedPersonalMessageExtra(),
					oneOrNone(done.response.UpdatedPersonalMessage())...,
				)
			},
		),
		infoRules(func(done transactionAnswer) []types.IdTokenInfoType {
			return oneOrNone(done.response.IdTokenInfo())
		}),
	)
}

// tokenRules are the rules for the idTokenInfo of the answer.
func tokenRules() []rule[transactionAnswer] {
	return []rule[transactionAnswer]{
		{
			func(done transactionAnswer) bool {
				return done.request.IdToken() != nil &&
					done.response.IdTokenInfo() == nil
			},
			"idTokenInfo: must be present for a request with an idToken " +
				"(E01.FR.12, C02.FR.02)",
		},
		{
			func(done transactionAnswer) bool {
				info := done.response.IdTokenInfo()

				return needsNoAuthorization(done.request) && info != nil &&
					info.Status() != types.AuthorizationStatusEnumTypeAccepted
			},
			"idTokenInfo.status: must be Accepted for an idToken of type " +
				"NoAuthorization (C02.FR.02)",
		},
	}
}

// needsNoAuthorization reports whether the idToken of the request has type
// NoAuthorization, for example after a start by button.
func needsNoAuthorization(request transactionevent.Request) bool {
	return request.IdToken() != nil && request.IdToken().Type().Value() ==
		types.IdTokenEnumStringTypeNoAuthorization
}

// vatAnswer is a VatNumberValidationRequest with its answer.
type vatAnswer = answered[
	vatnumbervalidation.Request, vatnumbervalidation.Response,
]

// vatRules are the rules for the answer to a VatNumberValidationRequest.
func vatRules() []rule[vatAnswer] {
	return []rule[vatAnswer]{
		{
			func(done vatAnswer) bool {
				return done.request.VatNumber() != done.response.VatNumber()
			},
			"vatNumber: must be the one of the request (Messages, section " +
				"1.91.2)",
		},
		{
			func(done vatAnswer) bool {
				asked, given := done.request.EvseId(), done.response.EvseId()

				return asked != nil && (given == nil || *asked != *given)
			},
			"evseId: must be the one of the request (C18.FR.10)",
		},
	}
}

// contractAnswer is a Get15118EVCertificateRequest with its answer.
type contractAnswer = answered[
	get15118evcertificate.Request, get15118evcertificate.Response,
]

// contractRules are the rules for the answer to a Get15118EVCertificateRequest.
// Only an EV with ISO 15118-20 asks for a number of contracts.
func contractRules() []rule[contractAnswer] {
	return []rule[contractAnswer]{
		{
			func(done contractAnswer) bool {
				return done.request.MaximumContractCertificateChains() != nil &&
					done.response.RemainingContracts() == nil &&
					done.response.Status() ==
						types.Iso15118EVCertificateStatusEnumTypeAccepted
			},
			"remainingContracts: must be there for a request with " +
				"maximumContractCertificateChains (M01.FR.04)",
		},
		{
			func(done contractAnswer) bool {
				return !isBase64(done.response.ExiResponse().Value())
			},
			"exiResponse: must be base64 encoded (Messages, section 1.23.2)",
		},
	}
}

// chainAnswer is a GetCertificateChainStatusRequest with its answer.
type chainAnswer = answered[
	getcertificatechainstatus.Request, getcertificatechainstatus.Response,
]

// chainRules are the rules for the answer to a
// GetCertificateChainStatusRequest.
func chainRules() []rule[chainAnswer] {
	return []rule[chainAnswer]{
		{
			func(done chainAnswer) bool {
				return !slices.Equal(
					certificateKeys(done.request.CertificateStatusRequests()),
					certificateKeys(done.response.CertificateStatus()),
				)
			},
			"certificateStatus: must have one entry for each certificate of " +
				"the request, with its certificateHashData and source " +
				"(M07.FR.08)",
		},
		{
			func(done chainAnswer) bool {
				return slices.ContainsFunc(
					done.response.CertificateStatus(), isUnknownToList,
				)
			},
			"certificateStatus.status: must be Good, Revoked or Failed with " +
				"source CRL (M07.FR.05, M07.FR.06 and M07.FR.07)",
		},
	}
}

// isUnknownToList reports whether the status is Unknown for a CRL. Only an OCSP
// responder can answer that it does not know a certificate.
func isUnknownToList(certificate types.CertificateStatusType) bool {
	return certificate.Source() ==
		types.CertificateStatusSourceEnumTypeCRL &&
		certificate.Status() == types.CertificateStatusEnumTypeUnknown
}

// certificate is an entry of the request or of the answer.
type certificate interface {
	CertificateHashData() types.CertificateHashDataType
	Source() types.CertificateStatusSourceEnumType
}

// certificateKeys returns the sorted keys of the certificates.
func certificateKeys[C certificate](certificates []C) []string {
	keys := make([]string, none, len(certificates))
	for _, each := range certificates {
		keys = append(keys, certificateKey(
			each.Source(), each.CertificateHashData(),
		))
	}

	slices.Sort(keys)

	return keys
}

// certificateKey returns a text that is the same for the same certificate and
// source. Upper and lower case are equal in an identifierString (Datatypes,
// section 2.1.4).
func certificateKey(
	source types.CertificateStatusSourceEnumType,
	hash types.CertificateHashDataType,
) string {
	return strings.Join([]string{
		string(source),
		string(hash.HashAlgorithm()),
		strings.ToLower(hash.IssuerNameHash().Value()),
		hash.IssuerKeyHash().Value(),
		strings.ToLower(hash.SerialNumber().Value()),
	}, "\x00")
}

// needsAnswer is a NotifyEVChargingNeedsRequest with its answer.
type needsAnswer = answered[
	notifyevchargingneeds.Request, notifyevchargingneeds.Response,
]

// needsRules are the rules for the answer to a NotifyEVChargingNeedsRequest.
func needsRules() []rule[needsAnswer] {
	return []rule[needsAnswer]{{
		func(done needsAnswer) bool {
			return done.response.Status() ==
				types.NotifyEVChargingNeedsStatusEnumTypeNoChargingProfile &&
				isISO15118Part2(done.request.ChargingNeeds())
		},
		"status: must be Rejected, not NoChargingProfile, in an ISO 15118-2 " +
			"session (K15.FR.04 and K17.FR.04)",
	}}
}

// isISO15118Part2 reports whether the needs come from an ISO 15118-2 session:
// they have the AC or DC parameters (K17.FR.06), and nothing of ISO 15118-20.
func isISO15118Part2(needs types.ChargingNeedsType) bool {
	return (needs.AcChargingParameters() != nil ||
		needs.DcChargingParameters() != nil) && !isISO15118Part20(needs)
}

// isISO15118Part20 reports whether the needs have a value that OCPP 2.1 added
// for ISO 15118-20: an energy transfer of that version, or one of its fields.
// The controlMode is optional, so a session of ISO 15118-20 can leave it out.
func isISO15118Part20(needs types.ChargingNeedsType) bool {
	older := []types.EnergyTransferModeEnumType{
		types.EnergyTransferModeEnumTypeACsinglephase,
		types.EnergyTransferModeEnumTypeACtwophase,
		types.EnergyTransferModeEnumTypeACthreephase,
		types.EnergyTransferModeEnumTypeDC,
	}

	return !slices.Contains(older, needs.RequestedEnergyTransfer()) ||
		needs.ControlMode() != nil ||
		needs.V2xChargingParameters() != nil ||
		needs.MobilityNeedsMode() != nil ||
		len(needs.AvailableEnergyTransfer()) > none ||
		needs.EvEnergyOffer() != nil ||
		needs.DerChargingParameters() != nil
}

// settlementAnswer is a NotifySettlementRequest with its answer.
type settlementAnswer = answered[
	notifysettlement.Request, notifysettlement.Response,
]

// receiptRules are the rules for the answer to a NotifySettlementRequest.
func receiptRules() []rule[settlementAnswer] {
	return []rule[settlementAnswer]{{
		func(done settlementAnswer) bool {
			receipt := done.response.ReceiptUrl()

			return receipt != nil && !isURL(receipt.Value())
		},
		"receiptUrl: must be a URL with a host (Messages, section 1.57.2)",
	}}
}

// statusAnswer is a GetCertificateStatusRequest with its answer.
type statusAnswer = answered[
	getcertificatestatus.Request, getcertificatestatus.Response,
]

// ocspRules are the rules for the answer to a GetCertificateStatusRequest.
func ocspRules() []rule[statusAnswer] {
	return []rule[statusAnswer]{
		{
			func(done statusAnswer) bool {
				result := done.response.OcspResult()
				if result == nil {
					return false
				}

				_, isResponse := ocspStatus(result.Value())

				return !isResponse
			},
			"ocspResult: must be an OCSPResponse, DER and then base64 " +
				"encoded (M06.FR.08 and M06.FR.09)",
		},
		{
			func(done statusAnswer) bool {
				result := done.response.OcspResult()
				if result == nil || done.response.Status() !=
					types.GetCertificateStatusEnumTypeAccepted {
					return false
				}

				status, _ := ocspStatus(result.Value())

				return status != successful
			},
			"status: must be Failed when the OCSPResponse has no " +
				"certificate status (M06.FR.04)",
		},
	}
}
