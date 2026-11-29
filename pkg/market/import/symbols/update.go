package symbols

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Report struct {
	Category Category  `json:"category"`
	Added    int       `json:"added"`
	Removed  int       `json:"removed"`
	Total    int       `json:"total"`
	Updated  time.Time `json:"updated"`
}

type currencyTable struct {
	Entries []currencyEntry `xml:"CcyTbl>CcyNtry"`
}

type currencyEntry struct {
	Country string       `xml:"CtryNm"`
	Name    currencyName `xml:"CcyNm"`
	Code    string       `xml:"Ccy"`
	Units   string       `xml:"CcyMnrUnts"`
}

type currencyName struct {
	Value string `xml:",chardata"`
	Fund  bool   `xml:"IsFund,attr"`
}

type exchangeInfo struct {
	Symbols []exchangeSymbol `json:"symbols"`
}

type exchangeSymbol struct {
	Status     string `json:"status"`
	BaseAsset  string `json:"baseAsset"`
	QuoteAsset string `json:"quoteAsset"`
}

const (
	MaxDownload   = 64 << 20
	UpdateTimeout = 2 * time.Minute
	MaxAsset      = 16
	UserAgent     = "metabox"
	CreationTime  = "File Creation Time"
)

func (self *Database) Update(ctx context.Context, client *http.Client,
	category Category) (Report, error) {
	result, err := self.internalUpdate(ctx, client, category)
	if err != nil {
		return Report{}, fmt.Errorf("symbols.Update failed: %w", err)
	}
	return result, nil
}

func (self *Database) internalUpdate(ctx context.Context, client *http.Client,
	category Category) (Report, error) {
	key := sourceKey(category)
	if key == "" {
		return Report{}, fmt.Errorf("%w '%v' cannot be downloaded", ErrInvalidCategory, category)
	}
	self.lock.RLock()
	sources := slices.Clone(self.file.Sources[string(key)])
	self.lock.RUnlock()
	if len(sources) == 0 {
		return Report{}, fmt.Errorf("no download sources for '%v'", key)
	}
	downloaded := make(map[Category][]Entry)
	for _, source := range sources {
		if data, err := download(ctx, client, source); err != nil {
			return Report{}, fmt.Errorf("failed to download '%v': %w", source, err)
		} else if err = parseSource(key, data, downloaded); err != nil {
			return Report{}, fmt.Errorf("failed to parse '%v': %w", source, err)
		}
	}
	self.lock.Lock()
	defer self.lock.Unlock()
	result := Report{Category: category, Updated: time.Now().UTC().Truncate(time.Second)}
	for _, target := range downloadCategories(key) {
		added, removed := self.file.replace(target, downloaded[target])
		result.Added, result.Removed = result.Added+added, result.Removed+removed
		self.file.Updated[string(target)] = result.Updated
	}
	self.apply(self.file)
	result.Total = len(self.file.Symbols[string(category)])
	if err := self.save(); err != nil {
		return Report{}, fmt.Errorf("failed to save symbols: %w", err)
	}
	return result, nil
}

func downloadCategories(key Category) []Category {
	if key == CategoryCurrency {
		return []Category{CategoryCurrency, CategoryMetal}
	}
	return []Category{key}
}

func download(ctx context.Context, client *http.Client, source string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	request.Header.Set("User-Agent", UserAgent)
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status '%v'", response.Status)
	} else if data, err := io.ReadAll(io.LimitReader(response.Body, MaxDownload+1)); err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	} else if len(data) > MaxDownload {
		return nil, fmt.Errorf("response is larger than %v bytes", MaxDownload)
	} else {
		return data, nil
	}
}

func parseSource(key Category, data []byte, target map[Category][]Entry) error {
	switch key {
	case CategoryCurrency:
		if currencies, metals, err := parseCurrencies(data); err != nil {
			return err
		} else {
			target[CategoryCurrency] = append(target[CategoryCurrency], currencies...)
			target[CategoryMetal] = append(target[CategoryMetal], metals...)
		}
	case CategoryCrypto:
		if entries, err := parseCrypto(data); err != nil {
			return err
		} else {
			target[CategoryCrypto] = append(target[CategoryCrypto], entries...)
		}
	case CategoryStock:
		if entries, err := parseStocks(data); err != nil {
			return err
		} else {
			target[CategoryStock] = append(target[CategoryStock], entries...)
		}
	}
	return nil
}

