package chargingstation

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Event is a TransactionEventRequest that the Charging Station sent while it
// had an instruction for it.
type Event struct {
	// Number tells the events of a Charging Station apart.
	Number int `json:"number"`
	// TransactionId is the transaction of the event.
	TransactionId string `json:"transactionId"`
	// EvseId is the EVSE of the transaction. It is nil as long as no event of
	// the transaction named it, which only one of them does (E01.FR.16).
	EvseId *int32 `json:"evseId,omitempty"`
	// SeqNo is the seqNo of the event, or nil when it has none.
	SeqNo *int32 `json:"seqNo,omitempty"`
}

// isOf reports whether the event is of the transaction. The case of a
// transactionId does not count (Part 2, 2.1.4).
func (e Event) isOf(transactionId string) bool {
	return strings.EqualFold(e.TransactionId, transactionId)
}

// isRepeated reports whether the message is an event that the Charging Station
// sent before for an instruction that it still has. A repeat names no other
// EVSE than the one of the transaction, and fits the instruction as the first
// one did.
func (c ChargingStation) isRepeated(message Message) bool {
	return message.isEvent() && message.SeqNo != nil &&
		slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
			return kept.covers(message) &&
				slices.ContainsFunc(kept.Events, message.repeats)
		})
}

// repeats reports whether m is the event again: it has the same transaction
// and seqNo, and it names no EVSE or the one of the transaction.
func (m Message) repeats(event Event) bool {
	return event.isOf(*m.TransactionId) &&
		event.SeqNo != nil && *event.SeqNo == *m.SeqNo &&
		(m.EvseId == nil || event.EvseId != nil && *event.EvseId == *m.EvseId)
}

// sentEvent returns c after an event of a transaction, and whether an
// instruction asked for it.
//
// The event can leave out its EVSE, so more than one instruction can ask for
// it, and nobody can tell which one it completes. So each of them keeps the
// event, but one whose place for it never gets free: see [ownedOf]. An
// instruction is over when the other ones are not enough for all the events
// that they keep. One that is over stays with its event, so that the Charging
// Station can send the event again: see [ChargingStation.Sent].
func (c ChargingStation) sentEvent(message Message) (ChargingStation, bool) {
	settled := settle(c.triggered)
	event := c.eventOf(message)
	triggered := withEVSE(settled.open(), event)
	owned := ownedOf(triggered)

	for index := range triggered {
		kept := &triggered[index]
		if kept.allows(message) && !owned[kept.placeOf(event, index)] {
			kept.Events = append(kept.Events, event)
		}
	}

	asked := slices.ContainsFunc(triggered, func(kept Instruction) bool {
		return kept.holds(event)
	})

	_, enough := ownersOf(triggered, eventsOf(triggered))
	if !asked || !enough {
		return c, false
	}

	c.triggered = slices.Concat(settled.over(), lastEvents(triggered))

	return c, true
}

// lastEvents returns the instructions without their oldest events, when they
// keep more than maxEvents. The place of such an event gets free, so the
// Charging Station can still send the event again.
func lastEvents(triggered []Instruction) []Instruction {
	events := eventsOf(triggered)
	if len(events) <= maxEvents {
		return triggered
	}

	return withoutEvents(triggered, events[:len(events)-maxEvents])
}

// eventOf returns the event of a TransactionEventRequest, with the EVSE that
// an earlier event of its transaction named.
func (c ChargingStation) eventOf(message Message) Event {
	return Event{
		Number:        nextNumber(c.triggered),
		TransactionId: *message.TransactionId,
		EvseId: cloned(cmp.Or(
			message.EvseId, evseOf(c.triggered, *message.TransactionId),
		)),
		SeqNo: cloned(message.SeqNo),
	}
}

// endedBy returns c after an event that ends the instruction for every EVSE at
// index, of those that are open. The instruction stays once for that event and
// for each one that it kept, as instructions that are over, so that the
// Charging Station can send those events again. When there are too many
// instructions, the oldest ones that are over go.
func (c ChargingStation) endedBy(index int, message Message) ChargingStation {
	settled := settle(c.triggered)
	over, open := settled.over(), settled.open()
	ended := open[index]

	events := slices.Concat(ended.Events, []Event{c.eventOf(message)})

	for _, event := range events {
		kept := ended.clone()
		kept.Once = true
		kept.Done = nil
		kept.Connectors = nil
		kept.Events = []Event{event}
		over = append(over, kept)
	}

	rest := withoutIndex(open, index)
	c.triggered = slices.Concat(newest(over, maxInstructions-len(rest)), rest)

	return c
}

