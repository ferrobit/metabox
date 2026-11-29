package decode

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unsafe"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Decoder struct {
	fields   []string
	Location *time.Location
	Ticker   string
	lines    int
	Err      error
}

type Clock struct {
	year       int
	month      int
	day        int
	hour       int
	minute     int
	second     int
	nanosecond int
}

const (
	MaxPrice      = 64
	ZoneMoscow    = "Europe/Moscow"
	ZoneNewYork   = "America/New_York"
	ZoneUTC       = "UTC"
	SamplePattern = `^\d{2}_[a-z0-9]+_`
)

func MakeDecoder(zone string) Decoder {
	result := Decoder{fields: make([]string, 0, imports.FieldCount), Location: time.UTC}
	if location, err := time.LoadLocation(zone); err != nil {
		result.Err = fmt.Errorf("failed to load time zone '%v': %w", zone, err)
	} else {
		result.Location = location
	}
	return result
}

func fileName(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	return regexp.MustCompile(SamplePattern).ReplaceAllString(base, "")
}

func FileSymbol(name, pattern string) string {
	if match := regexp.MustCompile(pattern).FindStringSubmatch(fileName(name)); match != nil {
		return strings.ReplaceAll(strings.TrimSpace(match[1]), " ", "-")
	}
	return ""
}

