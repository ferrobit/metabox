package download

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ulikunitz/xz/lzma"

	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The feed has no archives: ticks lie in one file per hour and one-minute bars in one file
// per day, both compressed with LZMA. A month of such files is packed here into one zip archive
// with a CSV file in the format of the Dukascopy export, so the import and the marks of the
// database treat it like any other archive. Prices are integers in tenths of a pip.
type Dukascopy struct {
	client      *http.Client
	feed        string
	list        string
	workers     int
	retry       time.Duration
	mutex       sync.Mutex
	instruments map[string]dukascopyInstrument
}

type dukascopyInstrument struct {
	name        string
	description string
	start       time.Time
	minutes     time.Time
	divisor     int64
	digits      int
}

type dukascopyList struct {
	Instruments map[string]dukascopyEntry `json:"instruments"`
}

type dukascopyEntry struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	File        string  `json:"historical_filename"`
	PipValue    float64 `json:"pipValue"`
	StartTick   string  `json:"history_start_tick"`
	StartMinute string  `json:"history_start_60sec"`
}

type dukascopySlot struct {
	moment time.Time
	data   []byte
	size   int
	err    error
}

type dukascopyWriter struct {
	archive    *zip.Writer
	buffer     *bufio.Writer
	instrument dukascopyInstrument
	data       quote.Data
	entry      string
	line       []byte
	records    int64
}

const (
	DukascopyID       = "dukascopy"
	DukascopyURL      = "https://www.dukascopy.com"
	DukascopyFeed     = "https://datafeed.dukascopy.com/datafeed"
	DukascopyList     = "https://freeserv.dukascopy.com/2.0/?path=common/instruments"
	DukascopyReferer  = "https://www.dukascopy.com/"
	DukascopyWorkers  = 8
	DukascopyRetries  = 6
	DukascopyRetry    = time.Second
	DukascopyTimeout  = time.Minute
	DukascopyTickSize = 20
	DukascopyBarSize  = 24
	DukascopyTime     = "02.01.2006 15:04:05.000"
	MaxListSize       = 16 << 20
	MaxFeedSize       = 16 << 20
)

var _ Source = &Dukascopy{}

func NewDukascopy(client *http.Client, feed, list string, workers int,
	retry time.Duration) *Dukascopy {
	return &Dukascopy{client: client, feed: strings.TrimRight(feed, "/"), list: list,
		workers: max(workers, 1), retry: retry}
}

func makeDukascopyInstrument(entry dukascopyEntry) (dukascopyInstrument, error) {
	result := dukascopyInstrument{name: entry.Name, description: entry.Description}
	if entry.PipValue <= 0 {
		return result, fmt.Errorf("unexpected pip value (%v)", entry.PipValue)
	}
	result.divisor = int64(math.Round(10 / entry.PipValue))
	for scale := result.divisor; scale > 1; scale /= 10 {
		if scale%10 != 0 {
			return result, fmt.Errorf("unexpected pip value (%v)", entry.PipValue)
		}
		result.digits++
	}
	if result.divisor < 1 {
		return result, fmt.Errorf("unexpected pip value (%v)", entry.PipValue)
	} else if start, err := strconv.ParseInt(entry.StartTick, 10, 64); err != nil || start <= 0 {
		return result, fmt.Errorf("unexpected start of ticks %q", entry.StartTick)
	} else if minutes, err := strconv.ParseInt(entry.StartMinute, 10, 64); err != nil ||
		minutes <= 0 {
		return result, fmt.Errorf("unexpected start of bars %q", entry.StartMinute)
	} else {
		result.start, result.minutes = time.UnixMilli(start).UTC(), time.UnixMilli(minutes).UTC()
	}
	return result, nil
}

func dukascopyPeriod(year, month int) (time.Time, time.Time) {
	if month == 0 {
		return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, 1, 0)
}

func dukascopyName(data quote.Data) string {
	if data == quote.DataCandles {
		return "M1"
	}
	return "T"
}

func (self *Dukascopy) Info() Info {
	return Info{ID: DukascopyID, Title: "Dukascopy", Website: DukascopyURL,
		ProviderID: DukascopyID, Data: []quote.Data{quote.DataTicks, quote.DataCandles},
		Timeframe: "m1", About: "Free feed of the Swiss bank: FX, metals, indices, stocks and " +
			"crypto with years of ticks. The site keeps one file per hour of ticks and per day of " +
			"bars; a month of them is packed into one archive."}
}

