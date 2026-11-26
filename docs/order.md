# Position manager (`pkg/market/order`)

The MetaTrader 5 account is netting: one real position per symbol. `order.Manager` serves one
symbol (`Config.Symbol`: name, digits, point, volume limits and step, stops level), keeps any
number of positions of it and maps their sum onto that single real position through
`mt5.API`. Create one manager, with its own storage folder, per symbol. Prices of stops are
normalized to the symbol digits.

## Cycle

1. `Manager.Tick(tick)`
   - reads the real position and compares it with the expected net volume; if the server
     closed it (stop loss, take profit, stop out, manual trade), the matching positions are
     closed with the price and reason of the server deal;
   - spreads the swap change over open positions of the net direction by volume;
   - checks stop loss, take profit, trailing stop and trailing take profit of every open
     position and closes the triggered ones at the current price.
2. The trading robot reads positions (`State`, `Reason`, prices, profit) and opens, closes or
   modifies them.
3. `Manager.Sync()` sends at most one `TRADE_ACTION_DEAL` for the difference between the net
   volume of all positions and the real one, then one `TRADE_ACTION_SLTP` with the limits.

## Positions

- `Open(Request)` returns `*Position` in state `Pending`; `Sync` makes it `Open` at the deal
  price (positions netted inside the manager get the current quote).
- A position has its own ticket (persistent counter), `Comment` (31 bytes) and `Label`
  (63 bytes, free identifier of the robot or reason).
- `Modify`, `SetStopLoss`, `SetTakeProfit`, `SetTrailingStop(distance, step)`,
  `SetTrailingTakeProfit(callback)`, `Close`, `ClosePartial`.
- A closed position never reopens. The manager archives it and drops its pointer; the robot
  is the last owner.
- Trailing take profit: touching the take profit starts tracking the best price; the
  position closes when the price retreats by `callback`.

## Real limits

- Stop loss of the real position = the farthest stop loss of the positions in the net
  direction; none if any of them has no stop loss.
- Take profit = the farthest take profit; none if any of them has no take profit or uses a
  trailing take profit.
- Nearer limits and positions against the net direction are executed by the manager.
- Limits closer than `StopsLevel` points to the price are not sent.

## Storage

`Storage` has `Load`, `Save`, `Archive` and `Log`. `FileStorage` keeps:

- `positions.dat`: snapshot of open and pending positions and counters, written via a
  temporary file and rename;
- `archive/`: `sequence` database of `Closing` records keyed by closing number;
- `syncs/`: `sequence` database of `SyncEntry` records keyed by request number (intent, then
  result with server tickets).

Every deal carries `Magic` from the config and `Comment` `mb:<request number>`. Pending
positions store that number before the deal is sent; after a restart `New` finds the deal in
the server history by the comment and opens them at its price.