func FileDate(name string) (Clock, bool) {
	text := fileName(name)
	for offset := 0; offset+8 <= len(text); offset++ {
		var result Clock
		if offset > 0 && isDigit(text[offset-1]) {
			continue
		} else if offset+8 < len(text) && isDigit(text[offset+8]) {
			continue
		} else if result.Parse(text[offset:offset+8], "yyyyMMdd") && result.year >= 1970 {
			return result, true
		}
	}
	return Clock{}, false
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func IsLetter(char byte) bool {
	return char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z'
}

func SameName(field, name string) bool {
	offset := 0
	for index := range len(field) {
		char := field[index]
		switch char {
		case ' ', '_', '<', '>', '"', '\t':
			continue
		}
		if offset >= len(name) || lower(char) != name[offset] {
			return false
		}
		offset++
	}
	return offset == len(name)
}

func lower(char byte) byte {
	if char >= 'A' && char <= 'Z' {
		return char + 'a' - 'A'
	}
	return char
}

func MatchHeader(fields []string, names ...string) bool {
	if len(fields) < len(names) {
		return false
	}
	for index, name := range names {
		if !SameName(fields[index], name) {
			return false
		}
	}
	return true
}

func FindColumns(fields []string, names ...string) ([]int, error) {
	result := make([]int, len(names))
	for index, name := range names {
		result[index] = -1
		for column, field := range fields {
			if SameName(field, name) {
				result[index] = column
				break
			}
		}
		if result[index] < 0 {
			return nil, fmt.Errorf("column '%v' does not exist", name)
		}
	}
	return result, nil
}

func FindColumn(fields []string, name string) int {
	for column, field := range fields {
		if SameName(field, name) {
			return column
		}
	}
	return -1
}

func ParseNumber(text string) (int64, bool) {
	if len(text) == 0 || len(text) > 19 {
		return 0, false
	}
	result := int64(0)
	for index := range len(text) {
		if char := text[index]; !isDigit(char) {
			return 0, false
		} else if digit := int64(char - '0'); result > (math.MaxInt64-digit)/10 {
			return 0, false
		} else {
			result = result*10 + digit
		}
	}
	return result, true
}

func ParseInteger(text string) error {
	if _, ok := ParseNumber(strings.TrimPrefix(text, "-")); !ok {
		return fmt.Errorf("cannot parse %q as integer", text)
	}
	return nil
}

func ParseDecimal(text string) error {
	if _, err := ParsePrice(text); err != nil {
		return err
	}
	return nil
}

func ParsePrice(text string) (quote.Double, error) {
	if text == "" {
		return 0, errors.New("value does not exist")
	} else if len(text) > MaxPrice {
		return 0, fmt.Errorf("value %q is too long", text)
	}
	var buffer [MaxPrice]byte
	for index := range len(text) {
		if char := text[index]; char == ',' {
			buffer[index] = '.'
		} else if isDigit(char) || char == '.' || char == '-' || char == '+' || char == 'e' ||
			char == 'E' {
			buffer[index] = char
		} else {
			return 0, fmt.Errorf("cannot parse %q as price", text)
		}
	}
	if result, err := strconv.ParseFloat(unsafe.String(&buffer[0], len(text)), 64); err == nil {
		return quote.Double(result), nil
	} else {
		return 0, fmt.Errorf("cannot parse %q as price: %w", text, err)
	}
}

func ParseEpoch(text string) (int64, error) {
	whole, fraction, dotted := strings.Cut(text, ".")
	seconds, ok := ParseNumber(whole)
	if !ok {
		return 0, fmt.Errorf("cannot parse %q as epoch time", text)
	} else if dotted {
		micro := int64(0)
		for index := range 6 {
			micro *= 10
			if index < len(fraction) {
				if !isDigit(fraction[index]) {
					return 0, fmt.Errorf("cannot parse %q as epoch time", text)
				}
				micro += int64(fraction[index] - '0')
			}
		}
		return seconds*1000000 + micro, nil
	}
	switch length := len(whole); {
	case length <= 11:
		return seconds * 1000000, nil
	case length <= 14:
		return seconds * 1000, nil
	case length <= 17:
		return seconds, nil
	default:
		return seconds / 1000, nil
	}
}

func ParseBool(text string) error {
	switch text {
	case "True", "False", "true", "false":
		return nil
	}
	return fmt.Errorf("cannot parse %q as bool", text)
}

func SetPrice(target *quote.Tick, price quote.Double) {
	target.Price.Ask, target.Price.Bid = price, price
}

func MakeTime(micro int64) quote.Time {
	return quote.NewTime(uint64(micro), 0)
}

func unquote(text string) string {
	if text = strings.TrimSpace(text); len(text) >= 2 && text[0] == '"' &&
		text[len(text)-1] == '"' {
		return text[1 : len(text)-1]
	}
	return text
}

func (self *Decoder) Symbol() string {
	return self.Ticker
}

func (self *Decoder) Validate() error {
	return self.Err
}

func (self *Decoder) SetSymbol(symbol string) {
	if self.Ticker == "" {
		self.Ticker = strings.ReplaceAll(strings.Clone(symbol), "/", "")
	}
}

func (self *Decoder) First() bool {
	self.lines++
	return self.lines == 1
}

func (self *Decoder) Split(line string, separator byte) []string {
	result := self.fields[:0]
	start, quoted := 0, false
	for index := range len(line) {
		if char := line[index]; char == '"' {
			quoted = !quoted
		} else if char == separator && !quoted {
			result = append(result, unquote(line[start:index]))
			start = index + 1
		}
	}
	result = append(result, unquote(line[start:]))
	self.fields = result
	return result
}

func (self *Decoder) Expect(fields []string, counts ...int) error {
	for _, count := range counts {
		if len(fields) == count {
			return nil
		}
	}
	return fmt.Errorf("invalid number of fields (%v)", len(fields))
}

func (self *Decoder) ParseTime(text string, layouts ...string) (int64, error) {
	for _, layout := range layouts {
		var moment Clock
		if moment.Parse(text, layout) {
			return moment.Micro(self.Location), nil
		}
	}
	return 0, fmt.Errorf("cannot parse %q as time", text)
}

func (self *Decoder) ParseDateTime(date, clockTime, dateLayout string,
	timeLayouts ...string) (int64, error) {
	var moment Clock
	if !moment.Parse(date, dateLayout) {
		return 0, fmt.Errorf("cannot parse %q as date", date)
	}
	for _, layout := range timeLayouts {
		if result := moment; result.Parse(clockTime, layout) {
			return result.Micro(self.Location), nil
		}
	}
	return 0, fmt.Errorf("cannot parse %q as time", clockTime)
}

func (self *Clock) Parse(text, layout string) bool {
	if len(text) != len(layout) {
		return false
	}
	for offset := 0; offset < len(layout); {
		letter, count := layout[offset], 1
		for offset+count < len(layout) && layout[offset+count] == letter {
			count++
		}
		switch letter {
		case 'y', 'M', 'd', 'H', 'm', 's', 'S', 'f':
			value, ok := ParseNumber(text[offset : offset+count])
			if !ok {
				return false
			}
			self.set(letter, count, int(value))
		default:
			if text[offset:offset+count] != layout[offset:offset+count] {
				return false
			}
		}
		offset += count
	}
	return self.month >= 1 && self.month <= 12 && self.day >= 1 && self.day <= 31 &&
		self.hour <= 23 && self.minute <= 59 && self.second <= 59
}

func (self *Clock) set(letter byte, count, value int) {
	switch letter {
	case 'y':
		if count == 2 {
			value += 2000
		}
		self.year = value
	case 'M':
		self.month = value
	case 'd':
		self.day = value
	case 'H':
		self.hour = value
	case 'm':
		self.minute = value
	case 's':
		self.second = value
	case 'S', 'f':
		for range 9 - count {
			value *= 10
		}
		self.nanosecond = value
	}
}

func (self *Clock) Micro(location *time.Location) int64 {
	return time.Date(self.year, time.Month(self.month), self.day, self.hour, self.minute,
		self.second, self.nanosecond, location).UnixMicro()
}