func (self *Dukascopy) Period(year, month int) (time.Time, time.Time) {
	return dukascopyPeriod(year, month)
}

func (self *Dukascopy) Symbols(ctx context.Context, data quote.Data) ([]Symbol, error) {
	instruments, err := self.load(ctx)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed: %w", err)
	}
	result := make([]Symbol, 0, len(instruments))
	for name, instrument := range instruments {
		since := instrument.start
		if data == quote.DataCandles {
			since = instrument.minutes
		}
		title := instrument.name
		if instrument.description != "" {
			title += " (" + instrument.description + ")"
		}
		result = append(result, Symbol{Name: name, Title: title, Since: since.Format("2006/Jan")})
	}
	slices.SortFunc(result, func(first, second Symbol) int {
		return strings.Compare(first.Name, second.Name)
	})
	return result, nil
}

func (self *Dukascopy) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]Archive, error) {
	result, err := self.internalArchives(ctx, data, symbol, need, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

func (self *Dukascopy) internalArchives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool, now time.Time) ([]Archive, error) {
	instrument, err := self.instrument(ctx, symbol)
	if err != nil {
		return nil, err
	}
	start := instrument.start
	if data == quote.DataCandles {
		start = instrument.minutes
	} else if data != quote.DataTicks {
		return nil, fmt.Errorf("unexpected data kind '%v'", data)
	}
	var result []Archive
	for year := start.Year(); year <= now.Year(); year++ {
		if !need(year) {
			continue
		}
		for month := 1; month <= 12; month++ {
			from, to := dukascopyPeriod(year, month)
			if !to.After(start) || from.After(now) {
				continue
			}
			result = append(result, Archive{Symbol: symbol, Data: data, Year: year, Month: month,
				Name: fmt.Sprintf("DUKASCOPY_%v_%v_%04d%02d.zip", symbol, dukascopyName(data), year,
					month), From: from, To: to})
		}
	}
	return result, nil
}

func (self *Dukascopy) Fetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc) error {
	if err := self.internalFetch(ctx, archive, target, progress, time.Now().UTC()); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

// NOTE: The files of a month are fetched by several workers at once and written in their order;
// a worker runs at most twice the number of workers ahead of the writer.
// The size of the archive is not known before, so the progress reports an estimate of it.
func (self *Dukascopy) internalFetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc, now time.Time) error {
	instrument, err := self.instrument(ctx, archive.Symbol)
	if err != nil {
		return err
	}
	step, kind := time.Hour, "ticks"
	if archive.Data == quote.DataCandles {
		step, kind = 24*time.Hour, "bars"
	}
	var moments []time.Time
	for moment := archive.From; moment.Before(archive.To) && !moment.After(now); moment =
		moment.Add(step) {
		moments = append(moments, moment)
	}
	writer := makeDukascopyWriter(target, instrument, archive)
	results := make([]chan dukascopySlot, len(moments))
	for index := range results {
		results[index] = make(chan dukascopySlot, 1)
	}
	ahead, next := make(chan struct{}, 2*self.workers), atomic.Int64{}
	ctx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	defer func() {
		cancel()
		group.Wait()
	}()
	for range self.workers {
		group.Go(func() {
			for {
				select {
				case ahead <- struct{}{}:
				case <-ctx.Done():
					return
				}
				index := int(next.Add(1) - 1)
				if index >= len(moments) {
					return
				}
				slot := dukascopySlot{moment: moments[index]}
				slot.data, slot.size, slot.err = self.feedFile(ctx, archive.Symbol, kind,
					slot.moment, archive.Data)
				results[index] <- slot
			}
		})
	}
	received := int64(0)
	for index, result := range results {
		var slot dukascopySlot
		select {
		case slot = <-result:
		case <-ctx.Done():
			return ctx.Err()
		}
		<-ahead
		if err = ctx.Err(); err != nil {
			return err
		} else if slot.err != nil {
			return fmt.Errorf("failed to fetch %v of %v: %w", kind,
				slot.moment.Format(time.DateTime), slot.err)
		} else if err = writer.write(slot.moment, slot.data); err != nil {
			return fmt.Errorf("failed to pack %v of %v: %w", kind,
				slot.moment.Format(time.DateTime), err)
		}
		received += int64(slot.size)
		progress(received, received*int64(len(moments))/int64(index+1))
	}
	if writer.records == 0 {
		return ErrNoArchive
	}
	return writer.close()
}

