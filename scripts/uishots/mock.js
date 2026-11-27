'use strict';

// NOTE: Mock of the metabox HTTP API for the screenshot stand. Data is deterministic: the same
// seed gives the same ticks and candles on every run, so screenshots can be compared.

const TICK_COUNT = 25000;
const CANDLE_COUNT = 3000;
const UNKNOWN_STATUS = 501;
const START_MS = Date.UTC(2024, 0, 2, 0, 0, 0);
const TIMEFRAMES = { s1: 1, s5: 5, s15: 15, m1: 60, m5: 300, m15: 900, m30: 1800, h1: 3600, h4: 14400, d1: 86400 };
const INTERVALS = Object.keys(TIMEFRAMES);

const PRICES = { eurusd: [1.0850, 5], gbpusd: [1.2710, 5], usdjpy: [141.250, 3], audjpy: [96.480, 3],
  xauusd: [2063.40, 2], btcusdt: [42350.5, 1], sber: [271.40, 2] };

const PROVIDERS = {
  test: [
    { name: 'dukascopy', symbols: ['eurusd', 'gbpusd', 'usdjpy', 'xauusd'] },
    { name: 'histdata', symbols: ['audjpy', 'eurusd.m1'] },
    { name: 'binance', symbols: ['btcusdt', 'btcusdt.m1'] },
    { name: 'finam', symbols: ['sber.h1'] },
    { name: 'empty', symbols: [] },
  ],
  realtime: [],
};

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

function baseOf(symbol) {
  return PRICES[symbol.split('.')[0]] || [100, 2];
}

const tickCache = new Map();
const candleCache = new Map();

function ticksOf(symbol) {
  if (!tickCache.has(symbol)) {
    const [price, digits] = baseOf(symbol);
    const next = random(seedOf(symbol));
    const point = 10 ** -digits;
    const data = new Float64Array(TICK_COUNT * 3);
    let time = START_MS;
    let bid = price;
    for (let index = 0; index < TICK_COUNT; index++) {
      time += 40 + Math.floor(next() * 1800);
      bid += (next() - 0.5 + Math.sin(index / 900) * 0.04) * point * 6;
      const spread = point * (4 + Math.floor(next() * 5));
      data[index * 3] = time + Math.floor(next() * 1000) / 1000;
      data[index * 3 + 1] = round(bid, digits);
      data[index * 3 + 2] = round(bid + spread, digits);
    }
    tickCache.set(symbol, data);
  }
  return tickCache.get(symbol);
}

function candlesOf(symbol, timeframe) {
  const key = `${symbol}/${timeframe}`;
  if (!candleCache.has(key)) {
    const [price, digits] = baseOf(symbol);
    const next = random(seedOf(key));
    const step = TIMEFRAMES[timeframe] || 60;
    const scale = price * 0.0004 * Math.sqrt(step / 60);
    const data = new Float64Array(CANDLE_COUNT * 6);
    let close = price;
    for (let index = 0; index < CANDLE_COUNT; index++) {
      const open = close;
      close = open + (next() - 0.5 + Math.sin(index / 60) * 0.08) * scale * 2;
      const high = Math.max(open, close) + next() * scale;
      const low = Math.min(open, close) - next() * scale;
      data.set([(START_MS / 1000 + index * step) * 1000, index, round(open, digits), round(close, digits),
        round(low, digits), round(high, digits)], index * 6);
    }
    candleCache.set(key, data);
  }
  return candleCache.get(key);
}

