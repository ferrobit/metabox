package okx

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The exchange keeps the trades and the one-minute candles of every instrument in one zip
// file a month and, until the file of a month is made, in one zip file a day; its days and months
// begin at midnight of UTC+8. The market data API lists the files of at most ten months or ten
// days a request. A month without a file of its own is packed here from the files of its days, so
// the running month comes too: the page of such an archive is the API request of its first days.
type Source struct {
	client  *http.Client
	api     string
	pause   time.Duration
	mutex   sync.Mutex
	symbols []download.Symbol
	gate    sync.Mutex
	last    time.Time
}

type answer struct {
	Code    string          `json:"code"`
	Message string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
}

type history struct {
	Details []struct {
		Files []dataFile `json:"groupDetails"`
	} `json:"details"`
}

type dataFile struct {
	Date string `json:"dateTs"`
	Name string `json:"filename"`
	Size string `json:"sizeMB"`
	URL  string `json:"url"`
	day  time.Time
}

type instrument struct {
	ID     string `json:"instId"`
	Base   string `json:"baseCcy"`
	Quote  string `json:"quoteCcy"`
	Family string `json:"instFamily"`
	Listed string `json:"listTime"`
	State  string `json:"state"`
}

// NOTE: The data of the API begin in September 2021. A month that ended before the last three
// months always has a file of its own, so only the last three months are packed from days.
const (
	ID          = "okx"
	URL         = "https://www.okx.com"
	API         = "https://www.okx.com/api/v5/public"
	Spot        = "SPOT"
	Swap        = "SWAP"
	SwapSuffix  = "-SWAP"
	Monthly     = "monthly"
	Daily       = "daily"
	MonthLayout = "2006-01"
	SinceLayout = "2006/Jan"
	FirstYear   = 2021
	FirstMonth  = 9
	MaxMonths   = 10
	MaxDays     = 10
	DayMonths   = 3
	Attempts    = 3
	Pause       = 400 * time.Millisecond
	ZoneOffset  = 8 * 60 * 60
	TempPattern = "okx-*.part"
	Timeout     = 3 * time.Hour
	MaxListSize = 16 << 20
	CodeOK      = "0"
	CodeRate    = "50011"
)

var _ download.Source = &Source{}

var zone = time.FixedZone("UTC+8", ZoneOffset)

var symbolPattern = regexp.MustCompile(`^[A-Z0-9]+(-[A-Z0-9]+)+$`)

func NewSource(client *http.Client, api string, pause time.Duration) *Source {
	return &Source{client: client, api: strings.TrimRight(api, "/"), pause: pause}
}

func checkData(data quote.Data) error {
	if data != quote.DataTicks && data != quote.DataCandles {
		return fmt.Errorf("unexpected data kind '%v'", data)
	}
	return nil
}

func checkSymbol(data quote.Data, symbol string) error {
	if err := checkData(data); err != nil {
		return err
	} else if !symbolPattern.MatchString(symbol) {
		return fmt.Errorf("unexpected symbol '%v'", symbol)
	}
	return nil
}

func module(data quote.Data) string {
	if data == quote.DataCandles {
		return "2"
	}
	return "1"
}

func stem(data quote.Data, symbol string) string {
	if data == quote.DataCandles {
		return symbol + "-candlesticks-"
	}
	return symbol + "-trades-"
}

func monthStart(moment time.Time) time.Time {
	local := moment.In(zone)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, zone)
}

func dayStart(moment time.Time) time.Time {
	local := moment.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
}

func later(first, second time.Time) time.Time {
	if second.After(first) {
		return second
	}
	return first
}

func earlier(first, second time.Time) time.Time {
	if second.Before(first) {
		return second
	}
	return first
}

func wanted(need func(year int) bool, from, to int) bool {
	for year := from; year <= to; year++ {
		if need(year) {
			return true
		}
	}
	return false
}

// NOTE: The API counts whole days of UTC+8, so a request names the noon of a day: its date is the
// same in UTC and in UTC+8.
func stamp(day time.Time) string {
	return strconv.FormatInt(day.Add(12*time.Hour).UnixMilli(), 10)
}

func title(item instrument) string {
	if item.Base != "" && item.Quote != "" {
		return item.Base + "/" + item.Quote
	} else if item.Family != "" {
		return strings.Replace(item.Family, "-", "/", 1) + " swap"
	}
	return item.ID
}

