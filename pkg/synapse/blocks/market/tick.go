package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Tick struct {
	Out struct {
		Bid synapse.Point
		Ask synapse.Point
	}
}
