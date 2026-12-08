package binance

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The site keeps the trades and the one-minute klines of every spot symbol in one zip file
// per month and, until the file of a month is made, in one zip file per day. The S3 bucket of the
// site lists the files. A month without a file of its own is packed here from the files of its
// days, so the running month comes too: the page of such an archive is the folder of the days.
type Source struct {
	client  *http.Client
	files   string
	bucket  string
	mutex   sync.Mutex
	symbols map[quote.Data][]download.Symbol
}

type listing struct {
	Truncated bool       `xml:"IsTruncated"`
	Next      string     `xml:"NextMarker"`
	Contents  []listItem `xml:"Contents"`
	Prefixes  []string   `xml:"CommonPrefixes>Prefix"`
}

type listItem struct {
	Key  string `xml:"Key"`
	Size int64  `xml:"Size"`
}

// NOTE: A monthly file of a busy symbol takes gigabytes, so a download may run long.
const (
	ID          = "binance"
	URL         = "https://data.binance.vision"
	Files       = "https://data.binance.vision"
	Bucket      = "https://s3-ap-northeast-1.amazonaws.com/data.binance.vision"
	Root        = "data/spot"
	Interval    = "1m"
	Monthly     = "monthly"
	Daily       = "daily"
	MonthLayout = "2006-01"
	DayLayout   = "2006-01-02"
	TempPattern = "metabox-binance-*.zip"
	Timeout     = 2 * time.Hour
	MaxListSize = 16 << 20
	MaxPages    = 1000
)

var _ download.Source = &Source{}

// NOTE: The title of a symbol splits off the first of these quote currencies its name ends with.
var currencies = []string{"FDUSD", "USDT", "USDC", "TUSD", "BUSD", "USDP", "DAI", "BTC", "ETH",
	"BNB", "EUR", "TRY", "BRL", "GBP", "AUD", "JPY", "RUB", "UAH", "PLN", "ZAR", "ARS", "MXN"}

func NewSource(client *http.Client, files, bucket string) *Source {
	return &Source{client: client, files: strings.TrimRight(files, "/"),
		bucket: strings.TrimRight(bucket, "/"), symbols: make(map[quote.Data][]download.Symbol)}
}

func checkData(data quote.Data) error {
	if data != quote.DataTicks && data != quote.DataCandles {
		return fmt.Errorf("unexpected data kind '%v'", data)
	}
	return nil
}

func validSymbol(name string) bool {
	return name != "" && strings.IndexFunc(name, func(char rune) bool {
		return (char < 'A' || char > 'Z') && (char < '0' || char > '9')
	}) < 0
}

func title(name string) string {
	for _, currency := range currencies {
		if base, ok := strings.CutSuffix(name, currency); ok && base != "" {
			return base + "/" + currency
		}
	}
	return name
}

func folder(period string, data quote.Data, symbol string) string {
	kind := "trades"
	if data == quote.DataCandles {
		kind = "klines"
	}
	if result := fmt.Sprintf("%v/%v/%v/", Root, period, kind); symbol == "" {
		return result
	} else if data == quote.DataCandles {
		return result + symbol + "/" + Interval + "/"
	} else {
		return result + symbol + "/"
	}
}

func stem(data quote.Data, symbol string) string {
	if data == quote.DataCandles {
		return symbol + "-" + Interval + "-"
	}
	return symbol + "-trades-"
}

func parseDate(key, prefix, layout string) (time.Time, bool) {
	if text, ok := strings.CutPrefix(key, prefix); !ok {
		return time.Time{}, false
	} else if text, ok = strings.CutSuffix(text, ".zip"); !ok || len(text) != len(layout) {
		return time.Time{}, false
	} else if result, err := time.Parse(layout, text); err != nil {
		return time.Time{}, false
	} else {
		return result, true
	}
}

