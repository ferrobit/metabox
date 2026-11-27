package desk

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/market/quote"
)

const (
	DefaultDigits   = 5
	MaxDigits       = 8
	DigitsSample    = 512
	DigitsTolerance = 1e-4
	MinBaseLength   = 2
)

var fiatCurrencies = []string{"USD", "EUR", "GBP", "JPY", "CHF", "CAD", "AUD", "NZD", "SEK", "NOK",
	"DKK", "PLN", "CZK", "HUF", "TRY", "ZAR", "MXN", "SGD", "HKD", "CNH", "CNY", "RUB", "INR",
	"BRL", "KRW", "ILS", "THB"}

var quoteCurrencies = []string{"FDUSD", "USDT", "USDC", "BUSD", "TUSD", "DAI", "BTC", "ETH", "BNB"}

var stableCurrencies = map[string]string{"FDUSD": "USD", "USDT": "USD", "USDC": "USD",
	"BUSD": "USD", "TUSD": "USD", "DAI": "USD"}

var metalContracts = map[string]float64{"XAU": 100, "XAG": 5000, "XPT": 100, "XPD": 100}

func priceDigits(price float64) int {
	scale := 1.0
	for digits := range MaxDigits {
		if scaled := price * scale; math.Abs(scaled-math.Round(scaled)) < DigitsTolerance {
			return digits
		}
		scale *= 10
	}
	return MaxDigits
}

func tickDigits(ticks []quote.Tick) int {
	result, found := 0, false
	for index := range min(len(ticks), DigitsSample) {
		for _, price := range [2]quote.Double{ticks[index].Price.Bid, ticks[index].Price.Ask} {
			if price > 0 {
				result, found = max(result, priceDigits(float64(price))), true
			}
		}
	}
	if !found {
		return DefaultDigits
	}
	return result
}

func rateDigits(rates []quote.MqlRate) int {
	result, found := 0, false
	for index := range min(len(rates), DigitsSample) {
		rate := &rates[index]
		for _, price := range [4]quote.Double{rate.Open, rate.High, rate.Low, rate.Close} {
			if price > 0 {
				result, found = max(result, priceDigits(float64(price))), true
			}
		}
	}
	if !found {
		return DefaultDigits
	}
	return result
}

func splitPair(name string) (string, string, bool) {
	for _, list := range [2][]string{quoteCurrencies, fiatCurrencies} {
		for _, currency := range list {
			if base, ok := strings.CutSuffix(name, currency); ok && len(base) >= MinBaseLength &&
				!strings.ContainsAny(base, ".-_ ") {
				return base, currency, true
			}
		}
	}
	return "", "", false
}

func terminalNames(symbol, provider string, data quote.Data, timeframe string) []string {
	base := symbol
	if suffix := "." + timeframe; data == quote.DataCandles && timeframe != "" &&
		len(symbol) > len(suffix) && strings.EqualFold(symbol[len(symbol)-len(suffix):], suffix) {
		base = symbol[:len(symbol)-len(suffix)]
	}
	result := []string{base}
	if symbol != base {
		result = append(result, symbol)
	}
	return append(result, symbol+"."+strings.ToUpper(provider))
}

func makeSpec(name string, digits int) virtual.Symbol {
	result := virtual.DefaultSymbol(name)
	result.Digits = types.Int(digits)
	result.CurrencyBase, result.CurrencyProfit = "", ""
	pair, _, _ := strings.Cut(strings.ToUpper(name), ".")
	pair, _, _ = strings.Cut(pair, catalog.VariantSeparator)
	base, profit, ok := splitPair(pair)
	if stable, found := stableCurrencies[profit]; found {
		profit = stable
	}
	if contract, found := metalContracts[base]; ok && found {
		result.CurrencyBase, result.CurrencyProfit = base, profit
		result.ContractSize = types.Double(contract)
		result.CalcMode = types.SymbolCalcModeCfdleverage
	} else if ok && slices.Contains(fiatCurrencies, base) && slices.Contains(fiatCurrencies, profit) {
		result.CurrencyBase, result.CurrencyProfit = base, profit
	} else {
		result.CurrencyBase, result.CurrencyProfit = base, profit
		result.ContractSize = 1
		result.CalcMode = types.SymbolCalcModeCfdleverage
	}
	return result
}

func convertible(specs []virtual.Symbol, source, target string) bool {
	if source == "" || source == target {
		return true
	}
	return slices.ContainsFunc(specs, func(spec virtual.Symbol) bool {
		return spec.CurrencyBase == source && spec.CurrencyProfit == target ||
			spec.CurrencyBase == target && spec.CurrencyProfit == source
	})
}

func resolveCurrencies(specs []virtual.Symbol, currency string) []string {
	var result []string
	source := slices.Clone(specs)
	for index := range specs {
		spec := &specs[index]
		if profit := spec.CurrencyProfit; !convertible(source, profit, currency) {
			result = append(result, fmt.Sprintf("%v: no symbol converts %v to %v, the profit is "+
				"counted in %v without conversion", spec.Name, profit, currency, currency))
			spec.CurrencyProfit = currency
		}
		if spec.CalcMode == types.SymbolCalcModeForex &&
			!convertible(source, spec.CurrencyBase, currency) {
			spec.CalcMode = types.SymbolCalcModeCfdleverage
			spec.CurrencyMargin = spec.CurrencyProfit
		}
	}
	return result
}
