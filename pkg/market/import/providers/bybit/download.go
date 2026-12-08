package bybit

import (
	"archive/zip"
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The site keeps the trades of every derivatives symbol in one gzipped CSV file a day, in
// folders that list their files as HTML pages. The days of a month are packed here into one zip
// archive, so the import and the marks of the database treat it like any other archive; the page
// of an archive is the folder of its symbol.
type Source struct {
	client  *http.Client
	base    string
	workers int
}

// NOTE: A day waits in a temporary file until the archive takes it in its turn.
type part struct {
	name string
	path string
	size int64
	err  error
}

// NOTE: A temporary file ends with the suffix of a cut download, so the next download job removes
// it if a crash left it in the folder of the downloads.
const (
	ID          = "bybit"
	URL         = "https://public.bybit.com"
	Trading     = "https://public.bybit.com/trading"
	Workers     = 8
	Connections = 16
	Timeout     = time.Hour
	DayLayout   = "2006-01-02"
	FileSuffix  = ".csv.gz"
	TempPattern = "bybit-*.part"
	MaxListSize = 16 << 20
)

var (
	_ download.Source      = &Source{}
	_ download.PartsSource = &Source{}
)

var linkPattern = regexp.MustCompile(`href="([^"]+)"`)

// NOTE: The title of a symbol splits off the first of these quote currencies its name ends with.
var currencies = []string{"USDT", "USDC", "USD"}

// NOTE: HTTP/2 puts all workers on one connection, and through a proxy one connection is slow:
// with HTTP/1.1 every worker gets a connection of its own. A clone of the default transport
// offers HTTP/2 in its TLS settings, and the site would answer in it, so they start anew.
func NewClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	transport.Protocols, transport.MaxIdleConnsPerHost = protocols, Connections
	transport.TLSClientConfig, transport.TLSNextProto = nil, nil
	return &http.Client{Timeout: Timeout, Transport: transport}
}

func NewSource(client *http.Client, base string, workers int) *Source {
	return &Source{client: client, base: strings.TrimRight(base, "/"), workers: max(workers, 1)}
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

func parseDay(name, symbol string) (time.Time, bool) {
	if text, ok := strings.CutPrefix(name, symbol); !ok {
		return time.Time{}, false
	} else if text, ok = strings.CutSuffix(text, FileSuffix); !ok || len(text) != len(DayLayout) {
		return time.Time{}, false
	} else if result, err := time.Parse(DayLayout, text); err != nil {
		return time.Time{}, false
	} else {
		return result, true
	}
}

func dayName(symbol string, day time.Time) string {
	return symbol + day.Format(DayLayout) + FileSuffix
}

func tempFolder(target io.Writer) string {
	if file, ok := target.(*os.File); ok {
		return filepath.Dir(file.Name())
	}
	return ""
}

func pack(writer *zip.Writer, part part, made time.Time) error {
	file, err := os.Open(part.path)
	if err != nil {
		return fmt.Errorf("failed to open temporary file: %w", err)
	}
	defer func() { _ = file.Close() }()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to open gzip data: %w", err)
	}
	name := strings.TrimSuffix(part.name, ".gz")
	if entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate,
		Modified: made}); err != nil {
		return fmt.Errorf("failed to create entry '%v': %w", name, err)
	} else if _, err = io.Copy(entry, reader); err != nil {
		return fmt.Errorf("failed to unpack gzip data: %w", err)
	}
	return nil
}

func (self *Source) Info() download.Info {
	return download.Info{ID: ID, Title: "Bybit", Website: URL, ProviderID: ID,
		Data: []quote.Data{quote.DataTicks}, Timeframe: "m1",
		About: "Free trades of the crypto derivatives of the exchange since 2019. The site " +
			"keeps one file a day; a month of them is packed into one archive."}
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

func (self *Source) internalSymbols(ctx context.Context,
	data quote.Data) ([]download.Symbol, error) {
	if data != quote.DataTicks {
		return nil, fmt.Errorf("unexpected data kind '%v'", data)
	}
	links, err := self.links(ctx, self.base+"/")
	if err != nil {
		return nil, fmt.Errorf("failed to list symbols: %w", err)
	}
	var result []download.Symbol
	for _, link := range links {
		if name, ok := strings.CutSuffix(link, "/"); ok && validSymbol(name) {
			result = append(result, download.Symbol{Name: name, Title: title(name)})
		}
	}
	if len(result) == 0 {
		return nil, errors.New("site lists no symbols")
	}
	slices.SortFunc(result, func(first, second download.Symbol) int {
		return strings.Compare(first.Name, second.Name)
	})
	return slices.CompactFunc(result, func(first, second download.Symbol) bool {
		return first.Name == second.Name
	}), nil
}

func (self *Source) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	result, err := self.internalArchives(ctx, data, symbol, need)
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

func (self *Source) internalArchives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	days, err := self.days(ctx, data, symbol)
	if err != nil {
		return nil, err
	}
	var result []download.Archive
	for _, day := range days {
		year, month := day.Year(), int(day.Month())
		if count := len(result); count != 0 && result[count-1].Year == year &&
			result[count-1].Month == month || !need(year) {
			continue
		}
		from, to := download.UTCPeriod(year, month)
		result = append(result, download.Archive{Symbol: symbol, Data: data, Year: year,
			Month: month, Name: fmt.Sprintf("Bybit_%v_%v.zip", symbol, from.Format("2006_01")),
			Page: self.folder(symbol), From: from, To: to})
	}
	return result, nil
}

func (self *Source) Fetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	return self.FetchParts(ctx, archive, target, progress, self.workers)
}

