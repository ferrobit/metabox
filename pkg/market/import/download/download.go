package download

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"orion.io/tools/metabox/pkg/market/quote"
)

type ProgressFunc func(received, size int64)
type FoundFunc func(archive Archive) error

type Buffer struct {
	Target   io.Writer
	Progress ProgressFunc
	head     []byte
	Received int64
	Size     int64
}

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
// source, month 0 is the whole year. `Fetch` writes one zip archive and reports its progress.
type Source interface {
	Info() Info
	Period(year, month int) (time.Time, time.Time)
	Symbols(ctx context.Context, data quote.Data) ([]Symbol, error)
	Archives(ctx context.Context, data quote.Data, symbol string,
		need func(year int) bool) ([]Archive, error)
	Fetch(ctx context.Context, archive Archive, target io.Writer, progress ProgressFunc) error
}

// NOTE: A source that puts an archive together from many files of the site fetches up to
// `workers` of them at once. A download job gives such a source all of its threads for one
// archive; an archive that is one file of the site takes one thread.
type PartsSource interface {
	FetchParts(ctx context.Context, archive Archive, target io.Writer, progress ProgressFunc,
		workers int) error
}

// NOTE: A source that reads its list of archives page by page hands every archive to `found` as
// soon as it is known, so the download of the first archives starts while the rest of the list
// is read. The archives of a symbol come in the order of their dates; an error of `found` ends
// the list.
type StreamSource interface {
	Stream(ctx context.Context, data quote.Data, symbol string, need func(year int) bool,
		found FoundFunc) error
}

const (
	Agent      = "Mozilla/5.0 (compatible; metabox)"
	ZipMagic   = "PK\x03\x04"
	MinZipYear = 1980
)

// NOTE: A source answers ErrNoArchive for a period the site lists but has no archive of.
var ErrNoArchive = errors.New("site has no archive of the period")

var _ io.Writer = &Buffer{}

func NilProgress(received, size int64) {
}

// NOTE: Reading every entry to the end makes the zip reader compare the checksums, so a cut or
// damaged download is found before it is kept or imported.
func CheckZip(path string) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("failed to open zip archive '%v': %w", path, err)
	}
	defer func() { _ = reader.Close() }()
	if len(reader.File) == 0 {
		return errors.New("zip archive has no files")
	}
	for _, file := range reader.File {
		if err = checkZipFile(file); err != nil {
			return fmt.Errorf("failed to check '%v' of zip archive '%v': %w", file.Name, path, err)
		}
	}
	return nil
}

// NOTE: The newest time of the files of a zip archive tells when the site made it. An archive
// without times gives zero.
func Made(path string) (time.Time, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to open zip archive '%v': %w", path, err)
	}
	defer func() { _ = reader.Close() }()
	result := time.Time{}
	for _, file := range reader.File {
		if modified := file.Modified; modified.Year() > MinZipYear && modified.After(result) {
			result = modified
		}
	}
	return result.UTC(), nil
}

func checkZipFile(file *zip.File) error {
	reader, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open entry: %w", err)
	}
	defer func() { _ = reader.Close() }()
	if _, err = io.Copy(io.Discard, reader); err != nil {
		return fmt.Errorf("failed to read entry: %w", err)
	}
	return nil
}

func UTCPeriod(year, month int) (time.Time, time.Time) {
	if month == 0 {
		return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, 1, 0)
}

// NOTE: An error page comes with status 200 too, so the first bytes must be those of a zip file.
func (self *Buffer) Write(data []byte) (int, error) {
	if len(self.head) < len(ZipMagic) {
		self.head = append(self.head, data[:min(len(data), len(ZipMagic)-len(self.head))]...)
		if !bytes.HasPrefix([]byte(ZipMagic), self.head) {
			return 0, errors.New("site sent no zip archive")
		}
	}
	count, err := self.Target.Write(data)
	self.Received += int64(count)
	self.Progress(self.Received, self.Size)
	return count, err
}