// newest returns the last instructions of kept, at most limit of them. The
// oldest ones are first.
func newest(kept []Instruction, limit int) []Instruction {
	return kept[max(len(kept)-max(limit, first), first):]
}

// evseOf returns the EVSE that an earlier event of the transaction named, or
// nil.
func evseOf(triggered []Instruction, transactionId string) *int32 {
	for _, event := range eventsOf(triggered) {
		if event.EvseId != nil && event.isOf(transactionId) {
			return event.EvseId
		}
	}

	return nil
}

// nextNumber returns a number that is higher than the one of every event.
func nextNumber(triggered []Instruction) int {
	number := one
	for _, event := range eventsOf(triggered) {
		number = max(number, event.Number+one)
	}

	return number
}

// eventsOf returns the events that the instructions keep, each of them once,
// in the order of their numbers.
func eventsOf(triggered []Instruction) []Event {
	var events []Event

	seen := make(map[int]bool)

	for _, kept := range triggered {
		for _, event := range kept.Events {
			if !seen[event.Number] {
				seen[event.Number] = true
				events = append(events, event)
			}
		}
	}

	slices.SortFunc(events, func(one, other Event) int {
		return one.Number - other.Number
	})

	return events
}

// withEVSE returns a copy of the instructions in which the earlier events of
// the same transaction have the EVSE of the event.
func withEVSE(triggered []Instruction, event Event) []Instruction {
	copied := make([]Instruction, first, len(triggered))

	for _, kept := range triggered {
		kept = kept.clone()

		for index, earlier := range kept.Events {
			if event.EvseId != nil && earlier.isOf(event.TransactionId) {
				kept.Events[index].EvseId = cloned(event.EvseId)
			}
		}

		copied = append(copied, kept)
	}

	return copied
}

// place is a place for one event in an instruction.
type place struct {
	// index is the index of the instruction.
	index int
	// of is the EVSE or the transaction that the place is for, when the
	// instruction asks for one event of each. Otherwise, it is empty.
	of string
}

// owners says which event completed which instruction.
type owners struct {
	triggered []Instruction
	// holders has the indexes of the instructions that keep an event, by the
	// number of the event.
	holders map[int][]int
	events  map[place]Event
}

// newOwners returns the owners of the instructions, before any event has a
// place.
func newOwners(triggered []Instruction) owners {
	holders := make(map[int][]int)

	for index, kept := range triggered {
		for _, event := range kept.Events {
			holders[event.Number] = append(holders[event.Number], index)
		}
	}

	return owners{
		triggered: triggered, holders: holders, events: make(map[place]Event),
	}
}

// ownedOf returns the places that never get free: each one is the only place of
// an event. An instruction keeps that event until it ends, and no instruction
// gets an older event later.
func ownedOf(triggered []Instruction) map[place]bool {
	owners := newOwners(triggered)
	owned := make(map[place]bool)

	for _, event := range eventsOf(triggered) {
		places := owners.placesOf(event)
		if len(places) == one {
			owned[places[first]] = true
		}
	}

	return owned
}

// ownersOf gives each event a place of its own. It returns false when there are
// not enough places.
func ownersOf(triggered []Instruction, events []Event) (owners, bool) {
	owners := newOwners(triggered)

	return owners, !slices.ContainsFunc(events, func(event Event) bool {
		return !owners.assign(event, make(map[place]bool))
	})
}

// assign gives the event a place, and reports whether there is one. An event
// that had the place gets another one. seen holds the places that were tried.
func (o owners) assign(event Event, seen map[place]bool) bool {
	return slices.ContainsFunc(o.placesOf(event), func(free place) bool {
		if seen[free] {
			return false
		}

		seen[free] = true

		other, taken := o.events[free]
		if taken && !o.assign(other, seen) {
			return false
		}

		o.events[free] = event

		return true
	})
}

// placesOf returns the places that the event can have.
func (o owners) placesOf(event Event) []place {
	holders := o.holders[event.Number]
	places := make([]place, first, len(holders))
	of := event.key()

	for _, index := range holders {
		kept := o.triggered[index]
		if fits(kept.EvseId, event.EvseId) {
			places = append(places, kept.placeAt(index, of))
		}
	}

	return places
}

