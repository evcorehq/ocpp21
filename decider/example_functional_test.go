//go:build !unit && !integration

package decider_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	types "github.com/evcorehq/ocpp21types"
)

// allowList accepts the IdTokens of one list, which has them in upper case: an
// IdToken is not case-sensitive. A real Decider implements every
// method. This one embeds the interface, because the example calls only
// Authorize.
type allowList struct {
	decider.Decider

	idTokens map[string]bool
}

// Authorize answers Accepted for an IdToken of the list, and Unknown for any
// other.
func (list allowList) Authorize(
	_ context.Context,
	_ ocpp21j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	status := types.AuthorizationStatusEnumTypeUnknown
	if list.idTokens[strings.ToUpper(request.IdToken().IdToken().String())] {
		status = types.AuthorizationStatusEnumTypeAccepted
	}

	info, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              status,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})
	if err != nil {
		return authorize.Response{}, err
	}

	return authorize.NewResponse(authorize.ResponseFields{
		CertificateStatus:     nil,
		AllowedEnergyTransfer: nil,
		Tariff:                nil,
		IdTokenInfo:           info,
		CustomData:            nil,
	})
}

// Give the business answers of a CSMS, here from a list of IdTokens.
func ExampleDecider() {
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(),
		Decider: allowList{
			Decider: nil, idTokens: map[string]bool{"04A1B2C3": true},
		},
		Now: nil,
	})

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, frame := range []string{
		`[2,"1","Authorize",` +
			`{"idToken":{"idToken":"04a1b2c3","type":"ISO14443"}}]`,
		`[2,"2","Authorize",` +
			`{"idToken":{"idToken":"FFFFFFFF","type":"ISO14443"}}]`,
	} {
		message, err := ocpp21j.Parse([]byte(frame))
		if err != nil {
			fmt.Println(err)

			return
		}

		call, isCall := message.(ocpp21j.Call)
		if !isCall {
			return
		}

		answer, err := dispatcher.HandleCall(
			context.Background(), identity, call,
		)
		if err != nil {
			fmt.Println(err)

			return
		}

		text, err := json.Marshal(answer)
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(string(text))
	}
	// Output:
	// [3,"1",{"idTokenInfo":{"status":"Accepted"}}]
	// [3,"2",{"idTokenInfo":{"status":"Unknown"}}]
}
