// Package transaction holds the Transaction aggregate of OCPP 2.1
// (functional block E).
//
// A Charging Station gives a transaction its transactionId and reports it with
// TransactionEventRequest messages: Started, any number of Updated, and Ended.
// The events can arrive late, more than once and out of order, because a
// Charging Station that was offline sends them again (use cases E04, E12 and
// E13). [Transaction.Record] takes them in any order.
package transaction
