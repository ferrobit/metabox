package download

import (
	"bytes"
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

	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The site lists every month of a year, also those it has no quotes for: the form of such
// a month comes without a token.
var ErrNoArchive = errors.New("site has no archive of the period")

// NOTE: The site is a chain of pages: the list of symbols, the years of a symbol, the months of a
// year and the page of one archive. That last page holds a form with a token; posting the form
// to 'get.php' with the page as the referer returns the zip file. Tick archives are monthly.
// Bar archives are yearly, the running year is also listed by months.
type HistData struct {
	client *http.Client
	base   string
	pause  time.Duration
	mutex  sync.Mutex
	last   time.Time
}

type histDataBuffer struct {
	target   io.Writer
	progress ProgressFunc
	head     []byte
	received int64
	size     int64
}

const (
	HistDataID       = "histdata"
	HistDataURL      = "https://www.histdata.com"
	HistDataPause    = 400 * time.Millisecond
	HistDataTimeout  = 30 * time.Minute
	HistDataTimezone = -5 * 60 * 60
	HistDataPages    = "/download-free-forex-historical-data/?/ascii/"
	HistDataGet      = "/get.php"
	HistDataTicks    = "tick-data-quotes"
	HistDataBars     = "1-minute-bar-quotes"
	HistDataAgent    = "Mozilla/5.0 (compatible; metabox)"
	MaxPageSize      = 4 << 20
	ZipMagic         = "PK\x03\x04"
)

var (
	_ Source    = &HistData{}
	_ io.Writer = &histDataBuffer{}
)

var (
	histDataSymbol = regexp.MustCompile(`quotes/([A-Za-z0-9]+)"[^>]*>\s*<strong>([^<]*)</strong>` +
		`\s*</a>\s*(?:<br\s*/?>)?\s*(?:\(([^)<]*)\))?`)
	histDataLink  = regexp.MustCompile(`quotes/([A-Za-z0-9]+)/(\d{4})(?:/(\d{1,2}))?"`)
	histDataForm  = regexp.MustCompile(`(?s)<form[^>]*id="file_down"[^>]*>(.*?)</form>`)
	histDataInput = regexp.MustCompile(`<input[^>]*name="([^"]*)"[^>]*value="([^"]*)"`)
)

func NewHistData(client *http.Client, base string, pause time.Duration) *HistData {
	return &HistData{client: client, base: strings.TrimRight(base, "/"), pause: pause}
}

func histDataSection(data quote.Data) (string, string, error) {
	switch data {
	case quote.DataTicks:
		return HistDataTicks, "T", nil
	case quote.DataCandles:
		return HistDataBars, "M1", nil
	}
	return "", "", fmt.Errorf("unexpected data kind '%v'", data)
}

func (self *HistData) Info() Info {
	return Info{ID: HistDataID, Title: "HistData.com", Website: HistDataURL,
		ProviderID: HistDataID, Data: []quote.Data{quote.DataTicks, quote.DataCandles},
		Timeframe: "m1", About: "Free FX, metals and index quotes since 2000: ticks in monthly " +
			"archives, one-minute bars in yearly ones."}
}

func (self *HistData) Symbols(ctx context.Context, data quote.Data) ([]Symbol, error) {
	section, _, err := histDataSection(data)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed: %w", err)
	}
	page, err := self.page(ctx, self.base+HistDataPages+section)
	if err != nil {
		return nil, fmt.Errorf("download.Symbols failed to read the list of symbols: %w", err)
	}
	var result []Symbol
	for _, match := range histDataSymbol.FindAllStringSubmatch(page, -1) {
		name := strings.ToUpper(match[1])
		if !slices.ContainsFunc(result, func(item Symbol) bool { return item.Name == name }) {
			result = append(result, Symbol{Name: name, Title: strings.TrimSpace(match[2]),
				Since: strings.TrimSpace(match[3])})
		}
	}
	if len(result) == 0 {
		return nil, errors.New("download.Symbols failed: page lists no symbols")
	}
	slices.SortFunc(result, func(first, second Symbol) int {
		return strings.Compare(first.Name, second.Name)
	})
	return result, nil
}

