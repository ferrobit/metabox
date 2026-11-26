package order

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

type Datetime = types.Datetime
type Double = types.Double
type Int = types.Int
type Long = types.Long
type Uint = types.Uint
type Ulong = types.Ulong
type EnumOrderType = types.EnumOrderType
type EnumOrderTypeFilling = types.EnumOrderTypeFilling
type EnumTradeRequestActions = types.EnumTradeRequestActions
type MqlTick = types.MqlTick
type MqlTradeRequest = types.MqlTradeRequest
type MqlTradeResult = types.MqlTradeResult

const (
	OrderTypeBuy  = types.OrderTypeBuy
	OrderTypeSell = types.OrderTypeSell
)
