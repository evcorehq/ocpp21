package dispatch

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"

	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/installcertificate"
)

// certificateBlock is the type of a PEM block with a certificate.
const certificateBlock = "CERTIFICATE"

// signedRules are the rules for a certificate that the CSMS sends after a
// SignCertificateRequest.
func signedRules() []rule[certificatesigned.Request] {
	return []rule[certificatesigned.Request]{{
		func(request certificatesigned.Request) bool {
			return !isPEM(request.CertificateChain().Value())
		},
		"certificateChain: must be PEM encoded (A00.FR.507)",
	}}
}

// installRules are the rules for a root certificate that the CSMS installs.
func installRules() []rule[installcertificate.Request] {
	return []rule[installcertificate.Request]{{
		func(request installcertificate.Request) bool {
			return !isPEM(request.Certificate().Value())
		},
		"certificate: must be PEM encoded (A00.FR.507)",
	}}
}

// isPEM reports whether text has one or more certificates in PEM format, and no
// other block. It reads no field of a certificate, because Go does not know
// each curve that the spec allows. The Charging Station verifies them.
func isPEM(text string) bool {
	block, rest := pem.Decode([]byte(text))
	if block == nil {
		return false
	}

	for block != nil {
		if block.Type != certificateBlock || !isSequence(block.Bytes) {
			return false
		}

		block, rest = pem.Decode(rest)
	}

	return len(bytes.TrimSpace(rest)) == none
}

// isSequence reports whether der is one ASN.1 sequence, as a certificate is.
func isSequence(der []byte) bool {
	var value asn1.RawValue

	rest, err := asn1.Unmarshal(der, &value)

	return err == nil && len(rest) == none &&
		value.Class == asn1.ClassUniversal &&
		value.Tag == asn1.TagSequence && value.IsCompound
}