func (self *HistData) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]Archive, error) {
	result, err := self.internalArchives(ctx, data, symbol, need)
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

func (self *HistData) internalArchives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]Archive, error) {
	section, _, err := histDataSection(data)
	if err != nil {
		return nil, err
	}
	root := self.base + HistDataPages + section + "/" + strings.ToLower(symbol)
	page, err := self.page(ctx, root)
	if err != nil {
		return nil, fmt.Errorf("failed to read the list of years: %w", err)
	}
	years, months := histDataPeriods(page, symbol)
	if len(years) == 0 && len(months) == 0 {
		return nil, errors.New("page lists no years")
	}
	var result []Archive
	for _, year := range years {
		if len(months[year]) != 0 || !need(year) {
			continue
		}
		address := root + "/" + strconv.Itoa(year)
		if page, err = self.page(ctx, address); err != nil {
			return nil, fmt.Errorf("failed to read the list of months of (%v): %w", year, err)
		} else if histDataForm.MatchString(page) {
			result = append(result, makeHistDataArchive(data, symbol, year, 0, address))
		} else {
			_, listed := histDataPeriods(page, symbol)
			months[year] = listed[year]
		}
	}
	for year, listed := range months {
		for _, month := range listed {
			if need(year) {
				result = append(result, makeHistDataArchive(data, symbol, year, month,
					root+"/"+strconv.Itoa(year)+"/"+strconv.Itoa(month)))
			}
		}
	}
	slices.SortFunc(result, func(first, second Archive) int {
		return first.From.Compare(second.From)
	})
	return result, nil
}

func histDataPeriods(page, symbol string) ([]int, map[int][]int) {
	var years []int
	months := make(map[int][]int)
	for _, match := range histDataLink.FindAllStringSubmatch(page, -1) {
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

func histDataPeriod(year, month int) (time.Time, time.Time) {
	zone := time.FixedZone("EST", HistDataTimezone)
	if month == 0 {
		result := time.Date(year, time.January, 1, 0, 0, 0, 0, zone)
		return result, result.AddDate(1, 0, 0)
	}
	result := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, zone)
	return result, result.AddDate(0, 1, 0)
}

func makeHistDataArchive(data quote.Data, symbol string, year, month int, page string) Archive {
	_, timeframe, _ := histDataSection(data)
	result := Archive{Symbol: strings.ToUpper(symbol), Data: data, Year: year, Month: month,
		Page: page}
	result.From, result.To = histDataPeriod(year, month)
	result.Name = fmt.Sprintf("HISTDATA_COM_ASCII_%v_%v_%04d.zip", result.Symbol, timeframe, year)
	if month != 0 {
		result.Name = fmt.Sprintf("HISTDATA_COM_ASCII_%v_%v_%04d%02d.zip", result.Symbol,
			timeframe, year, month)
	}
	return result
}

func (self *HistData) Period(year, month int) (time.Time, time.Time) {
	return histDataPeriod(year, month)
}

func (self *HistData) Fetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc) error {
	if err := self.internalFetch(ctx, archive, target, progress); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

func (self *HistData) internalFetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc) error {
	page, err := self.page(ctx, archive.Page)
	if err != nil {
		return fmt.Errorf("failed to read the page of the archive: %w", err)
	}
	form := histDataForm.FindStringSubmatch(page)
	if form == nil {
		return errors.New("page has no download form")
	}
	values := url.Values{}
	for _, match := range histDataInput.FindAllStringSubmatch(form[1], -1) {
		values.Set(match[1], match[2])
	}
	if values.Get("tk") == "" {
		return ErrNoArchive
	}
	request, err := self.request(ctx, http.MethodPost, self.base+HistDataGet,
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
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status '%v'", response.Status)
	}
	buffer := &histDataBuffer{target: target, progress: progress, size: response.ContentLength}
	if _, err = io.Copy(buffer, response.Body); err != nil {
		return fmt.Errorf("failed to receive the archive after %v bytes: %w", buffer.received, err)
	} else if buffer.received == 0 {
		return errors.New("site sent an empty file")
	} else if response.ContentLength > 0 && buffer.received != response.ContentLength {
		return fmt.Errorf("received (%v) bytes of (%v)", buffer.received, response.ContentLength)
	}
	return nil
}

func (self *HistData) page(ctx context.Context, address string) (string, error) {
	request, err := self.request(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := self.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("failed to request page '%v': %w", address, err)
	}
	defer response.Body.Close()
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
func (self *HistData) request(ctx context.Context, method, address string,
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
	request.Header.Set("User-Agent", HistDataAgent)
	request.Header.Set("Accept-Encoding", "identity")
	return request, nil
}

// NOTE: An error page comes with status 200 too, so the first bytes must be those of a zip file.
func (self *histDataBuffer) Write(data []byte) (int, error) {
	if len(self.head) < len(ZipMagic) {
		self.head = append(self.head, data[:min(len(data), len(ZipMagic)-len(self.head))]...)
		if !bytes.HasPrefix([]byte(ZipMagic), self.head) {
			return 0, errors.New("site sent no zip archive")
		}
	}
	count, err := self.target.Write(data)
	self.received += int64(count)
	self.progress(self.received, self.size)
	return count, err
}
