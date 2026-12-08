"use strict";

// NOTE: Model of the trading desk. Most of it is a demo: terminals, live quotes, robots, test runs,
// positions and orders are generated in the browser, so that the interface can be designed before
// the server gets these APIs. The provider catalog repeats the sources of docs/tick_samples/README.md.
// Terminal emulators are real: they live on the server (pkg/desk, /api/desk) and are mirrored into
// the same model, see the "Terminal emulators" part below. The demo can be switched off (Settings →
// Miscellaneous, see setDemo): then the model holds only what the server has.
const desk = (() => {
  const DEMO_KEY = "metabox.demo";
  const TICKING_KEY = "metabox.demo.ticking";
  const CUSTOM_PROVIDERS_KEY = "metabox.providers.custom";
  const TICK_MILLISECONDS = 500;
  const DEMO_NOW = Date.UTC(2026, 10, 26, 10, 30, 0);
  const HISTORY_TICKS = 6000;
  const HISTORY_CANDLES = 1200;
  const CURVE_POINTS = 160;
  const JOURNAL_LIMIT = 400;
  const MARK_PERIODS = { candles: [9, 26], ticks: [240, 720] };
  const MARK_NOTE_EVERY = 23;
  const MARK_NOTES = [
    ["info", "Trailing stop moved", () => "The stop loss of the position moved to breakeven after the price went " +
      "15 points in profit.", null],
    ["warning", "Spread is wide", (symbol, seeded) => `The spread widened to ${14 + Math.floor(seeded * 30)} points, ` +
      "the limit is 12. New entries wait until it narrows.",
      ["spreadGuard", "Pause entries on a wide spread", "The robot skips signals while the spread is above its limit."]],
    ["warning", "Volatility spike", (symbol, seeded) => `The range of the last bars is ${(2.4 + seeded * 2).toFixed(1)}× ` +
      "the average. The position size is cut by half.",
      ["volatilityGuard", "Reduce size on volatility spikes", "Halves the volume while the market is too fast."]],
    ["info", "News filter", () => "High-impact news is due in 15 minutes. New entries are blocked until it passes.",
      ["newsFilter", "News filter", "Blocks new entries around scheduled high-impact news."]],
    ["error", "Order rejected", (symbol, seeded) => `The server rejected buy 0.50 ${symbol}: not enough free margin ` +
      `(needed ${(900 + seeded * 400).toFixed(2)}, free ${(500 + seeded * 300).toFixed(2)}).`, null],
    ["success", "Take profit reached", (symbol, seeded) => "The position was closed by take profit, " +
      `+${(18 + seeded * 60).toFixed(2)}.`, null],
    ["info", "Parameters reloaded", () => "Inputs were changed on the fly: the new values apply from the next bar.",
      null],
  ];
  const TIMEFRAMES = { m1: 60, m5: 300, m15: 900, m30: 1800, h1: 3600, h4: 14400, d1: 86400 };
  const FRAME_UNITS = { s: 1, m: 60, h: 3600, d: 86400, w: 604800, mn: 2592000 };
  const REMOTE_API = "/api/desk";
  const REMOTE_DATA = "/api/test/providers";
  const REMOTE_POLL = 1000;
  const REMOTE_RETRY = 10000;
  const PLOT_WATCH = 5000;
  const PLOT_LIMIT = 1 << 18;
  const REMOTE_PROVIDER = "metatrader5";
  const REMOTE_LINK = "emulator";
  // NOTE: A demo terminal of the server makes its own ticks by the clock: the MetaTrader terminals of the
  // demo are such terminals, so robots of the server really trade on them.
  const DEMO_KIND = "demo";
  // NOTE: A MetaTrader terminal of the server is a real MetaTrader 5 with the connector expert of the app on a
  // chart: the server listens on its UDP port and mirrors its account, symbols and quotes.
  const MT5_KIND = "mt5";
  const MT5_LINK = "remote";
  const MT5_STATUS = { running: "connected", connecting: "connecting" };
  const PING_TIMEOUT = 3;
  // NOTE: A list shows how long the connector is in its current event from this many milliseconds on.
  const BUSY_SHOWN = 1000;
  const REMOTE_STATUS = { running: "connected", finished: "connected" };
  const SPEED_MAX = -1;
  const BENCH_ACCOUNT = { balance: 1000, currency: "USD", leverage: 500, hedging: false, speed: SPEED_MAX };
  const BENCH_NAME = 48;
  const REMOTE_ROBOT_STATUS = { running: "running", error: "error" };
  const REMOTE_NOTES = { paused: "paused", finished: "test data is over", stopped: "stopped" };
  // NOTE: The codicon of a breakpoint (circle-large, as on its button): the label of its line on a chart.
  const BREAK_GLYPH = "\uebb5";
  const REMOTE_WINDOW = 20 * 60000;
  const REMOTE_WINDOW_GROWTH = 8;
  const REMOTE_WINDOW_TRIES = 4;
  const REMOTE_WINDOW_ENOUGH = 500;
  const REMOTE_PAGES = 32;
  const SPEEDS = [[1, "×1, real time"], [10, "×10"], [60, "×60, a minute per second"], [600, "×600"],
    [3600, "×3600, an hour per second"], [SPEED_MAX, "Maximum"]];
  const LOG_LIMIT = 200;

  const PROVIDERS = [
    ["dukascopy", "Dukascopy", "https://www.dukascopy.com", "broker", ["Forex", "CFD"], "",
      "Swiss bank and broker. Free tick history of FX pairs and CFDs, exported as CSV."],
    ["histdata", "HistData.com", "https://www.histdata.com", "vendor", ["Forex"], "",
      "Free archive of FX quotes: ticks and one-minute bars in monthly files."],
    ["truefx", "TrueFX", "https://www.truefx.com", "vendor", ["Forex"], "",
      "Free tick quotes of the major FX pairs in monthly archives."],
    ["exness", "Exness", "https://www.exness.com", "broker", ["Forex", "CFD"], "",
      "Broker. Free bid and ask ticks of FX pairs, metals and indices since 2015, monthly archives."],
    ["metatrader5", "MetaTrader 5", "https://www.metatrader5.com", "platform",
      ["Forex", "CFD", "Futures", "Stocks"], "bridge",
      "Trading platform of MetaQuotes. Any broker symbol: exported ticks and bars, and live " +
      `trading through the ${APP_NAME} bridge (a DLL in the terminal or UDP).`],
    ["metatrader4", "MetaTrader 4", "https://www.metatrader4.com", "platform", ["Forex", "CFD"], "",
      "The older MetaQuotes platform. One-minute bars exported from the history center."],
    ["ninjatrader", "NinjaTrader 8", "https://ninjatrader.com", "platform",
      ["Futures", "Forex", "Stocks"], "",
      "Futures trading platform. Exports last, bid and ask ticks of an instrument as text files."],
    ["lean", "QuantConnect LEAN", "https://www.quantconnect.com", "platform", ["Stocks", "Futures", "Crypto"], "",
      "Open-source algorithmic trading engine with its own compact data files."],
    ["kibot", "Kibot", "https://www.kibot.com", "vendor", ["Stocks", "ETF", "Futures", "Forex"], "",
      "Paid historical data of US stocks, ETFs, futures and FX: ticks with bid and ask, minute bars."],
    ["polygon", "Polygon.io / Massive", "https://polygon.io", "vendor",
      ["Stocks", "Options", "Crypto", "Forex", "Futures"], "",
      "Market data vendor. Flat files with trades and NBBO quotes of the US markets."],
    ["databento", "Databento", "https://databento.com", "vendor", ["Stocks", "Futures", "Options"], "",
      "Market data vendor with nanosecond time stamps: US equities, CME futures and options."],
    ["binance", "Binance", "https://www.binance.com", "exchange", ["Crypto"], "",
      "Crypto exchange. Public archive of spot and futures trades and klines."],
    ["bybit", "Bybit", "https://www.bybit.com", "exchange", ["Crypto"], "",
      "Crypto derivatives exchange. Public trading history in daily files."],
    ["okx", "OKX", "https://www.okx.com", "exchange", ["Crypto"], "",
      "Crypto exchange. Trades and one-minute candles of spot and swaps in monthly archives."],
    ["kraken", "Kraken", "https://www.kraken.com", "exchange", ["Crypto"], "",
      "Crypto exchange. Downloadable time and sales, one file per currency pair."],
    ["tardis", "Tardis.dev", "https://tardis.dev", "vendor", ["Crypto"], "",
      "Vendor of tick-level crypto data of more than forty venues: trades and quotes."],
    ["finam", "Finam", "https://www.finam.ru", "broker", ["Stocks", "Futures", "Forex"], "",
      "Russian broker. Export of trades and bars of the Moscow Exchange instruments."],
    ["moex", "Moscow Exchange", "https://www.moex.com", "exchange", ["Stocks", "Bonds", "Forex"], "",
      "The exchange itself: full order log files of the stock and currency markets."],
    ["generic", "Other sources", "https://stooq.com", "custom", ["Any"], "",
      "Files of no particular provider: any CSV whose header names the date and the prices."],
  ];

  const PROVIDER_KINDS = { broker: "Broker", exchange: "Exchange", vendor: "Data vendor", platform: "Trading platform",
    custom: "Custom" };

  const SYMBOLS = {
    EURUSD: ["Euro vs US Dollar", "Forex", 5, 1.08412, 100000, 8],
    GBPUSD: ["British Pound vs US Dollar", "Forex", 5, 1.26735, 100000, 11],
    USDJPY: ["US Dollar vs Japanese Yen", "Forex", 3, 151.284, 660, 9],
    AUDUSD: ["Australian Dollar vs US Dollar", "Forex", 5, 0.6512, 100000, 9],
    USDCHF: ["US Dollar vs Swiss Franc", "Forex", 5, 0.88245, 113000, 12],
    USDCAD: ["US Dollar vs Canadian Dollar", "Forex", 5, 1.3987, 71500, 13],
    EURJPY: ["Euro vs Japanese Yen", "Forex", 3, 164.015, 660, 14],
    GBPJPY: ["British Pound vs Japanese Yen", "Forex", 3, 191.73, 660, 19],
    XAUUSD: ["Gold vs US Dollar", "Metals", 2, 2643.85, 100, 22],
    XAGUSD: ["Silver vs US Dollar", "Metals", 3, 30.412, 5000, 25],
    US500: ["S&P 500 index", "Indices", 1, 5987.4, 10, 5],
    GER40: ["DAX 40 index", "Indices", 1, 19312.5, 1, 12],
    BRENT: ["Brent crude oil", "Energy", 2, 72.84, 1000, 4],
    BTCUSDT: ["Bitcoin perpetual", "Crypto", 1, 94850.5, 1, 5],
    ETHUSDT: ["Ethereum perpetual", "Crypto", 2, 3342.18, 1, 4],
    SOLUSDT: ["Solana perpetual", "Crypto", 3, 238.415, 1, 12],
    BNBUSDT: ["BNB perpetual", "Crypto", 2, 652.34, 1, 5],
    XRPUSDT: ["XRP perpetual", "Crypto", 4, 1.4382, 100, 3],
    SBER: ["Sberbank", "Stocks", 2, 236.48, 0.1, 3],
    GAZP: ["Gazprom", "Stocks", 2, 124.35, 0.1, 4],
    LKOH: ["Lukoil", "Stocks", 1, 6872.5, 0.01, 15],
    "Si-12.26": ["USD/RUB futures", "Futures", 0, 103480, 0.01, 4],
    "RTS-12.26": ["RTS index futures", "Futures", 0, 78350, 0.02, 20],
  };

  const TERMINALS = [
    { id: "mt5-main", name: "MT5 Main", provider: "metatrader5", link: "direct", address: "metabox.dll",
      server: "Demo-Server", account: "50218844", mode: "demo", status: "connected", ping: 14, currency: "USD",
      rate: 1, balance: 25000, leverage: "1:100",
      symbols: ["EURUSD", "GBPUSD", "USDJPY", "AUDUSD", "USDCHF", "USDCAD", "XAUUSD", "XAGUSD", "US500", "GER40"] },
    { id: "mt5-hedge", name: "MT5 Hedge", provider: "metatrader5", link: "remote", address: "192.168.1.20:9200",
      server: "Live-Server-2", account: "70114290", mode: "real", status: "connected", ping: 38, currency: "USD",
      rate: 1, balance: 12400, leverage: "1:30", symbols: ["EURUSD", "EURJPY", "GBPJPY", "XAUUSD", "BRENT"] },
    { id: "binance-futures", name: "Binance Futures", provider: "binance", link: "api",
      address: "fapi.binance.com", server: "USD-M futures", account: "main", mode: "real", status: "connected",
      ping: 61, currency: "USDT", rate: 1, balance: 8300, leverage: "1:10",
      symbols: ["BTCUSDT", "ETHUSDT", "SOLUSDT", "BNBUSDT", "XRPUSDT"] },
    { id: "moex-finam", name: "MOEX via Finam", provider: "finam", link: "api", address: "trade-api.finam.ru",
      server: "Moscow Exchange", account: "K-204418", mode: "real", status: "disconnected", ping: 0,
      currency: "RUB", rate: 0.0097, balance: 1250000, leverage: "1:1",
      symbols: ["SBER", "GAZP", "LKOH", "Si-12.26", "RTS-12.26"] },
  ];

  const ROBOTS = [
    { id: "ma-cross", name: "MA Cross", version: "1.4.2", style: "Trend",
      description: "Follows the trend: enters when the fast moving average crosses the slow one.",
      inputs: [["fast", "Fast period", 12], ["slow", "Slow period", 48], ["lots", "Volume, lots", 0.1],
        ["stop", "Stop loss, points", 350], ["take", "Take profit, points", 700]] },
    { id: "grid-master", name: "Grid Master", version: "2.0.1", style: "Grid",
      description: "Places a ladder of limit orders around the price and takes profit level by level.",
      inputs: [["step", "Grid step, points", 150], ["levels", "Levels", 8], ["lots", "Volume, lots", 0.05],
        ["basket", "Basket profit", 45]] },
    { id: "breakout", name: "Breakout Hunter", version: "0.9.7", style: "Breakout",
      description: "Trades the breakout of the range of the previous session.",
      inputs: [["session", "Range session", "Asia"], ["buffer", "Buffer, points", 30], ["lots", "Volume, lots", 0.2],
        ["trail", "Trailing stop, points", 200]] },
    { id: "mean-reversion", name: "Mean Reversion", version: "1.1.0", style: "Counter-trend",
      description: "Fades moves away from the Bollinger band and exits at the mean.",
      inputs: [["period", "Band period", 20], ["width", "Band width", 2.2], ["lots", "Volume, lots", 0.1],
        ["stop", "Stop loss, points", 400]] },
    { id: "night-scalper", name: "Night Scalper", version: "3.2.0", style: "Scalping",
      description: "Scalps the quiet hours with tight stops, closes everything before the next session.",
      inputs: [["from", "Start hour (UTC)", 21], ["to", "End hour (UTC)", 1], ["lots", "Volume, lots", 0.3],
        ["spread", "Max spread, points", 12]] },
    { id: "pairs", name: "Pairs Arbitrage", version: "0.5.3", style: "Arbitrage",
      description: "Trades the spread between two correlated instruments on one terminal.",
      inputs: [["second", "Second symbol", "GBPUSD"], ["entry", "Entry, sigma", 2], ["exit", "Exit, sigma", 0.5],
        ["lots", "Volume, lots", 0.1]] },
  ];

  const listeners = new Map();
  const quotes = new Map();
  const history = new Map();
  const model = { catalog: [], terminals: [], instances: [], runs: [], positions: [], orders: [], deals: [],
    journal: [], flags: {}, note: 0, ticket: 100412, run: 37, magic: 1006 };
  let demo = true;
  let ticking = true;
  let timer = 0;
  let base = DEMO_NOW;
  let started = 0;
  let next = random(20261126);
  const remote = { timer: 0, delay: 0, sequence: 0, applied: 0, notes: new Map(), plots: new Map(),
    demo: false };

  function random(seed) {
    let value = seed >>> 0;
    return () => {
      value = (value + 0x6d2b79f5) >>> 0;
      let mixed = Math.imul(value ^ (value >>> 15), 1 | value);
      mixed = (mixed + Math.imul(mixed ^ (mixed >>> 7), 61 | mixed)) ^ mixed;
      return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
    };
  }

  function seedOf(text) {
    let result = 2166136261;
    for (let index = 0; index < text.length; index++) {
      result = Math.imul(result ^ text.charCodeAt(index), 16777619);
    }
    return result >>> 0;
  }

  function round(value, digits) {
    const scale = 10 ** digits;
    return Math.round(value * scale) / scale;
  }

  function stored(key) {
    try {
      return localStorage.getItem(key);
    } catch (error) {
      return null;
    }
  }

  function switched(key, fallback) {
    const value = stored(key);
    return value === "on" || value === "off" ? value === "on" : fallback;
  }

  function store(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch (error) {
      return;
    }
  }

  // NOTE: A terminal emulator has its own clock: the time of the test data it replays.
  function now(owner) {
    const item = owner ? terminal(owner) : null;
    if (item && item.remote) {
      return item.clock;
    }
    return ticking ? base + (Date.now() - started) : base;
  }

  function on(name, listener) {
    if (!listeners.has(name)) {
      listeners.set(name, new Set());
    }
    listeners.get(name).add(listener);
    return () => listeners.get(name).delete(listener);
  }

  function emit(name, detail) {
    for (const listener of listeners.get(name) || []) {
      listener(detail);
    }
  }

  function spec(symbol, owner) {
    const item = owner ? terminal(owner) : null;
    const live = item && item.remote ? quote(owner, symbol) : null;
    if (live) {
      return live.info;
    } else if (!SYMBOLS[symbol]) {
      for (const other of quotes.values()) {
        if (other.symbol === symbol && other.info.source) {
          return other.info;
        }
      }
    }
    const [description, category, digits, price, value, spread] = SYMBOLS[symbol] || [symbol, "Other", 2, 100, 1, 5];
    return { symbol, description, category, digits, price, value, spread, point: 10 ** -digits };
  }

  function quoteKey(terminal, symbol) {
    return `${terminal}/${symbol}`;
  }

  function quote(terminal, symbol) {
    return quotes.get(quoteKey(terminal, symbol));
  }

  function makeQuote(terminal, symbol) {
    const info = spec(symbol);
    const seeded = random(seedOf(quoteKey(terminal, symbol)));
    const bid = round(info.price * (1 + (seeded() - 0.5) * 0.0006), info.digits);
    const open = round(bid * (1 + (seeded() - 0.5) * 0.012), info.digits);
    return { terminal, symbol, info, bid, ask: round(bid + info.spread * info.point, info.digits), open,
      high: Math.max(bid, open), low: Math.min(bid, open), direction: 0, time: base, ticks: 0 };
  }

  function moveQuote(item, time) {
    const info = item.info;
    const step = Math.max(1, Math.round(item.bid * 0.00005 / info.point));
    const delta = Math.round((next() - 0.5 + (item.open - item.bid) / item.bid * 2) * 2 * step);
    if (delta === 0) {
      return false;
    }
    const bid = round(item.bid + delta * info.point, info.digits);
    item.direction = bid > item.bid ? 1 : -1;
    item.bid = bid;
    item.ask = round(bid + (info.spread + Math.floor(next() * 3)) * info.point, info.digits);
    item.high = Math.max(item.high, bid);
    item.low = Math.min(item.low, bid);
    item.time = time;
    item.ticks++;
    return true;
  }

  function terminal(id) {
    return model.terminals.find((item) => item.id === id);
  }

  function robot(id) {
    return ROBOTS.find((item) => item.id === id);
  }

  function instance(id) {
    return model.instances.find((item) => item.id === id);
  }

  function instanceTitle(item) {
    const program = item && robot(item.robot);
    return item ? `${program ? program.name : item.robot} · ${item.symbol}` : "";
  }

  function curve(seed, drift, noise, start) {
    const seeded = random(seedOf(seed));
    const result = [];
    let value = start;
    for (let index = 0; index < CURVE_POINTS; index++) {
      value += (seeded() - 0.5 + drift) * noise;
      result.push(round(value, 2));
    }
    return result;
  }

  function journal(source, text, level, time) {
    const entry = { id: ++model.note, time: time || now(), source, text, level: level || "info" };
    model.journal.push(entry);
    if (model.journal.length > JOURNAL_LIMIT) {
      model.journal.splice(0, model.journal.length - JOURNAL_LIMIT);
    }
    emit("journal");
    return entry;
  }

  // NOTE: A chart mark is shown in the journal as one entry: the first jump creates it, later jumps find it.
  function pinJournal(mark) {
    let entry = model.journal.find((item) => item.key === mark.key);
    if (!entry) {
      entry = { id: ++model.note, key: mark.key, time: mark.time, source: mark.source,
        text: `${mark.title}: ${mark.text}`, level: mark.level === "warning" ? "warning" : mark.level === "error" ?
          "error" : "info" };
      const index = model.journal.findIndex((item) => item.time > mark.time);
      model.journal.splice(index < 0 ? model.journal.length : index, 0, entry);
      emit("journal");
    }
    return entry;
  }

  function flag(owner, name) {
    const key = `${owner}/${name}`;
    return model.flags[key] === undefined ? true : model.flags[key];
  }

  function setFlag(owner, name, value) {
    model.flags[`${owner}/${name}`] = !!value;
    const worker = instance(owner);
    if (worker) {
      workerLog(worker, `${name} ${value ? "enabled" : "disabled"}`);
    }
    journal(worker ? instanceTitle(worker) : "Charts", `${name} ${value ? "enabled" : "disabled"}`);
    emit("robots");
    return !!value;
  }

  function positionProfit(position) {
    if (position.remote) {
      return position.profit;
    }
    const item = quote(position.terminal, position.symbol);
    if (!item) {
      return 0;
    }
    const price = position.side === "buy" ? item.bid : item.ask;
    const account = terminal(position.terminal);
    return round((price - position.price) * (position.side === "buy" ? 1 : -1) * position.volume * item.info.value *
      (account && account.currency === "RUB" ? 100 : 1), 2);
  }

  function account(id) {
    const item = terminal(id);
    const positions = model.positions.filter((position) => position.terminal === id);
    if (item.remote) {
      const funds = item.funds;
      return { balance: funds.balance, profit: round(funds.profit, 2), equity: round(funds.equity, 2),
        margin: round(funds.margin, 2), free: round(funds.free, 2), currency: item.currency,
        positions: positions.length };
    }
    const profit = positions.reduce((sum, position) => sum + positionProfit(position), 0);
    const margin = positions.reduce((sum, position) => sum + position.margin, 0);
    return { balance: item.balance, profit: round(profit, 2), equity: round(item.balance + profit, 2),
      margin: round(margin, 2), free: round(item.balance + profit - margin, 2), currency: item.currency,
      positions: positions.length };
  }

  function summary() {
    const result = { balance: 0, profit: 0, equity: 0, positions: model.positions.length, orders: model.orders.length,
      connected: 0, terminals: model.terminals.length,
      running: model.instances.filter((item) => item.status === "running").length, robots: model.instances.length,
      day: 0 };
    for (const item of model.terminals) {
      if (item.status === "connected") {
        const state = account(item.id);
        result.connected++;
        result.balance += state.balance * item.rate;
        result.profit += state.profit * item.rate;
        result.equity += state.equity * item.rate;
      }
    }
    const dayStart = Math.floor(now() / 86400000) * 86400000;
    result.day = model.deals.filter((deal) => deal.time >= dayStart).reduce((sum, deal) => sum + deal.profit, 0) +
      result.profit;
    return result;
  }

  function addDeal(position, price, entry, time) {
    const profit = entry === "out" ? positionProfit(position) : 0;
    model.deals.push({ id: ++model.ticket, time: time || now(), terminal: position.terminal, symbol: position.symbol,
      side: entry === "out" ? (position.side === "buy" ? "sell" : "buy") : position.side, entry,
      volume: position.volume, price, profit, robot: position.robot, position: position.id,
      comment: position.comment });
    return profit;
  }

  function openPosition(order, silent) {
    const item = quote(order.terminal, order.symbol);
    const owner = terminal(order.terminal);
    if (!item || !owner || owner.status !== "connected") {
      throw new Error("the terminal is not connected");
    }
    const price = order.side === "buy" ? item.ask : item.bid;
    const position = { id: ++model.ticket, terminal: order.terminal, symbol: order.symbol, side: order.side,
      volume: order.volume, price, stop: order.stop || 0, take: order.take || 0, time: now(),
      robot: order.robot || "", comment: order.comment || "",
      margin: round(price * order.volume * item.info.value / 100 * (owner.currency === "RUB" ? 100 : 1), 2) };
    model.positions.push(position);
    addDeal(position, price, "in");
    if (!silent) {
      journal(order.robot ? instanceTitle(instance(order.robot)) : owner.name,
        `${order.side} ${order.volume.toFixed(2)} ${order.symbol} at ${price.toFixed(item.info.digits)}, ` +
        `position #${position.id}`);
      emit("trade");
    }
    return position;
  }

  function placeOrder(order) {
    const owner = terminal(order.terminal);
    if (owner && owner.remote) {
      return trade(owner, { action: "open", symbol: order.symbol, side: order.side, type: order.type,
        volume: order.volume, price: order.price || 0, stop: order.stop || 0, take: order.take || 0,
        comment: order.comment || "" });
    } else if (order.type === "market") {
      return openPosition(order);
    }
    if (!owner || owner.status !== "connected") {
      throw new Error("the terminal is not connected");
    }
    const digits = spec(order.symbol).digits;
    const pending = { id: ++model.ticket, terminal: order.terminal, symbol: order.symbol,
      type: `${order.side} ${order.type}`, side: order.side, volume: order.volume, price: order.price,
      stop: order.stop || 0, take: order.take || 0, time: now(), robot: order.robot || "",
      comment: order.comment || "" };
    model.orders.push(pending);
    journal(owner.name, `${pending.type} ${order.volume.toFixed(2)} ${order.symbol} at ` +
      `${order.price.toFixed(digits)}, order #${pending.id}`);
    emit("trade");
    return pending;
  }

  function closePosition(id, silent) {
    const index = model.positions.findIndex((position) => position.id === id);
    if (index < 0) {
      return;
    }
    const position = model.positions[index];
    if (position.remote) {
      report(terminal(position.terminal), trade(terminal(position.terminal),
        { action: "close", ticket: position.ticket }));
      return;
    }
    const item = quote(position.terminal, position.symbol);
    const price = position.side === "buy" ? item.bid : item.ask;
    const profit = addDeal(position, price, "out");
    const owner = terminal(position.terminal);
    owner.balance = round(owner.balance + profit, 2);
    model.positions.splice(index, 1);
    const worker = instance(position.robot);
    if (worker) {
      worker.trades++;
      worker.wins += profit > 0 ? 1 : 0;
      worker.profit = round(worker.profit + profit, 2);
      worker.equity.push(round(worker.equity[worker.equity.length - 1] + profit, 2));
      worker.equity.shift();
    }
    if (!silent) {
      journal(worker ? instanceTitle(worker) : owner.name, `position #${position.id} closed at ` +
        `${price.toFixed(item.info.digits)}, profit ${profit.toFixed(2)} ${owner.currency}`);
      emit("trade");
    }
  }

  function closeAll() {
    for (const position of [...model.positions]) {
      closePosition(position.id, true);
    }
    journal("Trade", "all positions closed");
    emit("trade");
  }

  function cancelOrder(id) {
    const index = model.orders.findIndex((order) => order.id === id);
    if (index >= 0 && model.orders[index].remote) {
      const owner = terminal(model.orders[index].terminal);
      report(owner, trade(owner, { action: "cancel", ticket: model.orders[index].ticket }));
    } else if (index >= 0) {
      const [order] = model.orders.splice(index, 1);
      journal(terminal(order.terminal).name, `order #${order.id} cancelled`);
      emit("trade");
    }
  }

  function setTerminalStatus(id, status) {
    const item = terminal(id);
    if (item && item.remote) {
      if (item.status !== status || item.state === "error") {
        report(item, command(item, status === "connected" ? "start" : "pause"));
      }
      return;
    } else if (!item || item.status === status) {
      return;
    }
    item.status = status;
    if (status === "connected") {
      item.ping = 10 + Math.floor(next() * 60);
      journal(item.name, `connected to ${item.server} (demo data, ping ${item.ping} ms)`);
    } else {
      for (const worker of model.instances) {
        if (worker.terminal === id && worker.status === "running") {
          worker.status = "stopped";
          workerLog(worker, "stopped: the terminal is disconnected", "error");
        }
      }
      journal(item.name, "disconnected");
      emit("robots");
    }
    emit("terminals");
    emit("trade");
  }

  function saveTerminal(data) {
    let item = terminal(data.id);
    const bridge = provider(data.provider);
    if (item ? item.kind === MT5_KIND : data.link === MT5_LINK && data.provider === REMOTE_PROVIDER) {
      return saveLive(item, data);
    } else if (data.link === REMOTE_LINK || (item && item.remote)) {
      return saveRemote(item && item.remote ? item : null, data);
    } else if (!item && demo && remote.demo && bridge && bridge.live === "bridge") {
      return call("POST", "/terminals", { kind: DEMO_KIND, name: data.name }).then(applyOne);
    } else if (!item) {
      const slug = data.name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") || "terminal";
      let id = slug;
      for (let index = 2; terminal(id); index++) {
        id = `${slug}-${index}`;
      }
      const origin = model.terminals.find((other) => other.provider === data.provider);
      item = { id, status: "disconnected", ping: 0, currency: "USD", rate: 1, balance: 10000, leverage: "1:100",
        symbols: origin ? [...origin.symbols] : ["EURUSD", "GBPUSD", "USDJPY", "XAUUSD"] };
      model.terminals.push(item);
      for (const symbol of item.symbols) {
        quotes.set(quoteKey(id, symbol), makeQuote(id, symbol));
      }
      journal("Terminals", `terminal “${data.name}” added`);
    }
    Object.assign(item, { name: data.name, provider: data.provider, link: data.link, address: data.address,
      server: data.server, account: data.account, mode: data.mode });
    emit("terminals");
    return item;
  }

  function removeTerminal(id) {
    const item = terminal(id);
    if (item && item.remote) {
      report(item, call("DELETE", `/terminals/${encodeURIComponent(id)}`).then(() => dropTerminal(id)));
    } else {
      dropTerminal(id);
    }
  }

  function dropTerminal(id) {
    const index = model.terminals.findIndex((item) => item.id === id);
    if (index < 0) {
      return;
    }
    const [item] = model.terminals.splice(index, 1);
    if (item.remote) {
      remote.notes.delete(id);
      model.deals = model.deals.filter((deal) => deal.terminal !== id);
      for (const [key, entry] of quotes) {
        if (entry.terminal === id) {
          quotes.delete(key);
        }
      }
    }
    model.positions = model.positions.filter((position) => position.terminal !== id);
    model.orders = model.orders.filter((order) => order.terminal !== id);
    model.instances = model.instances.filter((worker) => worker.terminal !== id);
    journal("Terminals", `terminal “${item.name}” removed`);
    emit("terminals");
    emit("robots");
    emit("trade");
  }

  // NOTE: With a server that has demo terminals the generated MetaTrader terminals of the demo give way to
  // them: their quotes, robots, trades and journal lines leave with them, without a line in the journal.
  function yieldGenerated() {
    const gone = model.terminals.filter((item) => !item.remote && item.provider === REMOTE_PROVIDER);
    const ids = new Set(gone.map((item) => item.id));
    const names = new Set(gone.map((item) => item.name));
    if (ids.size === 0) {
      return false;
    }
    model.terminals = model.terminals.filter((item) => !ids.has(item.id));
    for (const [key, entry] of quotes) {
      if (ids.has(entry.terminal)) {
        quotes.delete(key);
      }
    }
    for (const name of ["instances", "positions", "orders", "deals"]) {
      model[name] = model[name].filter((record) => !ids.has(record.terminal));
    }
    model.journal = model.journal.filter((entry) => entry.terminal || !names.has(entry.source));
    return true;
  }

  function workerLog(worker, text, level) {
    worker.log.push({ time: now(), text, level: level || "info" });
    if (worker.log.length > LOG_LIMIT) {
      worker.log.shift();
    }
  }

  function setRobotStatus(id, status) {
    const worker = instance(id);
    if (!worker || worker.status === status) {
      return;
    }
    const owner = terminal(worker.terminal);
    if (worker.remote) {
      report(owner, command(owner, `robots/${encodeURIComponent(id)}/${status === "running" ? "start" : "stop"}`));
      return;
    } else if (status === "running" && (!owner || owner.status !== "connected")) {
      worker.status = "error";
      worker.error = "The terminal is not connected";
      workerLog(worker, "cannot start: the terminal is not connected", "error");
      journal(instanceTitle(worker), "cannot start: the terminal is not connected", "error");
      emit("robots");
      return;
    }
    worker.status = status;
    worker.error = "";
    if (status === "running") {
      worker.started = now();
    }
    workerLog(worker, status === "running" ? "started" : "stopped");
    journal(instanceTitle(worker), status === "running" ? "robot started" : "robot stopped");
    emit("robots");
  }

  function setAllRobots(status) {
    for (const worker of [...model.instances]) {
      if (status === "running" ? worker.status === "stopped" : worker.status === "running") {
        setRobotStatus(worker.id, status);
      }
    }
  }

  function attachRobot(data) {
    const program = robot(data.robot);
    const owner = terminal(data.terminal);
    if (owner && owner.remote) {
      return attachRemote(owner, program, data);
    }
    const worker = { id: `robot-${++model.magic}`, robot: data.robot, terminal: data.terminal, symbol: data.symbol,
      timeframe: data.timeframe, status: "stopped", magic: model.magic, started: 0, trades: 0, wins: 0, profit: 0,
      drawdown: 0, error: "", inputs: data.inputs || Object.fromEntries(program.inputs.map(([key, , value]) =>
        [key, value])), equity: new Array(CURVE_POINTS).fill(0), log: [] };
    model.instances.push(worker);
    workerLog(worker, `attached to ${data.symbol} ${data.timeframe} on ${terminal(data.terminal).name}`);
    journal(instanceTitle(worker), `robot attached to ${terminal(data.terminal).name}`);
    emit("robots");
    if (data.start) {
      setRobotStatus(worker.id, "running");
    }
    return worker;
  }

  // NOTE: Other inputs for an attached robot. A robot of the server is made again in its place with
  // them: its positions stay, its lines start anew. `restart` plays the test data of its terminal again
  // from the start, so the whole test is seen with the new inputs.
  function setRobotInputs(id, inputs, restart) {
    const worker = instance(id);
    if (!worker) {
      return null;
    } else if (!worker.remote) {
      worker.inputs = { ...inputs };
      workerLog(worker, "inputs changed");
      journal(instanceTitle(worker), "robot got other inputs");
      emit("robots");
      return worker;
    }
    const owner = terminal(worker.terminal);
    const numbers = Object.fromEntries(Object.entries(inputs || {}).filter(([, value]) => typeof value === "number"));
    return call("PUT", `/terminals/${encodeURIComponent(owner.id)}/robots/${encodeURIComponent(id)}`,
      { inputs: numbers }).then((snapshot) => {
      applyOne(snapshot);
      return restart ? command(owner, "restart") : null;
    }).then(() => instance(id));
  }

  function removeRobot(id) {
    const index = model.instances.findIndex((worker) => worker.id === id);
    if (index >= 0 && model.instances[index].remote) {
      const owner = terminal(model.instances[index].terminal);
      report(owner, command(owner, `robots/${encodeURIComponent(id)}`, "DELETE"));
    } else if (index >= 0) {
      const [worker] = model.instances.splice(index, 1);
      journal(instanceTitle(worker), "robot removed");
      emit("robots");
    }
  }

  function runResult(seed, deposit) {
    const seeded = random(seedOf(seed));
    const trades = 120 + Math.floor(seeded() * 900);
    const winRate = round(38 + seeded() * 30, 1);
    const factor = round(0.7 + seeded() * 1.4, 2);
    const profit = round((factor - 1) * deposit * (0.2 + seeded() * 0.5), 2);
    const equity = curve(seed, (factor - 1) * 0.08, deposit / 45, deposit);
    const scale = (deposit + profit - equity[0]) / ((equity[equity.length - 1] - equity[0]) || 1);
    const scaled = equity.map((value) => round(equity[0] + (value - equity[0]) * scale, 2));
    let peak = scaled[0];
    let drawdown = 0;
    for (const value of scaled) {
      peak = Math.max(peak, value);
      drawdown = Math.max(drawdown, (peak - value) / peak * 100);
    }
    return { profit, factor, trades, winRate, drawdown: round(drawdown, 1), sharpe: round((factor - 1) * 2.1, 2),
      payoff: round(profit / trades, 2), equity: scaled };
  }

  function runTrades(run) {
    const seeded = random(seedOf(`${run.id}/trades`));
    const info = spec(run.symbol.split(".")[0].toUpperCase());
    const span = run.to - run.from;
    const result = [];
    let price = info.price;
    for (let index = 0; index < 60; index++) {
      const side = seeded() > 0.5 ? "buy" : "sell";
      const open = price;
      price = round(price * (1 + (seeded() - 0.5) * 0.004), info.digits);
      const profit = round((price - open) * (side === "buy" ? 1 : -1) * 0.1 * info.value, 2);
      result.push({ id: index + 1, time: run.from + Math.floor(span * (index + seeded()) / 60), side, volume: 0.1,
        open, close: price, profit });
    }
    return result;
  }

  function startRun(data) {
    const run = { id: ++model.run, robot: data.robot, provider: data.provider, symbol: data.symbol,
      timeframe: data.timeframe, from: data.from, to: data.to, deposit: data.deposit, model: data.model,
      status: "running", progress: 0, started: now(), seconds: 0, inputs: data.inputs || {} };
    run.result = runResult(`run/${run.id}`, run.deposit);
    model.runs.unshift(run);
    journal("Tester", `run #${run.id} started: ${robot(run.robot).name} on ` +
      `${providerName(run.provider)} · ${run.symbol}`);
    emit("runs");
    return run;
  }

  function stopRun(id) {
    const run = model.runs.find((item) => item.id === id);
    if (run && run.status === "running") {
      run.status = "stopped";
      journal("Tester", `run #${run.id} stopped at ${Math.round(run.progress * 100)}%`);
      emit("runs");
    }
  }

  function removeRun(id) {
    model.runs = model.runs.filter((item) => item.id !== id);
    emit("runs");
  }

  function loadCatalog() {
    model.catalog = PROVIDERS.map(([id, name, website, kind, markets, live, description]) =>
      ({ id, name, website, kind, markets, live, description, origin: "built-in" }));
    try {
      for (const item of JSON.parse(stored(CUSTOM_PROVIDERS_KEY) || "[]")) {
        if (item && item.id && !model.catalog.some((other) => other.id === item.id)) {
          model.catalog.push({ ...item, origin: "user" });
        }
      }
    } catch (error) {
      console.warn("metabox: custom providers ignored", error);
    }
    sortCatalog();
  }

  // NOTE: The catalog is read before app.js is: its names are compared here as compareText of app.js does.
  function sortCatalog() {
    const name = (item) => String(item.name || "").toUpperCase();
    model.catalog.sort((left, right) => name(left) < name(right) ? -1 : name(left) > name(right) ? 1 : 0);
  }

  function saveCatalog() {
    store(CUSTOM_PROVIDERS_KEY, JSON.stringify(model.catalog.filter((item) => item.origin === "user")));
    emit("providers");
  }

  // NOTE: A provider is kept by its short identifier; people read its full name.
  function providerName(id) {
    const item = model.catalog.find((entry) => entry.id === id);
    return item ? item.name : String(id || "");
  }

  function provider(id) {
    return model.catalog.find((item) => item.id === id);
  }

  function saveProvider(data) {
    const existing = provider(data.id);
    if (existing && existing.origin !== "user") {
      throw new Error("built-in providers cannot be changed");
    }
    const record = { id: data.id, name: data.name, website: data.website, kind: data.kind,
      markets: data.markets, live: "", description: data.description, origin: "user" };
    if (existing) {
      Object.assign(existing, record);
    } else {
      model.catalog.push(record);
    }
    sortCatalog();
    saveCatalog();
    return record;
  }

  function removeProvider(id) {
    model.catalog = model.catalog.filter((item) => item.id !== id || item.origin !== "user");
    saveCatalog();
  }

  function seedModel() {
    model.terminals = TERMINALS.map((item) => ({ ...item, symbols: [...item.symbols] }));
    for (const item of model.terminals) {
      for (const symbol of item.symbols) {
        quotes.set(quoteKey(item.id, symbol), makeQuote(item.id, symbol));
      }
    }
    for (let pass = 0; pass < 40; pass++) {
      for (const item of quotes.values()) {
        if (next() < 0.6) {
          moveQuote(item, base - (40 - pass) * 700);
        }
      }
    }
    const hour = 3600000;
    const workers = [
      ["ma-cross", "mt5-main", "EURUSD", "M15", "running", 52, 212, 121, 1843.2, 3.1],
      ["grid-master", "mt5-main", "XAUUSD", "M5", "running", 30, 544, 371, 962.75, 7.8],
      ["night-scalper", "mt5-hedge", "EURJPY", "M1", "running", 9, 1280, 742, 318.4, 2.2],
      ["breakout", "binance-futures", "BTCUSDT", "H1", "running", 120, 86, 39, -412.6, 9.4],
      ["mean-reversion", "mt5-main", "GBPUSD", "M30", "stopped", 0, 154, 88, 640.1, 4.6],
      ["pairs", "moex-finam", "SBER", "M5", "error", 0, 47, 22, -3150, 5.9],
    ];
    model.instances = workers.map(([id, owner, symbol, timeframe, status, hours, trades, wins, profit, drawdown],
      index) => {
      const program = robot(id);
      const equity = curve(`${id}/${symbol}`, profit > 0 ? 0.12 : -0.08, Math.abs(profit) / 22, 0);
      const scale = profit / (equity[equity.length - 1] || 1);
      const worker = { id: `robot-${1001 + index}`, robot: id, terminal: owner, symbol, timeframe, status,
        magic: 1001 + index, started: hours ? base - hours * hour : 0, trades, wins, profit, drawdown,
        error: status === "error" ? "The terminal is not connected" : "",
        inputs: Object.fromEntries(program.inputs.map(([key, , value]) => [key, value])),
        equity: equity.map((value) => round(value * scale, 2)), log: [] };
      const lines = status === "error" ? [[7200, "attached"], [7100, "started"],
        [1900, "cannot send the order: the terminal is not connected", "error"], [1900, "stopped", "error"]] :
        [[hours * 3600 + 60, "attached"], [hours * 3600, "started"], [5400, "signal: fast average above slow"],
          [5398, "buy sent, position opened"], [2700, "trailing stop moved"], [840, "position closed in profit"],
          [300, "waiting for a signal"]];
      worker.log = lines.filter(([seconds]) => seconds > 0).map(([seconds, text, level]) =>
        ({ time: base - seconds * 1000, text, level: level || "info" }));
      return worker;
    });
    const trades = [
      ["mt5-main", "EURUSD", "buy", 0.1, -0.0019, "robot-1001", 5400],
      ["mt5-main", "XAUUSD", "sell", 0.05, 0.0012, "robot-1002", 9100],
      ["mt5-main", "XAUUSD", "sell", 0.05, -0.0021, "robot-1002", 3100],
      ["mt5-main", "US500", "buy", 1, -0.0034, "", 15200],
      ["mt5-hedge", "EURJPY", "sell", 0.3, 0.0006, "robot-1003", 700],
      ["binance-futures", "BTCUSDT", "buy", 0.02, 0.0041, "robot-1004", 22000],
      ["binance-futures", "ETHUSDT", "sell", 0.5, 0.0023, "", 4300],
    ];
    for (const [owner, symbol, side, volume, shift, worker, seconds] of trades) {
      const item = quote(owner, symbol);
      const price = round(item.bid * (1 + shift), item.info.digits);
      const stop = round(price * (side === "buy" ? 0.994 : 1.006), item.info.digits);
      const take = round(price * (side === "buy" ? 1.011 : 0.989), item.info.digits);
      const position = { id: ++model.ticket, terminal: owner, symbol, side, volume, price,
        stop: worker ? stop : 0, take: worker ? take : 0, time: base - seconds * 1000, robot: worker,
        comment: worker ? "" : "manual", margin: round(price * volume * item.info.value / 100, 2) };
      model.positions.push(position);
      addDeal(position, price, "in", position.time);
    }
    const pending = [
      ["mt5-main", "GBPUSD", "buy", "limit", 0.2, -0.004, "", 8000],
      ["mt5-main", "XAUUSD", "sell", "limit", 0.05, 0.003, "robot-1002", 3000],
      ["mt5-main", "XAUUSD", "buy", "limit", 0.05, -0.003, "robot-1002", 3000],
      ["binance-futures", "SOLUSDT", "buy", "stop", 3, 0.012, "", 12600],
    ];
    for (const [owner, symbol, side, type, volume, shift, worker, seconds] of pending) {
      const item = quote(owner, symbol);
      model.orders.push({ id: ++model.ticket, terminal: owner, symbol, type: `${side} ${type}`, side, volume,
        price: round(item.bid * (1 + shift), item.info.digits), stop: 0, take: 0, time: base - seconds * 1000,
        robot: worker, comment: worker ? "" : "manual" });
    }
    const seeded = random(77);
    const closed = [["mt5-main", "EURUSD", "robot-1001"], ["mt5-main", "XAUUSD", "robot-1002"],
      ["mt5-hedge", "EURJPY", "robot-1003"], ["binance-futures", "BTCUSDT", "robot-1004"],
      ["mt5-main", "GBPUSD", "robot-1005"], ["mt5-main", "USDJPY", ""]];
    for (let index = 0; index < 36; index++) {
      const [owner, symbol, worker] = closed[index % closed.length];
      const item = quote(owner, symbol);
      const side = seeded() > 0.5 ? "buy" : "sell";
      const volume = round(0.05 + Math.floor(seeded() * 6) * 0.05, 2);
      const price = round(item.bid * (1 + (seeded() - 0.5) * 0.01), item.info.digits);
      const profit = round((seeded() - 0.42) * 180, 2);
      model.deals.push({ id: 100100 + index, time: base - (40 - index) * 1700000 - Math.floor(seeded() * 900000),
        terminal: owner, symbol, side, entry: "out", volume, price, profit, robot: worker, position: 99000 + index,
        comment: worker ? "" : "manual" });
    }
    model.deals.sort((left, right) => left.time - right.time);
    const runs = [
      ["ma-cross", "dukascopy", "EURUSD", "M15", "done", 1, 2024, 2025],
      ["grid-master", "dukascopy", "XAUUSD", "M5", "done", 1, 2025, 2026],
      ["breakout", "binance", "BTCUSDT", "H1", "running", 0.42, 2025, 2026],
      ["mean-reversion", "histdata", "AUDJPY", "M30", "done", 1, 2023, 2025],
      ["night-scalper", "dukascopy", "GBPUSD", "M1", "failed", 0.17, 2025, 2026],
      ["ma-cross", "dukascopy", "USDJPY", "H1", "queued", 0, 2024, 2026],
    ];
    model.runs = runs.map(([id, source, symbol, timeframe, status, progress, from, to], index) => {
      const run = { id: model.run - index, robot: id, provider: source, symbol, timeframe, status, progress,
        from: Date.UTC(from, 0, 1), to: Date.UTC(to, 0, 1), deposit: 10000, model: index % 2 ? "Every tick" :
          "Real ticks", started: base - (index * 47 + 6) * 60000, seconds: status === "done" ? 38 + index * 21 : 0,
        inputs: Object.fromEntries(robot(id).inputs.map(([key, , value]) => [key, value])),
        error: status === "failed" ? "No ticks in the test period for gbpusd after 2025-03-02" : "" };
      run.result = runResult(`run/${run.id}`, run.deposit);
      return run;
    });
    const lines = [
      [7300, APP_NAME, "trading desk started with demo data"],
      [7290, "MT5 Main", "connected to Demo-Server (demo data, ping 14 ms)"],
      [7288, "MT5 Hedge", "connected to Live-Server-2 (demo data, ping 38 ms)"],
      [7285, "Binance Futures", "connected to USD-M futures (demo data, ping 61 ms)"],
      [7280, "MOEX via Finam", "connection refused: the session token has expired", "error"],
      [5398, "MA Cross · EURUSD", "buy 0.10 EURUSD, position opened"],
      [3100, "Grid Master · XAUUSD", "sell 0.05 XAUUSD, grid level 3"],
      [1900, "Pairs Arbitrage · SBER", "cannot send the order: the terminal is not connected", "error"],
      [840, "Night Scalper · EURJPY", "position closed in profit"],
      [360, "Tester", "run #35 started: Breakout Hunter on Binance · BTCUSDT"],
    ];
    model.journal = lines.map(([seconds, source, text, level]) =>
      ({ id: ++model.note, time: base - seconds * 1000, source, text, level: level || "info" }));
  }

  function tick() {
    const time = now();
    const changed = [];
    for (const item of quotes.values()) {
      const owner = terminal(item.terminal);
      if (owner && !owner.remote && owner.status === "connected" && next() < 0.45 && moveQuote(item, time)) {
        changed.push(item);
      }
    }
    if (changed.length !== 0) {
      emit("quotes", changed);
    }
    let traded = false;
    for (const worker of model.instances) {
      if (worker.remote || worker.status !== "running" || next() > 0.012) {
        continue;
      }
      const open = model.positions.find((position) => position.robot === worker.id);
      if (open) {
        closePosition(open.id, true);
        workerLog(worker, `position #${open.id} closed`);
      } else {
        const volume = Number(worker.inputs.lots) || 0.1;
        const position = openPosition({ terminal: worker.terminal, symbol: worker.symbol, volume, robot: worker.id,
          side: next() > 0.5 ? "buy" : "sell" }, true);
        workerLog(worker, `${position.side} ${volume.toFixed(2)} ${worker.symbol}, position #${position.id}`);
      }
      traded = true;
    }
    if (traded) {
      emit("trade");
      emit("robots");
    }
    let progressed = false;
    for (const run of model.runs) {
      if (run.status === "running") {
        run.progress = Math.min(1, run.progress + 0.004 + next() * 0.004);
        run.seconds += TICK_MILLISECONDS / 1000;
        if (run.progress >= 1) {
          run.status = "done";
          journal("Tester", `run #${run.id} finished: net profit ${run.result.profit.toFixed(2)}`);
          const queued = [...model.runs].reverse().find((item) => item.status === "queued");
          if (queued) {
            queued.status = "running";
            queued.started = now();
          }
        }
        progressed = true;
      }
    }
    if (progressed) {
      emit("runs");
    }
  }

  function seriesOf(owner, symbol) {
    const key = quoteKey(owner, symbol);
    if (!history.has(key)) {
      const item = quote(owner, symbol);
      const seeded = random(seedOf(`${key}/ticks`));
      const data = new Float64Array(HISTORY_TICKS * 3);
      const point = item.info.point;
      const step = Math.max(1, Math.round(item.bid * 0.00004 / point));
      let time = item.time;
      let bid = item.bid;
      for (let index = HISTORY_TICKS - 1; index >= 0; index--) {
        data[index * 3] = time;
        data[index * 3 + 1] = round(bid, item.info.digits);
        data[index * 3 + 2] = round(bid + (item.info.spread + Math.floor(seeded() * 3)) * point, item.info.digits);
        time -= 150 + Math.floor(seeded() * 2400);
        bid -= Math.round((seeded() - 0.5 + Math.sin(index / 500) * 0.05) * 2 * step) * point;
      }
      history.set(key, { ticks: data, candles: new Map() });
    }
    return history.get(key);
  }

  function candlesOf(owner, symbol, timeframe) {
    const cache = seriesOf(owner, symbol).candles;
    if (!cache.has(timeframe)) {
      const item = quote(owner, symbol);
      const seeded = random(seedOf(`${owner}/${symbol}/${timeframe}`));
      const seconds = TIMEFRAMES[timeframe] || 60;
      const scale = item.bid * 0.00016 * Math.sqrt(seconds / 60);
      const swing = item.bid * 0.0011 * Math.sqrt(seconds / 60);
      const data = new Float64Array(HISTORY_CANDLES * 6);
      let time = Math.floor(item.time / 1000 / seconds) * seconds;
      let close = item.bid;
      // NOTE: The price wanders around two slow waves, so that the demo candles show trends and ranges.
      for (let index = HISTORY_CANDLES - 1; index >= 0; index--) {
        const back = HISTORY_CANDLES - 1 - index;
        const target = item.bid + swing * (Math.sin(back / 47) * 2 + Math.sin(back / 13 + 1) - Math.sin(1));
        const open = close + (target - close) * 0.1 + (seeded() - 0.5) * scale * 2.4;
        const high = Math.max(open, close) + seeded() * scale;
        const low = Math.min(open, close) - seeded() * scale;
        data.set([time * 1000, index, round(open, item.info.digits), round(close, item.info.digits),
          round(low, item.info.digits), round(high, item.info.digits)], index * 6);
        time -= seconds;
        close = open;
      }
      cache.set(timeframe, data);
    }
    return cache.get(timeframe);
  }

  function lowerBound(data, stride, key) {
    let low = 0;
    let high = data.length / stride;
    while (low < high) {
      const middle = (low + high) >> 1;
      if (data[middle * stride] < key) {
        low = middle + 1;
      } else {
        high = middle;
      }
    }
    return low;
  }

  function parsePath(path) {
    const url = new URL(path, "http://metabox.invalid");
    const match = /^\/api\/live\/providers\/([^/]+)\/symbols\/([^/]+)(?:\/(quotes|candles))?$/.exec(url.pathname);
    if (!match) {
      return null;
    }
    return { terminal: decodeURIComponent(match[1]), symbol: decodeURIComponent(match[2]), what: match[3] || "",
      query: url.searchParams };
  }

  function handles(path) {
    return path.startsWith("/api/live/");
  }

  function request(method, path) {
    if (path === "/api/live/providers") {
      return model.terminals.map((item) => ({ name: item.id, symbols: item.symbols }));
    }
    const target = parsePath(path);
    if (!target || !quote(target.terminal, target.symbol)) {
      throw new Error("symbol is not available on this terminal");
    } else if (isRemote(target.terminal)) {
      return fetchJSON(sourcePath(target)).then((info) => ({ ...info, name: target.symbol, symbol: target.symbol }));
    }
    return { name: target.symbol, symbol: target.symbol, data: "ticks", timeframe: "",
      intervals: Object.keys(TIMEFRAMES), count: HISTORY_TICKS };
  }

  function series(path) {
    const target = parsePath(path);
    if (!target || !quote(target.terminal, target.symbol)) {
      throw new Error("symbol is not available on this terminal");
    }
    const count = Math.min(Number(target.query.get("count") || 1000), 10000);
    if (isRemote(target.terminal)) {
      return remoteSeries(target, count);
    } else if (target.what === "candles") {
      const data = candlesOf(target.terminal, target.symbol, target.query.get("timeframe") || "m1");
      const first = lowerBound(data, 6, Number(target.query.get("from") || 0) * 1000);
      const result = data.slice(first * 6, (first + count) * 6);
      const index = Number(target.query.get("index") || 0);
      for (let offset = 1; offset < result.length; offset += 6) {
        result[offset] = index + (offset - 1) / 6;
      }
      return result;
    }
    const data = seriesOf(target.terminal, target.symbol).ticks;
    const first = lowerBound(data, 3, Number(target.query.get("from") || 0) / 1000);
    return data.slice(first * 3, (first + count) * 3);
  }

  // NOTE: Terminal emulators. An emulator is a virtual trade server that replays test data on the
  // metabox server (pkg/desk). The desk asks for the state of all emulators once a second and mirrors
  // it into the model: terminals, quotes, positions, orders, deals, robots and journal lines of an
  // emulator carry remote: true (a journal line carries its terminal) and are never touched by the
  // demo generator. Their actions are requests to /api/desk; the answer is the new state.
  async function call(method, path, body) {
    const options = { method, headers: {} };
    if (body !== undefined) {
      options.body = JSON.stringify(body);
      options.headers["Content-Type"] = "application/json";
    }
    const response = await fetch(REMOTE_API + path, options);
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(data.error || response.statusText || `request failed (${response.status})`);
    }
    return data;
  }

  async function fetchJSON(path) {
    const response = await fetch(path);
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(data.error || response.statusText);
    }
    return data;
  }

  async function fetchSeries(path) {
    const response = await fetch(path);
    if (!response.ok) {
      const data = await response.json().catch(() => ({}));
      throw new Error(data.error || response.statusText);
    }
    return new Float64Array(await response.arrayBuffer());
  }

  // NOTE: A failed action of a button has no dialog to show the reason in, so it goes to the journal.
  function report(owner, pending) {
    return pending.catch((reason) => {
      journal(owner ? owner.name : "Terminals", reason.message, "error");
    });
  }

  function command(owner, action, method) {
    return call(method || "POST", `/terminals/${encodeURIComponent(owner.id)}/${action}`).then(applyOne);
  }

  function trade(owner, body) {
    return call("POST", `/terminals/${encodeURIComponent(owner.id)}/trade`, body).then((result) => {
      refresh();
      return result;
    });
  }

  function isRemote(id) {
    const item = terminal(id);
    return !!item && !!item.remote;
  }

  // NOTE: The connection of a terminal as a chart of its symbol shows it. A MetaTrader terminal and a generated
  // terminal are connected or not; an emulator and a demo terminal of the server play by themselves and have
  // no connection to lose. Before the first answer of the server its terminals are not known yet (`pending`):
  // a chart then waits and marks nothing.
  function link(id) {
    const item = terminal(id);
    if (!item) {
      return { online: false, pending: remote.applied === 0, label: "No terminal", name: String(id),
        note: "the terminal is not in the list of terminals" };
    } else if (item.status === "connected" || (item.remote && item.kind !== MT5_KIND)) {
      return { online: true, pending: false, label: "", name: item.name, note: "" };
    }
    return { online: false, pending: false, label: "No connection", name: item.name,
      note: item.remote ? item.note || item.status : "the terminal is disconnected" };
  }

  function speedLabel(speed) {
    return speed === SPEED_MAX ? "maximum speed" : `×${speed}`;
  }

  function frameSeconds(name) {
    const match = /^(mn|[smhdw])(\d+)$/.exec(String(name).toLowerCase());
    return match ? FRAME_UNITS[match[1]] * Number(match[2]) : TIMEFRAMES.m1;
  }

  // NOTE: Records of emulators are kept in place (views hold them) and stay ahead of the demo ones.
  function mergeRecords(list, owner, fresh) {
    const pending = new Map(fresh.map((record) => [record.id, record]));
    for (let index = list.length - 1; index >= 0; index--) {
      const existing = list[index];
      if (existing.terminal !== owner || !existing.remote) {
        continue;
      }
      const update = pending.get(existing.id);
      if (update) {
        Object.assign(existing, update);
        pending.delete(existing.id);
      } else {
        list.splice(index, 1);
      }
    }
    const at = list.findIndex((record) => !record.remote);
    list.splice(at < 0 ? list.length : at, 0, ...pending.values());
  }

  function applyQuotes(item, records, result) {
    const names = new Set();
    for (const record of records) {
      const key = quoteKey(item.id, record.name);
      const known = SYMBOLS[record.name];
      const info = { symbol: record.name, description: record.description || (known ? known[0] : record.name),
        category: item.kind === DEMO_KIND ? known ? known[1] : "Demo" : `${providerName(record.provider)} · ` +
          record.source, digits: record.digits, price: record.bid,
        value: record.contractSize, spread: record.point > 0 ? Math.round((record.ask - record.bid) / record.point) : 0,
        point: record.point, provider: record.provider, source: record.source, data: record.data,
        timeframe: record.timeframe, finished: record.finished };
      let entry = quotes.get(key);
      names.add(record.name);
      if (!entry) {
        entry = { terminal: item.id, symbol: record.name, info, bid: 0, ask: 0, open: 1, high: 0, low: 0,
          direction: 0, time: 0, ticks: -1 };
        quotes.set(key, entry);
      }
      if (entry.ticks === record.ticks && entry.bid === record.bid && entry.ask === record.ask) {
        continue;
      }
      const direction = entry.bid === 0 || record.bid === entry.bid ? entry.direction : record.bid > entry.bid ? 1 : -1;
      Object.assign(entry, { info, bid: record.bid, ask: record.ask, open: record.open || record.bid || 1,
        high: record.high || record.bid, low: record.low || record.bid, direction, time: record.time,
        ticks: record.ticks });
      if (record.bid > 0) {
        result.quotes.push(entry);
      }
    }
    for (const [key, entry] of quotes) {
      if (entry.terminal === item.id && !names.has(entry.symbol)) {
        quotes.delete(key);
      }
    }
  }

  function applyTrades(item, snapshot, result) {
    const common = (record) => ({ id: `${item.id}:${record.ticket}`, ticket: record.ticket, terminal: item.id,
      symbol: record.symbol, side: record.side, volume: record.volume, price: record.price, time: record.time,
      robot: record.robot || "", comment: record.comment || "", remote: true });
    const positions = (snapshot.positions || []).map((record) => ({ ...common(record), stop: record.stop,
      take: record.take, current: record.current, profit: round(record.profit + record.swap, 2), margin: 0 }));
    const orders = (snapshot.orders || []).map((record) => ({ ...common(record), stop: record.stop,
      take: record.take, type: `${record.side} ${record.type}` }));
    const deals = (snapshot.deals || []).map((record) => ({ ...common(record), entry: record.entry,
      profit: round(record.profit + record.swap + record.commission, 2), position: record.position }));
    const last = deals.length === 0 ? 0 : deals[deals.length - 1].ticket;
    const signature = [positions.map((record) => `${record.ticket}/${record.volume}/${record.stop}/${record.take}`),
      orders.map((record) => `${record.ticket}/${record.volume}/${record.price}/${record.stop}/${record.take}`),
      `${deals.length}/${last}`].join("|");
    mergeRecords(model.positions, item.id, positions);
    mergeRecords(model.orders, item.id, orders);
    if (item.trades !== signature) {
      item.trades = signature;
      model.deals = model.deals.filter((deal) => deal.terminal !== item.id).concat(deals);
      result.trade = true;
    }
  }

  // NOTE: A robot the server runs but this window does not know yet still needs a library record.
  function ensureProgram(record) {
    if (!robot(record.program)) {
      ROBOTS.unshift({ id: record.program, name: record.name || record.program, version: "", style: "Server",
        description: "", server: true, inputs: Object.entries(record.inputs || {}).map(([key, value]) =>
          [key, key, value]) });
    }
  }

  function applyRobots(item, records, result) {
    const fresh = records.map((record) => {
      ensureProgram(record);
      const curve = record.curve || [];
      const existing = instance(record.id);
      return { id: record.id, robot: record.program, terminal: item.id, symbol: record.symbol,
        timeframe: record.timeframe || "M1", status: REMOTE_ROBOT_STATUS[record.state] || "stopped",
        magic: record.magic, started: record.started, trades: record.trades, wins: record.wins,
        profit: round(record.profit, 2), drawdown: record.drawdown, error: record.error || "",
        wait: record.wait || "", inputs: record.inputs || {}, equity: curve.length < 2 ? [0, ...curve, ...(curve.length ? [] : [0])] : curve,
        log: existing && existing.remote ? existing.log : [], remote: true };
    });
    const signature = fresh.map((worker) => [worker.id, worker.status, worker.trades, worker.profit, worker.error,
      worker.wait, worker.equity.length].join("/")).join("|");
    mergeRecords(model.instances, item.id, fresh);
    if (item.robots !== signature) {
      item.robots = signature;
      result.robots = true;
    }
  }

  // NOTE: Journal lines of an emulator have growing ids. A terminal that was restarted drops its lines
  // and goes on counting; an emulator built again after a start of the server counts from 1, which is
  // seen by a known id with another text. Lines the server no longer has are dropped here too: a chart
  // must not show the errors of a replay that is gone.
  function applyJournal(item, entries, result) {
    let seen = remote.notes.get(item.id) || { id: 0, text: "" };
    let oldest = entries.length !== 0 ? entries[0].id : seen.id + 1;
    const same = entries.find((entry) => entry.id === seen.id);
    if (entries.length !== 0 && (entries[entries.length - 1].id < seen.id || (same && same.text !== seen.text))) {
      seen = { id: 0, text: "" };
      oldest = Infinity;
    }
    const kept = (line) => line.terminal !== item.id || line.origin >= oldest;
    if (!model.journal.every(kept)) {
      model.journal = model.journal.filter(kept);
      result.journal = true;
    }
    for (const worker of model.instances) {
      if (worker.remote && worker.terminal === item.id && !worker.log.every((line) => line.origin >= oldest)) {
        worker.log = worker.log.filter((line) => line.origin >= oldest);
        result.robots = true;
      }
    }
    for (const entry of entries) {
      if (entry.id <= seen.id) {
        continue;
      }
      seen = { id: entry.id, text: entry.text };
      const line = { time: entry.time || item.clock, text: entry.text, level: entry.level || "info",
        origin: entry.id };
      model.journal.push({ ...line, id: ++model.note, source: entry.source, terminal: item.id });
      const worker = entry.robot ? instance(entry.robot) : null;
      if (worker && worker.remote) {
        worker.log.push(line);
        if (worker.log.length > LOG_LIMIT) {
          worker.log.shift();
        }
        result.robots = true;
      }
      result.journal = true;
    }
    remote.notes.set(item.id, seen);
    if (model.journal.length > JOURNAL_LIMIT) {
      model.journal.splice(0, model.journal.length - JOURNAL_LIMIT);
    }
  }

  // NOTE: pingLabel gives two digits of a ping below 10 ms, as the journal of metabox does: 0.42 ms, 3.1 ms, 38 ms.
  function pingLabel(milliseconds) {
    const value = milliseconds || 0;
    return `${value < 1 ? value.toFixed(2) : value < 10 ? value.toFixed(1) : Math.round(value)} ms`;
  }

  // NOTE: busyLabel gives the time the connector is in its current event: 35 ms, 2.3 s.
  function busyLabel(milliseconds) {
    const value = milliseconds || 0;
    return value < 1000 ? `${Math.round(value)} ms` : `${(value / 1000).toFixed(1)} s`;
  }

  // NOTE: A MetaTrader terminal has no replay: its state is the state of the connection, its account and quotes
  // are those of the terminal itself. Robots and orders on it are not there yet.
  function applyLive(item, snapshot, result) {
    const records = snapshot.symbols || [];
    const symbols = records.map((record) => record.name);
    const funds = Object.assign({ balance: 0, equity: 0, profit: 0, margin: 0, free: 0 }, snapshot.account || {});
    const state = snapshot.state;
    const peer = snapshot.remote || (snapshot.address ? `from ${snapshot.address}` : "");
    const monitor = snapshot.monitor || null;
    const watch = monitor ? [monitor.process, monitor.pid, monitor.ours, monitor.count, monitor.arguments,
      pingLabel(monitor.ping), busyLabel(monitor.busy), monitor.answered ? 1 : 0, monitor.lost,
      monitor.answer > PING_TIMEOUT ?
        Math.round(monitor.answer) : 0, monitor.problem].join(",") : "";
    const signature = [snapshot.name, state, snapshot.error, snapshot.note || "", symbols.join(","), snapshot.port,
      peer, snapshot.path || "", funds.login || 0, funds.server || "", funds.mode || "", watch].join("|");
    Object.assign(item, { name: snapshot.name, status: MT5_STATUS[state] || "disconnected", state, monitor,
      ping: monitor && monitor.answered ? monitor.ping : 0,
      error: snapshot.error || "", halt: "", clock: snapshot.time, funds, breaks: [], stop: 0, symbols, history: [],
      ticks: snapshot.ticks || 0, resume: 0, kind: MT5_KIND, link: MT5_LINK, provider: REMOTE_PROVIDER,
      note: state === "error" ? snapshot.error || "error" : snapshot.note || state,
      address: `UDP ${snapshot.port}${peer ? ` · ${peer}` : ""}`,
      server: funds.server || (snapshot.path ? "MetaTrader 5 of this computer" : "MetaTrader 5"),
      account: funds.login ? String(funds.login) : "not connected yet", mode: funds.mode === "real" ? "real" : "demo",
      currency: funds.currency || "USD", balance: funds.balance, leverage: funds.leverage ? `1:${funds.leverage}` : "",
      settings: { path: snapshot.path || "", address: snapshot.address || "", port: snapshot.port || 0,
        symbol: snapshot.symbol || "", paused: !!snapshot.paused } });
    if (item.signature !== signature) {
      item.signature = signature;
      result.terminals = true;
    }
    applyQuotes(item, records, result);
    applyRobots(item, [], result);
    applyTrades(item, snapshot, result);
    applyJournal(item, snapshot.journal || [], result);
  }

  function applyTerminal(snapshot, result) {
    let item = terminal(snapshot.id);
    const live = snapshot.kind === DEMO_KIND;
    if (live) {
      remote.demo = true;
      if (yieldGenerated()) {
        item = terminal(snapshot.id);
        result.terminals = result.robots = result.trade = result.journal = true;
      }
    }
    if (item && !item.remote) {
      return;
    } else if (!item) {
      item = { id: snapshot.id, remote: true, provider: REMOTE_PROVIDER, link: REMOTE_LINK, mode: "demo", ping: 0,
        rate: 1, symbols: [] };
      model.terminals.splice(model.terminals.filter((other) => other.remote).length, 0, item);
    }
    if (snapshot.kind === MT5_KIND) {
      applyLive(item, snapshot, result);
      return;
    }
    const records = snapshot.symbols || [];
    const symbols = records.map((record) => record.name);
    const sources = snapshot.sources || [];
    const funds = snapshot.account || { balance: 0, equity: 0, profit: 0, margin: 0, free: 0 };
    // NOTE: A terminal that is restoring its saved state plays its test data again up to the tick it
    // had reached: it is shown as it will be after that, with the share of the way it has gone.
    const restoring = snapshot.state === "restoring";
    const restored = restoring && snapshot.resume > 0 ? Math.floor(snapshot.ticks / snapshot.resume * 100) : 0;
    const breaks = snapshot.breaks || [];
    const signature = [snapshot.name, snapshot.state, snapshot.error, snapshot.halt || "", snapshot.speed,
      symbols.join(","), snapshot.start || 0, restored, breaks.join(","), snapshot.break || 0].join("|");
    Object.assign(item, { name: snapshot.name, status: restoring ? (snapshot.paused ? "disconnected" : "connected") :
      REMOTE_STATUS[snapshot.state] || "disconnected",
      state: snapshot.state, error: snapshot.error || "", halt: snapshot.halt || "", clock: snapshot.time, funds,
      breaks, stop: snapshot.break || 0,
      symbols,
      history: snapshot.history || [], ticks: snapshot.ticks || 0, resume: snapshot.resume || 0,
      note: snapshot.state === "error" ? snapshot.error || "error" : restoring ? `restoring ${restored}%` :
        snapshot.state === "running" ? live ? "live" : `replay ${speedLabel(snapshot.speed)}` :
          snapshot.halt ? "paused: not enough money" : snapshot.break ? "paused at a breakpoint" :
            REMOTE_NOTES[snapshot.state] || snapshot.state,
      address: live ? "generated ticks, live" : `test data, ${speedLabel(snapshot.speed)}`,
      server: live ? "Demo emulator" : "Emulator", kind: snapshot.kind || REMOTE_LINK,
      account: live ? "demo market" : sources.map((source) => providerName(source.provider)).join(", "),
      currency: snapshot.currency, balance: funds.balance, leverage: `1:${snapshot.leverage}`,
      settings: { sources, balance: snapshot.balance, currency: snapshot.currency, leverage: snapshot.leverage,
        hedging: snapshot.hedging, speed: snapshot.speed, from: snapshot.from || "", start: snapshot.start || 0,
        origin: snapshot.origin || 0, paused: !!snapshot.paused } });
    if (item.signature !== signature) {
      item.signature = signature;
      result.terminals = true;
    }
    applyQuotes(item, records, result);
    applyRobots(item, snapshot.instances || [], result);
    applyTrades(item, snapshot, result);
    applyJournal(item, snapshot.journal || [], result);
  }

  function announce(result) {
    if (result.terminals) {
      emit("terminals");
    }
    if (result.quotes.length !== 0) {
      emit("quotes", result.quotes);
    }
    if (result.robots) {
      emit("robots");
    }
    if (result.trade || result.terminals) {
      emit("trade");
    }
    if (result.journal) {
      emit("journal");
    }
  }

  function applyOne(snapshot) {
    const result = { quotes: [], terminals: false, trade: false, robots: false, journal: false };
    applyTerminal(snapshot, result);
    announce(result);
    return terminal(snapshot.id);
  }

  // NOTE: Without the demo the demo terminals of the server are hidden: they go on playing there.
  function applyAll(list, first) {
    const result = { quotes: [], terminals: !!first, trade: false, robots: false, journal: false };
    list = list.filter((snapshot) => demo || snapshot.kind !== DEMO_KIND);
    const seen = new Set(list.map((snapshot) => snapshot.id));
    for (const snapshot of list) {
      applyTerminal(snapshot, result);
    }
    for (const item of [...model.terminals]) {
      if (item.remote && !seen.has(item.id)) {
        dropTerminal(item.id);
      }
    }
    announce(result);
    followPlots();
  }

  function plotState(id) {
    let state = remote.plots.get(id);
    if (!state) {
      state = { epoch: 0, after: 0, clock: 0, stamp: "", watched: 0, busy: false, again: false, pending: null,
        lines: new Map(),
        spectra: new Map() };
      remote.plots.set(id, state);
    }
    return state;
  }

  // NOTE: The lines of the robots of a terminal are asked for only while a chart shows them, and only
  // when the terminal has moved. The desk keeps what it has read and asks for the points that came
  // after: the answer starts at the asked moment, so the points of that moment are replaced.
  function followPlots() {
    const now = Date.now();
    for (const [id, state] of [...remote.plots]) {
      const item = terminal(id);
      if (!item || !item.remote) {
        remote.plots.delete(id);
      } else if (now - state.watched < PLOT_WATCH && state.stamp !== plotStamp(item)) {
        loadPlots(item, state);
      }
    }
  }

  function plotStamp(item) {
    return `${item.ticks}|${item.state}|${item.robots}`;
  }

  // NOTE: One reading at a time. A reading asked for while another runs starts right after it, so what
  // came in between (a step of the replay) is not left to the next poll.
  function loadPlots(item, state) {
    if (state.busy) {
      state.again = true;
      return state.pending;
    }
    state.busy = true;
    state.pending = readPlots(item, state).then(() => {
      state.busy = false;
      if (state.again) {
        state.again = false;
        return loadPlots(item, state);
      }
      return undefined;
    });
    return state.pending;
  }

  async function readPlots(item, state) {
    const stamp = plotStamp(item);
    const after = state.after;
    try {
      const data = await call("GET", `/terminals/${encodeURIComponent(item.id)}/plots?epoch=${state.epoch}` +
        `&after=${after}`);
      applyPlots(state, data, after);
      state.stamp = stamp;
      emit("plots", item.id);
    } catch (error) {
      state.stamp = "";
    }
  }

  function applyPlots(state, data, after) {
    if (data.epoch !== state.epoch) {
      state.lines.clear();
      state.epoch = data.epoch;
    }
    const seen = new Set();
    readSpectra(state.spectra, data);
    for (const record of data.robots || []) {
      for (const plot of record.plots || []) {
        const key = `${record.robot}/${plot.key}`;
        let line = state.lines.get(key);
        if (!line) {
          line = { time: [], value: [] };
          state.lines.set(key, line);
        }
        seen.add(key);
        Object.assign(line, { robot: record.robot, program: record.program, name: record.name, symbol: record.symbol,
          key: plot.key, title: plot.title, pane: plot.pane || "", format: plot.format || "",
          kind: plot.kind || "", fill: plot.fill || "" });
        let kept = line.time.length;
        while (kept > 0 && line.time[kept - 1] >= after) {
          kept--;
        }
        line.time.length = kept;
        line.value.length = kept;
        for (let index = 0; index < plot.time.length; index++) {
          line.time.push(plot.time[index]);
          line.value.push(plot.value[index] === null ? NaN : plot.value[index]);
        }
        if (line.time.length > PLOT_LIMIT) {
          thinPlot(line);
        }
      }
    }
    for (const key of [...state.lines.keys()]) {
      if (!seen.has(key)) {
        state.lines.delete(key);
      }
    }
    state.after = data.time || 0;
    state.clock = data.time || 0;
  }

  function readSpectra(target, data) {
    target.clear();
    for (const record of data.robots || []) {
      for (const shown of record.spectra || []) {
        target.set(`${record.robot}/${shown.key}`, { robot: record.robot, program: record.program,
          name: record.name, symbol: record.symbol, key: shown.key, title: shown.title,
          pane: shown.pane || (shown.kind === "curve" ? "" : shown.title),
          unit: shown.unit || "samples", time: shown.time, top: shown.top, window: shown.window, picked: shown.picked,
          span: shown.span || 0, levels: shown.levels || [], kind: shown.kind || "spectrum", base: shown.base || 0,
          format: shown.format || "" });
      }
    }
  }

  // NOTE: A very long line loses every second point of its older half. A break of the line stays.
  function thinPlot(line) {
    const half = line.time.length >> 1;
    let count = 0;
    for (let index = 0; index < line.time.length; index++) {
      if (index >= half || index % 2 === 1 || Number.isNaN(line.value[index])) {
        line.time[count] = line.time[index];
        line.value[count++] = line.value[index];
      }
    }
    line.time.length = count;
    line.value.length = count;
  }

  // NOTE: What the robots of a chart draw on it: the lines they look at when they decide. A group is
  // the lines of one robot that share a place: over the prices (an empty pane) or in a pane of their
  // own. A line holds its value until its next point and up to the clock of the terminal. A spectrum
  // (kind "spectrum") is not a line over time: the spectra of a pane are its `spectra`, each the last picture
  // of the robot (`spectrum` is the first one). A curve (kind "curve") is a line the robot draws anew as a
  // whole: it joins the lines of its pane (over the prices without one) as `curves`, `last` is the last one. An area (kind "area") is the stretch of time the robot
  // works on: it joins the group over the prices as `zones`, each a line of its length in seconds at
  // every moment it ends at. A mark (kind "mark", the oldest point of a History of a scheme) is kept the same
  // way and joins the group as `marks`: the chart draws its stretch as a lane. A line with `fill` (the key
  // of another line) makes a band with that line.
  // The chart shows what the robot has at its last tick, not at a moment of the screen: the earlier
  // pictures stay with the terminal (GET .../spectra?at=).
  // NOTE: What the outputs of the blocks of a scheme robot of the server hold after its last tick; a demo robot
  // has no blocks.
  async function robotState(id) {
    const item = instance(id);
    if (!item || !item.remote) {
      throw new Error(`robot '${id}' has no blocks`);
    }
    return call("GET", `/terminals/${encodeURIComponent(item.terminal)}/robots/${encodeURIComponent(id)}/state`);
  }

  function chartPlots(params) {
    const stand = bench(params);
    const holder = stand || (params && params.kind === "live" ? terminal(params.provider) : null);
    if (!holder || !holder.remote) {
      return [];
    }
    const symbol = String(stand ? stand.symbols[0] || "" : params.symbol).toLowerCase();
    const state = plotState(holder.id);
    const idle = Date.now() - state.watched >= PLOT_WATCH;
    state.watched = Date.now();
    if (idle && state.stamp !== plotStamp(holder)) {
      loadPlots(holder, state);
    }
    const groups = new Map();
    for (const line of state.lines.values()) {
      if (String(line.symbol).toLowerCase() !== symbol) {
        continue;
      }
      const id = `robot:${holder.id}/${line.robot}/${line.pane}`;
      if (!groups.has(id)) {
        groups.set(id, { id, saved: `${line.program}/${line.pane}`, name: line.name, program: line.program,
          pane: line.pane, format: line.format, clock: state.clock, lines: [], zones: [], marks: [] });
      }
      const group = groups.get(id);
      group[{ area: "zones", mark: "marks" }[line.kind] || "lines"].push(line);
      if (line.kind !== "area" && line.kind !== "mark" && group.lines.length === 1) {
        group.format = line.format;
      }
    }
    // NOTE: A curve with a pane goes into that pane: the window of a robot lies under its spectrum.
    for (const shown of state.spectra.values()) {
      if (String(shown.symbol).toLowerCase() !== symbol) {
        continue;
      }
      const id = `robot:${holder.id}/${shown.robot}/${shown.pane}`;
      if (!groups.has(id)) {
        groups.set(id, { id, saved: `${shown.program}/${shown.pane}`, name: shown.name, program: shown.program,
          pane: shown.pane, format: shown.format, clock: state.clock, lines: [] });
      }
      const group = groups.get(id);
      if (shown.kind === "curve") {
        group.curves = [...(group.curves || []), { title: shown.title, last: shown }];
      } else {
        const spectra = [...(group.spectra || []), shown];
        Object.assign(group, { kind: "spectrum", format: "decibel", lines: spectra, spectra, spectrum: spectra[0] });
      }
    }
    // NOTE: Two robots of one program on a chart are told apart by their magic numbers.
    for (const group of groups.values()) {
      const first = group.lines[0] || (group.curves ? group.curves[0].last : group.zones[0] || group.marks[0]);
      const worker = instance(first.robot);
      if (worker && [...state.lines.values(), ...state.spectra.values()].some((line) => line.robot !== first.robot &&
        line.program === first.program && String(line.symbol).toLowerCase() === symbol)) {
        group.name = `${first.name} #${worker.magic}`;
      }
      group.robot = first.robot;
    }
    return [...groups.values()];
  }

  // NOTE: The demo asks the server for its demo terminals, and the server adds them when it has none. They
  // take the place of the generated MetaTrader terminals; a server without them (an older one, the stand)
  // leaves the generated ones. A poll that was asked before is dropped: it does not know them yet.
  async function ensureDemo() {
    if (!demo || typeof fetch !== "function") {
      return;
    }
    try {
      const list = await call("POST", "/demo");
      if (!demo || !Array.isArray(list)) {
        return;
      }
      remote.applied = ++remote.sequence;
      remote.demo = true;
      const result = { quotes: [], terminals: false, trade: false, robots: false, journal: false };
      if (yieldGenerated()) {
        result.terminals = result.robots = result.trade = result.journal = true;
      }
      for (const snapshot of list) {
        applyTerminal(snapshot, result);
      }
      announce(result);
      followPlots();
    } catch (error) {
      return;
    }
  }

  // NOTE: An answer that comes after a newer one was applied is dropped. Without a server (a plain
  // browser demo) or with an older one the desk asks again rarely and stays a pure demo.
  async function refresh() {
    const sequence = ++remote.sequence;
    let delay = REMOTE_POLL;
    try {
      const list = await call("GET", "/terminals");
      if (sequence > remote.applied && Array.isArray(list)) {
        // NOTE: The first answer tells the charts which of their terminals are there, even when it has none.
        const first = remote.applied === 0;
        remote.applied = sequence;
        applyAll(list, first);
      }
    } catch (error) {
      delay = REMOTE_RETRY;
    }
    if (delay !== remote.delay) {
      remote.delay = delay;
      clearInterval(remote.timer);
      remote.timer = setInterval(() => {
        if (!document.hidden) {
          refresh();
        }
      }, delay);
    }
  }

  // NOTE: The schemes of the scheme editor are robots of the server too: a scheme that is gone leaves the list
  // unless a robot still runs it, a new one goes after the robots of the server before it.
  async function loadPrograms() {
    try {
      const programs = await call("GET", "/robots");
      const known = new Set(programs.map((program) => program.id));
      for (let index = ROBOTS.length - 1; index >= 0; index--) {
        const id = ROBOTS[index].id;
        if (ROBOTS[index].server && !known.has(id) && !model.instances.some((worker) => worker.robot === id)) {
          ROBOTS.splice(index, 1);
        }
      }
      let place = 0;
      for (const program of programs) {
        const record = { id: program.id, name: program.name, version: program.version, style: program.style,
          description: program.description, group: program.group || "", server: true,
          inputs: program.inputs.map((input) => [input.key, input.title, input.value, input.group || ""]) };
        const index = ROBOTS.findIndex((item) => item.id === program.id);
        if (index < 0) {
          ROBOTS.splice(place, 0, record);
          place++;
        } else {
          ROBOTS.splice(index, 1, record);
          place = index + 1;
        }
      }
      emit("robots");
    } catch (error) {
      return;
    }
  }

  function saveRemote(item, data) {
    const body = { kind: REMOTE_LINK, name: data.name, sources: data.sources, balance: data.balance,
      currency: data.currency, leverage: data.leverage, hedging: data.hedging, speed: data.speed, from: data.from,
      start: item && (data.from || "") === item.settings.from ? item.settings.start : 0,
      paused: item ? item.settings.paused : false };
    return call(item ? "PUT" : "POST", item ? `/terminals/${encodeURIComponent(item.id)}` : "/terminals", body)
      .then(applyOne);
  }

  // NOTE: A MetaTrader terminal keeps its path; port 0 keeps the port it has, or takes a free one of the range of
  // the settings for a new terminal.
  function saveLive(item, data) {
    const body = { kind: MT5_KIND, name: data.name, address: data.address, port: data.port || 0,
      symbol: data.symbol, path: item ? item.settings.path : "", paused: item ? item.settings.paused : false };
    return call(item ? "PUT" : "POST", item ? `/terminals/${encodeURIComponent(item.id)}` : "/terminals", body)
      .then(applyOne);
  }

  // NOTE: The server looks for MetaTrader terminals in the search paths of the settings and adds the new ones,
  // stopped. The answer tells how many it found, added and missed, and carries all MetaTrader terminals.
  function importTerminals() {
    return call("POST", "/import").then((data) => {
      const result = { quotes: [], terminals: false, trade: false, robots: false, journal: false };
      for (const snapshot of data.terminals || []) {
        applyTerminal(snapshot, result);
      }
      announce(result);
      return data;
    });
  }

  // NOTE: The bench of a test data symbol is the terminal emulator that replays this symbol alone. A
  // chart of the symbol shows the robots, the deals and the place of the replay of its bench.
  function bench(params) {
    if (!params || params.kind !== "test") {
      return null;
    }
    const provider = String(params.provider).toLowerCase();
    const symbol = String(params.symbol).toLowerCase();
    return model.terminals.find((item) => {
      const sources = item.remote && item.settings && item.settings.sources || [];
      return sources.length === 1 && String(sources[0].provider).toLowerCase() === provider &&
        (sources[0].symbols || []).length === 1 && String(sources[0].symbols[0]).toLowerCase() === symbol;
    }) || null;
  }

  function openBench(params) {
    const item = bench(params);
    if (item) {
      return Promise.resolve(item);
    }
    return call("POST", "/terminals", { kind: REMOTE_LINK, ...BENCH_ACCOUNT, paused: true,
      name: `Test · ${String(params.symbol).toUpperCase()}`.slice(0, BENCH_NAME),
      sources: [{ provider: params.provider, symbols: [params.symbol] }] }).then(applyOne);
  }

  function updateRemote(item, changes) {
    return report(item, call("PUT", `/terminals/${encodeURIComponent(item.id)}`, { kind: REMOTE_LINK,
      name: item.name, ...item.settings, ...changes }).then(applyOne));
  }

  // NOTE: A new start drops the account and waits, paused, at the chosen moment of the test data: the
  // replay goes from there when the terminal is started. Zero is the beginning of the data.
  function setReplayStart(id, time) {
    const item = terminal(id);
    if (item && item.remote) {
      const start = Math.max(0, Math.floor(time));
      item.settings.start = start;
      emit("urgent", item.id);
      updateRemote(item, { start, paused: true }).then(() => emit("urgent", item.id));
    }
  }

  function setTerminalSpeed(id, speed) {
    const item = terminal(id);
    if (item && item.remote) {
      updateRemote(item, { speed });
    }
  }

  // NOTE: A breakpoint is a moment of the test data the replay stops at. A click near a breakpoint
  // that is there already (closer than `reach` milliseconds) takes it away, another click adds one.
  function toggleBreak(id, time, reach) {
    const item = terminal(id);
    if (!item || !item.remote) {
      return;
    }
    const moment = Math.floor(time);
    const near = item.breaks.find((other) => Math.abs(other - moment) <= reach);
    setBreaks(id, near === undefined ? [...item.breaks, moment] : item.breaks.filter((other) => other !== near));
  }

  // NOTE: A breakpoint dragged over the chart: the one at `from` goes to `to`.
  function moveBreak(id, from, to) {
    const item = terminal(id);
    const moment = Math.floor(to);
    if (item && item.remote && moment > 0 && moment !== from) {
      setBreaks(id, [...item.breaks.filter((other) => other !== from && other !== moment), moment]);
    }
  }

  // NOTE: The charts show the new breakpoints at once ("urgent"), the answer of the server puts them right.
  function setBreaks(id, breaks) {
    const item = terminal(id);
    if (item && item.remote) {
      item.breaks = [...breaks].sort((left, right) => left - right);
      emit("urgent", item.id);
      report(item, call("PUT", `/terminals/${encodeURIComponent(item.id)}/breaks`, { breaks }).then(applyOne)
        .then(() => emit("urgent", item.id)));
    }
  }

  // NOTE: A step pauses the replay and plays `ticks` ticks of it at once. It is the hand of the user on
  // the replay, so nothing waits for the next poll: the charts are told at once ("urgent"), then the lines
  // of the robots are read and the charts are told again.
  function stepTerminal(id, ticks) {
    const item = terminal(id);
    if (item && item.remote) {
      report(item, call("POST", `/terminals/${encodeURIComponent(item.id)}/step?ticks=${ticks || 1}`).then(applyOne)
        .then(() => {
          emit("urgent", item.id);
          const state = remote.plots.get(item.id);
          return state && Date.now() - state.watched < PLOT_WATCH ?
            loadPlots(item, state).then(() => emit("urgent", item.id)) : null;
        }));
    }
  }

  function replayCursors(item) {
    const cursors = [];
    // NOTE: A cursor with a `handle` is moved and taken away by hand on the chart. The cursor of a replay
    // that stands (a step, a breakpoint, a pause) is `reveal`: a chart brings it into its window.
    for (const time of item.breaks || []) {
      cursors.push({ time, label: BREAK_GLYPH, glyph: true, flat: true, level: "warning", dashed: time !== item.stop,
        faint: time !== item.stop, handle: { icon: "circle-large", title: "Breakpoint: the replay stops here. " +
          "Drag it to another moment.", removal: "Remove the breakpoint",
        move: (to) => moveBreak(item.id, time, to),
        remove: () => setBreaks(item.id, item.breaks.filter((other) => other !== time)) } });
    }
    if (item.settings.start > 0) {
      cursors.push({ time: item.settings.start, label: "Start", level: "info", dashed: true,
        handle: { text: "Start", title: "Start of the replay. Drag it to another moment: the account starts anew.",
          removal: "Start from the beginning of the data", move: (to) => setReplayStart(item.id, to),
          remove: () => setReplayStart(item.id, 0) } });
    }
    if (item.ticks > 0 && item.clock > 0) {
      cursors.push({ time: item.clock, reveal: item.state !== "running" && item.state !== "restoring",
        ...(item.halt ? { label: "No money", level: "error" } :
          { label: item.state === "finished" ? "End" : item.stop ? "Breakpoint" : "Replay", level: "warning" }) });
    }
    return cursors;
  }

  function restartTerminal(id) {
    const item = terminal(id);
    if (item && item.remote) {
      report(item, command(item, "restart"));
    }
  }

  function attachRemote(owner, program, data) {
    if (!program || !program.server) {
      const names = ROBOTS.filter((item) => item.server).map((item) => item.name).join(", ");
      throw new Error(`“${program ? program.name : data.robot}” is a demo robot of this window. A terminal ` +
        `emulator runs the robots of the server${names ? `: ${names}` : ""}.`);
    }
    const known = new Set(model.instances.map((worker) => worker.id));
    const inputs = Object.fromEntries(Object.entries(data.inputs || {}).filter(([, value]) =>
      typeof value === "number"));
    return call("POST", `/terminals/${encodeURIComponent(owner.id)}/robots`, { program: data.robot,
      symbol: data.symbol, timeframe: data.timeframe, inputs, stopped: !data.start }).then((snapshot) => {
      applyOne(snapshot);
      return model.instances.find((worker) => worker.terminal === owner.id && !known.has(worker.id));
    });
  }

  // NOTE: A demo terminal has no test data: its chart reads the ticks the terminal has made so far. A chart of
  // a MetaTrader terminal reads the history of the terminal itself.
  function sourcePath(target) {
    const owner = terminal(target.terminal);
    if (owner && (owner.kind === DEMO_KIND || owner.kind === MT5_KIND)) {
      return `${REMOTE_API}/terminals/${encodeURIComponent(owner.id)}/symbols/${encodeURIComponent(target.symbol)}`;
    }
    const info = quote(target.terminal, target.symbol).info;
    return `${REMOTE_DATA}/${encodeURIComponent(info.provider)}/symbols/${encodeURIComponent(info.source)}`;
  }

  // NOTE: The history of an emulator symbol is the test data itself, cut at the tick the terminal has
  // shown last: a chart must not look into the future of the replay.
  function cutSeries(data, stride, limit, count) {
    const end = lowerBound(data, stride, limit + 0.0005);
    return data.subarray(Math.max(0, end - count) * stride, end * stride);
  }

  // NOTE: A chart opened without a start time shows the latest records. The test data is read forward
  // only, so the window before the clock is widened until it holds enough ticks, and a dense window
  // is read page by page up to the clock. Less than a full page is returned: the view then knows
  // that the history is complete and adds live ticks to it.
  async function latestTicks(root, limit, count) {
    let data = new Float64Array(0);
    let span = REMOTE_WINDOW;
    for (let attempt = 0; attempt < REMOTE_WINDOW_TRIES; attempt++, span *= REMOTE_WINDOW_GROWTH) {
      const first = Math.max(0, limit - span);
      let from = Math.round(first * 1000);
      data = new Float64Array(0);
      for (let page = 0; page < REMOTE_PAGES; page++) {
        const part = await fetchSeries(`${root}/quotes?from=${from}&count=${count}`);
        const joined = new Float64Array(data.length + part.length);
        joined.set(data);
        joined.set(part, data.length);
        data = joined.subarray(Math.max(0, joined.length - count * 3));
        if (part.length < count * 3 || part[part.length - 3] >= limit) {
          break;
        }
        from = Math.round(part[part.length - 3] * 1000) + 1;
      }
      data = cutSeries(data, 3, limit, count - 1);
      if (data.length >= REMOTE_WINDOW_ENOUGH * 3 || first === 0) {
        break;
      }
    }
    return data;
  }

  async function remoteSeries(target, count) {
    const item = quote(target.terminal, target.symbol);
    const root = sourcePath(target);
    const limit = item.time || terminal(target.terminal).clock;
    const from = Number(target.query.get("from") || 0);
    if (target.what !== "candles") {
      return from === 0 ? latestTicks(root, limit, count) :
        cutSeries(await fetchSeries(`${root}/quotes?from=${from}&count=${count}`), 3, limit, count);
    }
    const timeframe = target.query.get("timeframe") || item.info.timeframe || "m1";
    const seconds = frameSeconds(timeframe);
    const index = Number(target.query.get("index") || 0);
    const first = from !== 0 ? from : Math.max(0, Math.floor(limit / 1000) - (count - 1) * seconds);
    const data = await fetchSeries(`${root}/candles?from=${first}&count=${count}` +
      `&timeframe=${encodeURIComponent(timeframe)}&index=${index}`);
    const result = cutSeries(data, 6, limit - seconds * 1000 + 1, from === 0 ? count - 1 : count).slice();
    for (let offset = 1; offset < result.length; offset += 6) {
      result[offset] = index + (offset - 1) / 6;
    }
    return result;
  }

  function mixBucket(value) {
    let mixed = Math.imul((value ^ (value >>> 15)) >>> 0, 2246822519) >>> 0;
    mixed = Math.imul(mixed ^ (mixed >>> 13), 3266489917) >>> 0;
    return (mixed ^ (mixed >>> 16)) >>> 0;
  }

  // NOTE: Marks of a chart: trades, signals and robot notes. Positions, orders, deals and robot logs
  // come from the demo model. Signals and notes are derived from the loaded prices, so that the same
  // chart always shows the same marks. source = { count, candles, time, open, high, low, close }.
  function chartMarks(params, source, digits) {
    const stand = bench(params);
    if (stand && stand.symbols.length !== 0) {
      const target = { terminal: stand.id, symbol: stand.symbols[0] };
      const pack = chartMarks({ kind: "live", provider: target.terminal, symbol: target.symbol }, source, digits);
      for (const mark of pack.marks) {
        mark.target = target;
      }
      return { ...pack, cursors: replayCursors(stand) };
    }
    const marks = [];
    const lines = [];
    const count = source.count;
    const live = params.kind === "live";
    const holder = live ? terminal(params.provider) : null;
    const real = !!holder && !!holder.remote;
    const worker = live ? model.instances.find((item) => item.terminal === params.provider &&
      item.symbol === params.symbol) : null;
    const program = robot(worker ? worker.robot : "ma-cross");
    const owner = worker ? instanceTitle(worker) : real ? holder.name : `${program.name} · preview`;
    const flagOwner = worker ? worker.id : `preview/${program.id}`;
    const symbol = String(params.symbol).toUpperCase();
    const price = (value) => value.toFixed(digits);
    const prefix = `${params.kind}/${params.provider}/${params.symbol}`;
    const common = { source: owner, robot: worker ? worker.id : "", program: program.id, flagOwner, live };
    if (live) {
      for (const position of model.positions) {
        if (position.terminal === params.provider && position.symbol === params.symbol) {
          lines.push({ kind: "position", id: position.id, ticket: position.ticket || position.id,
            side: position.side, price: position.price,
            stop: position.stop, take: position.take, volume: position.volume, robot: position.robot,
            time: position.time });
        }
      }
      for (const order of model.orders) {
        if (order.terminal === params.provider && order.symbol === params.symbol) {
          lines.push({ kind: "order", id: order.id, ticket: order.ticket || order.id, side: order.side,
            type: order.type, price: order.price,
            volume: order.volume, robot: order.robot, time: order.time });
        }
      }
    }
    if (count < 40) {
      return { marks, lines, owner };
    }
    const first = source.time[0];
    const last = source.time[count - 1];
    const indexOf = (time) => {
      let low = 0;
      let high = count;
      while (low < high) {
        const middle = (low + high) >> 1;
        if (source.time[middle] < time) {
          low = middle + 1;
        } else {
          high = middle;
        }
      }
      return Math.min(count - 1, low);
    };
    const [fast, slow] = source.candles ? MARK_PERIODS.candles : MARK_PERIODS.ticks;
    let fastSum = 0;
    let slowSum = 0;
    let previous = 0;
    let opened = null;
    // NOTE: Signals and notes below are an invention of the demo. A terminal emulator shows only what
    // really happened on it: its positions, orders, deals and the messages of its robots.
    const invented = demo && !real;
    for (let index = 0; index < count && invented; index++) {
      fastSum += source.close[index] - (index >= fast ? source.close[index - fast] : 0);
      slowSum += source.close[index] - (index >= slow ? source.close[index - slow] : 0);
      if (index < slow) {
        continue;
      }
      const sign = fastSum / fast >= slowSum / slow ? 1 : -1;
      if (previous !== 0 && sign !== previous) {
        const side = sign > 0 ? "buy" : "sell";
        marks.push({ ...common, key: `${prefix}/signal/${source.time[index]}`, type: "signal", level: "info", side,
          index, time: source.time[index], price: source.close[index],
          title: side === "buy" ? "Buy signal" : "Sell signal",
          text: `The fast average (${fast}) crossed ${side === "buy" ? "above" : "below"} the slow one (${slow}).`,
          facts: [["Symbol", symbol], ["Price", price(source.close[index])],
            ["Averages", `${price(fastSum / fast)} / ${price(slowSum / slow)}`]] });
        if (!live && index + 1 < count) {
          const entry = index + 1;
          const fill = source.open[entry];
          if (opened) {
            const profit = (fill - opened.price) * (opened.side === "buy" ? 1 : -1);
            marks.push({ ...common, key: `${prefix}/out/${source.time[entry]}`, type: "trade", entry: "out",
              level: profit >= 0 ? "success" : "warning", side: opened.side === "buy" ? "sell" : "buy", index: entry,
              time: source.time[entry], price: fill, profit, link: { index: opened.index, price: opened.price },
              title: `Position closed, ${profit >= 0 ? "+" : "−"}${Math.round(Math.abs(profit) * 10 ** digits)} points`,
              text: `${opened.side === "buy" ? "Long" : "Short"} from ${price(opened.price)} closed at ` +
                `${price(fill)} by the opposite signal.`,
              facts: [["Symbol", symbol], ["Open price", price(opened.price)], ["Close price", price(fill)],
                ["Bars held", String(entry - opened.index)]] });
          }
          opened = { side, index: entry, price: fill };
          marks.push({ ...common, key: `${prefix}/in/${source.time[entry]}`, type: "trade", entry: "in", level: "info",
            side, index: entry, time: source.time[entry], price: fill,
            title: `${side === "buy" ? "Buy" : "Sell"} 0.10 ${symbol}`,
            text: `Position opened at ${price(fill)} after the ${side} signal.`,
            facts: [["Symbol", symbol], ["Volume", "0.10"], ["Price", price(fill)]] });
        }
      }
      previous = sign;
    }
    const bucketSize = source.candles ? Math.max(60000, source.time[1] - source.time[0]) : 60000;
    let bucket = Math.floor(first / bucketSize);
    for (let index = slow; index < count && invented; index++) {
      const current = Math.floor(source.time[index] / bucketSize);
      if (current === bucket) {
        continue;
      }
      bucket = current;
      const mixed = mixBucket(current ^ seedOf(prefix.toLowerCase()));
      if (mixed % MARK_NOTE_EVERY !== 0) {
        continue;
      }
      const [level, title, text, toggle] = MARK_NOTES[(mixed >>> 8) % MARK_NOTES.length];
      marks.push({ ...common, key: `${prefix}/note/${source.time[index]}`, type: "note", level, index,
        time: source.time[index], price: source.high[index], title,
        text: text(symbol, ((mixed >>> 16) & 255) / 255),
        facts: [["Symbol", symbol], ["Price", price(source.close[index])]],
        toggles: toggle ? [{ name: toggle[0], label: toggle[1], hint: toggle[2] }] : [] });
    }
    if (worker) {
      // NOTE: A server robot logs every step (each move of a trailing stop): the chart keeps its problems
      // only, the trades are marked by the positions and deals themselves.
      for (const line of worker.log) {
        if (line.time >= first && line.time <= last && (!real || line.level !== "info")) {
          const index = indexOf(line.time);
          marks.push({ ...common, key: `${prefix}/log/${line.time}/${line.text}`, type: "note",
            level: line.level === "error" ? "error" : "info", index, time: line.time, price: source.high[index],
            title: line.level === "error" ? "Robot error" : "Robot message", text: `${line.text}.`,
            facts: [["Symbol", symbol]], toggles: [] });
        }
      }
    }
    if (live) {
      let low = Infinity;
      let high = -Infinity;
      for (let index = 0; index < count; index++) {
        low = Math.min(low, source.low[index]);
        high = Math.max(high, source.high[index]);
      }
      for (const position of lines) {
        if (position.kind === "position" && position.time >= first && position.price >= low &&
          position.price <= high) {
          const holder = position.robot ? instance(position.robot) : null;
          marks.push({ ...common, source: holder ? instanceTitle(holder) : terminal(params.provider).name,
            robot: position.robot, key: `${prefix}/position/${position.id}`, type: "trade", entry: "in",
            level: "info", side: position.side, index: indexOf(position.time), time: position.time,
            price: position.price, position: position.id,
            title: `${position.side === "buy" ? "Buy" : "Sell"} ${position.volume.toFixed(2)} ${symbol}`,
            text: `Position #${position.ticket} opened at ${price(position.price)}.`,
            facts: [["Ticket", String(position.ticket)], ["Volume", position.volume.toFixed(2)],
              ["Price", price(position.price)]] });
        }
      }
      // NOTE: An emulator keeps the deals that opened closed positions too: a robot that turns often
      // shows every entry, the open position is marked by itself. A close by the stop loss or the take
      // profit carries "[sl price]" or "[tp price]" in its comment.
      const open = new Set(lines.filter((line) => line.kind === "position").map((line) => line.ticket));
      const entries = new Map();
      for (const deal of model.deals) {
        if (real && deal.terminal === params.provider && deal.entry === "in" && deal.time >= first) {
          entries.set(deal.position, deal);
        }
      }
      for (const deal of model.deals) {
        if (real && deal.terminal === params.provider && deal.symbol === params.symbol && deal.entry === "in" &&
          !open.has(deal.position) && deal.time >= first && deal.time <= last && deal.price >= low &&
          deal.price <= high) {
          const holder = deal.robot ? instance(deal.robot) : null;
          marks.push({ ...common, source: holder ? instanceTitle(holder) : terminal(params.provider).name,
            robot: deal.robot, key: `${prefix}/entry/${deal.id}`, type: "trade", entry: "in", level: "info",
            side: deal.side, index: indexOf(deal.time), time: deal.time, price: deal.price,
            title: `${deal.side === "buy" ? "Buy" : "Sell"} ${deal.volume.toFixed(2)} ${symbol}`,
            text: `Deal #${deal.ticket || deal.id} opened position #${deal.position} at ${price(deal.price)}.`,
            facts: [["Ticket", String(deal.ticket || deal.id)], ["Position", String(deal.position)],
              ["Volume", deal.volume.toFixed(2)], ["Price", price(deal.price)]] });
        }
      }
      for (const deal of model.deals) {
        if (deal.terminal === params.provider && deal.symbol === params.symbol && deal.entry === "out" &&
          deal.time >= first && deal.time <= last && deal.price >= low && deal.price <= high) {
          const holder = deal.robot ? instance(deal.robot) : null;
          const reason = String(deal.comment || "").startsWith("[sl") ? "Stop loss" :
            String(deal.comment || "").startsWith("[tp") ? "Take profit" :
              String(deal.comment || "").startsWith("[so") ? "Stop out" : "Position closed";
          const entry = entries.get(deal.position);
          marks.push({ ...common, source: holder ? instanceTitle(holder) : terminal(params.provider).name,
            robot: deal.robot, key: `${prefix}/deal/${deal.id}`, type: "trade", entry: "out",
            level: reason === "Stop loss" || reason === "Stop out" ? "error" : deal.profit >= 0 ? "success" :
              "warning", side: deal.side,
            index: indexOf(deal.time), time: deal.time, price: deal.price, profit: deal.profit,
            link: entry && entry.time <= deal.time ? { index: indexOf(entry.time), price: entry.price } : undefined,
            title: `${reason}, ${deal.profit >= 0 ? "+" : "−"}${Math.abs(deal.profit).toFixed(2)}`,
            text: `Deal #${deal.ticket || deal.id}: ${deal.side} ${deal.volume.toFixed(2)} ${symbol} at ` +
              `${price(deal.price)}.`,
            facts: [["Ticket", String(deal.ticket || deal.id)], ["Volume", deal.volume.toFixed(2)],
              ["Price", price(deal.price)],
              ["Profit", deal.profit.toFixed(2)], ...(deal.comment ? [["Comment", deal.comment]] : [])] });
        }
      }
    }
    marks.sort((left, right) => left.index - right.index);
    return { marks, lines, owner };
  }

  // NOTE: The demo is seeded next to what the server has: the records of the terminal emulators stay
  // in front of the generated ones, like after a start.
  function seedDemo() {
    const kept = { terminals: model.terminals, instances: model.instances, journal: model.journal };
    started = Date.now();
    base = ticking ? started : DEMO_NOW;
    seedModel();
    if (remote.demo) {
      yieldGenerated();
    }
    model.terminals.unshift(...kept.terminals);
    model.instances.unshift(...kept.instances);
    model.journal.push(...kept.journal);
    if (ticking) {
      timer = setInterval(tick, TICK_MILLISECONDS);
    }
  }

  // NOTE: Without the demo the model keeps what the server has: the terminal emulators with their
  // quotes, robots, trades and journal lines. Test runs exist in the demo only.
  function clearDemo() {
    clearInterval(timer);
    timer = 0;
    model.terminals = model.terminals.filter((item) => item.remote && item.kind !== DEMO_KIND);
    for (const [key, entry] of quotes) {
      if (!isRemote(entry.terminal)) {
        quotes.delete(key);
      }
    }
    history.clear();
    for (const name of ["instances", "positions", "orders", "deals"]) {
      model[name] = model[name].filter((record) => record.remote && isRemote(record.terminal));
    }
    model.runs = [];
    model.journal = model.journal.filter((entry) => isRemote(entry.terminal));
  }

  function setDemo(value) {
    if (demo === !!value) {
      return;
    }
    demo = !!value;
    store(DEMO_KEY, demo ? "on" : "off");
    if (demo) {
      seedDemo();
      ensureDemo();
    } else {
      clearDemo();
    }
    journal(APP_NAME, demo ? "demo mode switched on: generated terminals, robots and test runs are shown" :
      "demo mode switched off: only the data of the server is shown");
    for (const name of ["demo", "terminals", "robots", "trade", "runs"]) {
      emit(name);
    }
  }

  function start() {
    demo = switched(DEMO_KEY, DEFAULTS.demo.shown);
    ticking = switched(TICKING_KEY, DEFAULTS.demo.ticking);
    started = Date.now();
    base = ticking ? started : DEMO_NOW;
    loadCatalog();
    if (demo) {
      seedDemo();
    }
    if (typeof fetch === "function") {
      loadPrograms();
      refresh();
      ensureDemo();
    }
  }

  start();
  return {
    TIMEFRAMES, PROVIDER_KINDS, SPEEDS, SPEED_MAX, DEMO_KIND, MT5_KIND, MT5_LINK, model, on, now, spec, quote, terminal, link, robot, instance,
    instanceTitle, provider, providerName, account, summary, positionProfit, placeOrder, closePosition, closeAll,
    cancelOrder, setTerminalStatus, saveTerminal, importTerminals, removeTerminal, restartTerminal, setRobotStatus, setAllRobots, attachRobot,
    pingLabel, busyLabel, PING_TIMEOUT, BUSY_SHOWN,
    setRobotInputs, reloadPrograms: loadPrograms,
    removeRobot, bench, openBench, setReplayStart, setTerminalSpeed, toggleBreak, moveBreak, setBreaks, stepTerminal,
    startRun, stopRun, removeRun, runTrades, saveProvider, removeProvider, handles, request, series, tick,
    pinJournal, flag, setFlag, chartMarks, chartPlots, robotState, refresh, setDemo,
    get demo() {
      return demo;
    },
    get robots() {
      return demo ? ROBOTS : ROBOTS.filter((item) => item.server);
    },
    get ticking() {
      return ticking && timer !== 0;
    },
  };
})();