func since(item instrument) string {
	result := time.Date(FirstYear, FirstMonth, 1, 0, 0, 0, 0, zone)
	if listed, err := strconv.ParseInt(item.Listed, 10, 64); err == nil {
		result = later(result, time.UnixMilli(listed).In(zone))
	}
	return result.Format(SinceLayout)
}

func makeArchive(data quote.Data, symbol string, month time.Time,
	page string) download.Archive {
	return download.Archive{Symbol: symbol, Data: data, Year: month.Year(),
		Month: int(month.Month()), Name: stem(data, symbol) + month.Format(MonthLayout) + ".zip",
		Page: page, From: month.UTC(), To: month.AddDate(0, 1, 0).UTC()}
}

func tempFolder(target io.Writer) string {
	if file, ok := target.(*os.File); ok {
		return filepath.Dir(file.Name())
	}
	return ""
}

func (self *Source) Info() download.Info {
	return download.Info{ID: ID, Title: "OKX", Website: URL, ProviderID: ID,
		Data: []quote.Data{quote.DataTicks, quote.DataCandles}, Timeframe: "m1",
		About: "Free trades and one-minute candles of the spot and perpetual swap instruments " +
			"of the exchange since September 2021 in monthly archives; months begin at " +
			"midnight of UTC+8, and the running month is packed from the files of its days."}
}

func (self *Source) Period(year, month int) (time.Time, time.Time) {
	if month == 0 {
		return time.Date(year, 1, 1, 0, 0, 0, 0, zone).UTC(),
			time.Date(year+1, 1, 1, 0, 0, 0, 0, zone).UTC()
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, zone)
	return from.UTC(), from.AddDate(0, 1, 0).UTC()
}

func (self *Source) Symbols(ctx context.Context, data quote.Data) ([]download.Symbol, error) {
	result, err := self.internalSymbols(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed: %w", err)
	}
	return result, nil
}

// NOTE: The symbols are read once: the spot and the swap instruments have both kinds of data.
func (self *Source) internalSymbols(ctx context.Context,
	data quote.Data) ([]download.Symbol, error) {
	if err := checkData(data); err != nil {
		return nil, err
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.symbols != nil {
		return self.symbols, nil
	}
	var result []download.Symbol
	for _, kind := range [2]string{Spot, Swap} {
		var items []instrument
		if err := self.call(ctx, self.api+"/instruments?instType="+kind, &items); err != nil {
			return nil, fmt.Errorf("failed to list instruments '%v': %w", kind, err)
		}
		for _, item := range items {
			if item.State != "preopen" && symbolPattern.MatchString(item.ID) {
				result = append(result, download.Symbol{Name: item.ID, Title: title(item),
					Since: since(item)})
			}
		}
	}
	if len(result) == 0 {
		return nil, errors.New("site lists no symbols")
	}
	slices.SortFunc(result, func(first, second download.Symbol) int {
		return strings.Compare(first.Name, second.Name)
	})
	self.symbols = slices.CompactFunc(result, func(first, second download.Symbol) bool {
		return first.Name == second.Name
	})
	return self.symbols, nil
}

func (self *Source) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	result, err := self.internalArchives(ctx, data, symbol, need, time.Now())
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

// NOTE: The months are listed back from the running one, ten a request, while a year before them
// is needed; a request without files means the instrument was not traded yet. The last request
// always runs: it finds the newest month with a file of its own.
func (self *Source) internalArchives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool, now time.Time) ([]download.Archive, error) {
	if err := checkSymbol(data, symbol); err != nil {
		return nil, err
	}
	first, current := time.Date(FirstYear, FirstMonth, 1, 0, 0, 0, 0, zone), monthStart(now)
	var result []download.Archive
	newest, end := time.Time{}, current
	for !end.Before(first) && (end.Equal(current) || wanted(need, FirstYear, end.Year())) {
		begin := later(end.AddDate(0, 1-MaxMonths, 0), first)
		if end.Equal(current) || wanted(need, begin.Year(), end.Year()) {
			files, err := self.history(ctx, data, symbol, Monthly, begin, end)
			if err != nil {
				return nil, fmt.Errorf("failed to list months of '%v': %w", symbol, err)
			} else if len(files) == 0 && !end.Equal(current) {
				break
			}
			for _, file := range files {
				if month := monthStart(file.day); need(month.Year()) {
					result = append(result, makeArchive(data, symbol, month, file.URL))
				}
				newest = later(newest, monthStart(file.day))
			}
		}
		end = begin.AddDate(0, -1, 0)
	}
	start := later(current.AddDate(0, 1-DayMonths, 0), first)
	if !newest.IsZero() {
		start = later(start, newest.AddDate(0, 1, 0))
	}
	for month := start; !month.After(current); month = month.AddDate(0, 1, 0) {
		if need(month.Year()) {
			result = append(result, makeArchive(data, symbol, month, self.address(data, symbol,
				Daily, month, month.AddDate(0, 0, MaxDays-1))))
		}
	}
	slices.SortFunc(result, func(first, second download.Archive) int {
		return first.From.Compare(second.From)
	})
	return result, nil
}

