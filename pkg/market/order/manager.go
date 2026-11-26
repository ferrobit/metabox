package order

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type Config struct {
	Magic     Ulong
	Filling   EnumOrderTypeFilling
	Deviation Ulong
	Symbol    Symbol
}

type Manager struct {
	api     mt5.API
	storage Storage
	config  Config
	book    book
	header  Header
	records []Record
	entry   SyncEntry
	closing Closing
	dirty   bool
}

const (
	CommentPrefix = "mb:"
	HistoryEnd    = Datetime(1 << 40)
)

func New(api mt5.API, storage Storage, config Config) (*Manager, error) {
	result, err := internalNew(api, storage, config)
	if err != nil {
		return nil, fmt.Errorf("order.New failed: %w", err)
	}
	return result, nil
}

func internalNew(api mt5.API, storage Storage, config Config) (*Manager, error) {
	if api == nil {
		return nil, errors.New("unexpected <nil> API")
	} else if storage == nil {
		return nil, errors.New("unexpected <nil> storage")
	}
	symbol := config.Symbol
	if symbol.Name == "" || len(symbol.Name) >= TextSize {
		return nil, fmt.Errorf("invalid symbol name '%v'", symbol.Name)
	} else if symbol.Point <= 0 || symbol.Digits < 0 || symbol.VolumeStep <= 0 ||
		symbol.VolumeMin <= 0 || symbol.VolumeMax < symbol.VolumeMin {
		return nil, fmt.Errorf("invalid specification of symbol '%v'", symbol.Name)
	}
	result := &Manager{api: api, storage: storage, config: config}
	result.book.symbol = symbol
	if err := result.restore(); err != nil {
		return nil, fmt.Errorf("failed to restore positions: %w", err)
	}
	return result, nil
}

func comment(sync Ulong) string {
	return CommentPrefix + strconv.FormatUint(uint64(sync), 10)
}

func direction(volume Double) Double {
	switch {
	case volume > 0:
		return 1
	case volume < 0:
		return -1
	}
	return 0
}

func kindOf(direction Double) EnumOrderType {
	if direction > 0 {
		return OrderTypeBuy
	}
	return OrderTypeSell
}

func reasonOf(reason types.EnumDealReason) Reason {
	switch reason {
	case types.DealReasonSl:
		return ReasonStopLoss
	case types.DealReasonTp:
		return ReasonTakeProfit
	case types.DealReasonSo:
		return ReasonStopOut
	}
	return ReasonServer
}

func succeeded(retcode Uint) bool {
	return retcode == Uint(types.TradeRetcodeDone) || retcode == Uint(types.TradeRetcodeDonePartial)
}

func (self *Manager) Open(request Request) (*Position, error) {
	result, err := self.open(request)
	if err != nil {
		return nil, fmt.Errorf("failed to open position for '%v': %w", self.book.symbol.Name,
			err)
	}
	return result, nil
}

func (self *Manager) Tick(tick *MqlTick) error {
	book := &self.book
	if tick == nil || tick.Bid <= 0 || tick.Ask < tick.Bid {
		return fmt.Errorf("invalid tick for '%v'", book.symbol.Name)
	}
	book.tick, book.ready = *tick, true
	volume, ticket, _, _, swap := self.real(book)
	var err error
	if !book.same(volume, book.expected) {
		err = self.reconcile(book, volume)
	}
	self.share(book, volume, ticket, swap)
	for index := 0; index < len(book.positions); index++ {
		position := book.positions[index]
		if position.record.State != StateOpen {
			continue
		} else if reason := position.track(tick); reason != ReasonNone {
			if err := self.close(position, position.record.Volume, position.PriceCurrent(),
				reason); err != nil {
				return fmt.Errorf("failed to close position '%v': %w", position.record.Ticket, err)
			}
			index--
		}
	}
	if err != nil {
		return fmt.Errorf("failed to reconcile '%v': %w", book.symbol.Name, err)
	}
	return nil
}

func (self *Manager) Sync() error {
	result := self.syncBook(&self.book)
	if result != nil {
		result = fmt.Errorf("failed to sync '%v': %w", self.book.symbol.Name, result)
	}
	if !self.dirty {
		return result
	} else if err := self.save(); err != nil && result == nil {
		result = err
	}
	return result
}

func (self *Manager) Symbol() Symbol {
	return self.book.symbol
}

func (self *Manager) Positions() []*Position {
	return self.book.positions
}

func (self *Manager) Position(ticket Ulong) *Position {
	for _, position := range self.book.positions {
		if position.record.Ticket == ticket {
			return position
		}
	}
	return nil
}

