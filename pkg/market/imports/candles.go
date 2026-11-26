package imports

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/market/quote"
)

type metaTrader5BarsImporter struct{}
type metaTrader4BarsImporter struct{}
type histDataBarsImporter struct{}
type finamBarsImporter struct{}
type dukascopyBarsImporter struct{}
type binanceKlinesImporter struct{}
type kibotBarsImporter struct{}
type ohlcImporter struct{}

type headerDecoder struct {
	decoder
	separator byte
	columns   []int
	optional  []int
	count     int
}

type metaTrader5BarsDecoder struct {
	headerDecoder
}

type metaTrader4BarsDecoder struct {
	decoder
}

type histDataBarsDecoder struct {
	decoder
}

type finamBarsDecoder struct {
	headerDecoder
}

type dukascopyBarsDecoder struct {
	decoder
}

type binanceKlinesDecoder struct {
	decoder
}

type kibotBarsDecoder struct {
	decoder
}

type ohlcDecoder struct {
	headerDecoder
}

const (
	columnDate = iota
	columnTime
	columnOpen
	columnHigh
	columnLow
	columnClose
)

const (
	optionalTickVolume = iota
	optionalVolume
	optionalSpread
	optionalTicker
)

const (
	MinuteSeconds = 60
	HourSeconds   = 60 * MinuteSeconds
	DaySeconds    = 24 * HourSeconds
	WeekSeconds   = 7 * DaySeconds
)

var (
	_ RateImporter = metaTrader5BarsImporter{}
	_ RateImporter = metaTrader4BarsImporter{}
	_ RateImporter = histDataBarsImporter{}
	_ RateImporter = finamBarsImporter{}
	_ RateImporter = dukascopyBarsImporter{}
	_ RateImporter = binanceKlinesImporter{}
	_ RateImporter = kibotBarsImporter{}
	_ RateImporter = ohlcImporter{}
	_ RateDecoder  = &metaTrader5BarsDecoder{}
	_ RateDecoder  = &metaTrader4BarsDecoder{}
	_ RateDecoder  = &histDataBarsDecoder{}
	_ RateDecoder  = &finamBarsDecoder{}
	_ RateDecoder  = &dukascopyBarsDecoder{}
	_ RateDecoder  = &binanceKlinesDecoder{}
	_ RateDecoder  = &kibotBarsDecoder{}
	_ RateDecoder  = &ohlcDecoder{}
)

var ohlcLayouts = []string{"yyyy-MM-dd HH:mm:ss.SSS", "yyyy-MM-ddTHH:mm:ss.SSS",
	"yyyy-MM-dd HH:mm:ss", "yyyy-MM-ddTHH:mm:ss", "yyyy-MM-dd HH:mm", "yyyy-MM-ddTHH:mm",
	"yyyy-MM-dd", "yyyy.MM.dd HH:mm:ss", "yyyy.MM.dd HH:mm", "yyyy.MM.dd", "yyyyMMdd HHmmss",
	"yyyyMMdd", "dd.MM.yyyy HH:mm:ss", "dd.MM.yyyy HH:mm", "dd.MM.yyyy", "MM/dd/yyyy HH:mm:ss",
	"MM/dd/yyyy HH:mm", "MM/dd/yyyy"}

var ohlcTimeLayouts = []string{"HH:mm:ss.SSS", "HH:mm:ss", "HH:mm", "HHmmss", "HHmm"}

func Timeframe(rates []quote.MqlRate) string {
	times := make([]quote.Datetime, len(rates))
	for index := range rates {
		times[index] = rates[index].Time
	}
	return timeframeOf(times)
}

func TimeframeName(seconds int64) string {
	switch {
	case seconds <= 0:
		return ""
	case seconds%MinuteSeconds != 0:
		return fmt.Sprintf("s%v", seconds)
	case seconds < HourSeconds || seconds%HourSeconds != 0:
		return fmt.Sprintf("m%v", seconds/MinuteSeconds)
	case seconds < DaySeconds || seconds%DaySeconds != 0:
		return fmt.Sprintf("h%v", seconds/HourSeconds)
	case seconds == WeekSeconds:
		return "w1"
	case seconds >= 28*DaySeconds && seconds <= 31*DaySeconds:
		return "mn1"
	default:
		return fmt.Sprintf("d%v", seconds/DaySeconds)
	}
}