func (self *Source) Fetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	if err := self.internalFetch(ctx, archive, target, progress, time.Now()); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

func (self *Source) internalFetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc, now time.Time) error {
	if address, err := url.Parse(archive.Page); err != nil {
		return fmt.Errorf("failed to parse page '%v': %w", archive.Page, err)
	} else if strings.HasSuffix(address.Path, ".zip") {
		_, err = self.get(ctx, archive.Page, target, progress)
		return err
	} else if err = checkSymbol(archive.Data, archive.Symbol); err != nil {
		return err
	}
	return self.join(ctx, archive, target, progress, now)
}

// NOTE: The file of a day is a zip archive of its own: it waits in a temporary file next to the
// archive, and its entries go into the archive of the month as they are, without unpacking. The
// sizes the API lists give the size of the whole archive.
func (self *Source) join(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc, now time.Time) error {
	last := earlier(archive.To.In(zone).AddDate(0, 0, -1), dayStart(now))
	var days []dataFile
	for begin := archive.From.In(zone); !begin.After(last); begin = begin.AddDate(0, 0,
		MaxDays) {
		files, err := self.history(ctx, archive.Data, archive.Symbol, Daily, begin,
			earlier(begin.AddDate(0, 0, MaxDays-1), last))
		if err != nil {
			return fmt.Errorf("failed to list days of '%v': %w", archive.Name, err)
		}
		days = append(days, files...)
	}
	days = slices.DeleteFunc(days, func(day dataFile) bool {
		return day.day.Before(archive.From) || !day.day.Before(archive.To)
	})
	if len(days) == 0 {
		return download.ErrNoArchive
	}
	slices.SortFunc(days, func(first, second dataFile) int {
		return first.day.Compare(second.day)
	})
	size, received := int64(0), int64(0)
	for _, day := range days {
		if megabytes, err := strconv.ParseFloat(day.Size, 64); err == nil {
			size += int64(megabytes * (1 << 20))
		}
	}
	writer, folder := zip.NewWriter(target), tempFolder(target)
	for _, day := range days {
		if count, err := self.copyDay(ctx, writer, day.URL, folder, func(done, total int64) {
			progress(received+done, max(size, received+total))
		}); err != nil {
			return fmt.Errorf("failed to pack day '%v': %w", day.Name, err)
		} else {
			received += count
		}
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close archive: %w", err)
	}
	return nil
}