func makeArchive(data quote.Data, symbol string, moment time.Time,
	page string) download.Archive {
	year, month := moment.Year(), int(moment.Month())
	from, to := download.UTCPeriod(year, month)
	return download.Archive{Symbol: symbol, Data: data, Year: year, Month: month,
		Name: stem(data, symbol) + from.Format(MonthLayout) + ".zip", Page: page, From: from,
		To: to}
}

func (self *Source) Info() download.Info {
	return download.Info{ID: ID, Title: "Binance", Website: URL, ProviderID: ID,
		Data: []quote.Data{quote.DataTicks, quote.DataCandles}, Timeframe: "m1",
		About: "Free public data of the largest crypto exchange: every trade and one-minute " +
			"klines of the spot symbols since 2017 in monthly archives; the running month is " +
			"packed from the files of its days."}
}

func (self *Source) Period(year, month int) (time.Time, time.Time) {
	return download.UTCPeriod(year, month)
}

func (self *Source) Symbols(ctx context.Context, data quote.Data) ([]download.Symbol, error) {
	result, err := self.internalSymbols(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed: %w", err)
	}
	return result, nil
}

// NOTE: The symbols are read once for each kind of data: the list takes several pages of the
// bucket. A new symbol has daily files only, so both folders are read.
func (self *Source) internalSymbols(ctx context.Context,
	data quote.Data) ([]download.Symbol, error) {
	if err := checkData(data); err != nil {
		return nil, err
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if result, ok := self.symbols[data]; ok {
		return result, nil
	}
	var names []string
	for _, period := range [2]string{Monthly, Daily} {
		root := folder(period, data, "")
		if listed, err := self.list(ctx, root, ""); err != nil {
			return nil, fmt.Errorf("failed to list folder '%v': %w", root, err)
		} else {
			for _, prefix := range listed.Prefixes {
				if name := strings.TrimSuffix(strings.TrimPrefix(prefix, root), "/"); validSymbol(
					name) {
					names = append(names, name)
				}
			}
		}
	}
	slices.Sort(names)
	if names = slices.Compact(names); len(names) == 0 {
		return nil, errors.New("site lists no symbols")
	}
	result := make([]download.Symbol, len(names))
	for index, name := range names {
		result[index] = download.Symbol{Name: name, Title: title(name)}
	}
	self.symbols[data] = result
	return result, nil
}

func (self *Source) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	result, err := self.internalArchives(ctx, data, symbol, need)
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

// NOTE: The daily files are listed only after the last month with a file of its own, so the list
// takes one or two pages of the bucket.
func (self *Source) internalArchives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	if err := checkData(data); err != nil {
		return nil, err
	} else if !validSymbol(symbol) {
		return nil, fmt.Errorf("unexpected symbol '%v'", symbol)
	}
	monthly, daily, name := folder(Monthly, data, symbol), folder(Daily, data, symbol),
		stem(data, symbol)
	listed, err := self.list(ctx, monthly+name, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list folder '%v': %w", monthly, err)
	}
	var result []download.Archive
	found, next, marker := false, time.Time{}, ""
	for _, item := range listed.Contents {
		if moment, ok := parseDate(item.Key, monthly+name, MonthLayout); !ok {
			continue
		} else if found, next = true, moment.AddDate(0, 1, 0); need(moment.Year()) {
			result = append(result, makeArchive(data, symbol, moment, self.files+"/"+item.Key))
		}
	}
	if found {
		marker = daily + name + next.Format(MonthLayout)
	}
	if listed, err = self.list(ctx, daily+name, marker); err != nil {
		return nil, fmt.Errorf("failed to list folder '%v': %w", daily, err)
	}
	for _, item := range listed.Contents {
		if moment, ok := parseDate(item.Key, daily+name, DayLayout); !ok || moment.Before(next) {
			continue
		} else if found, next = true, time.Date(moment.Year(), moment.Month(), 1, 0, 0, 0, 0,
			time.UTC).AddDate(0, 1, 0); need(moment.Year()) {
			result = append(result, makeArchive(data, symbol, moment, self.files+"/"+daily))
		}
	}
	if !found {
		return nil, fmt.Errorf("symbol '%v' is not listed", symbol)
	}
	return result, nil
}