func timeframeOf(times []quote.Datetime) string {
	step := int64(math.MaxInt64)
	for index := 1; index < len(times); index++ {
		if delta := int64(times[index] - times[index-1]); delta > 0 {
			step = min(step, delta)
		}
	}
	if step == math.MaxInt64 {
		return ""
	}
	return TimeframeName(step)
}

func setRate(target *quote.MqlRate, micro int64, fields []string, open, high, low,
	close int) error {
	var err error
	*target = quote.MqlRate{Time: quote.Datetime(math.Floor(float64(micro) / 1e6))}
	if target.Open, err = parsePrice(fields[open]); err != nil {
		return fmt.Errorf("failed to parse open: %w", err)
	} else if target.High, err = parsePrice(fields[high]); err != nil {
		return fmt.Errorf("failed to parse high: %w", err)
	} else if target.Low, err = parsePrice(fields[low]); err != nil {
		return fmt.Errorf("failed to parse low: %w", err)
	} else if target.Close, err = parsePrice(fields[close]); err != nil {
		return fmt.Errorf("failed to parse close: %w", err)
	}
	return nil
}

func parseVolume(text string) (quote.Long, error) {
	if text == "" {
		return 0, nil
	} else if value, err := parsePrice(text); err != nil {
		return 0, fmt.Errorf("failed to parse volume: %w", err)
	} else {
		return quote.Long(math.Round(float64(value))), nil
	}
}

