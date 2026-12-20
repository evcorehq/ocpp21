package devicemodel

import (
	"maps"
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// Model is the device model of one Charging Station. Build one with [New].
//
// A Model is a value: [Model.Report] returns a new Model and leaves the one
// it is called on unchanged.
type Model struct {
	station   ocpp21j.ChargingStationIdentity
	variables map[key][]types.VariableAttributeType
}

// key identifies one Variable of one Component, in lower case.
//
// evseId 0 means "no EVSE" and connectorId 0 means "no connector". That
// cannot clash with a real EVSE or connector: EVSEType.id is greater than
// 0, and a connectorId counts from 1 within its EVSE.
type key struct {
	component         string
	componentInstance string
	evseId            int32
	connectorId       int32
	variable          string
	variableInstance  string
}

// New returns the empty device model of the Charging Station station.
func New(station ocpp21j.ChargingStationIdentity) Model {
	return Model{
		station:   station,
		variables: map[key][]types.VariableAttributeType{},
	}
}

// ChargingStation returns the identity of the Charging Station that the
// model describes.
func (m Model) ChargingStation() ocpp21j.ChargingStationIdentity {
	return m.station
}

// Len returns the number of Variables in the model.
func (m Model) Len() int {
	return len(m.variables)
}

// Report returns the model with the attributes of one Variable of one
// Component, as a NotifyReportRequest reports them. They replace the
// attributes recorded before for the same Component and Variable.
func (m Model) Report(
	component types.ComponentType,
	variable types.VariableType,
	attributes ...types.VariableAttributeType,
) Model {
	variables := maps.Clone(m.variables)
	if variables == nil {
		variables = map[key][]types.VariableAttributeType{}
	}

	variables[newKey(component, variable)] = slices.Clone(attributes)
	m.variables = variables

	return m
}

// Attributes returns the attributes recorded for one Variable of one
// Component, and whether the model holds that Variable.
func (m Model) Attributes(
	component types.ComponentType,
	variable types.VariableType,
) ([]types.VariableAttributeType, bool) {
	attributes, found := m.variables[newKey(component, variable)]

	return slices.Clone(attributes), found
}

func newKey(component types.ComponentType, variable types.VariableType) key {
	var evseId, connectorId int32

	if evse := component.Evse(); evse != nil {
		evseId = evse.Id().Value()

		if connector := evse.ConnectorId(); connector != nil {
			connectorId = connector.Value()
		}
	}

	return key{
		component:         strings.ToLower(component.Name().Value()),
		componentInstance: lowerInstance(component.Instance()),
		evseId:            evseId,
		connectorId:       connectorId,
		variable:          strings.ToLower(variable.Name().Value()),
		variableInstance:  lowerInstance(variable.Instance()),
	}
}

func lowerInstance(instance *types.IdentifierString50) string {
	if instance == nil {
		return ""
	}

	return strings.ToLower(instance.Value())
}
