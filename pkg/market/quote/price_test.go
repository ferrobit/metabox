package quote

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrice_Fields(t *testing.T) {
	price := Price{Ask: 1.25, Bid: 1.5}
	require.Equal(t, Double(1.25), price.Ask)
	require.Equal(t, Double(1.5), price.Bid)
	require.Equal(t, Price{}, Price{Ask: 0, Bid: 0})
}
