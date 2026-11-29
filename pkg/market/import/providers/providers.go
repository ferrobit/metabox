package providers

import imports "orion.io/tools/metabox/pkg/market/import"

func NewFactory() *imports.Factory {
	return imports.NewFactory([]imports.Importer{
		dukascopyImporter{},
		histDataImporter{},
		trueFXImporter{},
		exnessImporter{},
		metaTrader5Importer{},
		ninjaTraderImporter{},
		leanImporter{},
		kibotImporter{},
		polygonTradesImporter{},
		polygonQuotesImporter{},
		databentoImporter{},
		binanceImporter{},
		bybitImporter{},
		krakenImporter{},
		tardisTradesImporter{},
		tardisQuotesImporter{},
		finamImporter{},
		moexOrderLogImporter{},
		metaTrader5BarsImporter{},
		metaTrader4BarsImporter{},
		histDataBarsImporter{},
		finamBarsImporter{},
		dukascopyBarsImporter{},
		binanceKlinesImporter{},
		kibotBarsImporter{},
		ohlcImporter{},
	})
}
