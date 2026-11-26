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
		database, freeFunc, err := Create(path, Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, Config{FileSize: DefaultFileSize, RecordSize: QuoteSize}, database.Config())
		require.FileExists(t, filepath.Join(path, ConfigName))
		_, freeFunc, err = Create(path, Config{})
		defer freeFunc()
		require.Error(t, err)
	}
	{
		_, freeFunc, err := Create(t.TempDir(), Config{RecordSize: KeySize - 1})
		defer freeFunc()
		require.Error(t, err)
	}
	{
		_, freeFunc, err := Create(t.TempDir(), Config{FileSize: KeySize, RecordSize: 2 * KeySize})
		defer freeFunc()
		require.Error(t, err)
	}
}

func TestDatabase_Concurrent(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 4 * QuoteSize})
	defer freeFunc()
	require.NoError(t, err)
	var group sync.WaitGroup
	for index := range 50 {
		group.Go(func() {
			target := make([]quote.Quote, 3)
			_, err := database.ReadQuotes(0, target)
			require.NoError(t, err)
			_, err = database.Read(0, make([]byte, QuoteSize))
			require.NoError(t, err)
			require.LessOrEqual(t, database.Count(), 100)
		})
		require.NoError(t, database.WriteQuotes(makeQuotes(uint64(2*index+1))))
		require.NoError(t, database.Write(quoteBytes(makeQuotes(uint64(2*index+2)))))
	}
	group.Wait()
	require.Equal(t, 100, database.Count())
}

func TestOpen_Index(t *testing.T) {
	path := t.TempDir()
	database, freeFunc, err := Create(path, Config{FileSize: 4 * QuoteSize})
	defer freeFunc()
	require.NoError(t, err)
	require.NoError(t, database.WriteQuotes(makeQuotes(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)))
	entries, err := os.ReadDir(path)
	require.NoError(t, err)
	require.Len(t, entries, 4)
	require.Equal(t, "00000000000000000001", entries[0].Name())
	require.Equal(t, "00000000000000000005", entries[1].Name())
	require.Equal(t, "00000000000000000009", entries[2].Name())
	reopened, freeFunc, err := Open(path)
	defer freeFunc()
	require.NoError(t, err)
	require.Equal(t, 10, reopened.Count())
	require.Equal(t, database.Config(), reopened.Config())
	require.Error(t, reopened.WriteQuotes(makeQuotes(10)))
	require.NoError(t, reopened.WriteQuotes(makeQuotes(11)))
	require.Equal(t, 11, reopened.Count())
	{
		_, freeFunc, err := Open(t.TempDir())
		defer freeFunc()
		require.Error(t, err)
	}
}

func TestRead_Allocations(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 64 * QuoteSize})
	defer freeFunc()
	require.NoError(t, err)
	keys := make([]uint64, 100)
	for index := range keys {
		keys[index] = uint64(index + 1)
	}
	require.NoError(t, database.WriteQuotes(makeQuotes(keys...)))
	target := make([]quote.Quote, 50)
	allocations := testing.AllocsPerRun(100, func() {
		count, err := database.ReadQuotes(40, target)
		if err != nil || count != len(target) {
			panic("unexpected read result")
		}
	})
	require.Zero(t, allocations)
}

func TestRead_Quotes(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 4 * QuoteSize})
	defer freeFunc()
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

func TestWrite_Allocations(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{})
	defer freeFunc()
	require.NoError(t, err)
	source := makeQuotes(make([]uint64, 10)...)
	key := uint64(0)
	allocations := testing.AllocsPerRun(100, func() {
		for index := range source {
			key++
			source[index].Time = quote.NewTime(key, 0)
		}
		if err := database.WriteQuotes(source); err != nil {
			panic(err)
		}
	})
	require.Zero(t, allocations)
	require.Equal(t, 1010, database.Count())
}

func TestWrite_Errors(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{})
	defer freeFunc()
	require.NoError(t, err)
	require.Error(t, database.Write(make([]byte, QuoteSize+1)))
	require.Error(t, database.WriteQuotes(makeQuotes(3, 2)))
	require.Error(t, database.WriteQuotes(makeQuotes(3, 3)))
	require.NoError(t, database.WriteQuotes(nil))
	require.Zero(t, database.Count())
}

func TestWrite_RecordSize(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 3 * KeySize, RecordSize: KeySize})
	defer freeFunc()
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
