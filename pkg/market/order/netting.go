package order

import (
	"errors"
	"fmt"
	"math"
)

type Symbol struct {
	Name       string
	Digits     Int
	Point      Double
	VolumeMin  Double
	VolumeMax  Double
	VolumeStep Double
	StopsLevel Int
}

type book struct {
	symbol    Symbol
	tick      MqlTick
	ready     bool
	positions []*Position
	expected  Double
	swap      Double
	ticket    Ulong
}

func (self *book) closePrice(kind EnumOrderType) Double {
	if kind == OrderTypeBuy {
		return self.tick.Bid
	}
	return self.tick.Ask
}

func (self *book) openPrice(kind EnumOrderType) Double {
	if kind == OrderTypeBuy {
		return self.tick.Ask
	}
	return self.tick.Bid
}

func (self *book) time() Long {
	if self.tick.TimeMsc != 0 {
		return self.tick.TimeMsc
	}
	return Long(self.tick.Time) * 1000
}

func (self *book) normalize(price Double) Double {
	scale := math.Pow10(int(self.symbol.Digits))
	return Double(math.Round(float64(price)*scale) / scale)
}

func (self *book) round(volume Double) Double {
	step := self.symbol.VolumeStep
	return Double(math.Round(float64(volume/step))) * step
}

func (self *book) same(left, right Double) bool {
	return math.Abs(float64(left-right)) < float64(self.symbol.VolumeStep)/2
}

func (self *book) samePrice(left, right Double) bool {
	return math.Abs(float64(left-right)) < float64(self.symbol.Point)/2
}

func (self *book) checkVolume(volume Double) error {
	if volume < self.symbol.VolumeMin || volume > self.symbol.VolumeMax {
		return fmt.Errorf("volume (%v) is out of range [%v, %v]", volume, self.symbol.VolumeMin,
			self.symbol.VolumeMax)
	} else if !self.same(volume, self.round(volume)) {
		return fmt.Errorf("volume (%v) is not a multiple of %v", volume, self.symbol.VolumeStep)
	}
	return nil
}

func (self *book) checkStops(kind EnumOrderType, stopLoss, takeProfit Double) error {
	if !self.ready {
		return fmt.Errorf("no quote for '%v'", self.symbol.Name)
	} else if kind != OrderTypeBuy && kind != OrderTypeSell {
		return fmt.Errorf("unexpected position type '%v'", kind)
	} else if stopLoss < 0 || takeProfit < 0 {
		return errors.New("negative stop price")
	}
	price, distance := self.closePrice(kind), Double(self.symbol.StopsLevel)*self.symbol.Point
	if kind == OrderTypeBuy && stopLoss != 0 && (stopLoss >= price || price-stopLoss < distance) ||
		kind == OrderTypeSell && stopLoss != 0 && (stopLoss <= price ||
			stopLoss-price < distance) {
		return fmt.Errorf("invalid stop loss (%v) for price (%v)", stopLoss, price)
	} else if kind == OrderTypeBuy && takeProfit != 0 && (takeProfit <= price ||
		takeProfit-price < distance) || kind == OrderTypeSell && takeProfit != 0 &&
		(takeProfit >= price || price-takeProfit < distance) {
		return fmt.Errorf("invalid take profit (%v) for price (%v)", takeProfit, price)
	}
	return nil
}

func (self *book) net() Double {
	var result Double
	for _, position := range self.positions {
		result += position.sign() * position.record.Volume
	}
	return self.round(result)
}

func (self *book) limits(direction Double) (Double, Double) {
	var stopLoss, takeProfit Double
	noStop, noTake, count := false, false, 0
	for _, position := range self.positions {
		if record := &position.record; position.sign() != direction {
			continue
		} else if count++; record.StopLoss == 0 {
			noStop = true
		} else if stopLoss == 0 || direction > 0 && record.StopLoss < stopLoss ||
			direction < 0 && record.StopLoss > stopLoss {
			stopLoss = record.StopLoss
		}
		if record := &position.record; record.TakeProfit == 0 || record.TrailingTake > 0 {
			noTake = true
		} else if takeProfit == 0 || direction > 0 && record.TakeProfit > takeProfit ||
			direction < 0 && record.TakeProfit < takeProfit {
			takeProfit = record.TakeProfit
		}
	}
	if noStop || count == 0 {
		stopLoss = 0
	}
	if noTake || count == 0 {
		takeProfit = 0
	}
	return stopLoss, takeProfit
}

func (self *book) remove(position *Position) {
	for index, item := range self.positions {
		if item == position {
			copy(self.positions[index:], self.positions[index+1:])
			self.positions[len(self.positions)-1] = nil
			self.positions = self.positions[:len(self.positions)-1]
			return
		}
	}
}
