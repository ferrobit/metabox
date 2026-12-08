package providers

import (
	"net/http"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/providers/binance"
	"orion.io/tools/metabox/pkg/market/import/providers/bybit"
	"orion.io/tools/metabox/pkg/market/import/providers/databento"
	"orion.io/tools/metabox/pkg/market/import/providers/dukascopy"
	"orion.io/tools/metabox/pkg/market/import/providers/exness"
	"orion.io/tools/metabox/pkg/market/import/providers/finam"
	"orion.io/tools/metabox/pkg/market/import/providers/generic"
	"orion.io/tools/metabox/pkg/market/import/providers/histdata"
	"orion.io/tools/metabox/pkg/market/import/providers/kibot"
	"orion.io/tools/metabox/pkg/market/import/providers/kraken"
	"orion.io/tools/metabox/pkg/market/import/providers/lean"
	"orion.io/tools/metabox/pkg/market/import/providers/metatrader4"
	"orion.io/tools/metabox/pkg/market/import/providers/metatrader5"
	"orion.io/tools/metabox/pkg/market/import/providers/moex"
	"orion.io/tools/metabox/pkg/market/import/providers/ninjatrader"
	"orion.io/tools/metabox/pkg/market/import/providers/okx"
	"orion.io/tools/metabox/pkg/market/import/providers/polygon"
	"orion.io/tools/metabox/pkg/market/import/providers/tardis"
	"orion.io/tools/metabox/pkg/market/import/providers/truefx"
)

func NewFactory() *imports.Factory {
	return imports.NewFactory([]imports.Importer{
		dukascopy.Importer{},
		histdata.Importer{},
		truefx.Importer{},
		exness.Importer{},
		metatrader5.Importer{},
		metatrader5.TKCImporter{},
		ninjatrader.Importer{},
		lean.Importer{},
		kibot.Importer{},
		polygon.TradesImporter{},
		polygon.QuotesImporter{},
		databento.Importer{},
		binance.Importer{},
		bybit.Importer{},
		okx.Importer{},
		kraken.Importer{},
		tardis.TradesImporter{},
		tardis.QuotesImporter{},
		finam.Importer{},
		moex.OrderLogImporter{},
		metatrader5.BarsImporter{},
		metatrader5.HCCImporter{},
		metatrader5.HCSImporter{},
		metatrader4.BarsImporter{},
		histdata.BarsImporter{},
		finam.BarsImporter{},
		dukascopy.BarsImporter{},
		binance.KlinesImporter{},
		okx.CandlesImporter{},
		kibot.BarsImporter{},
		generic.Importer{},
	})
}

func NewSources() []download.Source {
	return []download.Source{
		histdata.NewSource(&http.Client{Timeout: histdata.Timeout}, histdata.URL, histdata.Pause),
		dukascopy.NewSource(&http.Client{Timeout: dukascopy.Timeout}, dukascopy.Feed, dukascopy.List,
			dukascopy.Workers, dukascopy.Retry),
		exness.NewSource(&http.Client{Timeout: exness.Timeout}, exness.Ticks),
		binance.NewSource(&http.Client{Timeout: binance.Timeout}, binance.Files, binance.Bucket),
		bybit.NewSource(bybit.NewClient(), bybit.Trading, bybit.Workers),
		okx.NewSource(&http.Client{Timeout: okx.Timeout}, okx.API, okx.Pause),
	}
}