func (self *Manager) Expected() Double {
	return self.book.expected
}

func (self *Manager) restore() error {
	header, records, err := self.storage.Load()
	if err != nil {
		return fmt.Errorf("failed to load positions: %w", err)
	}
	self.header = header
	for index := range records {
		record := &records[index]
		if symbol := getText(record.Symbol[:]); symbol != self.book.symbol.Name {
			return fmt.Errorf("unexpected symbol '%v' of position '%v'", symbol, record.Ticket)
		}
		position, err := self.attach(record)
		if err != nil {
			return fmt.Errorf("failed to restore position '%v': %w", record.Ticket, err)
		} else if record.State == StatePending && record.Sync != 0 {
			self.recover(position)
		}
	}
	book := &self.book
	for _, position := range book.positions {
		if position.record.State == StateOpen {
			book.expected += position.sign() * position.record.Volume
		}
	}
	book.expected = book.round(book.expected)
	return nil
}

func (self *Manager) attach(record *Record) (*Position, error) {
	if record.State == StateClosed {
		return nil, errors.New("position is closed")
	}
	book := &self.book
	result := &Position{record: *record, symbol: book.symbol.Name,
		comment: getText(record.Comment[:]), label: getText(record.Label[:]), manager: self,
		book: book}
	book.positions = append(book.positions, result)
	return result, nil
}

func (self *Manager) recover(position *Position) {
	if !self.api.HistorySelect(0, HistoryEnd) {
		return
	}
	text := comment(position.record.Sync)
	for index := self.api.HistoryDealsTotal() - 1; index >= 0; index-- {
		ticket := self.api.HistoryDealGetTicket(index)
		if Ulong(self.api.HistoryDealGetInteger(ticket, types.DealMagic)) != self.config.Magic ||
			self.api.HistoryDealGetString(ticket, types.DealComment) != text {
			continue
		}
		position.record.State = StateOpen
		position.record.Time = self.api.HistoryDealGetInteger(ticket, types.DealTimeMsc)
		position.record.PriceOpen = self.api.HistoryDealGetDouble(ticket, types.DealPrice)
		self.dirty = true
		return
	}
}

func (self *Manager) open(request Request) (*Position, error) {
	book := &self.book
	record := Record{Magic: request.Magic, Time: book.time(), Volume: request.Volume,
		StopLoss:     book.normalize(request.StopLoss),
		TakeProfit:   book.normalize(request.TakeProfit),
		TrailingStop: request.TrailingStop, TrailingStep: request.TrailingStep,
		TrailingTake: request.TrailingTake, Type: request.Type, State: StatePending}
	if err := book.checkStops(request.Type, record.StopLoss, record.TakeProfit); err != nil {
		return nil, fmt.Errorf("failed to check stops: %w", err)
	} else if err = book.checkVolume(request.Volume); err != nil {
		return nil, fmt.Errorf("failed to check volume: %w", err)
	} else if request.TrailingStop < 0 || request.TrailingStep < 0 || request.TrailingTake < 0 {
		return nil, errors.New("negative trailing distance")
	} else if err = setText(record.Symbol[:], book.symbol.Name); err != nil {
		return nil, fmt.Errorf("failed to set symbol: %w", err)
	} else if err = setText(record.Comment[:], request.Comment); err != nil {
		return nil, fmt.Errorf("failed to set comment: %w", err)
	} else if err = setText(record.Label[:], request.Label); err != nil {
		return nil, fmt.Errorf("failed to set label: %w", err)
	}
	self.header.Ticket++
	record.Ticket = self.header.Ticket
	result, err := self.attach(&record)
	if err != nil {
		return nil, fmt.Errorf("failed to attach position: %w", err)
	}
	self.dirty = true
	return result, nil
}

func (self *Manager) profit(position *Position, price Double) Double {
	var result Double
	record := &position.record
	if record.State == StatePending {
		return 0
	} else if !self.api.OrderCalcProfit(record.Type, position.symbol, record.Volume,
		record.PriceOpen, price, &result) {
		return 0
	}
	return result
}