// holds reports whether the instruction keeps the event.
func (i Instruction) holds(event Event) bool {
	return slices.ContainsFunc(i.Events, func(kept Event) bool {
		return kept.Number == event.Number
	})
}

// placeOf returns the place of the event in the instruction at index.
func (i Instruction) placeOf(event Event, index int) place {
	return i.placeAt(index, event.key())
}

// placeAt returns the place in the instruction at index for the event with the
// key. An instruction for one message has one place.
func (i Instruction) placeAt(index int, key string) place {
	if i.Once {
		key = ""
	}

	return place{index: index, of: key}
}

// key names the EVSE of the event, or its transaction as long as no event named
// the EVSE. An instruction for every EVSE has one place for each key.
func (e Event) key() string {
	if e.EvseId != nil {
		return strconv.Itoa(int(*e.EvseId))
	}

	// A transactionId has no space, so it is never the number of an EVSE.
	return " " + strings.ToLower(e.TransactionId)
}

// open returns c without the instructions that are over. Those stayed for a
// repeat of their event, and ask for nothing more.
func (c ChargingStation) open() ChargingStation {
	c.triggered = openOf(c.triggered)

	return c
}

// openOf returns the instructions that are not over.
func openOf(triggered []Instruction) []Instruction {
	return settle(triggered).open()
}

// settled says which instructions are over.
type settled struct {
	triggered []Instruction
	// events holds the event that completed the instruction at each index.
	events map[int]Event
}

// settle finds the instructions that are over: each event has a place, and the
// event of the only place of such an instruction can have no other one.
func settle(triggered []Instruction) settled {
	owners, _ := ownersOf(triggered, eventsOf(triggered))
	movable := owners.movable()
	events := make(map[int]Event, len(triggered))

	for index, kept := range triggered {
		only := place{index: index, of: ""}

		event, taken := owners.events[only]
		if kept.Once && taken && !movable[only] {
			events[index] = event
		}
	}

	return settled{triggered: triggered, events: events}
}

// over returns the instructions that are over, each with the event that
// completed it.
func (s settled) over() []Instruction {
	var over []Instruction

	for index, kept := range s.triggered {
		event, ended := s.events[index]
		if ended {
			kept.Events = []Event{event}
			over = append(over, kept)
		}
	}

	return over
}

// open returns the instructions that are not over, without the events that
// completed the other ones.
func (s settled) open() []Instruction {
	open := make([]Instruction, first, len(s.triggered))

	for index, kept := range s.triggered {
		_, ended := s.events[index]
		if !ended {
			open = append(open, kept)
		}
	}

	return withoutEvents(open, slices.Collect(maps.Values(s.events)))
}

// movable returns the places whose event can have another place: one that is
// free, or one whose own event can move.
func (o owners) movable() map[place]bool {
	movable := make(map[place]bool, len(o.events))

	// Each round finds more places. The last one finds none.
	for known := noIndex; known != len(movable); {
		known = len(movable)

		for taken := range o.events {
			if movable[taken] || o.canMove(taken, movable) {
				movable[taken] = true
			}
		}
	}

	return movable
}

// canMove reports whether the event of the place can have another place, when
// the events of the movable places make room.
func (o owners) canMove(taken place, movable map[place]bool) bool {
	return slices.ContainsFunc(
		o.placesOf(o.events[taken]), func(other place) bool {
			_, busy := o.events[other]

			return !busy || movable[other]
		},
	)
}

// withoutEvents returns a copy of the instructions that do not keep the events.
func withoutEvents(triggered []Instruction, gone []Event) []Instruction {
	isGone := func(event Event) bool {
		return slices.ContainsFunc(gone, func(other Event) bool {
			return event.Number == other.Number
		})
	}
	kept := slices.Clone(triggered)

	for index := range kept {
		kept[index].Events = slices.DeleteFunc(
			slices.Clone(kept[index].Events), isGone,
		)
	}

	return kept
}

// withoutIndex returns a copy of the instructions without the one at index. The
// events that it keeps count as its own.
func withoutIndex(triggered []Instruction, index int) []Instruction {
	return withoutEvents(
		slices.Delete(slices.Clone(triggered), index, index+one),
		triggered[index].Events,
	)
}
