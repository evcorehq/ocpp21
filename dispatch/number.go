package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// errNotInteger reports a number that is no integer of OCPP.
var errNotInteger = errors.New("dispatch: not a 32-bit integer")

// number is an integer in a payload. The JSON schemas of OCPP 2.1 are of
// draft 6, where a number with a zero fraction is an integer: 1, 1.0 and 1e0
// are the same. An int32 reads only the first one.
type number int32

// UnmarshalJSON implements [json.Unmarshaler].
func (n *number) UnmarshalJSON(text []byte) error {
	var value float64

	err := json.Unmarshal(text, &value)
	if err != nil {
		return fmt.Errorf("dispatch: integer: %w", err)
	}

	if value != math.Trunc(value) ||
		value < math.MinInt32 || value > math.MaxInt32 {
		return fmt.Errorf("%w: %s", errNotInteger, text)
	}

	*n = number(value)

	return nil
}
