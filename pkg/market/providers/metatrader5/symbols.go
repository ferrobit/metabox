package metatrader5

type EnumDayOfWeek Int
type EnumSymbolInfoInteger Int
type EnumSymbolInfoDouble Int
type EnumSymbolInfoString Int
type EnumSymbolChartMode Int
type EnumSymbolTradeMode Int
type EnumSymbolTradeExecution Int
type EnumSymbolCalcMode Int
type EnumSymbolOrderGtcMode Int
type EnumSymbolSwapMode Int
type EnumSymbolOptionMode Int
type EnumSymbolOptionRight Int
type EnumSymbolSector Int
type EnumSymbolIndustry Int
type EnumTickFlags Int
type EnumSymbolOrderFlags Int
type EnumSymbolFillingFlags Int
type EnumSymbolExpirationFlags Int

type Symbols interface {
	SymbolsTotal(selected bool) Int
	SymbolName(index Int, selected bool) string
	SymbolSelect(name string, selection bool) bool
	SymbolExist(name string, isCustom *bool) bool
	SymbolIsSynchronized(name string) bool
	SymbolInfoTick(symbol string, tick *MqlTick) bool
	SymbolInfoSessionQuote(symbol string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to *Datetime) bool
	SymbolInfoSessionTrade(symbol string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to *Datetime) bool
	SymbolInfoMarginRate(symbol string, orderType EnumOrderType, initial, maintenance *Double) bool
	SymbolInfoInteger(symbol string, property EnumSymbolInfoInteger) Long
	SymbolInfoIntegerValue(symbol string, property EnumSymbolInfoInteger, value *Long) bool
	SymbolInfoDouble(symbol string, property EnumSymbolInfoDouble) Double
	SymbolInfoDoubleValue(symbol string, property EnumSymbolInfoDouble, value *Double) bool
	SymbolInfoString(symbol string, property EnumSymbolInfoString) string
	SymbolInfoStringValue(symbol string, property EnumSymbolInfoString, value *string) bool
}

type SymbolsStub struct{}

const (
	Sunday    EnumDayOfWeek = 0
	Monday    EnumDayOfWeek = 1
	Tuesday   EnumDayOfWeek = 2
	Wednesday EnumDayOfWeek = 3
	Thursday  EnumDayOfWeek = 4
	Friday    EnumDayOfWeek = 5
	Saturday  EnumDayOfWeek = 6
)

const (
	SymbolSubscriptionDelay EnumSymbolInfoInteger = iota
	SymbolSector
	SymbolIndustry
	SymbolCustom
	SymbolBackgroundColor
	SymbolChartMode
	SymbolExist
	SymbolSelect
	SymbolVisible
	SymbolSessionDeals
	SymbolSessionBuyOrders
	SymbolSessionSellOrders
	SymbolVolume
	SymbolVolumehigh
	SymbolVolumelow
	SymbolTime
	SymbolTimeMsc
	SymbolDigits
	SymbolSpreadFloat
	SymbolSpread
	SymbolTicksBookdepth
	SymbolTradeCalcMode
	SymbolTradeMode
	SymbolStartTime
	SymbolExpirationTime
	SymbolTradeStopsLevel
	SymbolTradeFreezeLevel
	SymbolTradeExemode
	SymbolSwapMode
	SymbolSwapRollover3days
	SymbolMarginHedgedUseLeg
	SymbolExpirationMode
	SymbolFillingMode
	SymbolOrderMode
	SymbolOrderGtcMode
	SymbolOptionMode
	SymbolOptionRight
)