func parseCurrencies(data []byte) ([]Entry, []Entry, error) {
	var table currencyTable
	if err := xml.Unmarshal(data, &table); err != nil {
		return nil, nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	currencies, metals, seen := []Entry{}, []Entry{}, make(map[string]bool)
	for _, entry := range table.Entries {
		code := strings.TrimSpace(entry.Code)
		if len(code) != 3 || !isLetters(code) || entry.Name.Fund || seen[code] {
			continue
		}
		seen[code] = true
		name := strings.TrimSpace(entry.Name.Value)
		if code == "XAU" || code == "XAG" || code == "XPT" || code == "XPD" {
			metals = append(metals, Entry{Symbol: code, Name: name})
		} else if units := strings.TrimSpace(entry.Units); units != "N.A." {
			currencies = append(currencies, Entry{Symbol: code, Name: name})
		}
	}
	if len(currencies) == 0 {
		return nil, nil, errors.New("no currencies found")
	}
	return currencies, metals, nil
}

func parseCrypto(data []byte) ([]Entry, error) {
	var info exchangeInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	bases, quotes := make(map[string]bool), make(map[string]bool)
	for _, symbol := range info.Symbols {
		if symbol.Status != "TRADING" {
			continue
		} else if base := normalize(symbol.BaseAsset); base == symbol.BaseAsset && validAsset(base) {
			bases[base] = true
		}
		if quote := normalize(symbol.QuoteAsset); quote == symbol.QuoteAsset && validAsset(quote) {
			quotes[quote] = true
		}
	}
	result := []Entry{}
	for name := range bases {
		result = append(result, Entry{Symbol: name, Quote: quotes[name]})
	}
	for name := range quotes {
		if !bases[name] {
			result = append(result, Entry{Symbol: name, Quote: true})
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no trading assets found")
	}
	sortEntries(result)
	return result, nil
}

func validAsset(name string) bool {
	return len(name) >= MinBase && len(name) <= MaxAsset && !isDigits(name)
}

func parseStocks(data []byte) ([]Entry, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 4096), 1<<20)
	if !scanner.Scan() {
		return nil, errors.New("empty symbol directory")
	}
	header := strings.Split(strings.TrimSpace(scanner.Text()), "|")
	symbolIdx, nameIdx := slices.Index(header, "Symbol"), slices.Index(header, "Security Name")
	exchangeIdx, testIdx := slices.Index(header, "Exchange"), slices.Index(header, "Test Issue")
	if symbolIdx < 0 {
		symbolIdx = slices.Index(header, "ACT Symbol")
	}
	if symbolIdx < 0 || nameIdx < 0 || testIdx < 0 {
		return nil, fmt.Errorf("unexpected header '%v'", strings.Join(header, "|"))
	}
	result := []Entry{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, CreationTime) {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) != len(header) || fields[testIdx] == "Y" || !isLetters(fields[symbolIdx]) ||
			len(fields[symbolIdx]) > MaxStock {
			continue
		}
		exchange := "NASDAQ"
		if exchangeIdx >= 0 {
			exchange = exchangeName(fields[exchangeIdx])
		}
		result = append(result, Entry{Symbol: fields[symbolIdx],
			Name: strings.TrimSpace(fields[nameIdx]), Exchange: exchange})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read symbol directory: %w", err)
	} else if len(result) == 0 {
		return nil, errors.New("no stocks found")
	}
	return result, nil
}

func exchangeName(code string) string {
	switch code {
	case "A":
		return "NYSE American"
	case "N":
		return "NYSE"
	case "P":
		return "NYSE Arca"
	case "Z":
		return "Cboe BZX"
	case "V":
		return "IEX"
	}
	return code
}
