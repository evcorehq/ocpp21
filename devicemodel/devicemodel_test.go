//go:build !functional && !integration

package devicemodel_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	stationIdentity   = "CS001"
	commCtrlr         = "OCPPCommCtrlr"
	heartbeatInterval = "HeartbeatInterval"
	connector         = "Connector"
	firstValue        = "300"
	secondValue       = "60"
	noVariable        = 0
	oneVariable       = 1
	firstId           = 1
	secondId          = 2
)

func identifier(t *testing.T, value string) types.IdentifierString50 {
	t.Helper()

	result, err := types.NewIdentifierString50(value)
	if err != nil {
		t.Fatalf("NewIdentifierString50(%q): %v", value, err)
	}

	return result
}

func integer(t *testing.T, value int) *types.Integer {
	t.Helper()

	number, err := types.NewInteger(value)
	if err != nil {
		t.Fatalf("NewInteger(%d): %v", value, err)
	}

	return &number
}

func component(
	t *testing.T,
	name string,
	instance *types.IdentifierString50,
	evse *types.EVSEType,
) types.ComponentType {
	t.Helper()

	result, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       identifier(t, name),
		Instance:   instance,
		Evse:       evse,
		CustomData: nil,
	})
	if err != nil {
		t.Fatalf("NewComponentType: %v", err)
	}

	return result
}

func variable(t *testing.T, name string) types.VariableType {
	t.Helper()

	return types.NewVariableType(types.VariableTypeFields{
		Name:       identifier(t, name),
		Instance:   nil,
		CustomData: nil,
	})
}

func attribute(t *testing.T, value string) types.VariableAttributeType {
	t.Helper()

	text, err := types.NewString2500(value)
	if err != nil {
		t.Fatalf("NewString2500: %v", err)
	}

	result, err := types.NewVariableAttributeType(
		types.VariableAttributeTypeFields{
			Type:       nil,
			Value:      &text,
			Mutability: nil,
			Persistent: nil,
			Constant:   nil,
			CustomData: nil,
		},
	)
	if err != nil {
		t.Fatalf("NewVariableAttributeType: %v", err)
	}

	return result
}

func evse(
	t *testing.T, evseId int, connectorId *types.Integer,
) *types.EVSEType {
	t.Helper()

	result, err := types.NewEVSEType(types.EVSETypeFields{
		Id:          *integer(t, evseId),
		ConnectorId: connectorId,
		CustomData:  nil,
	})
	if err != nil {
		t.Fatalf("NewEVSEType: %v", err)
	}

	return &result
}

func newModel(t *testing.T) devicemodel.Model {
	t.Helper()

	station, err := ocpp21j.NewChargingStationIdentity(stationIdentity)
	if err != nil {
		t.Fatalf("NewChargingStationIdentity: %v", err)
	}

	return devicemodel.New(station)
}

func value(t *testing.T, attributes []types.VariableAttributeType) string {
	t.Helper()

	var values []string

	for _, each := range attributes {
		if each.Value() != nil {
			values = append(values, each.Value().Value())
		}
	}

	if len(values) != len(attributes) || values == nil {
		t.Fatalf("attributes = %v, want values", attributes)
	}

	return strings.Join(values, ",")
}

func TestNew(t *testing.T) {
	t.Parallel()

	model := newModel(t)

	if got := model.ChargingStation().Value(); got != stationIdentity {
		t.Errorf("ChargingStation() = %q, want %q", got, stationIdentity)
	}

	if got := model.Len(); got != noVariable {
		t.Errorf("Len() = %d, want 0", got)
	}

	_, found := model.Attributes(
		component(t, commCtrlr, nil, nil), variable(t, heartbeatInterval),
	)
	if found {
		t.Error("Attributes found a Variable in an empty model")
	}
}

func TestReport_CaseInsensitive(t *testing.T) {
	t.Parallel()

	model := newModel(t).Report(
		component(t, commCtrlr, nil, nil),
		variable(t, heartbeatInterval),
		attribute(t, firstValue),
	)

	attributes, found := model.Attributes(
		component(t, "ocppcommctrlr", nil, nil),
		variable(t, "HEARTBEATINTERVAL"),
	)
	if !found {
		t.Fatal("Attributes did not find the Variable in another case")
	}

	if got := value(t, attributes); got != firstValue {
		t.Errorf("value = %q, want %q", got, firstValue)
	}
}

func TestReport_ReplacesAttributes(t *testing.T) {
	t.Parallel()

	ctrlr := component(t, commCtrlr, nil, nil)
	interval := variable(t, heartbeatInterval)
	model := newModel(t).
		Report(ctrlr, interval, attribute(t, firstValue)).
		Report(ctrlr, interval, attribute(t, secondValue))

	attributes, _ := model.Attributes(ctrlr, interval)
	if got := value(t, attributes); got != secondValue {
		t.Errorf("value = %q, want %q", got, secondValue)
	}

	if got := model.Len(); got != oneVariable {
		t.Errorf("Len() = %d, want 1", got)
	}
}

func TestReport_ComponentKey(t *testing.T) {
	t.Parallel()

	instance := identifier(t, "Main")
	available := variable(t, "Available")
	first, second := integer(t, firstId), integer(t, secondId)
	components := map[string]types.ComponentType{
		"plain":       component(t, connector, nil, nil),
		"instance":    component(t, connector, &instance, nil),
		"evse":        component(t, connector, nil, evse(t, firstId, nil)),
		"connector 1": component(t, connector, nil, evse(t, firstId, first)),
		"connector 2": component(t, connector, nil, evse(t, firstId, second)),
	}

	model := newModel(t)
	for name, each := range components {
		model = model.Report(each, available, attribute(t, name))
	}

	if got := model.Len(); got != len(components) {
		t.Fatalf("Len() = %d, want %d", got, len(components))
	}

	for name, each := range components {
		attributes, found := model.Attributes(each, available)
		if !found {
			t.Fatalf("%s: not found", name)
		}

		if got := value(t, attributes); got != name {
			t.Errorf("%s: value = %q", name, got)
		}
	}
}

func TestReport_LeavesOriginal(t *testing.T) {
	t.Parallel()

	before := newModel(t)
	after := before.Report(
		component(t, commCtrlr, nil, nil), variable(t, heartbeatInterval),
	)

	if got := before.Len(); got != noVariable {
		t.Errorf("Len() of the original = %d, want 0", got)
	}

	if got := after.Len(); got != oneVariable {
		t.Errorf("Len() after Report = %d, want 1", got)
	}
}

func TestReport_ZeroModel(t *testing.T) {
	t.Parallel()

	model := devicemodel.Model{}.Report(
		component(t, commCtrlr, nil, nil), variable(t, heartbeatInterval),
	)

	if got := model.Len(); got != oneVariable {
		t.Errorf("Len() = %d, want 1", got)
	}
}