func (self *Source) FetchParts(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc, workers int) error {
	if err := self.internalFetch(ctx, archive, target, progress, max(workers, 1),
		time.Now().UTC()); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

// NOTE: The days of a month are fetched by several workers at once into temporary files next to
// the archive and packed in their order; a worker runs at most twice the number of workers ahead
// of the packing. The size of the archive is not known before, so the progress reports an
// estimate of it. The entries carry the time of the fetch, or the end of the month while its last
// day is missing, so the archive is complete only when the site had the whole month.
func (self *Source) internalFetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc, workers int, now time.Time) error {
	days, err := self.days(ctx, archive.Data, archive.Symbol)
	if err != nil {
		return err
	}
	days = slices.DeleteFunc(days, func(day time.Time) bool {
		return day.Before(archive.From) || !day.Before(archive.To)
	})
	if len(days) == 0 {
		return download.ErrNoArchive
	}
	made := now
	if last := days[len(days)-1]; last.AddDate(0, 0, 1).Before(archive.To) &&
		archive.To.Before(now) {
		made = archive.To
	}
	folder := tempFolder(target)
	results := make([]chan part, len(days))
	for index := range results {
		results[index] = make(chan part, 1)
	}
	ahead, next := make(chan struct{}, 2*workers), atomic.Int64{}
	ctx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	defer func() {
		cancel()
		group.Wait()
		for _, result := range results {
			select {
			case part := <-result:
				part.remove()
			default:
			}
		}
	}()
	for range workers {
		group.Go(func() {
			for {
				select {
				case ahead <- struct{}{}:
				case <-ctx.Done():
					return
				}
				index := int(next.Add(1) - 1)
				if index >= len(days) {
					return
				}
				results[index] <- self.fetchDay(ctx, archive.Symbol, days[index], folder)
			}
		})
	}
	writer := zip.NewWriter(target)
	writer.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, flate.BestSpeed)
	})
	received := int64(0)
	for index, result := range results {
		var part part
		select {
		case part = <-result:
		case <-ctx.Done():
			return ctx.Err()
		}
		<-ahead
		if err = part.err; err == nil {
			err = pack(writer, part, made)
		}
		if part.remove(); err != nil {
			return fmt.Errorf("failed to pack day '%v': %w", part.name, err)
		}
		received += part.size
		progress(received, received*int64(len(days))/int64(index+1))
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("failed to close archive: %w", err)
	}
	return nil
}

func (self *Source) folder(symbol string) string {
	return self.base + "/" + symbol + "/"
}

// NOTE: The days of a symbol come from its folder in the order of their dates.
func (self *Source) days(ctx context.Context, data quote.Data, symbol string) ([]time.Time,
	error) {
	if data != quote.DataTicks {
		return nil, fmt.Errorf("unexpected data kind '%v'", data)
	} else if !validSymbol(symbol) {
		return nil, fmt.Errorf("unexpected symbol '%v'", symbol)
	}
	links, err := self.links(ctx, self.folder(symbol))
	if err != nil {
		return nil, fmt.Errorf("failed to list folder of '%v': %w", symbol, err)
	}
	var result []time.Time
	for _, link := range links {
		if day, ok := parseDay(link, symbol); ok {
			result = append(result, day)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("symbol '%v' is not listed", symbol)
	}
	slices.SortFunc(result, time.Time.Compare)
	return slices.Compact(result), nil
}

func (self *Source) fetchDay(ctx context.Context, symbol string, day time.Time,
	folder string) part {
	result := part{name: dayName(symbol, day)}
	file, err := os.CreateTemp(folder, TempPattern)
	if err != nil {
		result.err = fmt.Errorf("failed to create temporary file: %w", err)
		return result
	}
	result.path = file.Name()
	result.size, result.err = self.get(ctx, self.folder(symbol)+result.name, file)
	if err = file.Close(); result.err == nil && err != nil {
		result.err = fmt.Errorf("failed to close temporary file: %w", err)
	}
	return result
}

func (self *Source) get(ctx context.Context, address string, target io.Writer) (int64, error) {
	response, err := self.request(ctx, address)
	if err != nil {
		return 0, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return 0, errors.New("site has no file it lists")
	} else if response.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	}
	received, err := io.Copy(target, response.Body)
	if err != nil {
		return received, fmt.Errorf("failed to receive '%v' after %v bytes: %w", address, received,
			err)
	} else if received == 0 {
		return 0, errors.New("site sent an empty file")
	} else if response.ContentLength > 0 && received != response.ContentLength {
		return received, fmt.Errorf("received (%v) bytes of (%v)", received,
			response.ContentLength)
	}
	return received, nil
}

// NOTE: A folder that does not exist lists nothing. A link keeps only its last name, with the
// slash of a folder.
func (self *Source) links(ctx context.Context, address string) ([]string, error) {
	response, err := self.request(ctx, address)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return nil, nil
	} else if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status '%v' of '%v'", response.Status, address)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxListSize))
	if err != nil {
		return nil, fmt.Errorf("failed to read '%v': %w", address, err)
	}
	var result []string
	for _, match := range linkPattern.FindAllSubmatch(data, -1) {
		if link, err := url.PathUnescape(string(match[1])); err != nil || link == "../" {
			continue
		} else if name := path.Base(strings.TrimSuffix(link, "/")); strings.HasSuffix(link, "/") {
			result = append(result, name+"/")
		} else {
			result = append(result, name)
		}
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

func (self part) remove() {
	if self.path != "" {
		_ = os.Remove(self.path)
	}
}
