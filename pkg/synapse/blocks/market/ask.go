package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Ask struct {
	Out struct {
		Ask synapse.Point
	}
}