function page(data, stride, first, count) {
  const total = data.length / stride;
  const from = Math.min(first, total);
  const to = Math.min(from + count, total);
  return Buffer.from(data.buffer, data.byteOffset + from * stride * 8, (to - from) * stride * 8);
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

function symbolInfo(symbol) {
  const [name, timeframe] = symbol.split('.');
  if (timeframe) {
    return { name: symbol, symbol: name, data: 'candles', timeframe, intervals: [timeframe], count: CANDLE_COUNT };
  }
  return { name: symbol, symbol: name, data: 'ticks', timeframe: '', intervals: INTERVALS, count: TICK_COUNT };
}

function readQuotes(symbol, query) {
  const data = ticksOf(symbol);
  const first = lowerBound(data, 3, Number(query.get('from') || 0) / 1000);
  return page(data, 3, first, Math.min(Number(query.get('count') || 1000), 10000));
}

function readCandles(symbol, query) {
  const [name, stored] = symbol.split('.');
  const timeframe = stored || query.get('timeframe') || 'm1';
  const source = candlesOf(name, timeframe);
  const first = lowerBound(source, 6, Number(query.get('from') || 0) * 1000);
  const index = Number(query.get('index') || 0);
  const result = Buffer.from(page(source, 6, first, Math.min(Number(query.get('count') || 1000), 10000)));
  const view = new Float64Array(result.buffer, result.byteOffset, result.length / 8);
  for (let offset = 1; offset < view.length; offset += 6) {
    view[offset] = index + (offset - 1) / 6;
  }
  return result;
}

function formatInfo(provider, title, data, kinds, extra) {
  return Object.assign({ provider, title, data, kinds, version: 'v1', format: `${provider}-${data}`,
    website: `https://www.${provider}.com`, markets: 'Forex, metals, CFD', timeFormat: 'yyyy.MM.dd HH:mm:ss.SSS',
    timeZone: 'UTC', delimiter: 'comma', header: true,
    description: 'Comma separated records with a header line. Prices are written with the full number of digits.',
    documents: [`https://www.${provider}.com/docs/export`, `https://www.${provider}.com/docs/format`],
    example: 'Time,Bid,Ask\n2024.01.02 00:00:00.123,1.08501,1.08507' }, extra);
}

const FORMATS = [
  formatInfo('dukascopy', 'Dukascopy CSV ticks', 'ticks', ['bid', 'ask']),
  formatInfo('dukascopy', 'Dukascopy CSV candles', 'candles', ['bid']),
  formatInfo('histdata', 'HistData ASCII ticks', 'ticks', ['bid', 'ask'], { timeZone: 'EST', header: false }),
  formatInfo('metatrader5', 'MetaTrader 5 exported ticks', 'ticks', ['bid', 'ask', 'last'],
    { delimiter: 'tab', timeZone: 'broker' }),
  formatInfo('metatrader5', 'MetaTrader 5 exported candles', 'candles', ['bid'], { delimiter: 'tab' }),
  formatInfo('binance', 'Binance trades', 'ticks', ['trades'], { markets: 'Crypto', header: false }),
  formatInfo('binance', 'Binance klines', 'candles', ['trades'], { markets: 'Crypto', header: false }),
  formatInfo('finam', 'Finam ticks', 'ticks', ['trades'], { markets: 'MOEX stocks', timeZone: 'Europe/Moscow' }),
];

const FILES = { path: '/home/user/quotes', parent: '/home/user', home: '/home/user', entries: [
  { name: 'dukascopy', kind: 'directory', size: 0, modified: '2026-10-01T10:00:00Z' },
  { name: 'histdata', kind: 'directory', size: 0, modified: '2026-10-02T10:00:00Z' },
  { name: 'binance-2025', kind: 'directory', size: 0, modified: '2026-10-05T10:00:00Z' },
  { name: 'histdata_2002_2024.zip', kind: 'archive', size: 12345678901, modified: '2026-10-02T10:00:00Z' },
  { name: 'ticks.7z', kind: 'archive', size: 734003200, modified: '2026-10-04T10:00:00Z' },
  { name: 'EURUSD_ticks_2024.csv', kind: 'file', size: 4567890123, modified: '2026-10-03T10:00:00Z' },
  { name: 'GBPUSD_M1_2024.csv', kind: 'file', size: 45678901, modified: '2026-10-03T11:00:00Z' },
  { name: 'XAUUSD_ticks_2024.csv', kind: 'file', size: 987654321, modified: '2026-10-03T12:00:00Z' },
  { name: 'readme.txt', kind: 'file', size: 1024, modified: '2026-09-01T12:00:00Z' },
] };

function planGroup(symbol, category, title, data, timeframe, count, size, score, alternatives) {
  return { symbol, category, title, data, timeframe, size, score, alternatives,
    files: Array.from({ length: count }, (_, index) => ({ path: `${symbol.toLowerCase()}/part_${index + 1}.csv`,
      size: Math.floor(size / count) })) };
}

const PLAN = { root: '/home/user/quotes', files: 214, size: 18234567890, symbols: ['eurusd', 'gbpusd', 'eurusd.m1'],
  groups: [
    planGroup('EURUSD', 'currency', 'HistData ASCII ticks', 'ticks', '', 96, 9123456789, 98, ['EURUSD', 'EUR']),
    planGroup('GBPUSD', 'currency', 'HistData ASCII ticks', 'ticks', '', 60, 5123456789, 97, []),
    planGroup('EURUSD', 'currency', 'MetaTrader 5 exported candles', 'candles', 'm1', 12, 623456789, 95, []),
    planGroup('XAUUSD', 'metal', 'Dukascopy CSV ticks', 'ticks', '', 24, 2123456789, 91, ['XAUUSD', 'GOLD']),
    planGroup('BTCUSDT', 'crypto', 'Binance klines', 'candles', '', 12, 123456789, 74, []),
    planGroup('', '', 'Finam ticks', 'ticks', '', 4, 23456789, 12, ['SBER', 'SBERP']),
  ],
  skipped: [{ path: 'readme.txt', size: 1024, reason: 'unknown file format' },
    { path: 'histdata/notes.pdf', size: 345678, reason: 'not a text file' }] };

function jobStatus(state) {
  return { id: 1, state, files: 214, done: state === 'running' ? 87 : 214, skipped: 2, failed: 1,
    bytes: state === 'running' ? 7423456789 : 18234567890, ticks: state === 'running' ? 412345678 : 1012345678,
    candles: 2345678, symbols: ['eurusd', 'gbpusd', 'eurusd.m1', 'xauusd'],
    current: state === 'running' ? 'histdata/gbpusd/DAT_ASCII_GBPUSD_T_201407.csv' : '',
    errors: ['histdata/gbpusd/DAT_ASCII_GBPUSD_T_201103.csv: line 120394: cannot parse "1.6O23" as price'],
    ignored: ['readme.txt: unknown file format'], error: '' };
}

const DATABASE = { pageSize: 16777216, cachePages: 16, prefetch: -1, compression: 'zstd', compressionLevel: 'default',
  compressionDelayMs: 5000, journal: 'sync', journalSize: 67108864 };

const SETTINGS = { dataPath: '/home/user/.config/metabox/data', cores: 8, database: DATABASE, defaults: DATABASE,
  options: { compressions: ['none', 's2', 'zstd'], levels: ['fastest', 'default', 'better', 'best'],
    journals: ['none', 'sync'] } };

function benchmarkStatus(state) {
  const megabyte = 1 << 20;
  const pageSizes = [128 << 10, 256 << 10, 512 << 10, megabyte, 2 * megabyte, 4 * megabyte, 8 * megabyte];
  const next = random(7);
  const steps = [];
  const limit = state === 'running' ? 4 : pageSizes.length;
  let best = null;
  pageSizes.slice(0, limit).forEach((fileSize, sizeIndex) => {
    steps.push({ phase: 'fill', fileSize, ratio: 3.1 + sizeIndex * 0.12, elapsed: 2.4 });
    const points = state === 'running' && sizeIndex === limit - 1 ? 4 : 9;
    for (let prefetch = 0; prefetch < points; prefetch++) {
      const throughput = 420 + sizeIndex * 95 + Math.min(prefetch, 5) * (160 - sizeIndex * 9) + next() * 60;
      const step = { phase: 'measure', fileSize, prefetch, throughput, records: throughput * 43690,
        passes: [throughput * 0.97, throughput, throughput * 1.02], elapsed: 1.1, best: false };
      if (!best || throughput > best.throughput) {
        best = step;
      }
      steps.push(step);
    }
  });
  best.best = true;
  return { state, pageSizes, steps, maxPrefetch: 8, dataSize: 2048 * megabyte, started: '2099-01-01T10:00:00Z',
    finished: state === 'running' ? '' : '2099-01-01T10:02:47Z', error: '',
    result: state === 'done' ? Object.assign({}, DATABASE, { pageSize: best.fileSize, prefetch: best.prefetch,
      cachePages: best.prefetch * 2 }) : null };
}

const DICTIONARY = { path: '/home/user/.config/metabox/symbols.toml',
  rules: { extensions: ['csv', 'txt', 'tsv', 'zip', 'gz', '7z'], stopwords: ['dat', 'ascii', 'ticks', 'last', 'bid',
    'ask', 'trades', 'quotes', 'm1', 'h1'], suffixes: ['.pro', '.ecn', '_i', 'micro', '.r'], months: 'FGHJKMNQUVXZ' },
  categories: [
    { category: 'currency', count: 168, downloadable: false, sources: [] },
    { category: 'metal', count: 6, downloadable: false, sources: [] },
    { category: 'crypto', count: 2412, downloadable: true, updated: '2026-10-01T10:00:00Z',
      sources: ['https://api.binance.com/api/v3/exchangeInfo'] },
    { category: 'future', count: 312, downloadable: false, sources: [] },
    { category: 'cfd', count: 94, downloadable: false, sources: [] },
    { category: 'stock', count: 11874, downloadable: true, updated: '0001-01-01T00:00:00Z',
      sources: ['https://www.nasdaqtrader.com/dynamic/symdir/nasdaqlisted.txt'] },
  ] };

const ENTRIES = {
  currency: [['EUR', 'Euro'], ['USD', 'United States dollar'], ['GBP', 'Pound sterling'], ['JPY', 'Japanese yen'],
    ['CHF', 'Swiss franc'], ['AUD', 'Australian dollar'], ['CAD', 'Canadian dollar'], ['NZD', 'New Zealand dollar'],
    ['SEK', 'Swedish krona'], ['NOK', 'Norwegian krone'], ['PLN', 'Polish zloty'], ['CZK', 'Czech koruna'],
    ['HUF', 'Hungarian forint'], ['TRY', 'Turkish lira'], ['ZAR', 'South African rand'], ['MXN', 'Mexican peso'],
    ['SGD', 'Singapore dollar'], ['HKD', 'Hong Kong dollar'], ['CNH', 'Chinese yuan (offshore)'],
    ['RUB', 'Russian ruble']],
  metal: [['XAU', 'Gold'], ['XAG', 'Silver'], ['XPT', 'Platinum'], ['XPD', 'Palladium'], ['XCU', 'Copper'],
    ['XAL', 'Aluminium']],
  crypto: [['BTC', 'Bitcoin'], ['ETH', 'Ethereum'], ['USDT', 'Tether'], ['BNB', 'BNB'], ['SOL', 'Solana'],
    ['XRP', 'XRP'], ['DOGE', 'Dogecoin'], ['ADA', 'Cardano'], ['TON', 'Toncoin'], ['LTC', 'Litecoin']],
  future: [['ES', 'E-mini S&P 500'], ['NQ', 'E-mini Nasdaq-100'], ['CL', 'Crude Oil WTI'], ['GC', 'Gold'],
    ['ZB', 'U.S. Treasury Bond'], ['6E', 'Euro FX']],
  cfd: [['US500', 'S&P 500'], ['US100', 'Nasdaq-100'], ['GER40', 'DAX 40'], ['UK100', 'FTSE 100'],
    ['USOIL', 'Crude Oil WTI']],
  stock: [['AAPL', 'Apple Inc.'], ['MSFT', 'Microsoft Corporation'], ['IBM', 'International Business Machines'],
    ['SPY', 'SPDR S&P 500 ETF Trust'], ['SBER', 'Sberbank']],
};

function entriesOf(category) {
  return (ENTRIES[category] || []).map(([symbol, name], index) => ({ symbol, name, origin: index % 7 === 3 ? 'user' :
    'builtin', aliases: category === 'crypto' && index === 0 ? ['XBT'] : category === 'cfd' && index === 0 ?
      ['SPX500', 'SP500'] : [], quote: category === 'crypto' && index === 2,
    exchange: category === 'future' ? 'CME' : category === 'stock' ? 'NASDAQ' : '' }));
}

function classify(path) {
  if (!path) {
    return [];
  }
  const upper = path.toUpperCase();
  const pair = upper.match(/(EUR|GBP|AUD|USD|XAU|BTC)(USD|JPY|USDT|CHF)/);
  if (!pair) {
    return [];
  }
  const category = pair[1] === 'XAU' ? 'metal' : pair[1] === 'BTC' ? 'crypto' : 'currency';
  return [{ symbol: pair[0], category, score: 98, name: `${pair[1]} / ${pair[2]}`, exchange: '',
    parts: ['file name', 'folder'] },
  { symbol: pair[1], category, score: 41, name: pair[1], exchange: '', parts: ['file name'] }];
}

const MESSAGES = {
  error: { id: 1, target: 'popup', level: 'error', title: 'Database error', html: false,
    text: 'The database of dukascopy/eurusd cannot be opened: the lock file is held by another process.',
    details: 'open /home/user/.config/metabox/data/test/dukascopy/eurusd/sequence.lock: resource temporarily unavailable' },
  info: { id: 2, target: 'popup', level: 'info', title: 'Import finished', html: true,
    text: 'Imported <b>214 files</b> into 4 symbols. <a href="#">Open the log</a>.', details: '' },
  console: { id: 3, target: 'console', level: 'error', title: 'Terminal bridge', html: false,
    text: 'MetaTrader 5 terminal is not connected.', details: '' },
};

const ROUTES = [
  ['POST', /^\/api\/ping$/, () => ({})],
  ['POST', /^\/api\/browser$/, () => ({})],
  ['GET', /^\/api\/import\/formats$/, () => FORMATS],
  ['POST', /^\/api\/import\/detect$/, (match, query) => {
    const name = (query.get('file') || '').toUpperCase();
    const symbol = (name.match(/[A-Z]{6}/) || [''])[0];
    if (name.includes('UNKNOWN')) {
      return [];
    } else if (name.includes('M1')) {
      return [{ info: FORMATS[4], symbol, timeframe: 'm1' }, { info: FORMATS[1], symbol, timeframe: 'm1' }];
    }
    return [{ info: FORMATS[3], symbol, timeframe: '' }];
  }],
  ['GET', /^\/api\/files$/, (match, query) => {
    const path = query.get('path');
    return path && path !== FILES.path ? Object.assign({}, FILES, { path, entries: FILES.entries.slice(5) }) : FILES;
  }],
  ['POST', /^\/api\/import\/scan$/, () => PLAN],
  ['POST', /^\/api\/import\/run$/, () => jobStatus('running')],
  ['GET', /^\/api\/import\/jobs\/\d+$/, () => jobStatus('running')],
  ['POST', /^\/api\/import\/jobs\/\d+\/cancel$/, () => jobStatus('cancelled')],
  ['GET', /^\/api\/settings\/database$/, () => SETTINGS],
  ['PUT', /^\/api\/settings\/database$/, () => SETTINGS],
  ['GET', /^\/api\/database\/benchmark$/, () => ({ status: 404, json: { error: 'benchmark does not exist' } })],
  ['POST', /^\/api\/database\/benchmark$/, () => benchmarkStatus('running')],
  ['POST', /^\/api\/database\/benchmark\/cancel$/, () => benchmarkStatus('cancelled')],
  ['GET', /^\/api\/dictionary$/, () => DICTIONARY],
  ['POST', /^\/api\/dictionary\/reload$/, () => DICTIONARY],
  ['GET', /^\/api\/dictionary\/classify$/, (match, query) => classify(query.get('path'))],
  ['GET', /^\/api\/dictionary\/symbols\/([^/]+)$/, (match) => entriesOf(match[1])],
  ['POST', /^\/api\/dictionary\/symbols\/([^/]+)\/update$/, () => ({ added: 12, updated: 3 })],
  ['GET', /^\/api\/([^/]+)\/providers$/, (match) => PROVIDERS[match[1]] || []],
  ['POST', /^\/api\/([^/]+)\/providers$/, () => ({ name: 'created' })],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)$/, (match) => symbolInfo(decodeURIComponent(match[1]))],
  ['POST', /^\/api\/[^/]+\/providers\/[^/]+\/symbols$/, () => ({ symbol: 'eurusd', count: 125000 })],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/quotes$/, (match, query) =>
    ({ body: readQuotes(decodeURIComponent(match[1]), query), fields: 'time,bid,ask' })],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/candles$/, (match, query) =>
    ({ body: readCandles(decodeURIComponent(match[1]), query), fields: 'time,index,open,close,low,high' })],
];