func (self *Source) copyDay(ctx context.Context, writer *zip.Writer, address, folder string,
	progress download.ProgressFunc) (int64, error) {
	file, err := os.CreateTemp(folder, TempPattern)
	if err != nil {
		return 0, fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()
	received, err := self.get(ctx, address, file, progress)
	if errors.Is(err, download.ErrNoArchive) {
		return received, errors.New("site has no file it lists")
	} else if err != nil {
		return received, err
	}
	reader, err := zip.NewReader(file, received)
	if err != nil {
		return received, fmt.Errorf("failed to open zip archive: %w", err)
	}
	for _, entry := range reader.File {
		if err = writer.Copy(entry); err != nil {
			return received, fmt.Errorf("failed to copy entry '%v': %w", entry.Name, err)
		}
	}
	return received, nil
}

func (self *Source) address(data quote.Data, symbol, period string, from, to time.Time) string {
	query := url.Values{"module": {module(data)}, "dateAggrType": {period},
		"begin": {stamp(from)}, "end": {stamp(to)}}
	if family, ok := strings.CutSuffix(symbol, SwapSuffix); ok {
		query.Set("instType", Swap)
		query.Set("instFamilyList", family)
	} else {
		query.Set("instType", Spot)
		query.Set("instIdList", symbol)
	}
	return self.api + "/market-data-history?" + query.Encode()
}

// NOTE: A request of a swap names its family, which may list other instruments too, so only the
// files of the symbol stay.
func (self *Source) history(ctx context.Context, data quote.Data, symbol, period string, from,
	to time.Time) ([]dataFile, error) {
	var answers []history
	if err := self.call(ctx, self.address(data, symbol, period, from, to), &answers); err != nil {
		return nil, err
	}
	var result []dataFile
	for _, answer := range answers {
		for _, detail := range answer.Details {
			for _, file := range detail.Files {
				if milli, err := strconv.ParseInt(file.Date, 10, 64); err != nil {
					return nil, fmt.Errorf("cannot parse %q as date of '%v': %w", file.Date,
						file.Name, err)
				} else if strings.HasPrefix(file.Name, stem(data, symbol)) && file.URL != "" {
					file.day = time.UnixMilli(milli).In(zone)
					result = append(result, file)
				}
			}
		}
	}
	slices.SortFunc(result, func(first, second dataFile) int {
		return first.day.Compare(second.day)
	})
	return result, nil
}

// NOTE: The API allows a few requests a second, so the requests keep a pause between them, and an
// answer that the limit is reached is repeated after a longer pause.
func (self *Source) call(ctx context.Context, address string, target any) error {
	for attempt := 1; ; attempt++ {
		if err := self.wait(ctx, self.pause); err != nil {
			return err
		} else if retry, err := self.callOnce(ctx, address, target); !retry || attempt == Attempts {
			return err
		} else if err = self.wait(ctx, self.pause*time.Duration(5*attempt)); err != nil {
			return err
		}
	}
}

func (self *Source) callOnce(ctx context.Context, address string, target any) (bool, error) {
	response, err := self.request(ctx, address)
	if err != nil {
		return false, err
	}
	defer func() { _ = response.Body.Close() }()
	var result answer
	if response.StatusCode == http.StatusTooManyRequests {
		return true, errors.New("site limits the rate of requests")
	} else if err = json.NewDecoder(io.LimitReader(response.Body, MaxListSize)).Decode(
		&result); err != nil && response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	} else if err != nil {
		return false, fmt.Errorf("failed to decode answer of '%v': %w", address, err)
	} else if result.Code == CodeRate {
		return true, errors.New("site limits the rate of requests")
	} else if result.Code != CodeOK {
		return false, fmt.Errorf("site answered code '%v': %v", result.Code, result.Message)
	} else if err = json.Unmarshal(result.Data, target); err != nil {
		return false, fmt.Errorf("failed to decode data of '%v': %w", address, err)
	}
	return false, nil
}

func (self *Source) wait(ctx context.Context, pause time.Duration) error {
	self.gate.Lock()
	defer self.gate.Unlock()
	if delay := pause - time.Since(self.last); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	self.last = time.Now()
	return nil
}

func (self *Source) get(ctx context.Context, address string, target io.Writer,
	progress download.ProgressFunc) (int64, error) {
	response, err := self.request(ctx, address)
	if err != nil {
		return 0, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return 0, download.ErrNoArchive
	} else if response.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	}
	buffer := &download.Buffer{Target: target, Progress: progress, Size: response.ContentLength}
	if _, err = io.Copy(buffer, response.Body); err != nil {
		return buffer.Received, fmt.Errorf("failed to receive '%v' after %v bytes: %w", address,
			buffer.Received, err)
	} else if buffer.Received == 0 {
		return 0, errors.New("site sent an empty file")
	} else if response.ContentLength > 0 && buffer.Received != response.ContentLength {
		return buffer.Received, fmt.Errorf("received (%v) bytes of (%v)", buffer.Received,
			response.ContentLength)
	}
	return buffer.Received, nil
}

func (self *Source) request(ctx context.Context, address string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request '%v': %w", address, err)
	}
	request.Header.Set("User-Agent", download.Agent)
	request.Header.Set("Accept-Encoding", "identity")
	response, err := self.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to request '%v': %w", address, err)
	}
	return response, nil
}
