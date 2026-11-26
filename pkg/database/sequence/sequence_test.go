package sequence

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/base/quote"
)

func makeQuotes(keys ...uint64) []quote.Quote {
	result := make([]quote.Quote, len(keys))
	for index, key := range keys {
		result[index].Time = quote.NewTime(key, 0)
		result[index].Price = quote.Price{Ask: quote.Float(key), Bid: quote.Float(key) / 2}
	}
	return result
}

func quoteKeys(quotes []quote.Quote) []uint64 {
	result := make([]uint64, len(quotes))
	for index := range quotes {
		result[index] = quotes[index].Time.Microsecond()
	}
	return result
}

func TestCreate_Config(t *testing.T) {
	{
		path := filepath.Join(t.TempDir(), "db")
		database, err := Create(path, Config{})
		require.NoError(t, err)
		require.Equal(t, Config{FileSize: DefaultFileSize, RecordSize: QuoteSize}, database.Config())
		require.FileExists(t, filepath.Join(path, ConfigName))
		_, err = Create(path, Config{})
		require.Error(t, err)
	}
	{
		_, err := Create(t.TempDir(), Config{RecordSize: KeySize - 1})
		require.Error(t, err)
	}
	{
		_, err := Create(t.TempDir(), Config{FileSize: KeySize, RecordSize: 2 * KeySize})
		require.Error(t, err)
	}
}

func TestNewSafeDatabase_Concurrent(t *testing.T) {
	database, err := Create(t.TempDir(), Config{FileSize: 4 * QuoteSize})
	require.NoError(t, err)
	safe := NewSafeDatabase(database)
	require.Same(t, safe, NewSafeDatabase(safe))
	require.Same(t, database.Locker(), safe.Locker())
	require.Equal(t, database.Config(), safe.Config())
	other := NewSafeDatabase(database)
	var group sync.WaitGroup
	for index := range 50 {
		group.Go(func() {
			target := make([]quote.Quote, 3)
			_, err := other.ReadQuotes(0, target)
			require.NoError(t, err)
			_, err = other.Read(0, make([]byte, QuoteSize))
			require.NoError(t, err)
			require.LessOrEqual(t, other.Count(), 100)
		})
		require.NoError(t, safe.WriteQuotes(makeQuotes(uint64(2*index+1))))
		require.NoError(t, safe.Write(quoteBytes(makeQuotes(uint64(2*index+2)))))
	}
	group.Wait()
	require.Equal(t, 100, safe.Count())
}

func TestOpen_Index(t *testing.T) {
	path := t.TempDir()
	database, err := Create(path, Config{FileSize: 4 * QuoteSize})
	require.NoError(t, err)
	require.NoError(t, database.WriteQuotes(makeQuotes(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)))
	entries, err := os.ReadDir(path)
	require.NoError(t, err)
	require.Len(t, entries, 4)
	require.Equal(t, "00000000000000000001", entries[0].Name())
	require.Equal(t, "00000000000000000005", entries[1].Name())
	require.Equal(t, "00000000000000000009", entries[2].Name())
	reopened, err := Open(path)
	require.NoError(t, err)
	require.Equal(t, 10, reopened.Count())
	require.Equal(t, database.Config(), reopened.Config())
	require.Error(t, reopened.WriteQuotes(makeQuotes(10)))
	require.NoError(t, reopened.WriteQuotes(makeQuotes(11)))
	require.Equal(t, 11, reopened.Count())
	{
		_, err := Open(t.TempDir())
		require.Error(t, err)
	}
}

func TestRead_Quotes(t *testing.T) {
	database, err := Create(t.TempDir(), Config{FileSize: 4 * QuoteSize})
	require.NoError(t, err)
	source := makeQuotes(2, 4, 6, 8, 10, 12, 14, 16, 18, 20)
	require.NoError(t, database.WriteQuotes(source[:3]))
	require.NoError(t, database.WriteQuotes(source[3:]))
	{
		target := make([]quote.Quote, 4)
		count, err := database.ReadQuotes(5, target)
		require.NoError(t, err)
		require.Equal(t, 4, count)
		require.Equal(t, []uint64{6, 8, 10, 12}, quoteKeys(target))
		require.Equal(t, source[2:6], target)
	}
	{
		target := make([]quote.Quote, 4)
		count, err := database.ReadQuotes(0, target)
		require.NoError(t, err)
		require.Equal(t, 4, count)
		require.Equal(t, []uint64{2, 4, 6, 8}, quoteKeys(target))
	}
	{
		target := make([]quote.Quote, 4)
		count, err := database.ReadQuotes(18, target)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		require.Equal(t, []uint64{18, 20}, quoteKeys(target[:count]))
	}
	{
		target := make([]quote.Quote, 20)
		count, err := database.ReadQuotes(1, target)
		require.NoError(t, err)
		require.Equal(t, 10, count)
		require.Equal(t, source, target[:count])
	}
	{
		target := make([]quote.Quote, 4)
		count, err := database.ReadQuotes(21, target)
		require.NoError(t, err)
		require.Zero(t, count)
	}
	{
		count, err := database.Read(1, make([]byte, QuoteSize+1))
		require.Error(t, err)
		require.Zero(t, count)
	}
}

func TestWrite_Errors(t *testing.T) {
	database, err := Create(t.TempDir(), Config{})
	require.NoError(t, err)
	require.Error(t, database.Write(make([]byte, QuoteSize+1)))
	require.Error(t, database.WriteQuotes(makeQuotes(3, 2)))
	require.Error(t, database.WriteQuotes(makeQuotes(3, 3)))
	require.NoError(t, database.WriteQuotes(nil))
	require.Zero(t, database.Count())
}

func TestWrite_RecordSize(t *testing.T) {
	database, err := Create(t.TempDir(), Config{FileSize: 3 * KeySize, RecordSize: KeySize})
	require.NoError(t, err)
	data := make([]byte, 0, 5*KeySize)
	for key := range uint64(5) {
		data = binary.NativeEndian.AppendUint64(data, key+100)
	}
	require.NoError(t, database.Write(data))
	require.Error(t, database.WriteQuotes(makeQuotes(200)))
	_, err = database.ReadQuotes(0, make([]quote.Quote, 1))
	require.Error(t, err)
	buffer := make([]byte, 2*KeySize)
	count, err := database.Read(102, buffer)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, data[2*KeySize:4*KeySize], buffer)
}
