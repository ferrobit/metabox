package decode

import (
	"errors"
	"fmt"
	"math"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type HeaderDecoder struct {
	Decoder
	Separator byte
	Columns   []int
	Optional  []int
	Count     int
}

const (
	ColumnDate = iota
	ColumnTime
	ColumnOpen
	ColumnHigh
	ColumnLow
	ColumnClose
)

const (
	OptionalTickVolume = iota
	OptionalVolume
	OptionalSpread
	OptionalTicker
)

func SetRate(target *quote.MqlRate, micro int64, fields []string, open, high, low,
	close int) error {
	var err error
	*target = quote.MqlRate{Time: quote.Datetime(math.Floor(float64(micro) / 1e6))}
	if target.Open, err = ParsePrice(fields[open]); err != nil {
		return fmt.Errorf("failed to parse open: %w", err)
	} else if target.High, err = ParsePrice(fields[high]); err != nil {
		return fmt.Errorf("failed to parse high: %w", err)
	} else if target.Low, err = ParsePrice(fields[low]); err != nil {
		return fmt.Errorf("failed to parse low: %w", err)
	} else if target.Close, err = ParsePrice(fields[close]); err != nil {
		return fmt.Errorf("failed to parse close: %w", err)
	}
	return nil
}

func ParseVolume(text string) (quote.Long, error) {
	if text == "" {
		return 0, nil
	} else if value, err := ParsePrice(text); err != nil {
		return 0, fmt.Errorf("failed to parse volume: %w", err)
	} else {
		return quote.Long(math.Round(float64(value))), nil
	}
}

func ParseOffset(text string) (string, int, error) {
	head, zone, found := strings.Cut(text, " GMT")
	if !found {
		return text, 0, nil
	} else if len(zone) != 5 || (zone[0] != '+' && zone[0] != '-') {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if hours, ok := ParseNumber(zone[1:3]); !ok {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if minutes, ok := ParseNumber(zone[3:]); !ok {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if offset := int(hours*imports.HourSeconds +
		minutes*imports.MinuteSeconds); zone[0] == '-' {
		return head, -offset, nil
	} else {
		return head, offset, nil
	}
}

func TrimZone(text string) (string, int, error) {
	if strings.HasSuffix(text, "Z") {
		return text[:len(text)-1], 0, nil
	} else if length := len(text); length > 16 && (text[length-6] == '+' ||
		text[length-6] == '-') && text[length-3] == ':' {
		hours, ok := ParseNumber(text[length-5 : length-3])
		minutes, valid := ParseNumber(text[length-2:])
		if !ok || !valid {
			return "", 0, fmt.Errorf("cannot parse %q as time zone", text[length-6:])
		} else if offset := int(hours*imports.HourSeconds +
			minutes*imports.MinuteSeconds); text[length-6] == '-' {
			return text[:length-6], -offset, nil
		} else {
			return text[:length-6], offset, nil
		}
	}
	return text, 0, nil
}

func (self *HeaderDecoder) SetRate(target *quote.MqlRate, micro int64, fields []string) error {
	return SetRate(target, micro, fields, self.Columns[ColumnOpen], self.Columns[ColumnHigh],
		self.Columns[ColumnLow], self.Columns[ColumnClose])
}

func (self *HeaderDecoder) MapColumns(fields []string) error {
	self.Columns = []int{FindColumn(fields, "date"), FindColumn(fields, "time"),
		FindColumn(fields, "open"), FindColumn(fields, "high"), FindColumn(fields, "low"),
		FindColumn(fields, "close")}
	for _, column := range self.Columns[ColumnOpen:] {
		if column < 0 {
			return errors.New("header has no open, high, low and close columns")
		}
	}
	self.Optional = []int{FindColumn(fields, "tickvol"), FindColumn(fields, "vol"),
		FindColumn(fields, "spread"), FindColumn(fields, "ticker")}
	if self.Optional[OptionalVolume] < 0 {
		self.Optional[OptionalVolume] = FindColumn(fields, "volume")
	}
	if self.Optional[OptionalTicker] < 0 {
		self.Optional[OptionalTicker] = FindColumn(fields, "symbol")
	}
	self.Count = len(fields)
	return nil
}

func (self *HeaderDecoder) MapDated(fields []string) error {
	if err := self.MapColumns(fields); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else if self.Columns[ColumnDate] < 0 {
		return errors.New("column 'date' does not exist")
	}
	return nil
}

func (self *HeaderDecoder) Volumes(fields []string, target *quote.MqlRate) error {
	var err error
	if column := self.Optional[OptionalTickVolume]; column >= 0 {
		if target.TickVol, err = ParseVolume(fields[column]); err != nil {
			return err
		}
	}
	if column := self.Optional[OptionalVolume]; column >= 0 {
		if target.Vol, err = ParseVolume(fields[column]); err != nil {
			return err
		}
	}
	if column := self.Optional[OptionalSpread]; column >= 0 {
		if spread, ok := ParseNumber(fields[column]); !ok {
			return fmt.Errorf("cannot parse %q as spread", fields[column])
		} else {
			target.Spread = quote.Int(spread)
		}
	}
	return nil
}
