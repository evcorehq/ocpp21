# Test data

`payloads/` holds a sample of each request and response that the engine
sends or takes. `full` has every field of the spec, and `minimal` only the
required ones. The files are copies of `testdata/payloads` in
[`ocpp21j`](https://github.com/evcorehq/ocpp21j).

`calls/` holds a CALL of the CSMS for each rule that `Dispatcher.Sending`
checks. `rule` is the ID of the rule that the payload breaks, and it is empty
for a payload that the CSMS may send.

`answers/` holds answers of the Decider to a request of a Charging Station.
`rule` is the ID of the rule that the answer breaks, or empty. `reply` is what
the Charging Station gets, or `null` for CALLERROR InternalError.
