// Package devicemodel holds the device model of a Charging Station, as the
// CSMS knows it from the reports of the Charging Station.
//
// OCPP 2.1 describes a Charging Station as Components, each with
// Variables, and each Variable with up to four attributes: Actual, Target,
// MinSet and MaxSet. The Charging Station reports them in
// NotifyReportRequest (use cases B07 and B08). A Component is identified by
// its name, its instance and its EVSE; a Variable by its name and its
// instance. Names and instances are identifierString values, which the spec
// makes case-insensitive, so the model compares them without regard to case.
//
// Proposal: the device model is a package of ocpp21, because it shares the
// module's release rhythm (plan, "Repositories and modules"). The M0 ADR
// confirms its shape.
//
// The package imports only the standard library and the OCPP 2.1 primitive
// libraries. It knows no SQL, gRPC, queue or WebSocket.
package devicemodel
