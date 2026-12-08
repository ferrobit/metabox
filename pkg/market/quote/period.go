package quote

import (
	"encoding"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Period struct {
	value uint64
}

type periodUnit struct {
	name string
	size uint64
}

const (
	periodDay      = 24 * uint64(time.Hour)
	periodWeek     = 7 * periodDay
	periodLimit    = uint64(math.MaxInt64) // NOTE: Nanoseconds of a period fit into time.Duration.
	periodFraction = 18                    // NOTE: Digits past these are below a nanosecond of a week.
)

var (
	_ encoding.TextMarshaler   = Period{}
	_ encoding.TextUnmarshaler = &Period{}
)

func NewPeriod(microsecond uint64) Period {
	return Period{value: microsecond}
}

func NewPeriodFromDuration(duration time.Duration) Period {
	return Period{value: uint64(max(duration, 0) / time.Microsecond)}
}

// NOTE: ParsePeriod reads a period the way the configuration writes it: numbers with units, "1w2d",
// "1h30m", "1.5d", "90s", "250ms"; spaces may stand between the parts ("1d 12h"). Units: ns, us
// (µs), ms, s, m, h, d (24 hours), w (7 days); no months, their days differ. A bare "0" is zero, a
// sign may lead, a negative period is an error. The web reads periods by parsePeriod of app.js.
func ParsePeriod(text string) (Period, error) {
	if nanosecond, negative, err := parseNanoseconds(text); err != nil {
		return Period{}, fmt.Errorf("cannot parse %q as period: %w", text, err)
	} else if negative && nanosecond != 0 {
		return Period{}, fmt.Errorf("negative period '%v'", text)
	} else {
		return NewPeriod(nanosecond / uint64(time.Microsecond)), nil
	}
}

func parseNanoseconds(text string) (uint64, bool, error) {
	rest := strings.TrimSpace(text)
	negative := strings.HasPrefix(rest, "-")
	if negative || strings.HasPrefix(rest, "+") {
		rest = rest[1:]
	}
	if rest == "0" {
		return 0, negative, nil
	} else if rest == "" {
		return 0, negative, errors.New("empty period")
	}
	var result uint64
	for rest != "" {
		var part uint64
		var err error
		if part, rest, err = parsePeriodPart(rest); err != nil {
			return 0, negative, err
		} else if part > periodLimit-result {
			return 0, negative, errors.New("period is too long")
		}
		result += part
		rest = strings.TrimLeft(rest, " \t")
	}
	return result, negative, nil
}

func parsePeriodPart(text string) (uint64, string, error) {
	whole, rest := leadingDigits(text)
	fraction := ""
	if strings.HasPrefix(rest, ".") {
		fraction, rest = leadingDigits(rest[1:])
	}
	if whole == "" && fraction == "" {
		return 0, "", fmt.Errorf("missing number at '%v'", text)
	}
	rest = strings.TrimLeft(rest, " \t")
	length := strings.IndexFunc(rest, func(char rune) bool { return !unicode.IsLetter(char) })
	if length < 0 {
		length = len(rest)
	}
	if name := rest[:length]; name == "" {
		return 0, "", fmt.Errorf("missing unit after '%v'",
			strings.TrimSpace(strings.TrimSuffix(text, rest)))
	} else if unit, ok := periodUnitSize(name); !ok {
		return 0, "", fmt.Errorf("unknown unit '%v' (ns, us, ms, s, m, h, d, w)", name)
	} else if count, err := parseWhole(whole); err != nil || count > periodLimit/unit {
		return 0, "", errors.New("period is too long")
	} else if part := fractionPart(fraction, unit); part > periodLimit-count*unit {
		return 0, "", errors.New("period is too long")
	} else {
		return count*unit + part, rest[length:], nil
	}
}

func parseWhole(digits string) (uint64, error) {
	if digits == "" {
		return 0, nil
	}
	return strconv.ParseUint(digits, 10, 64)
}

func fractionPart(digits string, unit uint64) uint64 {
	digits = digits[:min(len(digits), periodFraction)]
	if digits == "" {
		return 0
	}
	count, _ := strconv.ParseUint(digits, 10, 64)
	scale := uint64(1)
	for range len(digits) {
		scale *= 10
	}
	high, low := bits.Mul64(count, unit)
	result, _ := bits.Div64(high, low, scale)
	return result
}

func leadingDigits(text string) (string, string) {
	length := len(text) - len(strings.TrimLeft(text, "0123456789"))
	return text[:length], text[length:]
}

func periodUnitSize(name string) (uint64, bool) {
	switch name {
	case "ns":
		return 1, true
	case "us", "µs", "μs":
		return uint64(time.Microsecond), true
	case "ms":
		return uint64(time.Millisecond), true
	case "s":
		return uint64(time.Second), true
	case "m":
		return uint64(time.Minute), true
	case "h":
		return uint64(time.Hour), true
	case "d":
		return periodDay, true
	case "w":
		return periodWeek, true
	default:
		return 0, false
	}
}

func (self Period) Microsecond() uint64 {
	return self.value
}

func (self *Period) SetMicrosecond(microsecond uint64) {
	self.value = microsecond
}

func (self Period) Duration() time.Duration {
	return time.Duration(self.value) * time.Microsecond
}

func (self Period) Seconds() float64 {
	return float64(self.value) / MaxMicrosecond
}

// NOTE: MarshalText writes the period as ParsePeriod reads it, the largest units first and no unit
// that is zero: 1w2d, 1h30m, 1h5s, 1m0.5s; below a second as time.Duration does: 250ms, 1.5ms, 7µs.
// The web writes periods the same way by formatPeriodText of app.js.
func (self Period) MarshalText() ([]byte, error) {
	if self.value < MaxMicrosecond {
		return []byte(self.Duration().String()), nil
	}
	var result []byte
	rest := self.value
	for _, unit := range [...]periodUnit{{"w", periodWeek / 1000}, {"d", periodDay / 1000},
		{"h", uint64(time.Hour / time.Microsecond)}, {"m", uint64(time.Minute / time.Microsecond)}} {
		if count := rest / unit.size; count != 0 {
			result = append(strconv.AppendUint(result, count, 10), unit.name...)
			rest %= unit.size
		}
	}
	if rest != 0 {
		result = strconv.AppendUint(result, rest/MaxMicrosecond, 10)
		if fraction := rest % MaxMicrosecond; fraction != 0 {
			digits := strconv.FormatUint(fraction+MaxMicrosecond, 10)[1:]
			result = append(append(result, '.'), strings.TrimRight(digits, "0")...)
		}
		result = append(result, 's')
	}
	return result, nil
}

func (self *Period) UnmarshalText(text []byte) error {
	if period, err := ParsePeriod(string(text)); err != nil {
		return err
	} else {
		*self = period
		return nil
	}
}

func (self Period) String() string {
	second := self.value / MaxMicrosecond
	result := fmt.Sprintf("%02v:%02v:%02v.%06v", second/3600%24, second/60%60, second%60,
		self.value%MaxMicrosecond)
	if day := second / 86400; day != 0 {
		result = fmt.Sprintf("%vd %v", day, result)
	}
	return result
}
