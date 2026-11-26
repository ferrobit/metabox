package catalog

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type tickParser struct {
	separator string
	columns   map[string]int
	last      quote.Tick
	hasLast   bool
}

const (
	ImportBatch = 4096
	TimeLayout  = "2006.01.02 15:04:05"
)

func (self *Catalog) ImportSymbol(kind, provider, symbol string, reader io.Reader) (string,
	int, error) {
	path, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w", err)
	}
	providerPath, _, _ := self.providerPath(kind, provider)
	if _, err = os.Stat(providerPath); err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to find provider '%v': %w",
			provider, err)
	} else if _, err = os.Stat(path); err == nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: symbol '%v' %w", name,
			os.ErrExist)
	}
	count, err := importTicks(path, reader)
	if err != nil {
		_ = os.RemoveAll(path)
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to import '%v': %w", name, err)
	}
	return name, count, nil
}

func importTicks(path string, reader io.Reader) (int, error) {
	database, freeFunc, err := sequence.New(path,
		sequence.FlagReadWrite|sequence.FlagCreate|sequence.FlagExclusive, sequence.Config{})
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("failed to create database '%v': %w", path, err)
	}
	scanner := bufio.NewScanner(reader)
	if !scanner.Scan() {
		return 0, errors.New("file is empty")
	}
	parser, err := makeTickParser(scanner.Text())
	if err != nil {
		return 0, fmt.Errorf("failed to parse header: %w", err)
	}
	batch, result := make([]quote.Tick, 0, ImportBatch), 0
	for line := 2; scanner.Scan(); line++ {
		if record, ok, err := parser.parse(scanner.Text()); err != nil {
			return result, fmt.Errorf("failed to parse line %v: %w", line, err)
		} else if ok {
			batch = append(batch, record)
		}
		if len(batch) == ImportBatch {
			if err = database.Write(sequence.MakeSlice(batch)); err != nil {
				return result, fmt.Errorf("failed to write quotes at line %v: %w", line, err)
			}
			result, batch = result+len(batch), batch[:0]
		}
	}
	if err = scanner.Err(); err != nil {
		return result, fmt.Errorf("failed to read file: %w", err)
	} else if err = database.Write(sequence.MakeSlice(batch)); err != nil {
		return result, fmt.Errorf("failed to write last quotes: %w", err)
	} else if result += len(batch); result == 0 {
		return 0, errors.New("file has no quotes")
	}
	return result, nil
}

func makeTickParser(header string) (*tickParser, error) {
	result := &tickParser{separator: ",", columns: make(map[string]int)}
	if strings.Contains(header, "\t") {
		result.separator = "\t"
	}
	for index, name := range strings.Split(header, result.separator) {
		name = strings.ToUpper(strings.Trim(strings.TrimSpace(name), "<>"))
		result.columns[name] = index
	}
	for _, name := range []string{"DATE", "TIME", "BID", "ASK"} {
		if _, ok := result.columns[name]; !ok {
			return nil, fmt.Errorf("column '%v' does not exist", name)
		}
	}
	return result, nil
}

func (self *tickParser) parse(line string) (quote.Tick, bool, error) {
	if strings.TrimSpace(line) == "" {
		return quote.Tick{}, false, nil
	}
	fields := strings.Split(strings.TrimRight(line, "\r"), self.separator)
	record := self.last
	if stamp, err := time.Parse(TimeLayout,
		self.field(fields, "DATE")+" "+self.field(fields, "TIME")); err != nil {
		return quote.Tick{}, false, fmt.Errorf("failed to parse time: %w", err)
	} else {
		record.Time = quote.NewTime(uint64(stamp.UnixMicro()), 0)
	}
	if err := self.price(fields, "BID", &record.Price.Bid); err != nil {
		return quote.Tick{}, false, fmt.Errorf("failed to parse bid: %w", err)
	} else if err = self.price(fields, "ASK", &record.Price.Ask); err != nil {
		return quote.Tick{}, false, fmt.Errorf("failed to parse ask: %w", err)
	}
	if self.hasLast {
		if key, last := QuoteKey(&record), QuoteKey(&self.last); key <= last {
			record.Time = quote.NewTime(last+1, 0)
		}
	}
	self.last, self.hasLast = record, true
	return record, record.Price.Bid != 0 && record.Price.Ask != 0, nil
}

func (self *tickParser) field(fields []string, name string) string {
	if index := self.columns[name]; index < len(fields) {
		return strings.TrimSpace(fields[index])
	}
	return ""
}

func (self *tickParser) price(fields []string, name string, target *quote.Double) error {
	if value := self.field(fields, name); value == "" {
		return nil
	} else if result, err := strconv.ParseFloat(value, 64); err != nil {
		return fmt.Errorf("cannot parse %q as float: %w", value, err)
	} else {
		*target = quote.Double(result)
		return nil
	}
}

func QuoteKey(record *quote.Tick) uint64 {
	return binary.NativeEndian.Uint64(utils.MakeSlice(&record.Time))
}