func parseOffset(text string) (string, int, error) {
	head, zone, found := strings.Cut(text, " GMT")
	if !found {
		return text, 0, nil
	} else if len(zone) != 5 || (zone[0] != '+' && zone[0] != '-') {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if hours, ok := parseNumber(zone[1:3]); !ok {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if minutes, ok := parseNumber(zone[3:]); !ok {
		return "", 0, fmt.Errorf("cannot parse %q as time zone", zone)
	} else if offset := int(hours*HourSeconds + minutes*MinuteSeconds); zone[0] == '-' {
		return head, -offset, nil
	} else {
		return head, offset, nil
	}
}

func trimZone(text string) (string, int, error) {
	if strings.HasSuffix(text, "Z") {
		return text[:len(text)-1], 0, nil
	} else if length := len(text); length > 16 && (text[length-6] == '+' ||
		text[length-6] == '-') && text[length-3] == ':' {
		hours, ok := parseNumber(text[length-5 : length-3])
		minutes, valid := parseNumber(text[length-2:])
		if !ok || !valid {
			return "", 0, fmt.Errorf("cannot parse %q as time zone", text[length-6:])
		} else if offset := int(hours*HourSeconds + minutes*MinuteSeconds); text[length-6] ==
			'-' {
			return text[:length-6], -offset, nil
		} else {
			return text[:length-6], offset, nil
		}
	}
	return text, 0, nil
}

func (self metaTrader5BarsImporter) Info() Info {
	return Info{Format: quote.FormatMetaTrader5Bars, Version: quote.VersionV1,
		Title: "MetaTrader 5 bar export", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: "TAB", Header: true,
		TimeFormat: "yyyy.MM.dd + HH:mm[:ss]", TimeZone: "broker server time",
		Data: quote.DataCandles,
		Description: "Bars exported from the MetaTrader 5 terminal (View, Symbols, Bars, " +
			"Export Bars): open, high, low, close, tick volume, volume and spread.",
		Sample: "01_metatrader5_EURUSD_M1_202401020000_202401020004.csv",
		Documents: []string{
			"https://www.metatrader5.com/en/terminal/help/trading/market_watch",
			"https://www.mql5.com/en/docs/constants/structures/mqlrates",
		}}
}

func (self metaTrader5BarsImporter) NewRateDecoder(source Source) RateDecoder {
	result := &metaTrader5BarsDecoder{headerDecoder: headerDecoder{decoder: makeDecoder(ZoneUTC),
		separator: '\t'}}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9.]+)_(?:m|h|d|w|mn)[0-9]+_`)
	return result
}

func (self *metaTrader5BarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.first() {
		return false, self.header(line)
	}
	fields := self.split(line, self.separator)
	if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	date, clockTime := fields[self.columns[columnDate]], "00:00:00"
	if column := self.columns[columnTime]; column >= 0 {
		clockTime = fields[column]
	} else if head, tail, found := strings.Cut(date, " "); found {
		date, clockTime = head, tail
	}
	micro, err := self.parseDateTime(date, clockTime, "yyyy.MM.dd", "HH:mm:ss", "HH:mm")
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, self.columns[columnOpen],
		self.columns[columnHigh], self.columns[columnLow], self.columns[columnClose]); err != nil {
		return false, err
	} else if err = self.volumes(fields, target); err != nil {
		return false, err
	}
	return true, nil
}

func (self *metaTrader5BarsDecoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if !strings.Contains(line, "\t") {
		self.separator = ','
	}
	fields := self.split(line, self.separator)
	if findColumn(fields, "bid") >= 0 || findColumn(fields, "ticker") >= 0 ||
		findColumn(fields, "per") >= 0 {
		return errors.New("header is not a bar header")
	} else if column := findColumn(fields, "datetime"); column >= 0 {
		if err := self.mapColumns(fields); err != nil {
			return fmt.Errorf("failed to parse header: %w", err)
		}
		self.columns[columnDate], self.columns[columnTime] = column, -1
		return nil
	}
	return self.mapDated(fields)
}

func (self metaTrader4BarsImporter) Info() Info {
	return Info{Format: quote.FormatMetaTrader4Bars, Version: quote.VersionV1,
		Title:    "MetaTrader 4 history CSV (also HistData MetaTrader M1)",
		Provider: "MetaQuotes Ltd., HistData.com", Website: "https://www.histdata.com",
		Markets: "FX, metals, CFDs", Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",",
		Header: false, TimeFormat: "yyyy.MM.dd, HH:mm",
		TimeZone: "server time; HistData files: EST without DST (UTC-05:00)",
		Data:     quote.DataCandles,
		Description: "Bars from the MetaTrader 4 History Center export and HistData.com " +
			"MetaTrader files: date, time, open, high, low, close, volume.",
		Sample: "02_metatrader4_DAT_MT_EURUSD_M1_2024.csv",
		Documents: []string{
			"https://www.histdata.com/f-a-q/data-files-detailed-specification/",
		}}
}

func (self metaTrader4BarsImporter) NewRateDecoder(source Source) RateDecoder {
	result := &metaTrader4BarsDecoder{decoder: makeDecoder(ZoneUTC)}
	if result.symbol = fileSymbol(source.Name, `(?i)DAT_MT_([a-z0-9]+)_M1_`); result.symbol !=
		"" {
		result.location = time.FixedZone("EST", HistDataOffset)
	}
	return result
}

func (self *metaTrader4BarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.split(line, ',')
	if err := self.expect(fields, 7); err != nil {
		return false, err
	}
	micro, err := self.parseDateTime(fields[0], fields[1], "yyyy.MM.dd", "HH:mm", "HH:mm:ss")
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, 2, 3, 4, 5); err != nil {
		return false, err
	} else if target.TickVol, err = parseVolume(fields[6]); err != nil {
		return false, err
	}
	return true, nil
}

func (self histDataBarsImporter) Info() Info {
	return Info{Format: quote.FormatHistDataBars, Version: quote.VersionV1,
		Title:    "HistData.com Generic ASCII M1 bars (also NinjaTrader minute bars)",
		Provider: "HistData.com", Website: "https://www.histdata.com",
		Markets: "FX, metals, some indices", Kinds: []quote.Kind{quote.KindQuotes},
		Delimiter: ";", Header: false, TimeFormat: "yyyyMMdd HHmmss",
		TimeZone: "EST without DST (UTC-05:00)", Data: quote.DataCandles,
		Description: "Free one-minute bid bars in yearly or monthly ZIP files per pair: " +
			"open, high, low, close and volume.",
		Sample: "03_histdata_DAT_ASCII_EURUSD_M1_2024.csv",
		Documents: []string{
			"https://www.histdata.com/f-a-q/data-files-detailed-specification/",
		}}
}

func (self histDataBarsImporter) NewRateDecoder(source Source) RateDecoder {
	result := &histDataBarsDecoder{decoder: makeDecoder(ZoneUTC)}
	result.location = time.FixedZone("EST", HistDataOffset)
	result.symbol = fileSymbol(source.Name, `(?i)DAT_ASCII_([a-z0-9]+)_M1`)
	return result
}

func (self *histDataBarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.split(line, ';')
	if err := self.expect(fields, 6); err != nil {
		return false, err
	}
	micro, err := self.parseTime(fields[0], "yyyyMMdd HHmmss", "yyyyMMdd")
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = parseVolume(fields[5]); err != nil {
		return false, err
	}
	return true, nil
}

func (self finamBarsImporter) Info() Info {
	return Info{Format: quote.FormatFinamBars, Version: quote.VersionV1,
		Title: "Finam quote export: bars", Provider: "Finam (АО «Финам»)",
		Website: "https://www.finam.ru", Markets: "MOEX stocks, futures, FX, indices",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ", ; TAB or space", Header: true,
		TimeFormat: "yyyyMMdd, HHmmss", TimeZone: "Europe/Moscow", Data: quote.DataCandles,
		Description: "Bars from the «Экспорт котировок» page; columns are mapped by the " +
			"<TICKER>, <PER>, <DATE>, <TIME>, <OPEN>, <HIGH>, <LOW>, <CLOSE>, <VOL> header.",
		Sample: "04_finam_SBER_240103_240103.txt",
		Documents: []string{
			"https://www.finam.ru/profile/moex-akcii/sberbank/export/",
			"https://smart-lab.ru/blog/993785.php",
		}}
}

func (self finamBarsImporter) NewRateDecoder(source Source) RateDecoder {
	return &finamBarsDecoder{headerDecoder: headerDecoder{decoder: makeDecoder(ZoneMoscow)}}
}

func (self *finamBarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.first() {
		return false, self.header(line)
	}
	fields := self.split(line, self.separator)
	if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	date, clockTime := fields[self.columns[columnDate]], "000000"
	if column := self.columns[columnTime]; column >= 0 {
		clockTime = fields[column]
	}
	micro, err := self.parseDateTime(date, clockTime, finamDateLayout(date), "HHmmss",
		"HH:mm:ss", "HHmm", "HH:mm")
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, self.columns[columnOpen],
		self.columns[columnHigh], self.columns[columnLow], self.columns[columnClose]); err != nil {
		return false, err
	} else if err = self.volumes(fields, target); err != nil {
		return false, err
	} else if column := self.optional[optionalTicker]; column >= 0 {
		self.setSymbol(fields[column])
	}
	return true, nil
}

func (self *finamBarsDecoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if offset := strings.IndexByte(line, '>'); offset < 0 || offset+1 >= len(line) {
		return errors.New("header does not exist")
	} else {
		self.separator = line[offset+1]
	}
	switch self.separator {
	case ',', ';', '\t', ' ':
	default:
		return fmt.Errorf("unsupported separator %q", self.separator)
	}
	fields := self.split(line, self.separator)
	if findColumn(fields, "last") >= 0 || findColumn(fields, "tickvol") >= 0 ||
		findColumn(fields, "spread") >= 0 {
		return errors.New("header is not a Finam bar header")
	}
	return self.mapDated(fields)
}

func (self dukascopyBarsImporter) Info() Info {
	return Info{Format: quote.FormatDukascopyBars, Version: quote.VersionV1,
		Title: "Dukascopy historical candles", Provider: "Dukascopy Bank SA",
		Website: "https://www.dukascopy.com", Markets: "FX, metals, CFDs, crypto",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "dd.MM.yyyy HH:mm:ss.SSS[ GMT+hhmm]", TimeZone: "GMT or local with offset",
		Data: quote.DataCandles,
		Description: "Candles from the Historical Data Feed page and JForex: open, high, " +
			"low, close and volume of the bid or ask side.",
		Sample: "05_dukascopy_EURUSD_Candlestick_1_Hour_BID_02.01.2024-02.01.2024.csv",
		Documents: []string{
			"https://www.dukascopy.com/swiss/english/marketwatch/historical/",
		}}
}

func (self dukascopyBarsImporter) NewRateDecoder(source Source) RateDecoder {
	result := &dukascopyBarsDecoder{decoder: makeDecoder(ZoneUTC)}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9.]+)_candlestick`)
	return result
}

