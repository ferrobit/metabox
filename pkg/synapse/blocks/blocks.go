package blocks

import (
	"errors"
	"fmt"
	"reflect"

	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/average"
	"orion.io/tools/metabox/pkg/synapse/blocks/chart"
	"orion.io/tools/metabox/pkg/synapse/blocks/cycles"
	"orion.io/tools/metabox/pkg/synapse/blocks/generic"
	"orion.io/tools/metabox/pkg/synapse/blocks/logic"
	"orion.io/tools/metabox/pkg/synapse/blocks/market"
	"orion.io/tools/metabox/pkg/synapse/blocks/series"
	"orion.io/tools/metabox/pkg/synapse/blocks/trade"
	"orion.io/tools/metabox/pkg/synapse/blocks/transform"
)

func NewRegistry() (*synapse.Registry, error) {
	if registry, err := synapse.NewRegistry(); err != nil {
		return nil, fmt.Errorf("failed to create block registry: %w", err)
	} else if err = errors.Join(
		sources(registry),
		plain[synapse.Double](registry),
		plain[synapse.Point](registry),
		plain[synapse.Tick](registry),
		single(registry),
		cyclic(registry),
		trading(registry),
		sinks(registry),
	); err != nil {
		return nil, fmt.Errorf("failed to register blocks: %w", err)
	} else {
		return registry, nil
	}
}

func add[B any, P interface {
	*B
	synapse.Block
}](registry *synapse.Registry) error {
	return registry.Register(reflect.TypeFor[B]())
}

func plain[T any](registry *synapse.Registry) error {
	return errors.Join(
		add[generic.Accum[T]](registry),
	)
}

func sources(registry *synapse.Registry) error {
	return errors.Join(
		add[market.Bid](registry),
		add[market.Ask](registry),
		add[market.Tick](registry),
	)
}

func single(registry *synapse.Registry) error {
	return errors.Join(
		add[series.Bars](registry),
		add[average.SMA](registry),
		add[transform.Fourier](registry),
		add[transform.Wavelet](registry),
		add[logic.Cross](registry),
	)
}

func cyclic(registry *synapse.Registry) error {
	return errors.Join(
		add[cycles.Samples](registry),
		add[cycles.Dip](registry),
		add[cycles.Lowpass](registry),
		add[cycles.Noise](registry),
	)
}

func trading(registry *synapse.Registry) error {
	return errors.Join(
		add[trade.Trade](registry),
		add[trade.Trail](registry),
		add[trade.Swing](registry),
	)
}

func sinks(registry *synapse.Registry) error {
	return errors.Join(
		add[chart.Spectrum](registry),
		add[chart.Line](registry),
	)
}
