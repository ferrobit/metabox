package sequence

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
)

func makeQuotes(keys ...uint64) []quote.Tick {
	result := make([]quote.Tick, len(keys))
	for index, key := range keys {
		result[index].Time = quote.NewTime(key, 0)
		result[index].Price = quote.Price{Ask: quote.Double(key), Bid: quote.Double(key) / 2}
	}
	return result
}

func quoteKeys(quotes []quote.Tick) []uint64 {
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
			target := make([]quote.Tick, 3)
			_, err := database.Read(0, MakeSlice(target))
			require.NoError(t, err)
			_, err = database.Read(0, MakeSlice(make([]quote.Tick, 1)))
			require.NoError(t, err)
			require.LessOrEqual(t, database.Count(), 100)
		})
		require.NoError(t, database.Write(MakeSlice(makeQuotes(uint64(2*index+1)))))
		require.NoError(t, database.Write(MakeSlice(makeQuotes(uint64(2*index+2)))))
	}
	group.Wait()
	require.Equal(t, 100, database.Count())
}

func TestMakeSlice_Types(t *testing.T) {
	{
		slice := MakeSlice(makeQuotes(1, 2))
		require.NoError(t, slice.err)
		require.Equal(t, QuoteSize, slice.size)
		require.Equal(t, 2, slice.count)
		require.Len(t, slice.data, 2*QuoteSize)
	}
	{
		slice := MakeSlice(make([]quote.MqlRate, 3))
		require.NoError(t, slice.err)
		require.Equal(t, int(unsafe.Sizeof(quote.MqlRate{})), slice.size)
		require.Len(t, slice.data, 3*slice.size)
	}
	{
		slice := MakeSlice[quote.Tick](nil)
		require.NoError(t, slice.err)
		require.Zero(t, slice.count)
		require.Empty(t, slice.data)
	}
	{
		slice := MakeSlice(make([]struct{}, 3))
		require.Error(t, slice.err)
		require.Equal(t, 3, slice.count)
	}
}

func TestOpen_Index(t *testing.T) {
	path := t.TempDir()
	database, freeFunc, err := Create(path, Config{FileSize: 4 * QuoteSize})
	defer freeFunc()
	require.NoError(t, err)
	require.NoError(t, database.Write(MakeSlice(makeQuotes(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))))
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
	require.Error(t, reopened.Write(MakeSlice(makeQuotes(10))))
	require.NoError(t, reopened.Write(MakeSlice(makeQuotes(11))))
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
	require.NoError(t, database.Write(MakeSlice(makeQuotes(keys...))))
	target := make([]quote.Tick, 50)
	allocations := testing.AllocsPerRun(100, func() {
		count, err := database.Read(40, MakeSlice(target))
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
	require.NoError(t, database.Write(MakeSlice(source[:3])))
	require.NoError(t, database.Write(MakeSlice(source[3:])))
	{
		target := make([]quote.Tick, 4)
		count, err := database.Read(5, MakeSlice(target))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		require.Equal(t, []uint64{6, 8, 10, 12}, quoteKeys(target))
		require.Equal(t, source[2:6], target)
	}
	{
		target := make([]quote.Tick, 4)
		count, err := database.Read(0, MakeSlice(target))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		require.Equal(t, []uint64{2, 4, 6, 8}, quoteKeys(target))
	}
	{
		target := make([]quote.Tick, 4)
		count, err := database.Read(18, MakeSlice(target))
		require.NoError(t, err)
		require.Equal(t, 2, count)
		require.Equal(t, []uint64{18, 20}, quoteKeys(target[:count]))
	}
	{
		target := make([]quote.Tick, 20)
		count, err := database.Read(1, MakeSlice(target))
		require.NoError(t, err)
		require.Equal(t, 10, count)
		require.Equal(t, source, target[:count])
	}
	{
		target := make([]quote.Tick, 4)
		count, err := database.Read(21, MakeSlice(target))
		require.NoError(t, err)
		require.Zero(t, count)
	}
	{
		count, err := database.Read(1, MakeSlice(make([]uint64, 1)))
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
		if err := database.Write(MakeSlice(source)); err != nil {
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
	require.Error(t, database.Write(MakeSlice(make([]byte, QuoteSize+1))))
	require.Error(t, database.Write(MakeSlice(makeQuotes(3, 2))))
	require.Error(t, database.Write(MakeSlice(makeQuotes(3, 3))))
	require.NoError(t, database.Write(MakeSlice[quote.Tick](nil)))
	require.Zero(t, database.Count())
}

func TestWrite_MqlRates(t *testing.T) {
	size := int(unsafe.Sizeof(quote.MqlRate{}))
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 4 * size, RecordSize: size})
	defer freeFunc()
	require.NoError(t, err)
	source := make([]quote.MqlRate, 6)
	for index := range source {
		source[index] = quote.MqlRate{Time: quote.Datetime(index + 1), Close: quote.Double(index),
			TickVol: quote.Long(index), Spread: quote.Int(index), Vol: quote.Long(index)}
	}
	require.NoError(t, database.Write(MakeSlice(source)))
	require.Error(t, database.Write(MakeSlice(makeQuotes(7))))
	target := make([]quote.MqlRate, 10)
	count, err := database.Read(3, MakeSlice(target))
	require.NoError(t, err)
	require.Equal(t, 4, count)
	require.Equal(t, source[2:], target[:count])
	_, err = database.Read(0, MakeSlice(make([]quote.Tick, 1)))
	require.Error(t, err)
}

func TestWrite_RecordSize(t *testing.T) {
	database, freeFunc, err := Create(t.TempDir(), Config{FileSize: 3 * KeySize, RecordSize: KeySize})
	defer freeFunc()
	require.NoError(t, err)
	keys := []uint64{100, 101, 102, 103, 104}
	require.NoError(t, database.Write(MakeSlice(keys)))
	require.Error(t, database.Write(MakeSlice(makeQuotes(200))))
	_, err = database.Read(0, MakeSlice(make([]quote.Tick, 1)))
	require.Error(t, err)
	buffer := make([]uint64, 2)
	count, err := database.Read(102, MakeSlice(buffer))
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, keys[2:4], buffer)
}
