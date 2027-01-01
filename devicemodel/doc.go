// Package devicemodel holds the device model of an OCPP 2.1 Charging
// Station, as the station reports it (Part 1, and use cases B07 and B08).
//
// A Charging Station describes itself as Components with Variables. It reports
// them in NotifyReportRequest messages, one ReportDataType for each Variable
// of a Component. [Model] keeps the last report of each one, and
// its characteristics when that report has none.
//
// The names of Components and Variables are case-insensitive: [KeyOf] gives
// the same [Key] for "OCPPCommCtrlr" and "ocppcommctrlr".
package devicemodel