const (
	SymbolBid EnumSymbolInfoDouble = iota
	SymbolBidhigh
	SymbolBidlow
	SymbolAsk
	SymbolAskhigh
	SymbolAsklow
	SymbolLast
	SymbolLasthigh
	SymbolLastlow
	SymbolVolumeReal
	SymbolVolumehighReal
	SymbolVolumelowReal
	SymbolOptionStrike
	SymbolPoint
	SymbolTradeTickValue
	SymbolTradeTickValueProfit
	SymbolTradeTickValueLoss
	SymbolTradeTickSize
	SymbolTradeContractSize
	SymbolTradeAccruedInterest
	SymbolTradeFaceValue
	SymbolTradeLiquidityRate
	SymbolVolumeMin
	SymbolVolumeMax
	SymbolVolumeStep
	SymbolVolumeLimit
	SymbolSwapLong
	SymbolSwapShort
	SymbolSwapSunday
	SymbolSwapMonday
	SymbolSwapTuesday
	SymbolSwapWednesday
	SymbolSwapThursday
	SymbolSwapFriday
	SymbolSwapSaturday
	SymbolMarginInitial
	SymbolMarginMaintenance
	SymbolSessionVolume
	SymbolSessionTurnover
	SymbolSessionInterest
	SymbolSessionBuyOrdersVolume
	SymbolSessionSellOrdersVolume
	SymbolSessionOpen
	SymbolSessionClose
	SymbolSessionAw
	SymbolSessionPriceSettlement
	SymbolSessionPriceLimitMin
	SymbolSessionPriceLimitMax
	SymbolMarginHedged
	SymbolPriceChange
	SymbolPriceVolatility
	SymbolPriceTheoretical
	SymbolPriceDelta
	SymbolPriceTheta
	SymbolPriceGamma
	SymbolPriceVega
	SymbolPriceRho
	SymbolPriceOmega
	SymbolPriceSensitivity
)

const (
	SymbolBasis EnumSymbolInfoString = iota
	SymbolCategory
	SymbolCountry
	SymbolSectorName
	SymbolIndustryName
	SymbolCurrencyBase
	SymbolCurrencyProfit
	SymbolCurrencyMargin
	SymbolBank
	SymbolDescription
	SymbolExchange
	SymbolFormula
	SymbolIsin
	SymbolPage
	SymbolPath
)

const (
	SymbolChartModeBid EnumSymbolChartMode = iota
	SymbolChartModeLast
)

const (
	SymbolTradeModeDisabled  EnumSymbolTradeMode = 0
	SymbolTradeModeLongonly  EnumSymbolTradeMode = 1
	SymbolTradeModeShortonly EnumSymbolTradeMode = 2
	SymbolTradeModeCloseonly EnumSymbolTradeMode = 3
	SymbolTradeModeFull      EnumSymbolTradeMode = 4
)

const (
	SymbolTradeExecutionRequest EnumSymbolTradeExecution = iota
	SymbolTradeExecutionInstant
	SymbolTradeExecutionMarket
	SymbolTradeExecutionExchange
)

const (
	SymbolCalcModeForex EnumSymbolCalcMode = iota
	SymbolCalcModeForexNoLeverage
	SymbolCalcModeFutures
	SymbolCalcModeCfd
	SymbolCalcModeCfdindex
	SymbolCalcModeCfdleverage
	SymbolCalcModeExchStocks
	SymbolCalcModeExchFutures
	SymbolCalcModeExchFuturesForts
	SymbolCalcModeExchBonds
	SymbolCalcModeExchStocksMoex
	SymbolCalcModeExchBondsMoex
	SymbolCalcModeServCollateral
)

const (
	SymbolOrdersGtc EnumSymbolOrderGtcMode = iota
	SymbolOrdersDaily
	SymbolOrdersDailyExcludingStops
)

const (
	SymbolSwapModeDisabled EnumSymbolSwapMode = iota
	SymbolSwapModePoints
	SymbolSwapModeCurrencySymbol
	SymbolSwapModeCurrencyMargin
	SymbolSwapModeCurrencyDeposit
	SymbolSwapModeCurrencyProfit
	SymbolSwapModeInterestCurrent
	SymbolSwapModeInterestOpen
	SymbolSwapModeReopenCurrent
	SymbolSwapModeReopenBid
)

const (
	SymbolOptionModeEuropean EnumSymbolOptionMode = iota
	SymbolOptionModeAmerican
)

const (
	SymbolOptionRightCall EnumSymbolOptionRight = iota
	SymbolOptionRightPut
)

const (
	SectorUndefined EnumSymbolSector = iota
	SectorBasicMaterials
	SectorCommunicationServices
	SectorConsumerCyclical
	SectorConsumerDefensive
	SectorCurrency
	SectorCurrencyCrypto
	SectorEnergy
	SectorFinancial
	SectorHealthcare
	SectorIndustrials
	SectorRealEstate
	SectorTechnology
	SectorUtilities
)