func (self *Manager) close(position *Position, volume, price Double, reason Reason) error {
	record, book := &position.record, position.book
	if record.State == StatePending {
		record.State, record.Reason, record.TimeClose = StateClosed, reason, book.time()
		book.remove(position)
		self.dirty = true
		return nil
	}
	share := volume / record.Volume
	self.header.Deal++
	self.closing = Closing{Deal: self.header.Deal, Record: *record}
	closing := &self.closing.Record
	closing.Volume, closing.PriceClose, closing.TimeClose = volume, price, book.time()
	closing.State, closing.Reason = StateClosed, reason
	closing.Swap, closing.Commission = record.Swap*share, record.Commission*share
	if !self.api.OrderCalcProfit(record.Type, position.symbol, volume, record.PriceOpen, price,
		&closing.Profit) {
		closing.Profit = 0
	}
	if err := self.storage.Archive(&self.closing); err != nil {
		return fmt.Errorf("failed to archive position: %w", err)
	}
	if book.same(volume, record.Volume) {
		*record = *closing
		book.remove(position)
	} else {
		record.Volume = book.round(record.Volume - volume)
		record.Swap, record.Commission = record.Swap-closing.Swap,
			record.Commission-closing.Commission
	}
	if err := self.save(); err != nil {
		return fmt.Errorf("failed to save after closing: %w", err)
	}
	return nil
}

func (self *Manager) real(book *book) (Double, Ulong, Double, Double, Double) {
	if !self.api.PositionSelect(book.symbol.Name) {
		return 0, 0, 0, 0, 0
	}
	volume := self.api.PositionGetDouble(types.PositionVolume)
	if self.api.PositionGetInteger(types.PositionType) != Long(types.PositionTypeBuy) {
		volume = -volume
	}
	return book.round(volume), Ulong(self.api.PositionGetInteger(types.PositionTicket)),
		self.api.PositionGetDouble(types.PositionSl), self.api.PositionGetDouble(types.PositionTp),
		self.api.PositionGetDouble(types.PositionSwap)
}

func (self *Manager) syncBook(book *book) error {
	if !book.ready {
		return nil
	}
	volume, ticket, stopLoss, takeProfit, swap := self.real(book)
	var err error
	if !book.same(volume, book.expected) {
		err = self.reconcile(book, volume)
	}
	self.share(book, volume, ticket, swap)
	if delta := book.round(book.net() - volume); !book.same(delta, 0) {
		if err = self.deal(book, volume, delta); err != nil {
			return fmt.Errorf("failed to send deal: %w", err)
		}
		volume, ticket, stopLoss, takeProfit, swap = self.real(book)
		book.ticket, book.swap = ticket, swap
	} else {
		self.activate(book, OrderTypeBuy, 0, 0)
	}
	if volume == 0 {
		return err
	}
	kind := kindOf(direction(volume))
	limitLoss, limitTake := book.limits(direction(volume))
	if book.samePrice(limitLoss, stopLoss) && book.samePrice(limitTake, takeProfit) {
		return err
	} else if book.checkStops(kind, limitLoss, limitTake) != nil {
		return err
	} else if sltpErr := self.stops(book, ticket, limitLoss, limitTake); sltpErr != nil {
		return fmt.Errorf("failed to set stops: %w", sltpErr)
	}
	return err
}

func (self *Manager) reconcile(book *book, volume Double) error {
	expected := book.expected
	book.expected = volume
	if expected == 0 || volume != 0 && direction(volume) != direction(expected) ||
		math.Abs(float64(volume)) > math.Abs(float64(expected)) {
		return fmt.Errorf("unexpected position volume (%v), expected (%v)", volume, expected)
	}
	price, reason := self.lastDeal(book, direction(expected))
	shortfall := book.round(Double(math.Abs(float64(expected))) -
		Double(math.Abs(float64(volume))))
	all := volume == 0 && (reason == ReasonStopLoss || reason == ReasonTakeProfit)
	for index := len(book.positions) - 1; index >= 0 && (all || shortfall > 0); index-- {
		position := book.positions[index]
		if position.record.State != StateOpen || position.sign() != direction(expected) {
			continue
		}
		part := position.record.Volume
		if !all {
			part = min(part, shortfall)
		}
		if err := self.close(position, part, price, reason); err != nil {
			return fmt.Errorf("failed to close position '%v': %w", position.record.Ticket, err)
		}
		shortfall = book.round(shortfall - part)
	}
	return nil
}

func (self *Manager) lastDeal(book *book, direction Double) (Double, Reason) {
	price := book.closePrice(kindOf(direction))
	if !self.api.HistorySelect(0, HistoryEnd) {
		return price, ReasonServer
	}
	for index := self.api.HistoryDealsTotal() - 1; index >= 0; index-- {
		ticket := self.api.HistoryDealGetTicket(index)
		if self.api.HistoryDealGetString(ticket, types.DealSymbol) != book.symbol.Name {
			continue
		} else if entry := self.api.HistoryDealGetInteger(ticket, types.DealEntry); entry ==
			Long(types.DealEntryIn) {
			break
		}
		return self.api.HistoryDealGetDouble(ticket, types.DealPrice),
			reasonOf(types.EnumDealReason(self.api.HistoryDealGetInteger(ticket,
				types.DealReason)))
	}
	return price, ReasonServer
}

