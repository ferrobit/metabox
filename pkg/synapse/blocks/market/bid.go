package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Bid struct {
	Out struct {
		Bid synapse.Point
	}
}
