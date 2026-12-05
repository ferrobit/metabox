package synthetic

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

func tickKey(tick *quote.Tick) uint64 {
	return binary.NativeEndian.Uint64(utils.MakeSlice(&tick.Time))
}

func BenchmarkGenerator_Next(b *testing.B) {
	generator, err := NewGenerator(DefaultOptions())
	require.NoError(b, err)
	var tick quote.Tick
	for b.Loop() {
		generator.Next(&tick)
	}
}

func TestGenerator_Clone(t *testing.T) {
	generator, err := NewGenerator(DefaultOptions())
	require.NoError(t, err)
	var tick, other quote.Tick
	for range 1000 {
		generator.Next(&tick)
	}
	copied := generator.Clone()
	for range 1000 {
		generator.Next(&tick)
		copied.Next(&other)
		require.Equal(t, tick, other)
	}
	copied.Reset()
	copied.Next(&other)
	generator.Next(&tick)
	require.NotEqual(t, tick, other)
}

func TestGenerator_Fill(t *testing.T) {
	generator, err := NewGenerator(DefaultOptions())
	require.NoError(t, err)
	size := len(utils.MakeSlice(&quote.Tick{}))
	first, second := make([]byte, 1000*size), make([]byte, 1000*size)
	for index := range 1000 {
		generator.Fill(index, first[index*size:(index+1)*size])
	}
	for index := range 1000 {
		generator.Fill(index, second[index*size:(index+1)*size])
	}
	require.True(t, bytes.Equal(first, second))
	record := make([]byte, size)
	require.Zero(t, testing.AllocsPerRun(1000, func() {
		generator.Fill(1, record)
	}))
}

func TestGenerator_Next(t *testing.T) {
	options := DefaultOptions()
	generator, err := NewGenerator(options)
	require.NoError(t, err)
	var tick quote.Tick
	var last uint64
	hours, weekdays := [24]int{}, [7]int{}
	spreads := map[int64]int{}
	rollover, total := 0.0, 0.0
	for range 300000 {
		generator.Next(&tick)
		key := tickKey(&tick)
		require.Greater(t, key, last)
		last = key
		stamp := time.UnixMicro(int64(key)).UTC()
		hours[stamp.Hour()]++
		weekdays[stamp.Weekday()]++
		bid, ask := float64(tick.Price.Bid), float64(tick.Price.Ask)
		require.Equal(t, bid, math.Round(bid*1e5)/1e5)
		require.Equal(t, ask, math.Round(ask*1e5)/1e5)
		spread := int64(math.Round((ask - bid) * 1e5))
		require.GreaterOrEqual(t, spread, int64(0))
		require.LessOrEqual(t, spread, int64(options.Rollover+SpreadBand))
		spreads[spread]++
		if stamp.Hour() == 21 {
			rollover += float64(spread)
		}
		total += float64(spread)
	}
	require.Zero(t, weekdays[time.Saturday])
	require.Greater(t, hours[14], 3*hours[2])
	require.Greater(t, rollover/float64(hours[21]), 3*total/300000)
	require.Greater(t, spreads[2], spreads[6])
	generator.Reset()
	generator.Next(&tick)
	first := tick
	generator.Reset()
	generator.Next(&tick)
	require.Equal(t, first, tick)
	require.Zero(t, testing.AllocsPerRun(1000, func() {
		generator.Next(&tick)
	}))
}

func TestGenerator_Nonstop(t *testing.T) {
	options := DefaultOptions()
	options.Nonstop = true
	options.Start = time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC)
	generator, err := NewGenerator(options)
	require.NoError(t, err)
	var tick quote.Tick
	generator.Next(&tick)
	stamp := time.UnixMicro(int64(tickKey(&tick))).UTC()
	require.Equal(t, time.Saturday, stamp.Weekday())
	require.Equal(t, 12, stamp.Hour())
}

func TestGenerator_Pull(t *testing.T) {
	deviation := func(price float64, digits int, pull float64) float64 {
		options := DefaultOptions()
		options.Price, options.Digits, options.Pull = price, digits, pull
		generator, err := NewGenerator(options)
		require.NoError(t, err)
		result := 0.0
		var tick quote.Tick
		for range 200000 {
			generator.Next(&tick)
			result = max(result, math.Abs(float64(tick.Price.Bid)/price-1))
		}
		return result
	}
	require.Greater(t, deviation(72.84, 2, 0), 0.05)
	require.Less(t, deviation(72.84, 2, 400), 0.04)
	require.Less(t, deviation(1.1, 5, 0), 0.003)
	require.Greater(t, deviation(1.1, 5, 0.01), 0.01)
}

func TestGenerator_Volatility(t *testing.T) {
	generator, err := NewGenerator(DefaultOptions())
	require.NoError(t, err)
	var tick quote.Tick
	moves := make([]float64, 0, 200000)
	previous := 0.0
	for index := range 200001 {
		generator.Next(&tick)
		bid := float64(tick.Price.Bid)
		if index > 0 {
			moves = append(moves, math.Abs(bid-previous)*1e5)
		}
		previous = bid
	}
	mean, variance, covariance := 0.0, 0.0, 0.0
	for _, move := range moves {
		mean += move
	}
	mean /= float64(len(moves))
	for index, move := range moves {
		variance += (move - mean) * (move - mean)
		if index >= 100 {
			covariance += (move - mean) * (moves[index-100] - mean)
		}
	}
	require.Greater(t, covariance/variance, 0.05)
}

func TestNewGenerator_Options(t *testing.T) {
	{
		options := DefaultOptions()
		options.Digits = MaxDigits + 1
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Price = 0
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Rate = 0
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Branching = 1
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Volatility = 0
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Rollover = options.MaxSpread + 1
		_, err := NewGenerator(options)
		require.Error(t, err)
	}
	{
		options := DefaultOptions()
		options.Pull = -1
		_, err := NewGenerator(options)
		require.ErrorContains(t, err, "pull (-1) is negative")
	}
	{
		options := DefaultOptions()
		options.Start = time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC)
		generator, err := NewGenerator(options)
		require.NoError(t, err)
		var tick quote.Tick
		generator.Next(&tick)
		stamp := time.UnixMicro(int64(tickKey(&tick))).UTC()
		require.Equal(t, time.Sunday, stamp.Weekday())
		require.GreaterOrEqual(t, stamp.Hour(), 21)
	}
}
