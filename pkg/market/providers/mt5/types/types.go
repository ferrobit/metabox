package types

import "orion.io/tools/metabox/pkg/market/quote"

// NOTE: Declarations follow pkg/ports/mql5/include/mql5book.mqh; descriptions are there.
// NOTE: Constants with real values are in constants.go, exported by experts/metabox/constants.mq5.
type Char int8
type Uchar uint8
type Short int16
type Ushort uint16
type Int = quote.Int
type Uint uint32
type Color int32
type Float float32
type Long = quote.Long
type Ulong uint64
type Datetime = quote.Datetime
type Double = quote.Double
type Complex complex128
type MqlRates = quote.MqlRate

type EnumInitRetcode Int
type EnumOrderState Int
type EnumDealType Int
type EnumTradeTransactionType Int

type MqlTradeTransaction struct {
	Deal           Ulong
	Order          Ulong
	Symbol         string
	Type           EnumTradeTransactionType
	OrderType      EnumOrderType
	OrderState     EnumOrderState
	DealType       EnumDealType
	TimeType       EnumOrderTypeTime
	TimeExpiration Datetime
	Price          Double
	PriceTrigger   Double
	PriceSl        Double
	PriceTp        Double
	Volume         Double
	Position       Ulong
	PositionBy     Ulong
}

type Scalar interface {
	Double | Float | Complex
}
