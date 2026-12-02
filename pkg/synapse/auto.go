package synapse

import (
	"bytes"
	"encoding"
	"encoding/json"
	"fmt"
	"strconv"

	"orion.io/tools/metabox/pkg/market/quote"
)

var (
	_ encoding.TextMarshaler   = AutoPeriod{}
	_ encoding.TextUnmarshaler = &AutoPeriod{}
	_ json.Marshaler           = AutoCount(0)
	_ json.Unmarshaler         = new(AutoCount)
	_ encoding.TextUnmarshaler = new(AutoCount)
)

func NewAutoPeriod(microsecond uint64) AutoPeriod {
	return AutoPeriod{Period: quote.NewPeriod(microsecond)}
}

func (self AutoPeriod) Auto() bool {
	return self.Microsecond() == 0
}

// NOTE: Resolve is the period of the block: the span of the input for "auto", else its own.
func (self AutoPeriod) Resolve(span Period) Period {
	if self.Auto() {
		return span
	}
	return self.Period
}

func (self AutoPeriod) MarshalText() ([]byte, error) {
	if self.Auto() {
		return []byte("auto"), nil
	}
	return self.Period.MarshalText()
}

func (self *AutoPeriod) UnmarshalText(text []byte) error {
	if string(text) == "auto" {
		*self = AutoPeriod{}
		return nil
	}
	return self.Period.UnmarshalText(text)
}

func (self AutoCount) Auto() bool {
	return self == 0
}

// NOTE: Resolve is the count of the block: "auto" takes the size the input expects, or fallback
// when the input does not tell one; an own count takes the larger of its own and that size.
func (self AutoCount) Resolve(size, fallback int) int {
	if !self.Auto() {
		return max(int(self), size)
	} else if size > 0 {
		return size
	}
	return fallback
}

func (self AutoCount) MarshalJSON() ([]byte, error) {
	if self.Auto() {
		return []byte(`"auto"`), nil
	}
	return []byte(strconv.Itoa(int(self))), nil
}

func (self *AutoCount) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	} else if text, err := strconv.Unquote(string(data)); err == nil {
		return self.UnmarshalText([]byte(text))
	}
	return self.UnmarshalText(data)
}

func (self *AutoCount) UnmarshalText(text []byte) error {
	if string(text) == "auto" {
		*self = 0
		return nil
	} else if count, err := strconv.Atoi(string(text)); err != nil {
		return fmt.Errorf("cannot parse %q as count: %w", text, err)
	} else if count <= 0 {
		return fmt.Errorf("invalid count (%v)", count)
	} else {
		*self = AutoCount(count)
		return nil
	}
}
