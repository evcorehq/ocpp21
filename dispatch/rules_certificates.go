package dispatch

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"
	"strings"

	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/installcertificate"
)

const (
	// certificateBlock is the type of a PEM block with a certificate.
	certificateBlock = "CERTIFICATE"
	// blockStart is the start of the first line of a PEM block.
	blockStart = "-----BEGIN "
)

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
	// pem.Decode skips a block that it cannot read, so each line that begins
	// a block must give one.
	blocks := starts(text)
	if blocks == none {
		return false
	}

	rest := []byte(text)

	for range blocks {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil || block.Type != certificateBlock ||
			!isSequence(block.Bytes) {
			return false
		}
	}

	return len(bytes.TrimSpace(rest)) == none
}

// starts returns how many lines of text begin a PEM block. It counts an
// indented line too, which pem.Decode does not read.
func starts(text string) int {
	total := none

	for line := range strings.Lines(text) {
		if strings.HasPrefix(strings.TrimSpace(line), blockStart) {
			total++
		}
	}

	return total
}

// isSequence reports whether der is one ASN.1 sequence, as a certificate is.
func isSequence(der []byte) bool {
	var value asn1.RawValue

	rest, err := asn1.Unmarshal(der, &value)

	return err == nil && len(rest) == none &&
		value.Class == asn1.ClassUniversal &&
		value.Tag == asn1.TagSequence && value.IsCompound
}
