package devicemodel

import (
	"maps"
	"slices"
	"strings"

	types "github.com/evcorehq/ocpp21types"
)

// separator is between the parts of a Key. An identifierString cannot hold it
// (Part 2, section 2.1.4).
const separator = "/"

// Key names one Variable of one Component of a Charging Station. Two reports
// about the same Variable have the same Key. Keys sort by Component, then by
// Variable. A store can keep a Key as text.
type Key string

// KeyOf returns the Key of the Variable that report is about: the name, the
// instance and the EVSE of the Component, and the name and the instance of the
// Variable, in lower case.
func KeyOf(report types.ReportDataType) Key {
	component, variable := report.Component(), report.Variable()
	evseId, connectorId := "", ""

	if evse := component.Evse(); evse != nil {
		evseId = evse.Id().String()

		if connector := evse.ConnectorId(); connector != nil {
			connectorId = connector.String()
		}
	}

	return Key(strings.ToLower(strings.Join([]string{
		component.Name().Value(), optional(component.Instance()),
		evseId, connectorId,
		variable.Name().Value(), optional(variable.Instance()),
	}, separator)))
}

// Model is the device model of one Charging Station. The zero value is an
// empty model.
//
// A Model is a value: [Model.Report] returns a new Model and leaves the one
// it is called on unchanged.
type Model struct {
	variables map[Key]types.ReportDataType
}

// Report returns the model with the reports. Each one replaces the report
// kept for the same Variable of the same Component.
func (m Model) Report(reports ...types.ReportDataType) Model {
	variables := maps.Clone(m.variables)
	if variables == nil {
		variables = make(map[Key]types.ReportDataType)
	}

	for _, report := range reports {
		variables[KeyOf(report)] = report
	}

	return Model{variables: variables}
}

// Variables returns the reports in the order of their Keys: those after the
// given Key, and no more than limit. An empty Key starts with the first one.
func (m Model) Variables(after Key, limit int) []types.ReportDataType {
	var found []types.ReportDataType

	for _, key := range slices.Sorted(maps.Keys(m.variables)) {
		if key > after && len(found) < limit {
			found = append(found, m.variables[key])
		}
	}

	return found
}

func optional(instance *types.IdentifierString50) string {
	if instance == nil {
		return ""
	}

	return instance.Value()
}