const (
	IndustryUndefined EnumSymbolIndustry = iota
	IndustryAgriculturalInputs
	IndustryAluminium
	IndustryBuildingMaterials
	IndustryChemicals
	IndustryCokingCoal
	IndustryCopper
	IndustryGold
	IndustryLumberWood
	IndustryIndustrialMetals
	IndustryPreciousMetals
	IndustryPaper
	IndustrySilver
	IndustrySpecialtyChemicals
	IndustrySteel
	IndustryAdvertising
	IndustryBroadcasting
	IndustryGamingMultimedia
	IndustryEntertainment
	IndustryInternetContent
	IndustryPublishing
	IndustryTelecom
	IndustryApparelManufacturing
	IndustryApparelRetail
	IndustryAutoManufacturers
	IndustryAutoParts
	IndustryAutoDealership
	IndustryDepartmentStores
	IndustryFootwearAccessories
	IndustryFurnishings
	IndustryGambling
	IndustryHomeImprovRetail
	IndustryInternetRetail
	IndustryLeisure
	IndustryLodging
	IndustryLuxuryGoods
	IndustryPackagingContainers
	IndustryPersonalServices
	IndustryRecreationalVehicles
	IndustryResidentConstruction
	IndustryResortsCasinos
	IndustryRestaurants
	IndustrySpecialtyRetail
	IndustryTextileManufacturing
	IndustryTravelServices
	IndustryBeveragesBrewers
	IndustryBeveragesNonAlco
	IndustryBeveragesWineries
	IndustryConfectioners
	IndustryDiscountStores
	IndustryEducationTrainig
	IndustryFarmProducts
	IndustryFoodDistribution
	IndustryGroceryStores
	IndustryHouseholdProducts
	IndustryPackagedFoods
	IndustryTobacco
	IndustryOilGasDrilling
	IndustryOilGasEp
	IndustryOilGasEquipment
	IndustryOilGasIntegrated
	IndustryOilGasMidstream
	IndustryOilGasRefining
	IndustryThermalCoal
	IndustryUranium
	IndustryExchangeTradedFund
	IndustryAssetsManagement
	IndustryBanksDiversified
	IndustryBanksRegional
	IndustryCapitalMarkets
	IndustryCloseEndFundDebt
	IndustryCloseEndFundEquity
	IndustryCloseEndFundForeign
	IndustryCreditServices
	IndustryFinancialConglomerate
	IndustryFinancialDataExchange
	IndustryInsuranceBrokers
	IndustryInsuranceDiversified
	IndustryInsuranceLife
	IndustryInsuranceProperty
	IndustryInsuranceReinsurance
	IndustryInsuranceSpecialty
	IndustryMortgageFinance
	IndustryShellCompanies
	IndustryBiotechnology
	IndustryDiagnosticsResearch
	IndustryDrugsManufacturers
	IndustryDrugsManufacturersSpec
	IndustryHealthcarePlans
	IndustryHealthInformation
	IndustryMedicalFacilities
	IndustryMedicalDevices
	IndustryMedicalDistribution
	IndustryMedicalInstruments
	IndustryPharmRetailers
	IndustryAerospaceDefense
	IndustryAirlines
	IndustryAirportsServices
	IndustryBuildingProducts
	IndustryBusinessEquipment
	IndustryConglomerates
	IndustryConsultingServices
	IndustryElectricalEquipment
	IndustryEngineeringConstruction
	IndustryFarmHeavyMachinery
	IndustryIndustrialDistribution
	IndustryInfrastructureOperations
	IndustryFreightLogistics
	IndustryMarineShipping
	IndustryMetalFabrication
	IndustryPollutionControl
	IndustryRailroads
	IndustryRentalLeasing
	IndustrySecurityProtection
	IndustrySpealityBusinessServices
	IndustrySpealityMachinery
	IndustryStuffingEmployment
	IndustryToolsAccessories
	IndustryTrucking
	IndustryWasteManagement
	IndustryRealEstateDevelopment
	IndustryRealEstateDiversified
	IndustryRealEstateServices
	IndustryReitDiversified
	IndustryReitHealtcare
	IndustryReitHotelMotel
	IndustryReitIndustrial
	IndustryReitMortage
	IndustryReitOffice
	IndustryReitResidental
	IndustryReitRetail
	IndustryReitSpeciality
	IndustryCommunicationEquipment
	IndustryComputerHardware
	IndustryConsumerElectronics
	IndustryElectronicComponents
	IndustryElectronicDistribution
	IndustryItServices
	IndustryScientificInstruments
	IndustrySemiconductorEquipment
	IndustrySemiconductors
	IndustrySoftwareApplication
	IndustrySoftwareInfrastructure
	IndustrySolar
	IndustryUtilitiesDiversified
	IndustryUtilitiesPowerproducers
	IndustryUtilitiesRenewable
	IndustryUtilitiesRegulatedElectric
	IndustryUtilitiesRegulatedGas
	IndustryUtilitiesRegulatedWater
	IndustryUtilitiesFirst
	IndustryUtilitiesLast
)

