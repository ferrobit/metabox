package imports

import (
	"bytes"
	"fmt"

	"orion.io/tools/metabox/pkg/market/quote"
)

type Info struct {
	Format      quote.Format  `json:"format"`
	Version     quote.Version `json:"version"`
	Title       string        `json:"title"`
	Provider    string        `json:"provider"`
	Website     string        `json:"website"`
	Markets     string        `json:"markets"`
	Kinds       []quote.Kind  `json:"kinds"`
	Delimiter   string        `json:"delimiter"`
	Header      bool          `json:"header"`
	TimeFormat  string        `json:"timeFormat"`
	TimeZone    string        `json:"timeZone"`
	Description string        `json:"description"`
	Sample      string        `json:"sample"`
	Documents   []string      `json:"documents"`
}

type Source struct {
	Name   string
	Symbol string
}

type Match struct {
	Importer Importer
	Symbol   string
}

type Factory struct {
	importers []Importer
}

const (
	FieldCount = 32
	HeadSize   = 1024
	LineSize   = 1 << 16
)

func NewFactory() *Factory {
	return &Factory{importers: []Importer{
		dukascopyImporter{},
		histDataImporter{},
		trueFXImporter{},
		metaTrader5Importer{},
		ninjaTraderImporter{},
		leanImporter{},
		kibotImporter{},
		polygonTradesImporter{},
		polygonQuotesImporter{},
		databentoImporter{},
		binanceImporter{},
		bybitImporter{},
		krakenImporter{},
		tardisTradesImporter{},
		tardisQuotesImporter{},
		finamImporter{},
		moexOrderLogImporter{},
	}}
}

func (self *Factory) Importers() []Importer {
	return self.importers
}

func (self *Factory) Find(format quote.Format, version quote.Version) (Importer, error) {
	if version == "" {
		version = quote.VersionDefault
	}
	for _, importer := range self.importers {
		if info := importer.Info(); info.Format == format && info.Version == version {
			return importer, nil
		}
	}
	return nil, fmt.Errorf("unknown format '%v' version '%v'", format, version)
}

func (self *Factory) Detect(name string, head []byte) []Match {
	complete := len(head) < HeadSize
	if head = decodeHead(head); !complete {
		if index := bytes.LastIndexByte(head, '\n'); index >= 0 {
			head = head[:index]
		} else {
			return nil
		}
	}
	result := []Match{}
	for _, importer := range self.importers {
		if symbol, ok := probe(importer, name, head); ok {
			result = append(result, Match{Importer: importer, Symbol: symbol})
		}
	}
	return result
}

func probe(importer Importer, name string, head []byte) (string, bool) {
	decoder := importer.NewDecoder(Source{Name: name})
	var tick quote.Tick
	count := 0
	for len(head) != 0 {
		var line []byte
		if index := bytes.IndexByte(head, '\n'); index < 0 {
			line, head = head, nil
		} else {
			line, head = head[:index], head[index+1:]
		}
		if line = bytes.TrimRight(line, "\r"); len(bytes.TrimSpace(line)) == 0 {
			continue
		} else if _, err := decoder.Decode(string(line), &tick); err != nil {
			return "", false
		}
		count++
	}
	return decoder.Symbol(), count != 0
}

func decodeHead(head []byte) []byte {
	if bytes.HasPrefix(head, []byte{0xEF, 0xBB, 0xBF}) {
		return head[3:]
	} else if !bytes.HasPrefix(head, []byte{0xFF, 0xFE}) {
		return head
	}
	result := make([]byte, 0, len(head)/2)
	for offset := 2; offset+1 < len(head); offset += 2 {
		if head[offset+1] != 0 {
			break
		}
		result = append(result, head[offset])
	}
	return result
}
