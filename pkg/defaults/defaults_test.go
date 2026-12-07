package defaults

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecode_Path(t *testing.T) {
	{
		var path string
		require.NoError(t, Decode(&path, "dataPath"))
		require.NotEmpty(t, path)
		var volume float64
		require.NoError(t, Decode(&volume, "order", "volume"))
		require.Positive(t, volume)
		var root map[string]any
		require.NoError(t, Decode(&root))
		require.Contains(t, root, "database")
	}
	{
		var value any
		require.ErrorContains(t, Decode(&value, "missing"), "no defaults of 'missing'")
		require.ErrorContains(t, Decode(&value, "order", "missing"), "no defaults of 'order.missing'")
		require.ErrorContains(t, Decode(&value, "dataPath", "x"), "failed to parse defaults of")
		var order struct{}
		require.ErrorContains(t, Decode(&order, "order"), "unknown field")
	}
}

func TestDecodeFrom_Source(t *testing.T) {
	{
		var value struct {
			Count int `json:"count"`
		}
		require.NoError(t, DecodeFrom([]byte(`{"a": {"count": 3}}`), &value, "a"))
		require.Equal(t, 3, value.Count)
		var root map[string]any
		require.NoError(t, DecodeFrom([]byte(`{"a": 1}`), &root))
		require.Len(t, root, 1)
	}
	{
		var value any
		require.ErrorContains(t, DecodeFrom([]byte(`[`), &value, "a"), "defaults.DecodeFrom failed")
		require.ErrorContains(t, DecodeFrom([]byte(`[`), &value), "defaults.DecodeFrom failed")
		require.ErrorContains(t, DecodeFrom([]byte(`{}`), &value, "a"), "no defaults of 'a'")
	}
}

func TestScript_Generated(t *testing.T) {
	path := filepath.Join("..", "gui", "web", ScriptName)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(Script()), string(data), "run make defaults")
	require.True(t, json.Valid(Data()))
}