const (
	TickFlagBid    EnumTickFlags = 2
	TickFlagAsk    EnumTickFlags = 4
	TickFlagLast   EnumTickFlags = 8
	TickFlagVolume EnumTickFlags = 16
	TickFlagBuy    EnumTickFlags = 32
	TickFlagSell   EnumTickFlags = 64
)

const (
	SymbolOrderMarket    EnumSymbolOrderFlags = 1
	SymbolOrderLimit     EnumSymbolOrderFlags = 2
	SymbolOrderStop      EnumSymbolOrderFlags = 4
	SymbolOrderStopLimit EnumSymbolOrderFlags = 8
	SymbolOrderSl        EnumSymbolOrderFlags = 16
	SymbolOrderTp        EnumSymbolOrderFlags = 32
	SymbolOrderCloseby   EnumSymbolOrderFlags = 64
)

const (
	SymbolFillingFok EnumSymbolFillingFlags = 1
	SymbolFillingIoc EnumSymbolFillingFlags = 2
	SymbolFillingBoc EnumSymbolFillingFlags = 4
)

const (
	SymbolExpirationGtc          EnumSymbolExpirationFlags = 1
	SymbolExpirationDay          EnumSymbolExpirationFlags = 2
	SymbolExpirationSpecified    EnumSymbolExpirationFlags = 4
	SymbolExpirationSpecifiedDay EnumSymbolExpirationFlags = 8
)

var _ Symbols = SymbolsStub{}

func (self SymbolsStub) SymbolsTotal(selected bool) Int {
	panic("metatrader5.Symbols.SymbolsTotal is not implemented")
}

func (self SymbolsStub) SymbolName(index Int, selected bool) string {
	panic("metatrader5.Symbols.SymbolName is not implemented")
}

func (self SymbolsStub) SymbolSelect(name string, selection bool) bool {
	panic("metatrader5.Symbols.SymbolSelect is not implemented")
}

func (self SymbolsStub) SymbolExist(name string, isCustom *bool) bool {
	panic("metatrader5.Symbols.SymbolExist is not implemented")
}

func (self SymbolsStub) SymbolIsSynchronized(name string) bool {
	panic("metatrader5.Symbols.SymbolIsSynchronized is not implemented")
}

func (self SymbolsStub) SymbolInfoTick(symbol string, tick *MqlTick) bool {
	panic("metatrader5.Symbols.SymbolInfoTick is not implemented")
}

func (self SymbolsStub) SymbolInfoSessionQuote(symbol string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to *Datetime) bool {
	panic("metatrader5.Symbols.SymbolInfoSessionQuote is not implemented")
}

func (self SymbolsStub) SymbolInfoSessionTrade(symbol string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to *Datetime) bool {
	panic("metatrader5.Symbols.SymbolInfoSessionTrade is not implemented")
}

func (self SymbolsStub) SymbolInfoMarginRate(symbol string, orderType EnumOrderType,
	initial, maintenance *Double) bool {
	panic("metatrader5.Symbols.SymbolInfoMarginRate is not implemented")
}

func (self SymbolsStub) SymbolInfoInteger(symbol string, property EnumSymbolInfoInteger) Long {
	panic("metatrader5.Symbols.SymbolInfoInteger is not implemented")
}

func (self SymbolsStub) SymbolInfoIntegerValue(symbol string, property EnumSymbolInfoInteger,
	value *Long) bool {
	panic("metatrader5.Symbols.SymbolInfoIntegerValue is not implemented")
}

func (self SymbolsStub) SymbolInfoDouble(symbol string, property EnumSymbolInfoDouble) Double {
	panic("metatrader5.Symbols.SymbolInfoDouble is not implemented")
}

func (self SymbolsStub) SymbolInfoDoubleValue(symbol string, property EnumSymbolInfoDouble,
	value *Double) bool {
	panic("metatrader5.Symbols.SymbolInfoDoubleValue is not implemented")
}

func (self SymbolsStub) SymbolInfoString(symbol string, property EnumSymbolInfoString) string {
	panic("metatrader5.Symbols.SymbolInfoString is not implemented")
}

func (self SymbolsStub) SymbolInfoStringValue(symbol string, property EnumSymbolInfoString,
	value *string) bool {
	panic("metatrader5.Symbols.SymbolInfoStringValue is not implemented")
}
