package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// ErrWrongAnswer reports a CALLRESULT of the Charging Station that does not
// belong to the request: its elements are not those of the CALL.
var ErrWrongAnswer = errors.New("dispatch: the answer is for another request")

// element is the part of an element of a request or a response that says which
// variable it is about.
type element struct {
	AttributeType string    `json:"attributeType"`
	Component     component `json:"component"`
	Variable      variable  `json:"variable"`
}

type component struct {
	Evse     *evse   `json:"evse"`
	Instance *string `json:"instance"`
	Name     string  `json:"name"`
}

type evse struct {
	ConnectorId *number `json:"connectorId"`
	Id          number  `json:"id"`
}

type variable struct {
	Instance *string `json:"instance"`
	Name     string  `json:"name"`
}

// sameVariable reports whether both elements have the same component and
// variable. Names are compared without regard to case (Part 2, section 2.1.4).
func (e element) sameVariable(other element) bool {
	return same(e.Component.Evse, other.Component.Evse, samePlace) &&
		strings.EqualFold(e.Component.Name, other.Component.Name) &&
		sameInstance(e.Component.Instance, other.Component.Instance) &&
		strings.EqualFold(e.Variable.Name, other.Variable.Name) &&
		sameInstance(e.Variable.Instance, other.Variable.Instance)
}

// sameInstance reports whether both name the same instance. No instance and an
// empty one are the same: "no value or an empty string is provided for
// instance" (B06.FR.15). devicemodel.KeyOf follows the same rule.
func sameInstance(one, other *string) bool {
	return strings.EqualFold(textOf(one), textOf(other))
}

func textOf(optional *string) string {
	if optional == nil {
		return ""
	}

	return *optional
}

// samePlace reports whether both are the same EVSE or connector.
func samePlace(one, other evse) bool {
	return one.Id == other.Id &&
		same(one.ConnectorId, other.ConnectorId, func(one, other number) bool {
			return one == other
		})
}

// same reports whether two optional fields are equal. An absent field equals
// only an absent one.
func same[F any](one, other *F, equal func(one, other F) bool) bool {
	if one == nil || other == nil {
		return one == other
	}

	return equal(*one, *other)
}

// sameAttribute reports whether both elements have the same component,
// variable and attributeType.
func (e element) sameAttribute(other element) bool {
	return e.sameVariable(other) && e.attribute() == other.attribute()
}

// attribute returns the attributeType: "Default is Actual when omitted"
// (SetVariableResultType, GetVariableResultType).
func (e element) attribute() string {
	if e.AttributeType == "" {
		return types.AttributeEnumTypeActual.String()
	}

	return e.AttributeType
}

// pairing says how the elements of a response belong to those of a request.
type pairing struct {
	// asked and answered name the fields with the elements.
	asked, answered string
	// count, variable and attribute are the IDs of the rules: one result for
	// each element, with the same component and variable, and with the same
	// attributeType.
	count, variable, attribute string
}

func pairings() map[ocpp21j.Action]pairing {
	return map[ocpp21j.Action]pairing{
		ocpp21j.ActionSetVariables: {
			"setVariableData", "setVariableResult",
			"B05.FR.01", "B05.FR.02", "B05.FR.03",
		},
		ocpp21j.ActionGetVariables: {
			"getVariableData", "getVariableResult",
			"B06.FR.01", "B06.FR.02", "B06.FR.03",
		},
		// Its elements have no attributeType.
		ocpp21j.ActionSetVariableMonitoring: {
			"setMonitoringData", "setMonitoringResult",
			"N04.FR.01", "N04.FR.02", "N04.FR.02",
		},
	}
}

// CheckAnswer checks that the payload of a CALLRESULT belongs to the payload of
// the request of the CSMS with the Action. It returns an error that wraps
// [ErrWrongAnswer] and names the ID of the rule when:
//
//   - a SetVariablesResponse or a GetVariablesResponse has not one result for
//     each element of the request (B05.FR.01, B06.FR.01), or one with another
//     component and variable (B05.FR.02, B06.FR.02) or attributeType
//     (B05.FR.03, B06.FR.03)
//   - a SetVariableMonitoringResponse has not one result for each element of
//     the request (N04.FR.01), or one with another component and variable
//     (N04.FR.02)
//   - a ClearVariableMonitoringResponse has no result for an id of the request
//     (N06.FR.05)
//
// The Charging Station can have carried out the CALL all the same. CheckAnswer
// returns nil for any other Action. The Action of a signed CALL, such as
// SetVariables-Signed, counts as the normal one. The request and the response
// are the normal ones.
func CheckAnswer(
	action ocpp21j.Action,
	request, response json.RawMessage,
) error {
	action = unsigned(action)

	if action == ocpp21j.ActionClearVariableMonitoring {
		return checkCleared(request, response)
	}

	rules, known := pairings()[action]
	if !known {
		return nil
	}

	asked, askedErr := field[element](request, rules.asked)
	answered, answeredErr := field[element](response, rules.answered)

	err := errors.Join(askedErr, answeredErr)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWrongAnswer, err)
	}

	if len(asked) != len(answered) {
		return wrongAnswer(rules.count)
	}

	left := slices.Clone(asked)

	for _, result := range answered {
		index := slices.IndexFunc(left, result.sameAttribute)
		if index < none {
			return wrongAnswer(rules.broken(asked, result))
		}

		left = slices.Delete(left, index, index+single)
	}

	return nil
}

// broken returns the ID of the rule that a result breaks. No element of the
// request is left for it.
func (p pairing) broken(asked []element, result element) string {
	switch {
	case !slices.ContainsFunc(asked, result.sameVariable):
		return p.variable
	case !slices.ContainsFunc(asked, result.sameAttribute):
		return p.attribute
	default:
		return p.count
	}
}

// checkCleared checks a ClearVariableMonitoringResponse: "For every id in a
// ClearVariableMonitoringRequest the Charging Station SHALL add a
// clearMonitoringResult element" (N06.FR.05).
func checkCleared(request, response json.RawMessage) error {
	type result struct {
		Id number `json:"id"`
	}

	asked, askedErr := field[number](request, "id")
	answered, answeredErr := field[result](response, "clearMonitoringResult")

	err := errors.Join(askedErr, answeredErr)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWrongAnswer, err)
	}

	for _, id := range asked {
		if !slices.Contains(answered, result{Id: id}) {
			return wrongAnswer("N06.FR.05")
		}
	}

	return nil
}

// field returns the list in the field of a payload.
func field[E any](payload json.RawMessage, name string) ([]E, error) {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(payload, &fields)
	if err != nil {
		return nil, fmt.Errorf("dispatch: payload: %w", err)
	}

	var list []E

	err = json.Unmarshal(fields[name], &list)
	if err != nil {
		return nil, fmt.Errorf("dispatch: %s: %w", name, err)
	}

	return list, nil
}

func wrongAnswer(rule string) error {
	return fmt.Errorf("%w (%s)", ErrWrongAnswer, rule)
}
