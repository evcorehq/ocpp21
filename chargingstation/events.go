package chargingstation

import "slices"

// sentOnce returns c after an event of a transaction that completes an
// instruction for one event, and whether that changed it. The event can leave
// out its EVSE (E01.FR.16), so more than one instruction can allow it, and
// nobody can tell which one it completes. So each of them gets the number of
// the event in Events.
func (c ChargingStation) sentOnce(message Message) (ChargingStation, bool) {
	if !slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
		return kept.Once && kept.allows(message)
	}) {
		return c, false
	}

	// The number is higher than every one in use.
	number := one + slices.Max(append(eventsOf(c.triggered), first))
	triggered := slices.Clone(c.triggered)

	for index, kept := range triggered {
		if kept.Once && kept.allows(message) {
			triggered[index].Events = append(slices.Clone(kept.Events), number)
		}
	}

	c.triggered = openOf(triggered)

	return c, true
}

// eventsOf returns the numbers of the events in the instructions.
func eventsOf(triggered []Instruction) []int {
	var events []int
	for _, kept := range triggered {
		events = append(events, kept.Events...)
	}

	slices.Sort(events)

	return slices.Compact(events)
}

// openOf returns the instructions without the ones that are over. Each event
// completed one instruction. An instruction is over when the other ones are
// not enough for all the events.
func openOf(triggered []Instruction) []Instruction {
	events := eventsOf(triggered)
	open := make([]Instruction, first, len(triggered))

	for index, kept := range triggered {
		if isEnough(slices.Delete(
			slices.Clone(triggered), index, index+one,
		), events) {
			open = append(open, kept)
		}
	}

	return open
}

// isEnough reports whether each of the events can have an instruction of its
// own.
func isEnough(triggered []Instruction, events []int) bool {
	owners := owners{
		triggered: triggered,
		events:    make(map[int]int, len(events)),
	}

	return !slices.ContainsFunc(events, func(event int) bool {
		return !owners.assign(event, make(map[int]bool, len(triggered)))
	})
}

// owners says which instruction each event completed.
type owners struct {
	// triggered holds the instructions.
	triggered []Instruction
	// events holds the number of the event by the index of its instruction.
	events map[int]int
}

// assign gives the event an instruction of its own, and reports whether there
// is one. The event that had the instruction gets another one. seen holds the
// instructions that were tried for this event.
func (o owners) assign(event int, seen map[int]bool) bool {
	return slices.ContainsFunc(
		o.indexesOf(event), func(index int) bool {
			if seen[index] {
				return false
			}

			seen[index] = true

			other, taken := o.events[index]
			if taken && !o.assign(other, seen) {
				return false
			}

			o.events[index] = event

			return true
		},
	)
}

// indexesOf returns the indexes of the instructions that the event may have
// completed.
func (o owners) indexesOf(event int) []int {
	var indexes []int

	for index, kept := range o.triggered {
		if slices.Contains(kept.Events, event) {
			indexes = append(indexes, index)
		}
	}

	return indexes
}
