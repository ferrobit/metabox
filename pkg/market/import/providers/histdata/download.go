package histdata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The site is a chain of pages: the list of symbols, the years of a symbol, the months of a
// year and the page of one archive. That last page holds a form with a token; posting the form
// to 'get.php' with the page as the referer returns the zip file. Tick archives are monthly.
// Bar archives are yearly, the running year is also listed by months.
type Source struct {
	client *http.Client
	base   string
	pause  time.Duration
	mutex  sync.Mutex
	last   time.Time
}

const (
	ID          = "histdata"
	URL         = "https://www.histdata.com"
	Pause       = 400 * time.Millisecond
	Timeout     = 30 * time.Minute
	Pages       = "/download-free-forex-historical-data/?/ascii/"
	GetPage     = "/get.php"
	Ticks       = "tick-data-quotes"
	Bars        = "1-minute-bar-quotes"
	MaxPageSize = 4 << 20
)

var _ download.Source = &Source{}
var _ download.StreamSource = &Source{}

var (
	symbolPattern = regexp.MustCompile(`quotes/([A-Za-z0-9]+)"[^>]*>\s*<strong>([^<]*)</strong>` +
		`\s*</a>\s*(?:<br\s*/?>)?\s*(?:\(([^)<]*)\))?`)
	linkPattern  = regexp.MustCompile(`quotes/([A-Za-z0-9]+)/(\d{4})(?:/(\d{1,2}))?"`)
	formPattern  = regexp.MustCompile(`(?s)<form[^>]*id="file_down"[^>]*>(.*?)</form>`)
	inputPattern = regexp.MustCompile(`<input[^>]*name="([^"]*)"[^>]*value="([^"]*)"`)
)

func NewSource(client *http.Client, base string, pause time.Duration) *Source {
	return &Source{client: client, base: strings.TrimRight(base, "/"), pause: pause}
}

func section(data quote.Data) (string, string, error) {
	switch data {
	case quote.DataTicks:
		return Ticks, "T", nil
	case quote.DataCandles:
		return Bars, "M1", nil
	}
	return "", "", fmt.Errorf("unexpected data kind '%v'", data)
}

func (self *Source) Info() download.Info {
	return download.Info{ID: ID, Title: "HistData.com", Website: URL,
		ProviderID: ID, Data: []quote.Data{quote.DataTicks, quote.DataCandles},
		Timeframe: "m1", About: "Free FX, metals and index quotes since 2000: ticks in monthly " +
			"archives, one-minute bars in yearly ones."}
}

func (self *Source) Symbols(ctx context.Context, data quote.Data) ([]download.Symbol, error) {
	section, _, err := section(data)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed: %w", err)
	}
	page, err := self.page(ctx, self.base+Pages+section)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed to read the list of symbols: %w", err)
	}
	var result []download.Symbol
	for _, match := range symbolPattern.FindAllStringSubmatch(page, -1) {
		name := strings.ToUpper(match[1])
		if !slices.ContainsFunc(result, func(item download.Symbol) bool { return item.Name == name }) {
			result = append(result, download.Symbol{Name: name, Title: strings.TrimSpace(match[2]),
				Since: strings.TrimSpace(match[3])})
		}
	}
	if len(result) == 0 {
		return nil, errors.New("download.Symbols failed: page lists no symbols")
	}
	slices.SortFunc(result, func(first, second download.Symbol) int {
		return strings.Compare(first.Name, second.Name)
	})
	return result, nil
}