func (self *Dukascopy) instrument(ctx context.Context, symbol string) (dukascopyInstrument,
	error) {
	instruments, err := self.load(ctx)
	if err != nil {
		return dukascopyInstrument{}, err
	} else if instrument, ok := instruments[symbol]; ok {
		return instrument, nil
	}
	return dukascopyInstrument{}, fmt.Errorf("symbol '%v' is not listed", symbol)
}

// NOTE: The list of instruments is loaded once: it is large and changes seldom. Instruments
// without a feed or with an unexpected pip value are left out.
func (self *Dukascopy) load(ctx context.Context) (map[string]dukascopyInstrument, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.instruments != nil {
		return self.instruments, nil
	}
	data, err := self.get(ctx, self.list, MaxListSize, true)
	if err != nil {
		return nil, fmt.Errorf("failed to read the list of instruments: %w", err)
	}
	text := string(data)
	if begin, end := strings.IndexByte(text, '('), strings.LastIndexByte(text, ')'); begin >= 0 &&
		end > begin {
		text = text[begin+1 : end]
	}
	var list dukascopyList
	if err = json.Unmarshal([]byte(text), &list); err != nil {
		return nil, fmt.Errorf("failed to decode the list of instruments: %w", err)
	}
	result := make(map[string]dukascopyInstrument)
	for _, entry := range list.Instruments {
		if name := strings.ToUpper(entry.File); name == "" {
			continue
		} else if instrument, err := makeDukascopyInstrument(entry); err == nil {
			result[name] = instrument
		}
	}
	if len(result) == 0 {
		return nil, errors.New("list has no instruments")
	}
	self.instruments = result
	return result, nil
}

// NOTE: The path of a file holds the month counted from 0. A missing or empty file is a period
// without records: the feed has such files for closed markets.
func (self *Dukascopy) feedFile(ctx context.Context, symbol, kind string, moment time.Time,
	data quote.Data) ([]byte, int, error) {
	address := fmt.Sprintf("%v/%v/%04d/%02d/%02d/", self.feed, symbol, moment.Year(),
		int(moment.Month())-1, moment.Day())
	size := DukascopyTickSize
	if data == quote.DataCandles {
		address, size = address+"BID_candles_min_1.bi5", DukascopyBarSize
	} else {
		address += fmt.Sprintf("%02dh_ticks.bi5", moment.Hour())
	}
	var err error
	for attempt := range DukascopyRetries {
		if attempt != 0 {
			select {
			case <-ctx.Done():
				return nil, 0, ctx.Err()
			case <-time.After(self.retry << (attempt - 1)):
			}
		}
		var packed, result []byte
		if packed, err = self.get(ctx, address, MaxFeedSize, false); err != nil {
			continue
		} else if len(packed) == 0 {
			return nil, 0, nil
		} else if result, err = unpackLZMA(packed); err != nil {
			continue
		} else if len(result)%size != 0 {
			err = fmt.Errorf("unexpected size of %v (%v)", kind, len(result))
			continue
		}
		return result, len(packed), nil
	}
	if ctx.Err() != nil {
		return nil, 0, ctx.Err()
	}
	return nil, 0, fmt.Errorf("failed after (%v) attempts: %w", DukascopyRetries, err)
}

func unpackLZMA(data []byte) ([]byte, error) {
	reader, err := lzma.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to open LZMA stream: %w", err)
	}
	result, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to unpack LZMA stream: %w", err)
	}
	return result, nil
}

// NOTE: The list wants the website as the referer. A file of the feed that does not exist is a
// period without records.
func (self *Dukascopy) get(ctx context.Context, address string, limit int64,
	list bool) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request '%v': %w", address, err)
	}
	request.Header.Set("User-Agent", HistDataAgent)
	request.Header.Set("Accept-Encoding", "identity")
	if list {
		request.Header.Set("Referer", DukascopyReferer)
	}
	response, err := self.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to request '%v': %w", address, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound && !list {
		return nil, nil
	} else if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	}
	result, err := io.ReadAll(io.LimitReader(response.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("failed to read '%v': %w", address, err)
	} else if response.ContentLength > 0 && int64(len(result)) != response.ContentLength {
		return nil, fmt.Errorf("received (%v) bytes of (%v)", len(result), response.ContentLength)
	}
	return result, nil
}

