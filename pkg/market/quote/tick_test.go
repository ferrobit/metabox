package quote

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTick_Key(t *testing.T) {
	tick := Tick{Time: NewTime(7, 0)}
	key := tick.Key()
	require.Len(t, key, 8)
	require.Equal(t, uint64(7), binary.NativeEndian.Uint64(key))
	binary.NativeEndian.PutUint64(key, 9)
	require.Equal(t, uint64(9), tick.Time.Microsecond())
}

func TestTick_Value(t *testing.T) {
	tick := Tick{Price: Price{Ask: 1.5, Bid: 2.5}}
	value := tick.Value()
	require.Len(t, value, 16)
	require.Equal(t, 1.5, math.Float64frombits(binary.NativeEndian.Uint64(value[0:8])))
	require.Equal(t, 2.5, math.Float64frombits(binary.NativeEndian.Uint64(value[8:16])))
}