func (self *Source) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	var result []download.Archive
	if err := self.internalStream(ctx, data, symbol, need, func(archive download.Archive) error {
		result = append(result, archive)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

func (self *Source) Stream(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool, found download.FoundFunc) error {
	if err := self.internalStream(ctx, data, symbol, need, found); err != nil {
		return fmt.Errorf("download.Stream failed for '%v': %w", symbol, err)
	}
	return nil
}

// NOTE: The years go from the oldest one, so the archives come in the order of their dates, each
// one as soon as the page of its year is read.
func (self *Source) internalStream(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool, found download.FoundFunc) error {
	section, _, err := section(data)
	if err != nil {
		return err
	}
	root := self.base + Pages + section + "/" + strings.ToLower(symbol)
	page, err := self.page(ctx, root)
	if err != nil {
		return fmt.Errorf("failed to read the list of years: %w", err)
	}
	years, months := periods(page, symbol)
	if len(years) == 0 && len(months) == 0 {
		return errors.New("page lists no years")
	}
	for year := range months {
		if !slices.Contains(years, year) {
			years = append(years, year)
		}
	}
	slices.Sort(years)
	for _, year := range years {
		if !need(year) {
			continue
		} else if err = self.year(ctx, data, symbol, root, year, months[year], found); err != nil {
			return err
		}
	}
	return nil
}

// NOTE: A year that the page of the symbol lists with its months needs no page of its own. The
// page of a year holds either the form of the archive of the whole year or the links of its
// months.
func (self *Source) year(ctx context.Context, data quote.Data, symbol, root string, year int,
	months []int, found download.FoundFunc) error {
	address := root + "/" + strconv.Itoa(year)
	if len(months) != 0 {
		months = slices.Sorted(slices.Values(months))
	} else if page, err := self.page(ctx, address); err != nil {
		return fmt.Errorf("failed to read the list of months of (%v): %w", year, err)
	} else if formPattern.MatchString(page) {
		return found(makeArchive(data, symbol, year, 0, address))
	} else {
		_, listed := periods(page, symbol)
		months = slices.Sorted(slices.Values(listed[year]))
	}
	for _, month := range months {
		if err := found(makeArchive(data, symbol, year, month,
			address+"/"+strconv.Itoa(month))); err != nil {
			return err
		}
	}
	return nil
}

func periods(page, symbol string) ([]int, map[int][]int) {
	var years []int
	months := make(map[int][]int)
	for _, match := range linkPattern.FindAllStringSubmatch(page, -1) {
		year, _ := strconv.Atoi(match[2])
		if !strings.EqualFold(match[1], symbol) {
			continue
		} else if month, _ := strconv.Atoi(match[3]); month >= 1 && month <= 12 {
			if !slices.Contains(months[year], month) {
				months[year] = append(months[year], month)
			}
		} else if match[3] == "" && !slices.Contains(years, year) {
			years = append(years, year)
		}
	}
	return years, months
}

func period(year, month int) (time.Time, time.Time) {
	zone := time.FixedZone("EST", Offset)
	if month == 0 {
		result := time.Date(year, time.January, 1, 0, 0, 0, 0, zone)
		return result, result.AddDate(1, 0, 0)
	}
	result := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, zone)
	return result, result.AddDate(0, 1, 0)
}

func makeArchive(data quote.Data, symbol string, year, month int, page string) download.Archive {
	_, timeframe, _ := section(data)
	result := download.Archive{Symbol: strings.ToUpper(symbol), Data: data, Year: year, Month: month,
		Page: page}
	result.From, result.To = period(year, month)
	result.Name = fmt.Sprintf("HISTDATA_COM_ASCII_%v_%v_%04d.zip", result.Symbol, timeframe, year)
	if month != 0 {
		result.Name = fmt.Sprintf("HISTDATA_COM_ASCII_%v_%v_%04d%02d.zip", result.Symbol,
			timeframe, year, month)
	}
	return result
}

func (self *Source) Period(year, month int) (time.Time, time.Time) {
	return period(year, month)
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
	page, err := self.page(ctx, archive.Page)
	if err != nil {
		return fmt.Errorf("failed to read the page of the archive: %w", err)
	}
	form := formPattern.FindStringSubmatch(page)
	if form == nil {
		return errors.New("page has no download form")
	}
	values := url.Values{}
	for _, match := range inputPattern.FindAllStringSubmatch(form[1], -1) {
		values.Set(match[1], match[2])
	}
	if values.Get("tk") == "" {
		return download.ErrNoArchive
	}
	request, err := self.request(ctx, http.MethodPost, self.base+GetPage,
		strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Referer", archive.Page)
	response, err := self.client.Do(request)
	if err != nil {
		return fmt.Errorf("failed to request the archive: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status '%v'", response.Status)
	}
	buffer := &download.Buffer{Target: target, Progress: progress, Size: response.ContentLength}
	if _, err = io.Copy(buffer, response.Body); err != nil {
		return fmt.Errorf("failed to receive the archive after %v bytes: %w", buffer.Received, err)
	} else if buffer.Received == 0 {
		return errors.New("site sent an empty file")
	} else if response.ContentLength > 0 && buffer.Received != response.ContentLength {
		return fmt.Errorf("received (%v) bytes of (%v)", buffer.Received, response.ContentLength)
	}
	return nil
}

func (self *Source) page(ctx context.Context, address string) (string, error) {
	request, err := self.request(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := self.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("failed to request page '%v': %w", address, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status '%v' of page '%v'", response.Status, address)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxPageSize))
	if err != nil {
		return "", fmt.Errorf("failed to read page '%v': %w", address, err)
	}
	return string(data), nil
}

// NOTE: The requests go one by one with a pause between them: the site is free and slow.
func (self *Source) request(ctx context.Context, method, address string,
	body io.Reader) (*http.Request, error) {
	self.mutex.Lock()
	wait := self.pause - time.Since(self.last)
	self.last = time.Now().Add(max(wait, 0))
	self.mutex.Unlock()
	if wait > 0 {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("failed to wait for the request: %w", ctx.Err())
		case <-time.After(wait):
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, fmt.Errorf("failed to build request '%v': %w", address, err)
	}
	request.Header.Set("User-Agent", download.Agent)
	request.Header.Set("Accept-Encoding", "identity")
	return request, nil
}