func (self *dukascopyBarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.split(line, ',')
	if self.first() {
		if !matchHeader(fields, "gmttime", "open", "high", "low", "close", "volume") &&
			!matchHeader(fields, "localtime", "open", "high", "low", "close", "volume") &&
			!matchHeader(fields, "time(utc)", "open", "high", "low", "close", "volume") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.expect(fields, 6); err != nil {
		return false, err
	}
	text, offset, err := parseOffset(fields[0])
	if err != nil {
		return false, err
	}
	micro, err := self.parseTime(text, "dd.MM.yyyy HH:mm:ss.SSS", "dd.MM.yyyy HH:mm:ss",
		"yyyy-MM-dd HH:mm:ss.SSS", "yyyy-MM-dd HH:mm:ss", "yyyy.MM.dd HH:mm:ss.SSS")
	if err != nil {
		return false, err
	} else if err = setRate(target, micro-int64(offset)*1e6, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = parseVolume(fields[5]); err != nil {
		return false, err
	}
	return true, nil
}

func (self binanceKlinesImporter) Info() Info {
	return Info{Format: quote.FormatBinanceKlines, Version: quote.VersionV1,
		Title: "Binance public data: klines", Provider: "Binance",
		Website: "https://data.binance.vision", Markets: "crypto spot, USD-M and COIN-M futures",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "Unix epoch ms (spot from 2025-01-01: µs)", TimeZone: "UTC",
		Data: quote.DataCandles,
		Description: "Free daily and monthly ZIP archives of candles: open time, open, high, " +
			"low, close, volume, close time, quote volume, trade count and taker volumes.",
		Sample: "06_binance_BTCUSDT-1m-2025-01-01.csv",
		Documents: []string{
			"https://github.com/binance/binance-public-data",
		}}
}

func (self binanceKlinesImporter) NewRateDecoder(source Source) RateDecoder {
	result := &binanceKlinesDecoder{decoder: makeDecoder(ZoneUTC)}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9]+)-[0-9]+[smhdwM]o?-`)
	return result
}

func (self *binanceKlinesDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.split(line, ',')
	if err := self.expect(fields, 12); err != nil {
		return false, err
	} else if self.first() && sameName(fields[0], "opentime") {
		return false, nil
	}
	micro, err := parseEpoch(fields[0])
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = parseVolume(fields[5]); err != nil {
		return false, err
	} else if count, ok := parseNumber(fields[8]); !ok {
		return false, fmt.Errorf("cannot parse %q as trade count", fields[8])
	} else {
		target.TickVol = quote.Long(count)
	}
	return true, nil
}

func (self kibotBarsImporter) Info() Info {
	return Info{Format: quote.FormatKibotBars, Version: quote.VersionV1,
		Title: "Kibot intraday and daily bars", Provider: "Kibot",
		Website: "http://www.kibot.com", Markets: "US stocks, ETFs, futures, FX",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "MM/dd/yyyy[, HH:mm]", TimeZone: "US Eastern", Data: quote.DataCandles,
		Description: "Historical bars: date, time, open, high, low, close, volume; daily " +
			"files have no time column.",
		Sample:    "07_kibot_IBM_1min.txt",
		Documents: []string{"http://www.kibot.com/support.aspx"}}
}

func (self kibotBarsImporter) NewRateDecoder(source Source) RateDecoder {
	result := &kibotBarsDecoder{decoder: makeDecoder(ZoneNewYork)}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9.]+)(_|\.)`)
	return result
}