func (self *Manager) share(book *book, volume Double, ticket Ulong, swap Double) {
	if ticket != book.ticket {
		book.ticket, book.swap = ticket, swap
		return
	} else if swap == book.swap || volume == 0 {
		return
	}
	delta, total := swap-book.swap, Double(math.Abs(float64(volume)))
	book.swap = swap
	for _, position := range book.positions {
		if position.record.State == StateOpen && position.sign() == direction(volume) {
			position.record.Swap += delta * position.record.Volume / total
			self.dirty = true
		}
	}
}

func (self *Manager) deal(book *book, volume, delta Double) error {
	kind := kindOf(direction(delta))
	self.header.Sync++
	for _, position := range book.positions {
		if position.record.State == StatePending {
			position.record.Sync = self.header.Sync
		}
	}
	if err := self.save(); err != nil {
		return fmt.Errorf("failed to save intent: %w", err)
	}
	request := MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.config.Magic,
		Symbol: book.symbol.Name, Volume: Double(math.Abs(float64(delta))),
		Price: book.openPrice(kind), Deviation: self.config.Deviation, Type: kind,
		TypeFilling: self.config.Filling, Comment: comment(self.header.Sync)}
	var result MqlTradeResult
	sent := self.send(book, &request, &result)
	if !sent || !succeeded(result.Retcode) {
		return fmt.Errorf("deal is rejected (%v): %v", result.Retcode, result.Comment)
	}
	executed := result.Volume
	if executed == 0 {
		executed = request.Volume
	}
	book.expected = book.round(volume + direction(delta)*executed)
	var commission Double
	if result.Deal != 0 && self.api.HistoryDealSelect(result.Deal) {
		commission = self.api.HistoryDealGetDouble(result.Deal, types.DealCommission)
	}
	price := result.Price
	if price == 0 {
		price = request.Price
	}
	self.activate(book, kind, price, commission)
	return nil
}

func (self *Manager) stops(book *book, ticket Ulong, stopLoss, takeProfit Double) error {
	self.header.Sync++
	request := MqlTradeRequest{Action: types.TradeActionSltp, Magic: self.config.Magic,
		Symbol: book.symbol.Name, Sl: stopLoss, Tp: takeProfit, Position: ticket}
	var result MqlTradeResult
	if sent := self.send(book, &request, &result); !sent || !succeeded(result.Retcode) {
		return fmt.Errorf("stops are rejected (%v): %v", result.Retcode, result.Comment)
	}
	return nil
}

func (self *Manager) send(book *book, request *MqlTradeRequest, result *MqlTradeResult) bool {
	self.entry = SyncEntry{Sync: self.header.Sync, Time: book.time(), Position: request.Position,
		Volume: request.Volume, Price: request.Price, StopLoss: request.Sl,
		TakeProfit: request.Tp, Action: request.Action, Type: request.Type}
	copy(self.entry.Symbol[:], book.symbol.Name)
	logErr := self.storage.Log(&self.entry)
	sent := self.api.OrderSend(request, result)
	self.entry.Order, self.entry.Deal, self.entry.Retcode = result.Order, result.Deal,
		result.Retcode
	if result.Price != 0 {
		self.entry.Price = result.Price
	}
	if err := self.storage.Log(&self.entry); err != nil || logErr != nil {
		return false
	}
	return sent
}

func (self *Manager) activate(book *book, kind EnumOrderType, price, commission Double) {
	var total Double
	for _, position := range book.positions {
		if position.record.State == StatePending && position.record.Type == kind {
			total += position.record.Volume
		}
	}
	for _, position := range book.positions {
		record := &position.record
		if record.State != StatePending {
			continue
		} else if record.Type == kind && price != 0 {
			record.PriceOpen, record.Commission = price, commission*record.Volume/total
		} else {
			record.PriceOpen = book.openPrice(record.Type)
		}
		record.State, record.Time = StateOpen, book.time()
		self.dirty = true
	}
}

func (self *Manager) save() error {
	self.records = self.records[:0]
	for _, position := range self.book.positions {
		self.records = append(self.records, position.record)
	}
	self.header.Count = Ulong(len(self.records))
	if err := self.storage.Save(self.header, self.records); err != nil {
		return fmt.Errorf("failed to save positions: %w", err)
	}
	self.dirty = false
	return nil
}
