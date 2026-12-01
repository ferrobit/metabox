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
	"orion.io/tools/metabox/pkg/synapse/blocks/math"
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
		add[math.Const](registry),
		operations[synapse.Array[synapse.Point], synapse.Double](registry),
		operations[synapse.Double, synapse.Double](registry),
		operations[synapse.Array[synapse.Point], synapse.Array[synapse.Point]](registry),
		functions[synapse.Array[synapse.Point]](registry),
		functions[synapse.Double](registry),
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

// NOTE: The math blocks of two operands come in three variants: a series and a number (the first,
// shown while the block is open), two numbers and two series.
func operations[T, U math.Operand](registry *synapse.Registry) error {
	return errors.Join(
		add[math.Add[T, U]](registry),
		add[math.Sub[T, U]](registry),
		add[math.Mul[T, U]](registry),
		add[math.Div[T, U]](registry),
		add[math.Mod[T, U]](registry),
		add[math.Pow[T, U]](registry),
		add[math.Min[T, U]](registry),
		add[math.Max[T, U]](registry),
	)
}

func functions[T math.Operand](registry *synapse.Registry) error {
	return errors.Join(
		add[math.Neg[T]](registry),
		add[math.Abs[T]](registry),
		add[math.Sign[T]](registry),
		add[math.Sqrt[T]](registry),
		add[math.Ln[T]](registry),
		add[math.Log[T]](registry),
		add[math.Exp[T]](registry),
		add[math.Floor[T]](registry),
		add[math.Ceil[T]](registry),
		add[math.Round[T]](registry),
		add[math.Trunc[T]](registry),
		add[math.Sin[T]](registry),
		add[math.Cos[T]](registry),
		add[math.Tan[T]](registry),
		add[math.Asin[T]](registry),
		add[math.Acos[T]](registry),
		add[math.Atan[T]](registry),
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
		add[transform.Filter](registry),
		add[transform.Restore](registry),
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
		add[chart.Pane](registry),
		add[chart.Line](registry),
		add[chart.Curve](registry),
		add[chart.Spectrum](registry),
	)
}