func (self *kibotBarsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.split(line, ',')
	if err := self.expect(fields, 6, 7); err != nil {
		return false, err
	}
	var micro int64
	var err error
	offset := len(fields) - 6
	if offset == 0 {
		micro, err = self.parseTime(fields[0], "MM/dd/yyyy")
	} else {
		micro, err = self.parseDateTime(fields[0], fields[1], "MM/dd/yyyy", "HH:mm")
	}
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, offset+1, offset+2, offset+3,
		offset+4); err != nil {
		return false, err
	} else if target.Vol, err = parseVolume(fields[offset+5]); err != nil {
		return false, err
	}
	return true, nil
}

func (self ohlcImporter) Info() Info {
	return Info{Format: quote.FormatOHLC, Version: quote.VersionV1,
		Title: "OHLC CSV with header (Yahoo Finance, Stooq and others)", Provider: "generic",
		Website: "https://stooq.com", Markets: "any", Kinds: []quote.Kind{quote.KindTrades},
		Delimiter: ", or ;", Header: true, TimeFormat: "ISO 8601, yyyy-MM-dd, epoch and others",
		TimeZone: "UTC", Data: quote.DataCandles,
		Description: "Any comma or semicolon separated file whose header names the date " +
			"(or date and time), open, high, low and close columns; volume is optional.",
		Sample:    "08_ohlc_spy.us_d.csv",
		Documents: []string{"https://stooq.com/db/h/"}}
}

func (self ohlcImporter) NewRateDecoder(source Source) RateDecoder {
	return &ohlcDecoder{headerDecoder: headerDecoder{decoder: makeDecoder(ZoneUTC)}}
}