func makeDukascopyWriter(target io.Writer, instrument dukascopyInstrument,
	archive Archive) *dukascopyWriter {
	result := &dukascopyWriter{archive: zip.NewWriter(target), instrument: instrument,
		data: archive.Data}
	if archive.Data == quote.DataCandles {
		last := archive.To.Add(-time.Second)
		result.entry = fmt.Sprintf("%v_Candlestick_1_M_BID_%v-%v.csv", archive.Symbol,
			archive.From.Format("02.01.2006"), last.Format("02.01.2006"))
	} else {
		result.entry = fmt.Sprintf("%v_Ticks_%v.csv", archive.Symbol, archive.From.Format("2006.01"))
	}
	return result
}

func (self *dukascopyWriter) open() error {
	file, err := self.archive.Create(self.entry)
	if err != nil {
		return fmt.Errorf("failed to create entry '%v': %w", self.entry, err)
	}
	self.buffer = bufio.NewWriterSize(file, 1<<16)
	if self.data == quote.DataCandles {
		_, err = self.buffer.WriteString("Gmt time,Open,High,Low,Close,Volume\n")
	} else {
		_, err = self.buffer.WriteString("Time,Ask,Bid,AskVolume,BidVolume\n")
	}
	if err != nil {
		return fmt.Errorf("failed to write header of '%v': %w", self.entry, err)
	}
	return nil
}

// NOTE: A bar without volume is a minute of a closed market: the feed fills the whole day.
func (self *dukascopyWriter) write(moment time.Time, data []byte) error {
	if self.data == quote.DataCandles {
		for offset := 0; offset+DukascopyBarSize <= len(data); offset += DukascopyBarSize {
			record := data[offset : offset+DukascopyBarSize]
			volume := math.Float32frombits(binary.BigEndian.Uint32(record[20:]))
			if volume <= 0 {
				continue
			}
			line := moment.Add(time.Duration(binary.BigEndian.Uint32(record))*
				time.Second).AppendFormat(self.line[:0], DukascopyTime)
			for _, field := range [4]int{4, 16, 12, 8} {
				line = self.appendPrice(append(line, ','), binary.BigEndian.Uint32(record[field:]))
			}
			line = strconv.AppendFloat(append(line, ','), float64(volume), 'f', -1, 32)
			if err := self.flush(append(line, '\n')); err != nil {
				return err
			}
		}
		return nil
	}
	for offset := 0; offset+DukascopyTickSize <= len(data); offset += DukascopyTickSize {
		record := data[offset : offset+DukascopyTickSize]
		line := moment.Add(time.Duration(binary.BigEndian.Uint32(record))*
			time.Millisecond).AppendFormat(self.line[:0], DukascopyTime)
		line = self.appendPrice(append(line, ','), binary.BigEndian.Uint32(record[4:]))
		line = self.appendPrice(append(line, ','), binary.BigEndian.Uint32(record[8:]))
		for _, field := range [2]int{12, 16} {
			volume := math.Float32frombits(binary.BigEndian.Uint32(record[field:]))
			line = strconv.AppendFloat(append(line, ','), float64(volume), 'f', -1, 32)
		}
		if err := self.flush(append(line, '\n')); err != nil {
			return err
		}
	}
	return nil
}

func (self *dukascopyWriter) appendPrice(line []byte, value uint32) []byte {
	divisor := self.instrument.divisor
	if line = strconv.AppendInt(line, int64(value)/divisor, 10); divisor == 1 {
		return line
	}
	line = append(line, '.')
	for scale := divisor / 10; scale > 0; scale /= 10 {
		line = append(line, byte('0'+int64(value)/scale%10))
	}
	return line
}

func (self *dukascopyWriter) flush(line []byte) error {
	if self.line = line; self.buffer == nil {
		if err := self.open(); err != nil {
			return err
		}
	}
	if _, err := self.buffer.Write(line); err != nil {
		return fmt.Errorf("failed to write '%v': %w", self.entry, err)
	}
	self.records++
	return nil
}

func (self *dukascopyWriter) close() error {
	if err := self.buffer.Flush(); err != nil {
		return fmt.Errorf("failed to write '%v': %w", self.entry, err)
	} else if err = self.archive.Close(); err != nil {
		return fmt.Errorf("failed to close archive: %w", err)
	}
	return nil
}