// NOTE: Returns { status, json } or { status, body, fields }, or null when the request must hang
// (the long poll of /api/messages after its messages are delivered).
function respond(method, url, overrides, delivered) {
  const key = `${method} ${url.pathname}`;
  for (const [pattern, value] of Object.entries(overrides || {})) {
    if (new RegExp(pattern).test(key)) {
      const result = typeof value === 'function' ? value(url.searchParams) : value;
      return result && (result.status || result.body) ? result : { status: 200, json: result };
    }
  }
  if (method === 'GET' && url.pathname === '/api/messages') {
    const after = Number(url.searchParams.get('after') || 0);
    const fresh = delivered.filter((message) => message.id > after);
    return fresh.length ? { status: 200, json: fresh } : null;
  }
  for (const [routeMethod, pattern, handler] of ROUTES) {
    const match = routeMethod === method && pattern.exec(url.pathname);
    if (match) {
      const result = handler(match, url.searchParams);
      return result && (result.status || result.body) ? Object.assign({ status: 200 }, result) :
        { status: 200, json: result };
    }
  }
  return { status: UNKNOWN_STATUS, json: { error: `no mock for ${key}` } };
}

module.exports = { respond, UNKNOWN_STATUS, benchmarkStatus, jobStatus, MESSAGES, PROVIDERS, PLAN, SETTINGS };
