"use strict";

// NOTE: Demo model of the trading desk. Nothing here talks to a terminal or to the server:
// terminals, live quotes, robots, test runs, positions and orders are generated in the browser,
// so that the interface can be designed before the server gets these APIs. The provider catalog
// repeats the sources of docs/tick_samples/README.md.
const desk = (() => {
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

  const PROVIDERS = [
    ["dukascopy", "Dukascopy", "https://www.dukascopy.com", "broker", ["Forex", "CFD"], "",
      "Swiss bank and broker. Free tick history of FX pairs and CFDs, exported as CSV."],
    ["histdata", "HistData.com", "https://www.histdata.com", "vendor", ["Forex"], "",
      "Free archive of FX quotes: ticks and one-minute bars in monthly files."],
    ["truefx", "TrueFX", "https://www.truefx.com", "vendor", ["Forex"], "",
      "Free tick quotes of the major FX pairs in monthly archives."],
    ["metatrader5", "MetaTrader 5", "https://www.metatrader5.com", "platform",
      ["Forex", "CFD", "Futures", "Stocks"], "bridge",
      "Trading platform of MetaQuotes. Any broker symbol: exported ticks and bars, and live " +
      "trading through the metabox bridge (a DLL in the terminal or UDP)."],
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
    ["kraken", "Kraken", "https://www.kraken.com", "exchange", ["Crypto"], "",
      "Crypto exchange. Downloadable time and sales, one file per currency pair."],
    ["tardis", "Tardis.dev", "https://tardis.dev", "vendor", ["Crypto"], "",
      "Vendor of tick-level crypto data of more than forty venues: trades and quotes."],
    ["finam", "Finam", "https://www.finam.ru", "broker", ["Stocks", "Futures", "Forex"], "",
      "Russian broker. Export of trades and bars of the Moscow Exchange instruments."],
    ["moex", "Moscow Exchange", "https://www.moex.com", "exchange", ["Stocks", "Bonds", "Forex"], "",
      "The exchange itself: full order log files of the stock and currency markets."],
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
  let ticking = true;
  let timer = 0;
  let base = DEMO_NOW;
  let started = 0;
  let next = random(20261126);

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

  function store(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch (error) {
      return;
    }
  }

  function now() {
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

  function spec(symbol) {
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
    if (order.type === "market") {
      return openPosition(order);
    }
    const owner = terminal(order.terminal);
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
    if (index >= 0) {
      const [order] = model.orders.splice(index, 1);
      journal(terminal(order.terminal).name, `order #${order.id} cancelled`);
      emit("trade");
    }
  }

  function setTerminalStatus(id, status) {
    const item = terminal(id);
    if (!item || item.status === status) {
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
    if (!item) {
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
    const index = model.terminals.findIndex((item) => item.id === id);
    if (index < 0) {
      return;
    }
    const [item] = model.terminals.splice(index, 1);
    model.positions = model.positions.filter((position) => position.terminal !== id);
    model.orders = model.orders.filter((order) => order.terminal !== id);
    model.instances = model.instances.filter((worker) => worker.terminal !== id);
    journal("Terminals", `terminal “${item.name}” removed`);
    emit("terminals");
    emit("robots");
    emit("trade");
  }

  function workerLog(worker, text, level) {
    worker.log.push({ time: now(), text, level: level || "info" });
    if (worker.log.length > 200) {
      worker.log.shift();
    }
  }

  function setRobotStatus(id, status) {
    const worker = instance(id);
    if (!worker || worker.status === status) {
      return;
    }
    const owner = terminal(worker.terminal);
    if (status === "running" && (!owner || owner.status !== "connected")) {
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

  function removeRobot(id) {
    const index = model.instances.findIndex((worker) => worker.id === id);
    if (index >= 0) {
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
    journal("Tester", `run #${run.id} started: ${robot(run.robot).name} on ${run.provider}/${run.symbol}`);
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
  }

  function saveCatalog() {
    store(CUSTOM_PROVIDERS_KEY, JSON.stringify(model.catalog.filter((item) => item.origin === "user")));
    emit("providers");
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
      ["ma-cross", "dukascopy", "eurusd", "M15", "done", 1, 2024, 2025],
      ["grid-master", "dukascopy", "xauusd", "M5", "done", 1, 2025, 2026],
      ["breakout", "binance", "btcusdt", "H1", "running", 0.42, 2025, 2026],
      ["mean-reversion", "histdata", "audjpy", "M30", "done", 1, 2023, 2025],
      ["night-scalper", "dukascopy", "gbpusd", "M1", "failed", 0.17, 2025, 2026],
      ["ma-cross", "dukascopy", "usdjpy", "H1", "queued", 0, 2024, 2026],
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
      [7300, "metabox", "trading desk started with demo data"],
      [7290, "MT5 Main", "connected to Demo-Server (demo data, ping 14 ms)"],
      [7288, "MT5 Hedge", "connected to Live-Server-2 (demo data, ping 38 ms)"],
      [7285, "Binance Futures", "connected to USD-M futures (demo data, ping 61 ms)"],
      [7280, "MOEX via Finam", "connection refused: the session token has expired", "error"],
      [5398, "MA Cross · EURUSD", "buy 0.10 EURUSD, position opened"],
      [3100, "Grid Master · XAUUSD", "sell 0.05 XAUUSD, grid level 3"],
      [1900, "Pairs Arbitrage · SBER", "cannot send the order: the terminal is not connected", "error"],
      [840, "Night Scalper · EURJPY", "position closed in profit"],
      [360, "Tester", "run #35 started: Breakout Hunter on binance/btcusdt"],
    ];
    model.journal = lines.map(([seconds, source, text, level]) =>
      ({ id: ++model.note, time: base - seconds * 1000, source, text, level: level || "info" }));
  }

  function tick() {
    const time = now();
    const changed = [];
    for (const item of quotes.values()) {
      const owner = terminal(item.terminal);
      if (owner && owner.status === "connected" && next() < 0.45 && moveQuote(item, time)) {
        changed.push(item);
      }
    }
    if (changed.length !== 0) {
      emit("quotes", changed);
    }
    let traded = false;
    for (const worker of model.instances) {
      if (worker.status !== "running" || next() > 0.012) {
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
    if (target.what === "candles") {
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

  function mixBucket(value) {
    let mixed = Math.imul((value ^ (value >>> 15)) >>> 0, 2246822519) >>> 0;
    mixed = Math.imul(mixed ^ (mixed >>> 13), 3266489917) >>> 0;
    return (mixed ^ (mixed >>> 16)) >>> 0;
  }

  // NOTE: Marks of a chart: trades, signals and robot notes. Positions, orders, deals and robot logs
  // come from the demo model. Signals and notes are derived from the loaded prices, so that the same
  // chart always shows the same marks. source = { count, candles, time, open, high, low, close }.
  function chartMarks(params, source, digits) {
    const marks = [];
    const lines = [];
    const count = source.count;
    const live = params.kind === "live";
    const worker = live ? model.instances.find((item) => item.terminal === params.provider &&
      item.symbol === params.symbol) : null;
    const program = robot(worker ? worker.robot : "ma-cross");
    const owner = worker ? instanceTitle(worker) : `${program.name} · preview`;
    const flagOwner = worker ? worker.id : `preview/${program.id}`;
    const symbol = String(params.symbol).toUpperCase();
    const price = (value) => value.toFixed(digits);
    const prefix = `${params.kind}/${params.provider}/${params.symbol}`;
    const common = { source: owner, robot: worker ? worker.id : "", program: program.id, flagOwner, live };
    if (live) {
      for (const position of model.positions) {
        if (position.terminal === params.provider && position.symbol === params.symbol) {
          lines.push({ kind: "position", id: position.id, side: position.side, price: position.price,
            stop: position.stop, take: position.take, volume: position.volume, robot: position.robot,
            time: position.time });
        }
      }
      for (const order of model.orders) {
        if (order.terminal === params.provider && order.symbol === params.symbol) {
          lines.push({ kind: "order", id: order.id, side: order.side, type: order.type, price: order.price,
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
    for (let index = 0; index < count; index++) {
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
    for (let index = slow; index < count; index++) {
      const current = Math.floor(source.time[index] / bucketSize);
      if (current === bucket) {
        continue;
      }
      bucket = current;
      const mixed = mixBucket(current ^ seedOf(prefix));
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
      for (const line of worker.log) {
        if (line.time >= first && line.time <= last) {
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
            text: `Position #${position.id} opened at ${price(position.price)}.`,
            facts: [["Ticket", String(position.id)], ["Volume", position.volume.toFixed(2)],
              ["Price", price(position.price)]] });
        }
      }
      for (const deal of model.deals) {
        if (deal.terminal === params.provider && deal.symbol === params.symbol && deal.entry === "out" &&
          deal.time >= first && deal.time <= last && deal.price >= low && deal.price <= high) {
          const holder = deal.robot ? instance(deal.robot) : null;
          marks.push({ ...common, source: holder ? instanceTitle(holder) : terminal(params.provider).name,
            robot: deal.robot, key: `${prefix}/deal/${deal.id}`, type: "trade", entry: "out",
            level: deal.profit >= 0 ? "success" : "warning", side: deal.side, index: indexOf(deal.time),
            time: deal.time, price: deal.price, profit: deal.profit,
            title: `Position closed, ${deal.profit >= 0 ? "+" : "−"}${Math.abs(deal.profit).toFixed(2)}`,
            text: `Deal #${deal.id}: ${deal.side} ${deal.volume.toFixed(2)} ${symbol} at ${price(deal.price)}.`,
            facts: [["Ticket", String(deal.id)], ["Volume", deal.volume.toFixed(2)], ["Price", price(deal.price)],
              ["Profit", deal.profit.toFixed(2)]] });
        }
      }
    }
    marks.sort((left, right) => left.index - right.index);
    return { marks, lines, owner };
  }

  function start() {
    ticking = stored(TICKING_KEY) !== "off";
    started = Date.now();
    base = ticking ? started : DEMO_NOW;
    loadCatalog();
    seedModel();
    if (ticking) {
      timer = setInterval(tick, TICK_MILLISECONDS);
    }
  }

  start();
  return {
    TIMEFRAMES, PROVIDER_KINDS, robots: ROBOTS, model, on, now, spec, quote, terminal, robot, instance,
    instanceTitle, provider, account, summary, positionProfit, placeOrder, closePosition, closeAll, cancelOrder,
    setTerminalStatus, saveTerminal, removeTerminal, setRobotStatus, setAllRobots, attachRobot, removeRobot,
    startRun, stopRun, removeRun, runTrades, saveProvider, removeProvider, handles, request, series, tick,
    pinJournal, flag, setFlag, chartMarks,
    get ticking() {
      return ticking && timer !== 0;
    },
  };
})();