func (self *ohlcDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.first() {
		return false, self.header(line)
	}
	fields := self.split(line, self.separator)
	if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := self.moment(fields)
	if err != nil {
		return false, err
	} else if err = setRate(target, micro, fields, self.columns[columnOpen],
		self.columns[columnHigh], self.columns[columnLow], self.columns[columnClose]); err != nil {
		return false, err
	} else if err = self.volumes(fields, target); err != nil {
		return false, err
	} else if column := self.optional[optionalTicker]; column >= 0 {
		self.setSymbol(fields[column])
	}
	return true, nil
}

func (self *ohlcDecoder) header(line string) error {
	if strings.ContainsAny(line, "<>") {
		return errors.New("header has angle brackets")
	} else if strings.Contains(line, ",") {
		self.separator = ','
	} else if strings.Contains(line, ";") {
		self.separator = ';'
	} else {
		return errors.New("header does not exist")
	}
	fields := self.split(line, self.separator)
	if err := self.mapColumns(fields); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else if self.columns[columnDate] >= 0 {
		return nil
	}
	for _, name := range []string{"datetime", "timestamp", "time"} {
		if column := findColumn(fields, name); column >= 0 {
			self.columns[columnDate], self.columns[columnTime] = column, -1
			return nil
		}
	}
	return errors.New("column 'date' does not exist")
}

func (self *ohlcDecoder) moment(fields []string) (int64, error) {
	text := fields[self.columns[columnDate]]
	if column := self.columns[columnTime]; column >= 0 {
		for _, layout := range ohlcLayouts {
			var moment clock
			if !moment.parse(text, layout) {
				continue
			}
			for _, timeLayout := range ohlcTimeLayouts {
				if result := moment; result.parse(fields[column], timeLayout) {
					return result.micro(self.location), nil
				}
			}
		}
		return 0, fmt.Errorf("cannot parse %q and %q as time", text, fields[column])
	} else if isEpoch(text) {
		return parseEpoch(text)
	}
	text, offset, err := trimZone(text)
	if err != nil {
		return 0, err
	}
	for _, layout := range ohlcLayouts {
		var moment clock
		if moment.parse(text, layout) {
			return moment.micro(self.location) - int64(offset)*1e6, nil
		}
	}
	return 0, fmt.Errorf("cannot parse %q as time", text)
}

func isEpoch(text string) bool {
	whole, _, _ := strings.Cut(text, ".")
	if len(whole) < 10 {
		return false
	}
	_, ok := parseNumber(whole)
	return ok
}

func finamDateLayout(text string) string {
	switch {
	case len(text) == 8 && strings.Contains(text, "/"):
		return "dd/MM/yy"
	case len(text) == 6:
		return "yyMMdd"
	default:
		return "yyyyMMdd"
	}
}

func (self *headerDecoder) mapColumns(fields []string) error {
	self.columns = []int{findColumn(fields, "date"), findColumn(fields, "time"),
		findColumn(fields, "open"), findColumn(fields, "high"), findColumn(fields, "low"),
		findColumn(fields, "close")}
	for _, column := range self.columns[columnOpen:] {
		if column < 0 {
			return errors.New("header has no open, high, low and close columns")
		}
	}
	self.optional = []int{findColumn(fields, "tickvol"), findColumn(fields, "vol"),
		findColumn(fields, "spread"), findColumn(fields, "ticker")}
	if self.optional[optionalVolume] < 0 {
		self.optional[optionalVolume] = findColumn(fields, "volume")
	}
	if self.optional[optionalTicker] < 0 {
		self.optional[optionalTicker] = findColumn(fields, "symbol")
	}
	self.count = len(fields)
	return nil
}

func (self *headerDecoder) mapDated(fields []string) error {
	if err := self.mapColumns(fields); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else if self.columns[columnDate] < 0 {
		return errors.New("column 'date' does not exist")
	}
	return nil
}

func (self *headerDecoder) volumes(fields []string, target *quote.MqlRate) error {
	var err error
	if column := self.optional[optionalTickVolume]; column >= 0 {
		if target.TickVol, err = parseVolume(fields[column]); err != nil {
			return err
		}
	}
	if column := self.optional[optionalVolume]; column >= 0 {
		if target.Vol, err = parseVolume(fields[column]); err != nil {
			return err
		}
	}
	if column := self.optional[optionalSpread]; column >= 0 {
		if spread, ok := parseNumber(fields[column]); !ok {
			return fmt.Errorf("cannot parse %q as spread", fields[column])
		} else {
			target.Spread = quote.Int(spread)
		}
	}
	return nil
}
