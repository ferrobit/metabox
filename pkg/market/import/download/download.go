package download

import (
	"context"
	"io"
	"time"

	"orion.io/tools/metabox/pkg/market/quote"
)

type ProgressFunc func(received, size int64)

type Info struct {
	ID         string       `json:"id"`
	Title      string       `json:"title"`
	Website    string       `json:"website"`
	ProviderID string       `json:"providerId"`
	Data       []quote.Data `json:"data"`
	Timeframe  string       `json:"timeframe"`
	About      string       `json:"about"`
}

type Symbol struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Since string `json:"since"`
}

// NOTE: Month 0 is an archive of the whole year. `From` and `To` are the half-open period of the
// records of the archive.
type Archive struct {
	Symbol string
	Data   quote.Data
	Year   int
	Month  int
	Name   string
	Page   string
	From   time.Time
	To     time.Time
}

// NOTE: `need` tells whether the archives of a year are wanted at all: a source skips the pages
// of the other years. `Period` is the half-open period of a month in the time zone of the
// source, month 0 is the whole year. `Fetch` writes one archive and reports its progress.
type Source interface {
	Info() Info
	Period(year, month int) (time.Time, time.Time)
	Symbols(ctx context.Context, data quote.Data) ([]Symbol, error)
	Archives(ctx context.Context, data quote.Data, symbol string,
		need func(year int) bool) ([]Archive, error)
	Fetch(ctx context.Context, archive Archive, target io.Writer, progress ProgressFunc) error
}

func NilProgress(received, size int64) {
}