func (self *Source) Fetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	if err := self.internalFetch(ctx, archive, target, progress); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

func (self *Source) internalFetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	if !strings.HasSuffix(archive.Page, "/") {
		_, err := self.get(ctx, archive.Page, target, progress)
		return err
	}
	return self.join(ctx, archive, target, progress)
}

// NOTE: The file of a day is a zip archive of its own: it waits in a temporary file, and its
// entries go into the archive of the month as they are, without unpacking. The sizes the bucket
// lists give the size of the whole archive.
func (self *Source) join(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	folder, ok := strings.CutPrefix(archive.Page, self.files+"/")
	if !ok {
		return fmt.Errorf("unexpected page '%v'", archive.Page)
	}
	prefix := folder + stem(archive.Data, archive.Symbol) + archive.From.Format(MonthLayout) + "-"
	listed, err := self.list(ctx, prefix, "")
	if err != nil {
		return fmt.Errorf("failed to list folder '%v': %w", folder, err)
	}
	days := slices.DeleteFunc(listed.Contents, func(item listItem) bool {
		return !strings.HasSuffix(item.Key, ".zip")
	})
	if len(days) == 0 {
		return download.ErrNoArchive
	}
	size, received := int64(0), int64(0)
	for _, day := range days {
		size += day.Size
	}
	writer := zip.NewWriter(target)
	for _, day := range days {
		if count, err := self.copyDay(ctx, writer, day.Key, func(done, total int64) {
			progress(received+done, max(size, received+total))
		}); err != nil {
			return fmt.Errorf("failed to pack day '%v': %w", path.Base(day.Key), err)
		} else {
			received += count
		}
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("failed to close archive: %w", err)
	}
	return nil
}

func (self *Source) copyDay(ctx context.Context, writer *zip.Writer, key string,
	progress download.ProgressFunc) (int64, error) {
	file, err := os.CreateTemp("", TempPattern)
	if err != nil {
		return 0, fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()
	received, err := self.get(ctx, self.files+"/"+key, file, progress)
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

// NOTE: The bucket gives at most a thousand names a page; the next page starts after the last
// name of the page.
func (self *Source) list(ctx context.Context, prefix, marker string) (listing, error) {
	var result listing
	for range MaxPages {
		query := url.Values{"prefix": {prefix}, "delimiter": {"/"}}
		if marker != "" {
			query.Set("marker", marker)
		}
		page, err := self.page(ctx, self.bucket+"?"+query.Encode())
		if err != nil {
			return listing{}, err
		}
		result.Contents = append(result.Contents, page.Contents...)
		result.Prefixes = append(result.Prefixes, page.Prefixes...)
		if next := page.next(); !page.Truncated {
			return result, nil
		} else if next <= marker {
			return listing{}, errors.New("listing of the bucket does not move on")
		} else {
			marker = next
		}
	}
	return listing{}, fmt.Errorf("listing of the bucket is longer than (%v) pages", MaxPages)
}

func (self *Source) page(ctx context.Context, address string) (listing, error) {
	response, err := self.request(ctx, address)
	if err != nil {
		return listing{}, err
	}
	defer func() { _ = response.Body.Close() }()
	var result listing
	if response.StatusCode != http.StatusOK {
		return listing{}, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	} else if err = xml.NewDecoder(io.LimitReader(response.Body, MaxListSize)).Decode(
		&result); err != nil {
		return listing{}, fmt.Errorf("failed to decode listing '%v': %w", address, err)
	}
	return result, nil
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

func (self listing) next() string {
	result := self.Next
	if count := len(self.Contents); count != 0 {
		result = max(result, self.Contents[count-1].Key)
	}
	if count := len(self.Prefixes); count != 0 {
		result = max(result, self.Prefixes[count-1])
	}
	return result
}
