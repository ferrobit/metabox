package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: The archive keeps one zip file per symbol and month at a fixed path, the running month
// is updated every day. The page that lists the symbols does not answer programs, so the source
// knows the regular FX pairs itself; a month without a file is a period without an archive.
type Exness struct {
	client *http.Client
	base   string
}

const (
	ExnessID      = "exness"
	ExnessURL     = "https://www.exness.com/tick-history/"
	ExnessTicks   = "https://ticks.ex2archive.com/ticks"
	ExnessYear    = 2015
	ExnessMonth   = 8
	ExnessTimeout = 30 * time.Minute
)

var _ Source = &Exness{}

var exnessSymbols = []string{"AUDCAD", "AUDCHF", "AUDJPY", "AUDNZD", "AUDUSD", "CADCHF", "CADJPY",
	"CHFJPY", "EURAUD", "EURCAD", "EURCHF", "EURGBP", "EURJPY", "EURNZD", "EURUSD", "GBPAUD",
	"GBPCAD", "GBPCHF", "GBPJPY", "GBPNZD", "GBPUSD", "NZDCAD", "NZDCHF", "NZDJPY", "NZDUSD",
	"USDCAD", "USDCHF", "USDJPY"}

func NewExness(client *http.Client, base string) *Exness {
	return &Exness{client: client, base: strings.TrimRight(base, "/")}
}

func (self *Exness) Info() Info {
	return Info{ID: ExnessID, Title: "Exness", Website: ExnessURL, ProviderID: ExnessID,
		Data: []quote.Data{quote.DataTicks}, Timeframe: "m1", About: "Free bid and ask ticks " +
			"of the broker since August 2015 in monthly archives: the 28 major and cross FX pairs."}
}

func (self *Exness) Period(year, month int) (time.Time, time.Time) {
	return utcPeriod(year, month)
}

func (self *Exness) Symbols(ctx context.Context, data quote.Data) ([]Symbol, error) {
	if data != quote.DataTicks {
		return nil, fmt.Errorf("download.Symbols failed: unexpected data kind '%v'", data)
	}
	since := time.Date(ExnessYear, ExnessMonth, 1, 0, 0, 0, 0, time.UTC).Format("2006/Jan")
	result := make([]Symbol, len(exnessSymbols))
	for index, name := range exnessSymbols {
		result[index] = Symbol{Name: name, Title: name[:3] + "/" + name[3:], Since: since}
	}
	return result, nil
}

func (self *Exness) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]Archive, error) {
	result, err := self.internalArchives(data, symbol, need, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("download.Archives failed for '%v': %w", symbol, err)
	}
	return result, nil
}

func (self *Exness) internalArchives(data quote.Data, symbol string, need func(year int) bool,
	now time.Time) ([]Archive, error) {
	if data != quote.DataTicks {
		return nil, fmt.Errorf("unexpected data kind '%v'", data)
	} else if !slices.Contains(exnessSymbols, symbol) {
		return nil, fmt.Errorf("symbol '%v' is not listed", symbol)
	}
	start := time.Date(ExnessYear, ExnessMonth, 1, 0, 0, 0, 0, time.UTC)
	var result []Archive
	for year := ExnessYear; year <= now.Year(); year++ {
		if !need(year) {
			continue
		}
		for month := 1; month <= 12; month++ {
			if from, to := utcPeriod(year, month); from.Before(start) || from.After(now) {
				continue
			} else {
				name := fmt.Sprintf("Exness_%v_%04d_%02d.zip", symbol, year, month)
				result = append(result, Archive{Symbol: symbol, Data: data, Year: year,
					Month: month, Name: name, Page: fmt.Sprintf("%v/%v/%04d/%02d/%v", self.base,
						symbol, year, month, name), From: from, To: to})
			}
		}
	}
	return result, nil
}

func (self *Exness) Fetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc) error {
	if err := self.internalFetch(ctx, archive, target, progress); err != nil {
		return fmt.Errorf("download.Fetch failed for '%v': %w", archive.Name, err)
	}
	return nil
}

func (self *Exness) internalFetch(ctx context.Context, archive Archive, target io.Writer,
	progress ProgressFunc) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, archive.Page, nil)
	if err != nil {
		return fmt.Errorf("failed to build request '%v': %w", archive.Page, err)
	}
	request.Header.Set("User-Agent", HistDataAgent)
	request.Header.Set("Accept-Encoding", "identity")
	response, err := self.client.Do(request)
	if err != nil {
		return fmt.Errorf("failed to request the archive: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return ErrNoArchive
	} else if response.StatusCode != http.StatusOK {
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
