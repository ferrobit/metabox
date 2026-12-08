'use strict';

// NOTE: Mock of the metabox HTTP API for the screenshot stand. Data is deterministic: the same
// seed gives the same ticks and candles on every run, so screenshots can be compared.

const TICK_COUNT = 25000;
const CANDLE_COUNT = 3000;
const UNKNOWN_STATUS = 501;
const START_MS = Date.UTC(2024, 0, 2, 0, 0, 0);
const TIMEFRAMES = { s1: 1, s5: 5, s15: 15, m1: 60, m5: 300, m15: 900, m30: 1800, h1: 3600, h4: 14400, d1: 86400 };
const INTERVALS = Object.keys(TIMEFRAMES);

const PRICES = { EURUSD: [1.0850, 5], GBPUSD: [1.2710, 5], USDJPY: [141.250, 3], AUDJPY: [96.480, 3],
  XAUUSD: [2063.40, 2], BTCUSDT: [42350.5, 1], SBER: [271.40, 2], EURCHF: [0.9420, 5] };
// NOTE: EURCHF is the history with pauses and spikes: [tick, milliseconds] is a pause before a tick,
// [tick, factor] a tick with a wrong price.
const PAUSED = 'EURCHF';
const PAUSES = [[6000, 5 * 3600000], [11000, 49 * 3600000], [19000, 90 * 60000]];
const SPIKES = [[3000, 1.004], [14000, 0.996], [22000, 1.006]];
const WEEK_MS = 7 * 86400000;
const WEEKEND_MS = 2 * 86400000;
const SATURDAY_MS = 2 * 86400000;

const PROVIDERS = {
  test: [
    { name: 'dukascopy', symbols: ['EURUSD', 'EURUSD@20261127', 'GBPUSD', 'USDJPY', 'XAUUSD'] },
    { name: 'histdata', symbols: ['AUDJPY', 'EURCHF', 'EURUSD.m1'] },
    { name: 'binance', symbols: ['BTCUSDT', 'BTCUSDT.m1'] },
    { name: 'finam', symbols: ['SBER.h1'] },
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
  return PRICES[symbol.split('.')[0]] || PRICES[symbol.split('.')[0].toUpperCase()] || [100, 2];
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
    const paused = symbol === PAUSED;
    for (let index = 0; index < TICK_COUNT; index++) {
      const pause = paused && PAUSES.find(([tick]) => tick === index);
      const spike = paused && SPIKES.find(([tick]) => tick === index);
      time += 40 + Math.floor(next() * 1800) + (pause ? pause[1] : 0);
      bid += (next() - 0.5 + Math.sin(index / 900) * 0.04) * point * 6;
      const spread = point * (4 + Math.floor(next() * 5));
      data[index * 3] = time + Math.floor(next() * 1000) / 1000;
      data[index * 3 + 1] = round(bid * (spike ? spike[1] : 1), digits);
      data[index * 3 + 2] = round(bid * (spike ? spike[1] : 1) + spread, digits);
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
    // NOTE: Only crypto trades on a weekend: the candles of the other symbols skip it.
    const weekends = step < 86400 && !symbol.startsWith('BTC');
    let close = price;
    let time = START_MS;
    for (let index = 0; index < CANDLE_COUNT; index++) {
      const open = close;
      close = open + (next() - 0.5 + Math.sin(index / 60) * 0.08) * scale * 2;
      const high = Math.max(open, close) + next() * scale;
      const low = Math.min(open, close) - next() * scale;
      data.set([time, index, round(open, digits), round(close, digits), round(low, digits), round(high, digits)],
        index * 6);
      time += step * 1000;
      if (weekends && (time % WEEK_MS + WEEK_MS) % WEEK_MS >= SATURDAY_MS &&
        (time % WEEK_MS + WEEK_MS) % WEEK_MS < SATURDAY_MS + WEEKEND_MS) {
        time += WEEKEND_MS - (time % WEEK_MS - SATURDAY_MS);
      }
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

// NOTE: 'EURUSD@20261127' is a database of EURUSD that was imported without merging.
function withoutVariant(symbol) {
  return symbol.replace(/@\d{8}(-\d+)?/, '');
}

// NOTE: What the server reads from the headers of the data files of a database.
function databaseInfo(provider, symbol, count, recordSize) {
  const dataSize = count * recordSize;
  const diskSize = Math.round(dataSize / 2.84);
  const files = Math.max(1, Math.ceil(dataSize / (2 << 20)));
  return { path: `/home/user/.config/metabox/data/test/${provider}/${symbol.toLowerCase()}`,
    uuid: '0190a1b2-c3d4-4e5f-8a6b-7c8d9e0f1a2b', version: 6, type: recordSize === 24 ? 'ticks' : 'candles',
    filter: 1, compression: 's2', compressionLevel: 'fastest', recordSize, files, packed: files, records: count, dataSize, fileSize: diskSize, diskSize,
    modified: '2026-11-27T09:41:00Z' };
}

function symbolInfo(provider, symbol) {
  const [name, timeframe] = withoutVariant(symbol).split('.');
  if (timeframe) {
    return { name: symbol, symbol: name, data: 'candles', timeframe, intervals: [timeframe], count: CANDLE_COUNT,
      database: databaseInfo(provider, symbol, CANDLE_COUNT, 60) };
  }
  return { name: symbol, symbol: name, data: 'ticks', timeframe: '', intervals: INTERVALS, count: TICK_COUNT,
    database: databaseInfo(provider, symbol, TICK_COUNT, 24) };
}

function readQuotes(symbol, query) {
  const data = ticksOf(withoutVariant(symbol));
  const first = lowerBound(data, 3, Number(query.get('from') || 0) / 1000);
  return page(data, 3, first, Math.min(Number(query.get('count') || 1000), 10000));
}

// NOTE: The keys of the first and the last record: microseconds for ticks, seconds for candles.
function readRange(symbol) {
  const [name, timeframe] = withoutVariant(symbol).split('.');
  if (timeframe) {
    const candles = candlesOf(name, timeframe);
    return { first: candles[0] / 1000, last: candles[candles.length - 6] / 1000 };
  }
  const data = ticksOf(name);
  return { first: Math.round(data[0] * 1000), last: Math.round(data[data.length - 3] * 1000) };
}

// NOTE: The pauses of a tick history (catalog.QuoteGaps): pairs of the last tick before a pause and
// the first one after it, in milliseconds.
function readGaps(symbol, query) {
  const data = ticksOf(withoutVariant(symbol));
  const least = Number(query.get('least')) / 1000;
  const result = [];
  for (let index = 3; index < data.length; index += 3) {
    if (data[index] - data[index - 3] >= least) {
      result.push(data[index - 3], data[index]);
    }
  }
  return { body: Buffer.from(new Float64Array(result).buffer), fields: 'start,end', status: 200 };
}

// NOTE: The reduced ticks of the server (catalog.ReduceQuotes): every bucket of `step` microseconds
// gives its first and last tick and the ticks with the lowest and the highest bid and ask.
function reduceQuotes(symbol, query) {
  const data = ticksOf(withoutVariant(symbol));
  const [from, to, step] = ['from', 'to', 'step'].map((name) => Number(query.get(name)));
  const first = lowerBound(data, 3, from / 1000);
  const last = lowerBound(data, 3, to / 1000);
  const kept = [];
  let bucket = -1;
  let marks = [];
  const flush = () => kept.push(...new Set(marks.slice().sort((left, right) => left - right)));
  for (let index = first; index < last; index++) {
    const position = Math.floor(Math.round(data[index * 3] * 1000) / step);
    if (position !== bucket) {
      flush();
      bucket = position;
      marks = [index, index, index, index, index, index];
      continue;
    }
    marks[1] = index;
    marks[2] = data[index * 3 + 1] < data[marks[2] * 3 + 1] ? index : marks[2];
    marks[3] = data[index * 3 + 1] > data[marks[3] * 3 + 1] ? index : marks[3];
    marks[4] = data[index * 3 + 2] < data[marks[4] * 3 + 2] ? index : marks[4];
    marks[5] = data[index * 3 + 2] > data[marks[5] * 3 + 2] ? index : marks[5];
  }
  flush();
  const result = new Float64Array(kept.length * 3);
  kept.forEach((index, offset) => result.set(data.subarray(index * 3, index * 3 + 3), offset * 3));
  return { body: Buffer.from(result.buffer), fields: 'time,bid,ask', records: last - first, status: 200 };
}

function readCandles(symbol, query) {
  const [name, stored] = withoutVariant(symbol).split('.');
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
  return Object.assign({ provider, providerId: provider, title, data, kinds, version: 'v1',
    format: `${provider}-${data}`,
    website: `https://www.${provider}.com`, markets: 'Forex, metals, CFD', timeFormat: 'yyyy.MM.dd HH:mm:ss.SSS',
    timeZone: 'UTC', delimiter: 'comma', header: true,
    description: 'Comma separated records with a header line. Prices are written with the full number of digits.',
    documents: [`https://www.${provider}.com/docs/export`, `https://www.${provider}.com/docs/format`],
    sample: '' }, extra);
}

const FORMATS = [
  formatInfo('dukascopy', 'Dukascopy CSV ticks', 'ticks', ['bid', 'ask'], { sample: '01_dukascopy_EURUSD_Ticks.csv' }),
  formatInfo('dukascopy', 'Dukascopy CSV candles', 'candles', ['bid'],
    { sample: '05_dukascopy_EURUSD_Candlestick_1_Hour_BID_02.01.2024-02.01.2024.csv' }),
  formatInfo('histdata', 'HistData ASCII ticks', 'ticks', ['bid', 'ask'], { timeZone: 'EST', header: false,
    sample: '02_histdata_DAT_ASCII_EURUSD_T_201202.csv' }),
  formatInfo('metatrader5', 'MetaTrader 5 exported ticks', 'ticks', ['bid', 'ask', 'last'],
    { delimiter: 'tab', timeZone: 'broker', sample: '04_metatrader5_EURUSD_ticks.csv' }),
  formatInfo('metatrader5', 'MetaTrader 5 exported candles', 'candles', ['bid'], { delimiter: 'tab',
    sample: '01_metatrader5_EURUSD_M1_202401020000_202401020004.csv' }),
  formatInfo('metatrader5', 'MetaTrader 5 history file (hcc)', 'candles', ['quotes'], { delimiter: 'none, binary',
    timeFormat: 'Unix seconds, int64', timeZone: 'broker server time', sample: '09_metatrader5_EURUSD_2024.hcc' }),
  formatInfo('metatrader5', 'MetaTrader 5 packed history file (hcs)', 'candles', ['quotes'],
    { delimiter: 'none, binary', timeFormat: 'Unix seconds in a bit stream', timeZone: 'broker server time',
      sample: '10_metatrader5_EURUSD_2024.hcs' }),
  formatInfo('metatrader5', 'MetaTrader 5 tick file (tkc)', 'ticks', ['quotes'], { delimiter: 'none, binary',
    timeFormat: 'Unix milliseconds, int64 deltas', timeZone: 'broker server time',
    sample: '20_metatrader5_EURUSD_201707.tkc' }),
  formatInfo('binance', 'Binance trades', 'ticks', ['trades'], { markets: 'Crypto', header: false,
    sample: '07_binance_BTCUSDT-trades-2025-01-01.csv' }),
  formatInfo('binance', 'Binance klines', 'candles', ['trades'], { markets: 'Crypto', header: false,
    sample: '06_binance_BTCUSDT-1m-2025-01-01.csv' }),
  formatInfo('finam', 'Finam ticks', 'ticks', ['trades'], { markets: 'MOEX stocks', timeZone: 'Europe/Moscow',
    sample: '15_finam_SBER_ticks_default.txt' }),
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

function planGroup(provider, symbol, category, title, data, timeframe, count, size, score, alternatives) {
  return { provider, symbol, category, title, data, timeframe, size, score, alternatives,
    files: Array.from({ length: count }, (_, index) => ({ path: `${symbol.toLowerCase()}/part_${index + 1}.csv`,
      size: Math.floor(size / count) })) };
}

// NOTE: A scan without a provider files every group under the provider of its file format.
const PLAN_STORED = { histdata: ['AUDJPY', 'EURUSD', 'EURUSD.m1'], metatrader5: [], dukascopy: ['EURUSD', 'XAUUSD'],
  binance: ['BTCUSDT'], finam: [] };
const PLAN = { root: '/home/user/quotes', provider: '', files: 214, size: 18234567890, symbols: [],
  stored: PLAN_STORED,
  groups: [
    planGroup('histdata', 'EURUSD', 'currency', 'HistData ASCII ticks', 'ticks', '', 96, 9123456789, 98,
      ['EURUSD', 'EUR']),
    planGroup('histdata', 'GBPUSD', 'currency', 'HistData ASCII ticks', 'ticks', '', 60, 5123456789, 97, []),
    planGroup('metatrader5', 'EURUSD', 'currency', 'MetaTrader 5 exported candles', 'candles', 'm1', 12, 623456789,
      95, []),
    planGroup('dukascopy', 'XAUUSD', 'metal', 'Dukascopy CSV ticks', 'ticks', '', 24, 2123456789, 91,
      ['XAUUSD', 'GOLD']),
    planGroup('binance', 'BTCUSDT', 'crypto', 'Binance klines', 'candles', '', 12, 123456789, 74, []),
    planGroup('finam', '', '', 'Finam ticks', 'ticks', '', 4, 23456789, 12, ['SBER', 'SBERP']),
  ],
  skipped: [{ path: 'readme.txt', size: 1024, reason: 'unknown file format' },
    { path: 'histdata/notes.pdf', size: 345678, reason: 'not a text file' }] };

// NOTE: With a chosen provider every group of the plan belongs to it.
function planFor(provider) {
  const symbols = PLAN_STORED[provider] || ['EURUSD', 'GBPUSD', 'EURUSD.m1'];
  return Object.assign({}, PLAN, { provider, symbols, stored: { [provider]: symbols },
    groups: PLAN.groups.map((group) => Object.assign({}, group, { provider })) });
}

// NOTE: The data folder of another computer: every database brings its provider, symbol and timeframe.
function databaseGroup(provider, symbol, category, data, timeframe, path, size) {
  return { provider, symbol, category, title: 'MetaBox database', format: 'series', version: 'v5', data, timeframe,
    size, score: 100, alternatives: [], files: [{ path, size }] };
}

const DATABASE_PLAN = { root: '/media/backup/metabox/data', provider: '', files: 0, databases: 6, size: 6234567890,
  symbols: [], stored: PLAN_STORED,
  groups: [
    databaseGroup('histdata', 'EURUSD', 'currency', 'ticks', '', 'test/histdata/eurusd', 3123456789),
    databaseGroup('histdata', 'EURUSD', 'currency', 'candles', 'm1', 'test/histdata/eurusd.m1', 123456789),
    databaseGroup('histdata', 'EURUSD@20261127', 'currency', 'ticks', '', 'test/histdata/eurusd@20261127',
      1023456789),
    databaseGroup('dukascopy', 'XAUUSD', 'metal', 'ticks', '', 'test/dukascopy/xauusd', 1823456789),
  ],
  skipped: [{ path: 'test/histdata/gbpusd', size: 123456789, reason: 'format 4, MetaBox reads formats 5 to 6' },
    { path: 'test/usdjpy', size: 23456789, reason: 'provider of the database is not known' }] };

function databaseJob() {
  const entry = (provider, symbol, data, records) => ({ provider, symbol, format: 'series',
    title: 'MetaBox database', data, files: 1, failed: 0, records });
  return { id: 1, state: 'done', files: 6, done: 6, skipped: 2, failed: 0, bytes: 6087654321, ticks: 254345678,
    candles: 2345678, providers: ['histdata', 'dukascopy'], symbols: ['EURUSD', 'EURUSD.m1', 'EURUSD@20261127',
      'XAUUSD'], current: '', active: { provider: '', symbol: '', format: '', title: '', data: '', files: 0,
      failed: 0, records: 0 },
    entries: [entry('histdata', 'EURUSD', 'ticks', 130123456), entry('histdata', 'EURUSD.m1', 'candles', 2345678),
      entry('histdata', 'EURUSD@20261127', 'ticks', 42345678), entry('dukascopy', 'XAUUSD', 'ticks', 81876544)],
    errors: [], replaced: [], ignored: ['test/histdata/gbpusd: format 4, MetaBox reads formats 5 to 6',
      'test/usdjpy: provider of the database is not known'], error: '' };
}

function jobStatus(state) {
  return { id: 1, state, files: 214, done: state === 'running' ? 87 : 214, skipped: 2, failed: 1,
    bytes: state === 'running' ? 7423456789 : 18234567890, ticks: state === 'running' ? 412345678 : 1012345678,
    candles: 2345678, providers: ['histdata', 'metatrader5', 'dukascopy'],
    symbols: ['EURUSD', 'GBPUSD', 'EURUSD.m1', 'XAUUSD'],
    current: state === 'running' ? 'histdata/gbpusd/DAT_ASCII_GBPUSD_T_201407.csv' : '',
    active: state === 'running' ? { provider: 'histdata', symbol: 'GBPUSD', format: 'histdata-ticks',
      title: 'HistData ASCII ticks', data: 'ticks', files: 0, failed: 0, records: 0 } :
      { provider: '', symbol: '', format: '', title: '', data: '', files: 0, failed: 0, records: 0 },
    entries: [
      { provider: 'histdata', symbol: 'EURUSD', format: 'histdata-ticks', title: 'HistData ASCII ticks',
        data: 'ticks', files: 48, failed: 0, records: 268345120 },
      { provider: 'histdata', symbol: 'GBPUSD', format: 'histdata-ticks', title: 'HistData ASCII ticks',
        data: 'ticks', files: state === 'running' ? 31 : 96, failed: 1, records: state === 'running' ? 144000558 :
          432001674 },
      { provider: 'metatrader5', symbol: 'EURUSD.m1', format: 'metatrader5-bars',
        title: 'MetaTrader 5 exported candles', data: 'candles', files: 6, failed: 0, records: 2345678 },
      ...(state === 'running' ? [] : [{ provider: 'dukascopy', symbol: 'XAUUSD', format: 'dukascopy-ticks',
        title: 'Dukascopy CSV ticks', data: 'ticks', files: 62, failed: 0, records: 311998884 }]),
    ],
    errors: ['histdata/gbpusd/DAT_ASCII_GBPUSD_T_201103.csv: line 120394: cannot parse "1.6O23" as price'],
    replaced: ['EURUSD of histdata: old database moved to /home/user/.config/metabox/data/removed/test/histdata/eurusd'],
    ignored: ['readme.txt: unknown file format'], error: '' };
}

const WEB = { folder: '/home/user/.cache/metabox/downloads', sources: [{ id: 'histdata', title: 'HistData.com',
  website: 'https://www.histdata.com', providerId: 'histdata', data: ['ticks', 'candles'], timeframe: 'm1',
  about: 'Free FX, metals and index quotes since 2000: ticks in monthly archives, one-minute bars in yearly ones.' },
{ id: 'dukascopy', title: 'Dukascopy', website: 'https://www.dukascopy.com', providerId: 'dukascopy',
  data: ['ticks', 'candles'], timeframe: 'm1', parts: true, about: 'Free feed of the Swiss bank: FX, metals, indices, stocks ' +
  'and crypto with years of ticks. The site keeps one file per hour of ticks and per day of bars; a month of them is ' +
  'packed into one archive.' },
{ id: 'exness', title: 'Exness', website: 'https://www.exness.com/tick-history/', providerId: 'exness',
  data: ['ticks'], timeframe: 'm1', about: 'Free bid and ask ticks of the broker since August 2015 in monthly ' +
  'archives: the 28 major and cross FX pairs.' }] };

const WEB_SYMBOLS = [['AUDCAD', '2007/July'], ['AUDJPY', '2002/August'], ['AUDUSD', '2000/June'],
  ['BCOUSD', '2010/November'], ['ETXEUR', '2010/November', 1330552799], ['EURCHF', '2002/March'],
  ['EURGBP', '2002/March'], ['EURJPY', '2002/March'], ['EURUSD', '2000/May', 1794607080],
  ['GBPJPY', '2002/May'], ['GBPUSD', '2000/May', 0], ['NZDUSD', '2005/August'], ['SPXUSD', '2010/November'],
  ['USDCAD', '2000/June'], ['USDCHF', '2000/May'], ['USDJPY', '2000/May'], ['XAGUSD', '2009/May'],
  ['XAUUSD', '2009/March']].map(([name, since, last]) => ({ name, title: `${name.slice(0, 3)}/${name.slice(3)}`,
  since, local: last !== undefined, last: last || 0 }));

// NOTE: The rows of the table of downloads, in the order of the import: one archive has not told
// its size yet and is downloaded again. While the import runs, three of the eight rows are free.
const WEB_FILES = {
  downloading: [[202608, 'loading', 3145728, 8190605, 1153433], [202609, 'queued', 7340032, 7340032, 1398101],
    [202610, 'loading', 1048576, 9437184, 699050], [202611, 'queued', 6815744, 6815744, 1310720],
    [202612, 'loading', 5242880, 8388608, 1048576], [202701, 'loading', 2097152, 8912896, 873813],
    [202702, 'loading', 262144, 0, 262144, 1], [202703, 'loading', 131072, 9437184, 131072]],
  importing: [[202606, 'imported', 7864320, 7864320, 1572864], [202607, 'importing', 8126464, 8126464, 1354752],
    [202608, 'queued', 8190605, 8190605, 1170086], [202609, 'loading', 4194304, 7340032, 1048576],
    [202610, 'loading', 524288, 0, 524288]] };
const webFiles = (stage) => (WEB_FILES[stage] || []).map(([month, state, loaded, size, speed, attempt]) =>
  ({ symbol: 'EURUSD', archive: `HISTDATA_COM_ASCII_EURUSD_T_${month}.zip`, state, attempt: attempt || 0, loaded,
    size, speed }));

// NOTE: A download job is an import job with the counters of the archives.
function webStatus(state, stage) {
  const running = state === 'running';
  const active = running ? webFiles(stage) : [];
  const status = jobStatus(state);
  return Object.assign(status, { provider: 'histdata', files: running ? 7 : 24, done: running ? 7 : 24, skipped: 0,
    failed: running ? 0 : 1, bytes: running ? 412345678 : 1423456789, ticks: running ? 6412345 : 22123456,
    candles: 0, providers: ['histdata'], symbols: running ? ['EURUSD'] : ['EURUSD', 'ETXEUR'], current: '',
    active: running && stage === 'importing' ? { provider: 'histdata', symbol: 'EURUSD', format: 'histdata-ticks',
      title: 'HistData.com Generic ASCII ticks', data: 'ticks', files: 0, failed: 0, records: 412345 } :
      { provider: '', symbol: '', format: '', title: '', data: '', files: 0, failed: 0, records: 0 },
    entries: [{ provider: 'histdata', symbol: 'EURUSD', format: 'histdata-ticks',
      title: 'HistData.com Generic ASCII ticks', data: 'ticks', files: running ? 7 : 12, failed: 0,
      records: running ? 6412345 : 11234567 },
    ...(running ? [] : [{ provider: 'histdata', symbol: 'ETXEUR', format: 'histdata-ticks',
      title: 'HistData.com Generic ASCII ticks', data: 'ticks', files: 12, failed: 1, records: 10888889 }])],
    errors: running ? [] : ['HISTDATA_COM_ASCII_ETXEUR_T_201203.zip: download.Fetch failed for ' +
      "'HISTDATA_COM_ASCII_ETXEUR_T_201203.zip': site sent no zip archive"],
    replaced: [], ignored: [],
    download: { source: 'histdata', folder: '/home/user/.cache/metabox/downloads/histdata', keep: true,
      data: 'ticks', threads: 8, retries: 3, slots: 8, active, queued: { downloading: 2, importing: 1 }[running && stage] || 0, speed: stage === 'listing' ? 0 : running ? 3407872 : 2936012, stage: running ? stage : '', symbol: running ? 'EURUSD' : '',
      archive: running && stage !== 'listing' ? 'HISTDATA_COM_ASCII_EURUSD_T_202608.zip' : '',
      archives: stage === 'listing' ? 0 : 25, finished: running ? (stage === 'listing' ? 0 : 7) : 25,
      fetched: running ? 7 : 20, reused: running ? 0 : 2, present: stage === 'listing' ? 0 : 296,
      missing: running ? 0 : 2,
      received: running ? 48234567 : 162345678, loaded: stage === 'downloading' ? 3145728 : 0,
      size: stage === 'downloading' ? 8190605 : 0 } });
}

const DATABASE = { pageSize: 16777216, cachePages: 16, prefetch: -1, compression: 'zstd', compressionLevel: 'default',
  compressionDelayMs: 5000, journal: 'sync', journalSize: 67108864, filters: { ticks: 1, candles: 2 } };

// NOTE: The built-in defaults of metabox: the same file the server embeds (pkg/defaults/defaults.json).
const DEFAULTS = JSON.parse(require('fs').readFileSync(require('path').join(__dirname, '..', '..', '..', 'pkg',
  'defaults', 'defaults.json'), 'utf8'));

const SETTINGS = { dataPath: '/home/user/.config/metabox/data', cores: 8, database: DATABASE, defaults: DATABASE,
  defaultLevels: DEFAULTS.compressionLevels, benchmarkSize: DEFAULTS.benchmarkSize,
  options: { compressions: ['none', 's2', 'zstd', 'misa77', 'misa77ec'],
    levels: { none: [], s2: ['fastest', 'better', 'best'], zstd: ['fastest', 'default', 'better', 'best'],
      misa77: ['fastest', 'default', 'better', 'best'], misa77ec: ['fastest', 'better', 'best'] },
    journals: ['none', 'sync'], types: ['ticks', 'candles'], filters: [0, 1, 2] } };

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
    text: 'The database of dukascopy/EURUSD cannot be opened: the lock file is held by another process.',
    details: 'open /home/user/.config/metabox/data/test/dukascopy/eurusd/series.lock: resource temporarily unavailable' },
  info: { id: 2, target: 'popup', level: 'info', title: 'Import finished', html: true,
    text: 'Imported <b>214 files</b> into 4 symbols. <a href="#">Open the log</a>.', details: '' },
  console: { id: 3, target: 'console', level: 'error', title: 'Terminal bridge', html: false,
    text: 'MetaTrader 5 terminal is not connected.', details: '' },
};

// NOTE: Terminal emulators of /api/desk. The stand has none by default, so the demo desk looks as
// before; a scene that shows one overrides GET /api/desk/terminals with [emulator()]. The clock of
// the emulator stands three hours into the mock ticks, its quotes are the ticks at that time.
const DESK_TIME = START_MS + 3 * 3600000;
const DESK_KINDS = [{ id: 'emulator', name: 'Terminal emulator',
  description: 'A virtual MetaTrader 5 trade server inside metabox.' },
{ id: 'demo', name: 'Demo terminal',
  description: 'A virtual MetaTrader 5 trade server inside metabox that makes its own ticks by the clock.' },
{ id: 'mt5', name: 'MetaTrader 5 terminal',
  description: 'A real MetaTrader 5 terminal with the connector expert of metabox, over UDP.' }];
const DESK_ROBOTS = [{ id: 'ma-cross', name: 'MA Cross', version: '1.5.0', style: 'Trend', group: 'robot',
  description: 'Follows the trend: enters when the fast moving average crosses the slow one, protects the ' +
    'position with a stop loss, a take profit and a trailing stop.',
  inputs: [{ key: 'fast', title: 'Fast period', value: 12 }, { key: 'slow', title: 'Slow period', value: 48 },
    { key: 'lots', title: 'Volume, lots', value: 0.1 }, { key: 'stop', title: 'Stop loss, points', value: 350 },
    { key: 'take', title: 'Take profit, points', value: 700 },
    { key: 'trail', title: 'Trailing stop, points', value: 200 }] },
{ id: 'minimax', name: 'Minimax', version: '2.3.0', style: 'Cycles', group: 'robot',
  description: 'Filters the price at the first dip of its spectrum (Fourier or wavelets). Trades when the price ' +
    'leaves the band of the noise around the filtered line; without the band, at the turns of the line.',
  inputs: [{ key: 'window', title: 'Length, seconds (0: by samples)', value: 600, group: 'Window' },
    { key: 'samples', title: 'Samples, at most', value: 4096, group: 'Window' },
    { key: 'least', title: 'Filled before trading, %', value: 100, group: 'Window' },
    { key: 'ticks', title: 'Ticks per sample (0: bars)', value: 1, group: 'Window' },
    { key: 'clock', title: 'Time of a tick (0: its number, 1: the clock)', value: 1, group: 'Window' },
    { key: 'history', title: 'Ticks of the history at the start, at most (0: none)', value: 100000,
      group: 'Window' },
    { key: 'method', title: 'Transform (0: Fourier of the window, 1: running wavelets)', value: 0,
      group: 'Spectrum' },
    { key: 'harmonics', title: 'Waves', value: 64, group: 'Spectrum' },
    { key: 'cycles', title: 'Wavelet length, periods', value: 4, group: 'Spectrum' },
    { key: 'memory', title: 'Averaging, windows (0: none)', value: 2, group: 'Spectrum' },
    { key: 'refit', title: 'Look again every N samples', value: 16, group: 'Spectrum' },
    { key: 'family', title: 'Filter (0: Bessel, 1: Butterworth, 2: Chebyshev, 3: none)', value: 0,
      group: 'Smoothing' },
    { key: 'order', title: 'Filter order', value: 2, group: 'Smoothing' },
    { key: 'period', title: 'Filter period, s or samples (0: first dip)', value: 0, group: 'Smoothing' },
    { key: 'depth', title: 'Dip depth, dB', value: 0, group: 'Smoothing' },
    { key: 'change', title: 'Period dead band, %', value: 20, group: 'Smoothing' },
    { key: 'glide', title: 'Period glide, % per sample (0: at once)', value: 2, group: 'Smoothing' },
    { key: 'restore', title: 'Restored price on the chart (0: off, 1: on)', value: 1, group: 'Smoothing' },
    { key: 'band', title: 'Noise band, multiplier (0: off)', value: 1.2, group: 'Trading' },
    { key: 'entry', title: 'Beyond the band (0: follow the breakout, 1: trade the return)', value: 0,
      group: 'Trading' },
    { key: 'lots', title: 'Volume, lots', value: 1, group: 'Trading' },
    { key: 'stops', title: 'Stop loss (0: none, 1: fixed, 2: trailing)', value: 2, group: 'Protection' },
    { key: 'guard', title: 'Stop, noise multiplier', value: 0.5, group: 'Protection' },
    { key: 'stop', title: 'Stop, points', value: 300, group: 'Protection' },
    { key: 'takes', title: 'Take profit (0: none, 1: fixed, 2: trailing)', value: 2, group: 'Protection' },
    { key: 'take', title: 'Target, noise multiplier', value: 2, group: 'Protection' },
    { key: 'back', title: 'Pullback, noise multiplier', value: 0.25, group: 'Protection' },
    { key: 'again', title: 'After a stop (0: back inside the band, 1: the other side only, 2: at once)', value: 0,
      group: 'Protection' }] },
{ id: 'standard:ma-cross', name: 'MA Cross Scheme', version: '1.0.0', style: 'Scheme', group: 'standard',
  description: 'MA Cross robot built of blocks: bars of the bid, two simple moving averages, their cross, a trade ' +
    'with a stop loss and a take profit and a trailing stop.', inputs: [] },
{ id: 'standard:minimax', name: 'Minimax Scheme', version: '1.0.0', style: 'Scheme', group: 'standard',
  description: 'Minimax robot built of blocks: the window of samples, the first dip of its spectrum, the low-pass ' +
    'filter at that period, the band of the noise around the filtered line and the trade of the band with stops by ' +
    'the noise.', inputs: [] }];
const DESK_SYMBOLS = [['dukascopy', 'EURUSD', 100000], ['dukascopy', 'GBPUSD', 100000], ['dukascopy', 'USDJPY', 100000],
  ['dukascopy', 'XAUUSD', 100], ['binance', 'BTCUSDT', 1]];
const PLOT_EPOCH = 7;
const TRADE_DONE = { retcode: 10009, comment: 'Request completed', order: 12, deal: 12, price: 1.0852, volume: 0.1 };

function emulatorSymbol([provider, source, contractSize]) {
  const data = ticksOf(source);
  const digits = baseOf(source)[1];
  const last = Math.max(0, lowerBound(data, 3, DESK_TIME) - 1);
  let high = -Infinity;
  let low = Infinity;
  for (let index = 0; index <= last; index++) {
    high = Math.max(high, data[index * 3 + 1]);
    low = Math.min(low, data[index * 3 + 1]);
  }
  return { name: source.toUpperCase(), provider, source, data: 'ticks', timeframe: '', digits,
    point: 10 ** -digits, contractSize, base: source.slice(0, 3).toUpperCase(), profit: 'USD',
    bid: data[last * 3 + 1], ask: data[last * 3 + 2], open: data[1], high, low, time: Math.floor(data[last * 3]),
    ticks: last + 1, finished: false };
}

function emulator() {
  const symbols = DESK_SYMBOLS.map(emulatorSymbol);
  const [euro, , , gold] = symbols;
  const minute = 60000;
  const inputs = Object.fromEntries(DESK_ROBOTS[0].inputs.map((input) => [input.key, input.value]));
  const robot = { id: 'bot-5001', program: 'ma-cross', symbol: 'EURUSD', timeframe: 'M5', magic: 5001, inputs,
    stopped: false };
  const deal = (ticket, minutes, side, entry, price, profit) => ({ ticket, order: ticket,
    position: entry === 'in' ? ticket : ticket - 1, symbol: 'EURUSD', side, entry, volume: 0.1, price, profit, swap: 0,
    commission: 0, time: DESK_TIME - minutes * minute, magic: 5001, robot: robot.id, comment: 'ma-cross' });
  const note = (id, minutes, source, text, level, owner) => ({ id, time: DESK_TIME - minutes * minute, source,
    robot: owner || '', level: level || 'info', text });
  const title = 'MA Cross · EURUSD';
  return { id: 'emu-1', kind: 'emulator', name: 'Emulator', balance: 10000, currency: 'USD', leverage: 100,
    hedging: false, speed: 60, from: '', paused: false, robots: [robot],
    sources: [{ provider: 'dukascopy', symbols: [] }, { provider: 'binance', symbols: ['BTCUSDT'] }],
    state: 'running', error: '', time: DESK_TIME, ticks: symbols.reduce((sum, item) => sum + item.ticks, 0),
    account: { balance: 10046.3, equity: 10061.5, profit: 15.2, margin: 315.4, free: 9746.1, level: 3190.1,
      currency: 'USD', leverage: 100, hedging: false },
    symbols,
    positions: [
      { ticket: 9, symbol: 'EURUSD', side: 'buy', volume: 0.1, price: round(euro.bid - 0.00094, 5),
        stop: round(euro.bid - 0.00444, 5), take: round(euro.bid + 0.00606, 5), current: euro.bid, profit: 9.4,
        swap: 0, time: DESK_TIME - 24 * minute, magic: 5001, robot: robot.id, comment: 'ma-cross' },
      { ticket: 11, symbol: 'XAUUSD', side: 'sell', volume: 0.05, price: round(gold.ask + 1.16, 2), stop: 0, take: 0,
        current: gold.ask, profit: 5.8, swap: 0, time: DESK_TIME - 9 * minute, magic: 0, robot: '',
        comment: 'manual' }],
    orders: [{ ticket: 12, symbol: 'GBPUSD', side: 'buy', type: 'limit', volume: 0.2,
      price: round(symbols[1].bid - 0.0021, 5), stop: 0, take: 0, time: DESK_TIME - 4 * minute, magic: 0, robot: '',
      comment: 'manual' }],
    deals: [deal(3, 151, 'sell', 'in', 1.08412, 0), deal(4, 118, 'buy', 'out', 1.08377, 3.5),
      deal(5, 118, 'buy', 'in', 1.08379, 0), deal(6, 77, 'sell', 'out', 1.08521, 14.2),
      deal(7, 77, 'sell', 'in', 1.08519, 0), deal(8, 24, 'buy', 'out', round(euro.bid - 0.00096, 5), -6.1),
      deal(9, 24, 'buy', 'in', round(euro.bid - 0.00094, 5), 0)],
    instances: [Object.assign({ name: 'MA Cross', state: 'running', error: '', started: DESK_TIME - 176 * minute,
      first: DESK_TIME - 150 * minute, trades: 3, wins: 2, profit: 11.6, drawdown: 0.1, curve: [0, 3.5, 17.7, 11.6] }, robot)],
    journal: [
      note(1, 180, 'Emulator', 'terminal emulator is ready: 5 symbols of 2 providers, balance 10000.00 USD'),
      note(2, 176, title, 'robot attached to EURUSD M5, magic 5001', 'info', robot.id),
      note(3, 176, title, 'started on EURUSD: averages 12/48, volume 0.10', 'info', robot.id),
      note(4, 151, title, 'sell 0.10 EURUSD at 1.08412, sl 1.08762, tp 1.07712, order #3', 'info', robot.id),
      note(5, 118, title, 'buy 0.10 EURUSD at 1.08379, sl 1.08029, tp 1.09079, order #5', 'info', robot.id),
      note(6, 77, title, 'sell 0.10 EURUSD at 1.08519, sl 1.08869, tp 1.07819, order #7', 'info', robot.id),
      note(7, 31, title, 'trailing stop moved to 1.08702', 'info', robot.id),
      note(8, 24, title, 'buy 0.10 EURUSD, order #9', 'info', robot.id),
      note(9, 9, 'Emulator', 'sell 0.05 XAUUSD, order #11'),
      note(10, 6, 'Emulator', 'open GBPUSD rejected: Invalid volume (retcode 10014)', 'error')] };
}

// NOTE: The demo terminals of POST /api/desk/demo: the MetaTrader terminals of the demo as the server
// makes them, with ticks of their own. The stand answers that route with 404 by default (a server
// without demo terminals), so the desk keeps its generated ones; a scene with them overrides both
// POST /api/desk/demo and GET /api/desk/terminals with demoTerminals().
const DEMO_SYMBOLS = [['EURUSD', 100000], ['GBPUSD', 100000], ['USDJPY', 100000], ['XAUUSD', 100]];

function demoTerminals() {
  const minute = 60000;
  const symbols = DEMO_SYMBOLS.map(([source, size]) => emulatorSymbol(['demo', source, size]));
  const robot = (id, program, symbol) => ({ id, program, symbol, timeframe: 'M1', magic: Number(id.slice(4)),
    inputs: {}, stopped: false });
  const instance = (config, name, trades, profit) => Object.assign({ name, state: 'running', error: '',
    started: DESK_TIME - 180 * minute, first: trades ? DESK_TIME - 150 * minute : 0, trades, wins: trades ? 1 : 0,
    profit, drawdown: 0, curve: trades ? [0, profit] : [] }, config);
  const ready = (name, count, balance) => ({ id: 1, time: DESK_TIME - 180 * minute, source: name, robot: '',
    level: 'info', text: `demo terminal is ready: ${count} symbols with generated ticks, balance ` +
      `${balance.toFixed(2)} USD` });
  const main = emulator();
  const cross = robot('bot-5001', 'ma-cross', 'EURUSD');
  const minimax = robot('bot-5002', 'minimax', 'GBPUSD');
  Object.assign(main, { id: 'mt5-main', kind: 'demo', name: 'MT5 Main', balance: 25000, speed: 1,
    start: DESK_TIME - 180 * minute, origin: DESK_TIME - 1620 * minute,
    sources: [{ provider: 'demo', symbols: DEMO_SYMBOLS.map(([name]) => name) }], symbols,
    ticks: symbols.reduce((sum, item) => sum + item.ticks, 0), robots: [cross, minimax],
    instances: [instance(cross, 'MA Cross', 3, 11.6), instance(minimax, 'Minimax', 0, 0)],
    account: Object.assign(main.account, { balance: 25011.6, equity: 25026.8 }),
    journal: [ready('MT5 Main', symbols.length, 25000), ...main.journal.slice(1).map((entry) =>
      Object.assign({}, entry, { source: entry.source === 'Emulator' ? 'MT5 Main' : entry.source }))] });
  const hedge = emulator();
  const scheme = robot('bot-5003', 'standard:ma-cross', 'USDJPY');
  const kept = symbols.filter((item) => item.name !== 'GBPUSD');
  Object.assign(hedge, { id: 'mt5-hedge', kind: 'demo', name: 'MT5 Hedge', balance: 12400, leverage: 30,
    hedging: true, speed: 1, start: DESK_TIME - 180 * minute, origin: DESK_TIME - 1620 * minute,
    sources: [{ provider: 'demo', symbols: kept.map((item) => item.name) }], symbols: kept,
    ticks: kept.reduce((sum, item) => sum + item.ticks, 0), robots: [scheme],
    instances: [instance(scheme, 'MA Cross Scheme', 0, 0)], positions: [], orders: [], deals: [],
    account: { balance: 12400, equity: 12400, profit: 0, margin: 0, free: 12400, level: 0, currency: 'USD',
      leverage: 30, hedging: true },
    journal: [ready('MT5 Hedge', kept.length, 12400)] });
  return [main, hedge];
}

// NOTE: The MetaTrader 5 terminals of the server (kind mt5): one imported from the system and connected,
// one added by hand that waits for its connector, one imported whose terminal64.exe is gone.
const MT5_DESCRIPTIONS = { EURUSD: 'Euro vs US Dollar', GBPUSD: 'Great Britain Pound vs US Dollar',
  USDJPY: 'US Dollar vs Japanese Yen', XAUUSD: 'Gold vs US Dollar' };
const MT5_HOME = '/home/user/.wine/drive_c/Program Files';
const METATRADER = { firstPort: 8900, lastPort: 8999, paths: ['$WINEPREFIX', '~/.wine', '~/.wine*', '~/.mt5',
  '~/.local/share/bottles/bottles/*', '~/.PlayOnLinux/wineprefix/*', '~/Games/*'], symbol: 'EURUSD',
timerMs: 250, wine: 'wine', screen: 'auto' };
const SETTINGS_METATRADER = { metatrader: METATRADER, defaults: METATRADER };
const LOG_PATH = '/home/xen/Codespace/metabox-build/metabox.log';
const SETTINGS_LOG = { logFile: { enabled: true, path: LOG_PATH }, defaults: { enabled: true, path: LOG_PATH },
  active: LOG_PATH };

function metatraderTerminals() {
  const minute = 60000;
  const symbols = DEMO_SYMBOLS.map(([source, size]) => Object.assign(emulatorSymbol(['', source, size]),
    { source: '', description: MT5_DESCRIPTIONS[source] }));
  const base = (id, name, extra) => Object.assign({ id, kind: 'mt5', name, paused: false, path: '', address: '',
    port: 8900, symbol: '', sources: [], robots: [], state: 'connecting', error: '', halt: '', break: 0, time: 0,
    ticks: 0, account: { balance: 0, equity: 0, profit: 0, margin: 0, free: 0, level: 0, currency: '',
      leverage: 0, hedging: false }, symbols: [], positions: [], orders: [], deals: [], instances: [],
    journal: [], history: [], resume: 0 }, extra);
  const line = (id, ago, source, text, level) => ({ id, time: DESK_TIME - ago * minute, source, robot: '',
    level: level || 'info', text });
  const main = base('mt5-1', 'MetaTrader 5', { path: `${MT5_HOME}/MetaTrader 5/terminal64.exe`, state: 'running',
    note: 'connected from 127.0.0.1:41873', remote: '127.0.0.1:41873', time: DESK_TIME,
    ticks: symbols.reduce((sum, item) => sum + item.ticks, 0), symbols,
    account: { balance: 10000, equity: 10000, profit: 0, margin: 0, free: 10000, level: 0, currency: 'USD',
      leverage: 100, hedging: true, login: 5034567, server: 'MetaQuotes-Demo', company: 'MetaQuotes Ltd.',
      mode: 'demo' },
    monitor: monitor({ process: 'running', pid: 48213, arguments: '/config:config\\metabox.ini /portable', ours: true,
      count: 1, ping: 0.42, pings: 312, answered: 310, lost: 2, answer: 0.3, event: 0.1 }),
    journal: [line(1, 6, 'MetaTrader 5', 'listening on UDP port 8900'),
      line(2, 6, 'MetaTrader 5', 'compiling the connector with MetaEditor'),
      line(3, 5, 'MetaTrader 5', 'terminal started with the connector on EURUSD M1'),
      line(4, 5, 'MetaTrader 5', 'terminal64.exe runs: PID 48213, started by metabox with the connector'),
      line(5, 5, 'MetaTrader 5', 'connector connected from 127.0.0.1:41873: account 5034567 on ' +
        'MetaQuotes-Demo, 4 symbols')] });
  const office = base('mt5-2', 'Office PC', { address: '192.168.1.20', port: 8901,
    note: 'waiting for the connector on port 8901', monitor: monitor({}),
    journal: [line(1, 2, 'Office PC', 'listening on UDP port 8901')] });
  const gone = base('mt5-3', 'MetaTrader 5 (.mt5)', { path: '/home/user/.mt5/drive_c/Program Files/' +
    'MetaTrader 5/terminal64.exe', port: 8902, paused: true, state: 'error',
  error: 'terminal64.exe is not found at \'/home/user/.mt5/drive_c/Program Files/MetaTrader 5/terminal64.exe\'' });
  return [main, office, gone];
}

// NOTE: The terminal of a chart through a loss of its connection: not connected yet after a start of metabox
// (it has told no symbols), connected, and silent (the symbols it told before are kept).
function metatraderLink() {
  const [main, office, gone] = metatraderTerminals();
  const away = { state: 'connecting', remote: '', monitor: monitor({ process: 'running', pid: 48213, ours: true,
    count: 1, arguments: main.monitor.arguments }) };
  const waiting = Object.assign({}, main, away, { symbols: [], ticks: 0,
    note: 'terminal64.exe runs (PID 48213), waiting for the connector on port 8900' });
  const lost = Object.assign({}, main, away,
    { note: 'terminal64.exe runs (PID 48213), the connector is silent for 12s' });
  return { waiting: [waiting, office, gone], connected: [main, office, gone], lost: [lost, office, gone] };
}

// NOTE: monitor is what the server sees of a real terminal every second (pkg/desk Monitor).
function monitor(values) {
  return Object.assign({ process: '', pid: 0, arguments: '', ours: false, count: 0, ping: 0, busy: 0, pings: 0,
    answered: 0, lost: 0, answer: -1, event: -1, problem: '' }, values);
}

// NOTE: The states the monitor of a real terminal tells apart: terminal64.exe is not running, it runs without
// the start config of metabox (started by hand), its connector answers pings but metabox refuses its events
// (a connector of another version), and a connected one whose pings get no answer for a while (its last pong
// came while it was in an event for 2.3 s).
function metatraderMonitor() {
  const [main] = metatraderTerminals();
  const note = (source, text, level) => [{ id: 1, time: DESK_TIME - 60000, source, robot: '', level, text }];
  const path = (name) => `/home/user/${name}/drive_c/Program Files/MetaTrader 5/terminal64.exe`;
  const stopped = Object.assign({}, main, { id: 'mt5-1', name: 'MetaTrader 5', state: 'paused', remote: '',
    note: 'terminal64.exe is not running, Connect starts it with the connector', symbols: [], ticks: 0,
    monitor: monitor({ process: 'stopped' }),
    journal: [...main.journal, Object.assign({}, main.journal[3], { id: 9, text: 'terminal64.exe exited (PID 48213)',
      level: 'warning' })] });
  const hand = Object.assign({}, main, { id: 'mt5-2', name: 'MetaTrader 5 (.mt5)', path: path('.mt5'), port: 8901,
    state: 'connecting', remote: '', symbols: [], ticks: 0, account: Object.assign({}, main.account, { login: 0 }),
    note: 'terminal64.exe runs (PID 5120), waiting for the connector on port 8901',
    journal: note('MetaTrader 5 (.mt5)', 'terminal64.exe runs: PID 5120, started without the start config of ' +
      'metabox', 'info'),
    monitor: monitor({ process: 'running', pid: 5120, count: 1, arguments: '/portable' }) });
  const refused = Object.assign({}, main, { id: 'mt5-3', name: 'MetaTrader 5 (old connector)', path: path('.wine2'),
    port: 8902, state: 'connecting', remote: '', symbols: [], ticks: 0,
    account: Object.assign({}, main.account, { login: 0 }),
    note: 'terminal64.exe runs (PID 7311), the connector answers ping, its events are refused: failed to load ' +
      'event packet: unexpected protocol hash \'0xd31ae98f3ea80eb9\'',
    monitor: monitor({ process: 'running', pid: 7311, count: 1, ours: true, arguments: '/config:config\\metabox.ini',
      ping: 0.61, pings: 40, answered: 38, lost: 2, answer: 0.6,
      problem: 'failed to load event packet: unexpected protocol hash \'0xd31ae98f3ea80eb9\'' }),
    journal: note('MetaTrader 5 (old connector)', 'metabox refuses the events of the connector: failed to load ' +
      'event packet: unexpected protocol hash \'0xd31ae98f3ea80eb9\' (the connector is of another version of ' +
      'metabox: Restart compiles it again, close terminal64.exe first if the terminal keeps the old one)', 'error') });
  const silent = Object.assign({}, main, { id: 'mt5-4', name: 'Office PC', path: '', address: '192.168.1.20',
    port: 8903, note: 'connected from 192.168.1.20:52011', remote: '192.168.1.20:52011',
    monitor: monitor({ ping: 38.4, busy: 2300, pings: 120, answered: 112, lost: 8, answer: 4.2, event: 0.4 }),
    journal: note('Office PC', 'the connector does not answer ping for 3s', 'warning') });
  return [stopped, hand, refused, silent];
}

// NOTE: The bench of a test data chart: an emulator that replays EURUSD of dukascopy alone, paused
// some way into the data, with a start chosen on the chart.
function bench() {
  const base = emulator();
  const minute = 60000;
  const symbols = base.symbols.filter((item) => item.name === 'EURUSD');
  const history = Array.from({ length: 36 }, (unused, index) => ({ time: DESK_TIME - (175 - index * 5) * minute,
    balance: 1000 + Math.floor(index / 9) * 4, equity: round(1000 + index * 0.6 + 9 * Math.sin(index / 3), 2) }));
  return Object.assign(base, { name: 'Test · EURUSD', balance: 1000, leverage: 500, paused: true, state: 'paused',
    start: DESK_TIME - 170 * minute, resume: 0, sources: [{ provider: 'dukascopy', symbols: ['EURUSD'] }], symbols,
    ticks: symbols[0].ticks, positions: base.positions.filter((item) => item.symbol === 'EURUSD'), orders: [],
    history, account: Object.assign(base.account, { balance: 1011.6, equity: 1021, profit: 9.4, leverage: 500 }) });
}

// NOTE: The test chart whose replay stopped: the last position was closed by a stop out and the server
// refused the next order of the robot for lack of money.
function broke() {
  const base = bench();
  const minute = 60000;
  const robot = base.robots[0];
  const opened = base.deals[base.deals.length - 1];
  const halt = 'not enough money: balance 11.60, equity 11.60, free margin 11.60 USD';
  const last = base.journal[base.journal.length - 1].id;
  return Object.assign(base, { halt, positions: [],
    deals: [...base.deals, Object.assign({}, opened, { ticket: opened.ticket + 1, order: opened.ticket + 1,
      side: 'sell', entry: 'out', price: round(opened.price + 0.0012, 5), profit: -1000, time: DESK_TIME - 6 * minute,
      comment: '[so]' })],
    account: Object.assign(base.account, { balance: 11.6, equity: 11.6, profit: 0, margin: 0, free: 11.6, level: 0 }),
    journal: [...base.journal,
      { id: last + 1, time: DESK_TIME, source: 'MA Cross · EURUSD', robot: robot.id, level: 'error',
        text: 'order rejected: Not enough money (retcode 10019, error 4756)' },
      { id: last + 2, time: DESK_TIME, source: base.name, robot: '', level: 'error', text: `replay paused: ${halt}` }] });
}

// NOTE: The test chart whose replay stands at a breakpoint: one breakpoint is behind, the replay stopped
// at the second, two more wait ahead.
function stopped() {
  const base = bench();
  const minute = 60000;
  const last = base.journal[base.journal.length - 1].id;
  return Object.assign(base, { break: DESK_TIME + 1000,
    breaks: [DESK_TIME - 95 * minute, DESK_TIME + 1000, DESK_TIME + 70 * minute, DESK_TIME + 150 * minute],
    journal: [...base.journal, { id: last + 1, time: DESK_TIME, source: base.name, robot: '', level: 'info',
      text: 'replay paused at a breakpoint' }] });
}

// NOTE: The bench with two different robots on one chart: MA Cross and Minimax.
function pair() {
  const base = bench();
  const robot = { id: 'bot-5002', program: 'minimax', symbol: 'EURUSD', timeframe: 'M1', magic: 5002,
    inputs: Object.assign(Object.fromEntries(DESK_ROBOTS[1].inputs.map((input) => [input.key, input.value])),
      { lots: 0.01 }),
    stopped: false };
  return Object.assign(base, { robots: [...base.robots, robot],
    instances: [...base.instances, Object.assign({ name: 'Minimax', state: 'running', error: '', wait: '',
      started: DESK_TIME - 170 * 60000, first: DESK_TIME - 140 * 60000, trades: 5, wins: 3, profit: 2.4, drawdown: 0.2,
      curve: [0, 1.1, -0.4, 0.9, 3.0, 2.4] }, robot)] });
}

// NOTE: The same bench with a Minimax that has not traded yet: it tells what it waits for.
function waiting(wait) {
  const base = pair();
  Object.assign(base.instances[base.instances.length - 1], { wait: wait || 'a dip in the spectrum', first: 0, trades: 0,
    wins: 0, profit: 0, drawdown: 0, curve: [] });
  return base;
}

// NOTE: The same bench with a robot of a scheme next to Minimax: spectra-apart draws in three panes of its own
// (see schemeSpectra), waves-pane in one (see wavesSpectra), fourier-filter and wavelet-filter over the prices (see
// overlaySpectra, waveletSpectra).
function schemePanes(name) {
  const base = pair();
  const program = name || 'spectra-apart';
  const robot = { id: name ? 'bot-5007' : 'bot-5006', program: `scheme:${program}`, symbol: 'EURUSD',
    timeframe: 'M1', magic: name ? 5007 : 5006, inputs: {}, stopped: false };
  return Object.assign(base, { robots: [...base.robots, robot],
    instances: [...base.instances, Object.assign({ name: program, state: 'running', error: '', wait: '',
      started: DESK_TIME - 90 * 60000, first: 0, trades: 0, wins: 0, profit: 0, drawdown: 0, curve: [] }, robot)] });
}

// NOTE: What the scheme spectra-apart draws: the spectrum of its wavelet, the same waves after a low pass and the
// price restored from them, each in a pane of its own.
function schemeSpectra() {
  const spectrum = spectrumAt(DESK_TIME);
  Object.assign(spectrum, { title: 'Wavelet spectrum', pane: 'Wavelet spectrum', unit: 'seconds', picked: 0,
    window: round(spectrum.span / 1000, 3) });
  const filtered = Object.assign({}, spectrum, { key: 'filtered', title: 'Filtered spectrum',
    pane: 'Filtered spectrum', levels: spectrum.levels.map((level, point) =>
      round(level / Math.sqrt(1 + (point / 300) ** 8), 6)) });
  return [spectrum, filtered, Object.assign(curveAt(DESK_TIME), { title: 'Restored', pane: 'Restored price' })];
}

// NOTE: What the scheme waves-pane (SYNAPSE_WAVES_PANE) draws: the same two spectra, the price of its history and
// the price restored from the filtered waves, all in its pane Waves. The keys are the ids of its chart blocks.
function wavesSpectra() {
  const [spectrum, filtered] = schemeSpectra();
  return [Object.assign(spectrum, { pane: 'Waves' }), Object.assign(filtered, { pane: 'Waves' }),
    Object.assign(windowAt(DESK_TIME), { key: 'price', title: 'Price', pane: 'Waves' }),
    Object.assign(curveAt(DESK_TIME), { title: 'Restored price', pane: 'Waves' })];
}

// NOTE: What the scheme of docs/scheme_samples/fourier-filter.msh draws: its two spectra in its pane Spectrum and
// the filtered price over the prices at its own times. Its History marks where the window begins (overlayMark).
function overlaySpectra() {
  const [spectrum, filtered] = schemeSpectra();
  return [Object.assign(spectrum, { title: 'Fourier spectrum', pane: 'Spectrum' }),
    Object.assign(filtered, { pane: 'Spectrum' }), Object.assign(curveAt(DESK_TIME), { title: 'Filtered price' })];
}

// NOTE: What the scheme of docs/scheme_samples/wavelet-filter.msh draws: its two spectra in its pane Waves, the
// longest wave 10 min, and the filtered price over the prices. Restore keeps a point of every spectrum for the
// stretch of the longest wave, so the curve is the trail of what it gave tick by tick (see trailAt) over the same
// 10 min as the lane of the pane, though its History keeps 1 min.
function waveletSpectra() {
  const [spectrum, filtered] = schemeSpectra();
  const span = 600000;
  const reach = (entry, title) => Object.assign(entry, { title, pane: 'Waves', span, window: span / 1000 });
  return [reach(spectrum, 'Wavelet spectrum'), reach(filtered, 'Filtered spectrum'),
    Object.assign(trailAt(DESK_TIME, span), { title: 'Filtered price' })];
}

// NOTE: The mark of the History of fourier-filter: an area of the kind mark that ends at each tick, its length in
// seconds the stretch of the restored curve (or `seconds`, with the title of its own).
function overlayMark(after, title, seconds) {
  const ticks = ticksOf('EURUSD');
  const length = seconds || round(curveAt(DESK_TIME).span / 1000, 3);
  const time = [];
  const value = [];
  for (let index = 0; index < TICK_COUNT && ticks[index * 3] <= DESK_TIME; index++) {
    if (ticks[index * 3] >= after) {
      time.push(Math.floor(ticks[index * 3]));
      value.push(length);
    }
  }
  return { key: 'history', title: title || 'history · 10m', pane: '', format: '', kind: 'mark', time, value };
}

// NOTE: The Fourier spectrum Minimax had at a moment, with the period it picked at the first dip: the
// spectrum moves with the moment, so a chart scrolled back shows another picture than the last one. The
// window of the robot is its last 512 ticks.
function spectrumAt(moment) {
  const ticks = ticksOf('EURUSD');
  const top = 64;
  const window = 511;
  let last = 0;
  while (last + 1 < TICK_COUNT && ticks[(last + 1) * 3] <= moment) {
    last++;
  }
  const time = Math.floor(ticks[last * 3]);
  const shift = (DESK_TIME - time) / 3600000;
  const levels = Array.from({ length: 600 }, (unused, point) => {
    const frequency = top ** (point / 599);
    return round(1.6 / frequency * (0.3 + Math.abs(Math.sin(1.9 * Math.log(frequency) + 0.4 + shift))), 6);
  });
  const dip = levels.findIndex((level, point) => point > 0 && level < levels[point - 1] && level <= levels[point + 1]);
  return { key: 'spectrum', title: 'Amplitude', pane: 'Fourier spectrum', format: '', kind: 'spectrum',
    unit: 'ticks', time, top, window, picked: round(window / top ** (dip / 599), 3),
    span: Math.floor(time - ticks[Math.max(0, last - window) * 3]), levels };
}

// NOTE: The restored price Minimax had at a moment: its window of 512 ticks without the short waves, drawn
// with hindsight, as prices less the first one evenly in time.
function curveAt(moment) {
  const ticks = ticksOf('EURUSD');
  const window = 511;
  const reach = 40;
  let last = 0;
  while (last + 1 < TICK_COUNT && ticks[(last + 1) * 3] <= moment) {
    last++;
  }
  const first = Math.max(0, last - window);
  const time = Math.floor(ticks[last * 3]);
  const start = ticks[first * 3];
  const smooth = (index) => {
    const from = Math.max(first, index - reach);
    const to = Math.min(last, index + reach);
    let sum = 0;
    for (let place = from; place <= to; place++) {
      sum += ticks[place * 3 + 1];
    }
    const share = Math.min(index - first, last - index, reach) / reach;
    return ticks[index * 3 + 1] + (sum / (to - from + 1) - ticks[index * 3 + 1]) * share;
  };
  let index = first;
  const values = Array.from({ length: 160 }, (unused, point) => {
    const wanted = start + (time - start) * point / 159;
    while (index < last && ticks[(index + 1) * 3] <= wanted) {
      index++;
    }
    return smooth(index);
  });
  return { key: 'restored', title: 'Restored price', pane: '', format: 'price', kind: 'curve', unit: '', time,
    top: 0, window: 0, picked: 0, span: Math.floor(time - start), base: values[0],
    levels: values.map((value) => round(value - values[0], 7)) };
}

// NOTE: The trail of a filtered price that a robot gave tick by tick over the `span` milliseconds before a moment:
// a low pass of about a minute that sees only the past (two stages of 15 s, started a span earlier), so it lags the
// price a little, as the price restored from wavelets does. It is held between the ticks, 240 points evenly in time.
function trailAt(moment, span) {
  const ticks = ticksOf('EURUSD');
  let last = 0;
  while (last + 1 < TICK_COUNT && ticks[(last + 1) * 3] <= moment) {
    last++;
  }
  const time = Math.floor(ticks[last * 3]);
  const start = time - span;
  let index = 0;
  while (index < last && ticks[(index + 1) * 3] <= start - span) {
    index++;
  }
  let first = ticks[index * 3 + 1];
  let second = first;
  let previous = ticks[index * 3];
  const values = [];
  for (let point = 0; point < 240; point++) {
    const wanted = start + span * point / 239;
    while (index <= last && ticks[index * 3] <= wanted) {
      const share = 1 - Math.exp(-(ticks[index * 3] - previous) / 15000);
      first += (ticks[index * 3 + 1] - first) * share;
      second += (first - second) * share;
      previous = ticks[index * 3];
      index++;
    }
    values.push(second);
  }
  return { key: 'restored', title: 'Restored price', pane: '', format: 'price', kind: 'curve', unit: '', time,
    top: 0, window: 0, picked: 0, span, base: values[0], levels: values.map((value) => round(value - values[0], 7)) };
}

// NOTE: The window Minimax had at a moment: the prices of its last 512 ticks its spectrum was computed
// from, evenly in time. The chart draws them in the pane of the spectrum.
function windowAt(moment) {
  const ticks = ticksOf('EURUSD');
  const window = 511;
  let last = 0;
  while (last + 1 < TICK_COUNT && ticks[(last + 1) * 3] <= moment) {
    last++;
  }
  const first = Math.max(0, last - window);
  const time = Math.floor(ticks[last * 3]);
  const start = ticks[first * 3];
  let index = first;
  const values = Array.from({ length: 512 }, (unused, point) => {
    const wanted = start + (time - start) * point / 511;
    while (index < last && ticks[(index + 1) * 3] <= wanted) {
      index++;
    }
    return ticks[index * 3 + 1];
  });
  return { key: 'window', title: 'Price in the window', pane: 'Fourier spectrum', format: 'price', kind: 'curve',
    unit: '', time, top: 0, window: 0, picked: 0, span: Math.floor(time - start), base: values[0],
    levels: values.map((value) => round(value - values[0], 7)) };
}

// NOTE: The emulator with its robot running the standard scheme MA Cross: the scheme page can watch it.
function schemeRobot() {
  const base = emulator();
  const program = { program: 'standard:ma-cross', inputs: {} };
  base.robots = base.robots.map((robot) => Object.assign({}, robot, program));
  base.instances = base.instances.map((item) => Object.assign({}, item, program, { name: 'MA Cross Scheme' }));
  return base;
}

// NOTE: What GET /api/desk/terminals/{id}/robots/{robot}/state answers for the scheme MA Cross: the outputs of
// its blocks after the last tick (null is not a number).
function schemeState() {
  const time = DESK_TIME - 1500;
  const bid = { Time: time, Price: 1.08436 };
  return { ready: true, time, ports: [
    { port: 'bid.Out.Bid', value: bid },
    { port: 'tick.Out.Tick', value: { Time: time, Price: { Ask: 1.08441, Bid: 1.08436 } } },
    { port: 'bars.Out.Out', value: { length: 1024, capacity: 1024, pushed: 2112,
      last: { Time: DESK_TIME - 300000, Price: 1.08429 } } },
    { port: 'fast.Out.Out', value: 1.084312 },
    { port: 'slow.Out.Out', value: null },
    { port: 'cross.Out.Signal', value: 0 },
    { port: 'trade.Out.Position', value: { Ticket: 9, Side: 1, Volume: 0.1, Open: 1.08342, Sl: 1.07992,
      Tp: 1.08942 } }] };
}

// NOTE: What GET /api/desk/terminals/{id}/robots/{robot}/state answers for a robot of a scheme of the stand: its
// blocks as the engine tells them (class, settings, the output every input takes) and values of its outputs made
// up by their types.
function stateOf(scheme) {
  const time = DESK_TIME - 1500;
  const variantOf = (type) => SYNAPSE_BLOCKS.flatMap((block) => block.variants).find((item) => item.type === type);
  const point = (age, price) => ({ Time: time - age, Price: price });
  const valueOf = (block, port, order) => {
    const type = port.type.replace(/^\*/, '');
    if (type === 'quote.Point') {
      return point(0, 1.08436);
    } else if (type === 'quote.Tick') {
      return { Time: time, Price: { Ask: 1.08441, Bid: 1.08436 } };
    } else if (type === 'synapse.Array[quote.Point]') {
      return { length: 1024, capacity: 1024, pushed: 5321 + order, first: point(600000, 1.08391),
        last: point(0, 1.08436 - order * 0.00001) };
    } else if (type === 'synapse.Array[synapse.Wave]') {
      return { length: 64, capacity: 64, pushed: 64, first: { Period: 600, Value: 0.00212 },
        last: { Period: 9.375, Value: 0.00002 } };
    } else if (type === 'synapse.Pane') {
      return { Title: (block.conf || {}).Title || '' };
    } else if (type === 'quote.Double') {
      return port.name === 'Mean' ? null : 0.00003 + order * 0.00001;
    }
    return null;
  };
  const ports = [];
  const blocks = scheme.blocks.map((block, order) => {
    const variant = variantOf(block.type) || { conf: [], in: [], out: [] };
    for (const port of variant.out) {
      ports.push({ port: `${block.id}.Out.${port.name}`, value: valueOf(block, port, order) });
    }
    return { name: block.id, class: block.type,
      conf: variant.conf.map((item) => ({ name: item.name, value: (block.conf || {})[item.name] === undefined ?
        item.default : block.conf[item.name] })),
      inputs: variant.in.map((item) => ({ port: item.name, from: (scheme.links.find((link) =>
        link.to === `${block.id}.In.${item.name}`) || { from: '' }).from })) };
  });
  return { ready: true, time, ports, blocks };
}

// NOTE: What GET /api/desk/terminals/{id}/spectra?at= answers for the bench with Minimax.
// NOTE: What synapse.ParseScheme answers (POST /api/synapse/parse) for the files of the scenes: the JSON, blocks the
// catalog knows and links between blocks of the file. The server checks much more (types, ports, configurations).
function parseScheme(text) {
  let scheme = null;
  try {
    scheme = JSON.parse(text);
  } catch (error) {
    return { scheme: null, problems: [{ place: 'line 1, column 1', text: `invalid JSON: ${error.message.replace(/^JSON\.parse: /, '')}` }] };
  }
  if (!scheme || typeof scheme !== 'object' || Array.isArray(scheme)) {
    return { scheme: null, problems: [{ place: 'line 1, column 1', text: 'file holds array, not a scheme' }] };
  }
  const known = new Set(SYNAPSE_BLOCKS.map((block) => `${block.group}.${block.name}`));
  const problems = [];
  const missing = new Map();
  const blocks = scheme.blocks || [];
  for (const block of blocks) {
    if (!known.has(block.block)) {
      missing.set(block.id, block.block);
      problems.push({ place: `block '${block.id}'`, text: `unknown block '${block.block}'` });
    }
  }
  const ids = new Set(blocks.map((block) => block.id));
  const links = [];
  for (const link of scheme.links || []) {
    const ends = [link.from, link.to].map((end) => end.split('.')[0]);
    const gone = ends.find((end) => !ids.has(end));
    const lost = ends.find((end) => missing.has(end));
    if (gone || lost) {
      problems.push({ place: `link '${link.from}' → '${link.to}'`, text: gone ?
        `unknown block '${gone}': the link is dropped` :
        `block '${lost}' (${missing.get(lost)}) is missing: the link is dropped` });
    } else {
      links.push(link);
    }
  }
  return { scheme: { blocks, links }, problems };
}

function spectra(query) {
  const moment = Number(query && query.get('at')) || 0;
  return { epoch: PLOT_EPOCH, time: DESK_TIME, robots: [{ robot: 'bot-5002', program: 'minimax', name: 'Minimax',
    symbol: 'EURUSD', plots: [], spectra: [spectrumAt(moment), windowAt(moment), curveAt(moment)] }] };
}

// NOTE: The lines the robots of an emulator draw on the chart of EURUSD, up to the clock of the desk:
// two averages of MA Cross and, when asked, the filtered price of Minimax and its last Fourier spectrum.
// 'minimax-turns' is Minimax without its band of the noise: its window is a shaded stretch.
function plots(query, programs) {
  const ticks = ticksOf('EURUSD');
  const after = Number(query && query.get('epoch')) === PLOT_EPOCH ? Number(query.get('after')) : 0;
  const smooth = (share) => {
    const time = [];
    const value = [];
    let level = ticks[1];
    for (let index = 0; index < TICK_COUNT && ticks[index * 3] <= DESK_TIME; index++) {
      level += (ticks[index * 3 + 1] - level) * share;
      if (index >= 2 / share && index % 4 === 0 && ticks[index * 3] >= after) {
        time.push(Math.floor(ticks[index * 3]));
        value.push(round(level, 7));
      }
    }
    return { time, value };
  };
  // NOTE: The window of Minimax is its last 512 ticks: an area that ends at each tick, its length in seconds.
  const zone = () => {
    const time = [];
    const value = [];
    for (let index = 0; index < TICK_COUNT && ticks[index * 3] <= DESK_TIME; index++) {
      if (ticks[index * 3] >= after) {
        time.push(Math.floor(ticks[index * 3]));
        value.push(round((ticks[index * 3] - ticks[Math.max(0, index - 511) * 3]) / 1000, 3));
      }
    }
    return { time, value };
  };
  // NOTE: The band of the noise of Minimax: a level over its filtered line and one under it, both breathe.
  const level = (line, side) => ({ time: line.time, value: line.value.map((value, index) =>
    round(value + side * (0.00014 + 0.00005 * Math.sin(index / 37 + side)), 7)) });
  const filtered = smooth(1 / 25);
  const minimax = (band) => ({ robot: 'bot-5002', program: 'minimax', name: 'Minimax', symbol: 'EURUSD', plots: [
    Object.assign({ key: 'line', title: 'Filtered price', pane: '', format: 'price' }, filtered),
    Object.assign({ key: 'zone', title: 'Window', pane: '', format: '', kind: 'area' }, zone()),
    ...(band ? [Object.assign({ key: 'upper', title: 'Upper level', pane: '', format: 'price', fill: 'lower' },
      level(filtered, 1)), Object.assign({ key: 'lower', title: 'Lower level', pane: '', format: 'price' },
      level(filtered, -1))] : [])],
  spectra: [spectrumAt(DESK_TIME), windowAt(DESK_TIME), curveAt(DESK_TIME)] });
  const all = { 'ma-cross': { robot: 'bot-5001', program: 'ma-cross', name: 'MA Cross', symbol: 'EURUSD', plots: [
    Object.assign({ key: 'fast', title: 'Fast average 12', pane: '', format: 'price' }, smooth(1 / 60)),
    Object.assign({ key: 'slow', title: 'Slow average 48', pane: '', format: 'price' }, smooth(1 / 240))] },
  minimax: minimax(true), 'minimax-turns': minimax(false),
  'spectra-apart': { robot: 'bot-5006', program: 'scheme:spectra-apart', name: 'spectra-apart', symbol: 'EURUSD',
    plots: [], spectra: schemeSpectra() },
  'waves-pane': { robot: 'bot-5007', program: 'scheme:waves-pane', name: 'waves-pane', symbol: 'EURUSD',
    plots: [], spectra: wavesSpectra() },
  'fourier-filter': { robot: 'bot-5007', program: 'scheme:fourier-filter', name: 'fourier-filter', symbol: 'EURUSD',
    plots: [overlayMark(after)], spectra: overlaySpectra() },
  'wavelet-filter': { robot: 'bot-5007', program: 'scheme:wavelet-filter', name: 'wavelet-filter', symbol: 'EURUSD',
    plots: [overlayMark(after, 'history · 1m', 60)], spectra: waveletSpectra() } };
  return { epoch: PLOT_EPOCH, time: DESK_TIME, robots: (programs || ['ma-cross']).map((name) => all[name]) };
}

const ABOUT = { version: '0.2.0', revision: '3f9c2a71d0be', built: '2026-11-28T23:40:12Z', modified: false,
  go: 'go1.27.4', system: 'linux/amd64', modules: [
    ['github.com/BurntSushi/toml', 'v1.4.0'], ['github.com/andybalholm/brotli', 'v1.2.2'],
    ['github.com/bodgit/plumbing', 'v1.3.0'], ['github.com/bodgit/sevenzip', 'v1.6.5'],
    ['github.com/bodgit/windows', 'v1.0.1'], ['github.com/ferrobit/go-series', 'v0.1.0', true],
    ['github.com/ferrobit/go-setjmp', 'v0.2.0', true], ['github.com/hashicorp/golang-lru/v2', 'v2.0.7'],
    ['github.com/klauspost/compress', 'v1.19.0'], ['github.com/pierrec/lz4/v4', 'v4.1.34'],
    ['github.com/spf13/afero', 'v1.15.0'], ['github.com/stangelandcl/ppmd', 'v0.1.1'],
    ['github.com/ulikunitz/xz', 'v0.5.15'], ['go4.org', 'v0.0.0-20260112195520-a5071408f32f'],
    ['golang.org/x/text', 'v0.40.0']].map(([path, version, local]) => ({ path, version, local: !!local })) };

// NOTE: The catalog is what blocks.NewRegistry of pkg/synapse/blocks describes (GET /api/synapse/blocks).
const SYNAPSE_BLOCKS = [
  {
    group: 'market',
    name: 'Bid',
    description: 'The bid of the tick of the run as a point: its time and price.',
    variants: [{ type: 'market.Bid', conf: [], in: [], out: [{ name: 'Bid', type: 'quote.Point', kind: 'struct' }] }],
  },
  {
    group: 'market',
    name: 'Ask',
    description: 'The ask of the tick of the run as a point: its time and price.',
    variants: [{ type: 'market.Ask', conf: [], in: [], out: [{ name: 'Ask', type: 'quote.Point', kind: 'struct' }] }],
  },
  {
    group: 'market',
    name: 'Tick',
    description: 'The tick of the run: its time, bid and ask.',
    variants: [{ type: 'market.Tick', conf: [], in: [], out: [{ name: 'Tick', type: 'quote.Tick', kind: 'struct' }] }],
  },
  {
    group: 'series',
    name: 'Bars',
    description: 'The closes of the bars of a timeframe: a point at the start of a bar when the next one begins.',
    variants: [
      {
        type: 'series.Bars',
        conf: [
          {
            name: 'Timeframe',
            type: 'series.Timeframe',
            kind: 'int',
            default: 'chart',
            factory: 'chart',
            choices: ['chart', 'm1', 'm5', 'm15', 'm30', 'h1', 'h4', 'd1'],
          },
          { name: 'Capacity', type: 'int', kind: 'int', default: 1024, factory: 1024, min: 1 },
        ],
        in: [{ name: 'In', type: '*quote.Point', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'series',
    name: 'History',
    description: 'The points of the last Span of time; the memory grows when they do not fit (Span 0: the last ' +
      'Capacity points).',
    variants: [
      {
        type: 'series.History[quote.Point]',
        conf: [
          { name: 'Span', type: 'quote.Period', kind: 'struct', default: '10m', factory: '10m' },
          {
            name: 'Capacity',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 1048576,
          },
          {
            name: 'Limit',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 16777216,
          },
        ],
        in: [{ name: 'In', type: '*quote.Point', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'series.History[quote.Tick]',
        conf: [
          { name: 'Span', type: 'quote.Period', kind: 'struct', default: '10m', factory: '10m' },
          {
            name: 'Capacity',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 1048576,
          },
          {
            name: 'Limit',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 16777216,
          },
        ],
        in: [{ name: 'In', type: '*quote.Tick', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Tick]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'average',
    name: 'SMA',
    description: 'The simple moving average of the last Period points of a series.',
    variants: [
      {
        type: 'average.SMA',
        conf: [{ name: 'Period', type: 'int', kind: 'int', default: 12, factory: 12, min: 1, max: 65536 }],
        in: [{ name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Fourier',
    description: 'The spectrum of a series less its trend: amplitudes and phases of the harmonics of the window or ' +
      'of periods on a log scale.',
    variants: [
      {
        type: 'transform.Fourier',
        conf: [
          { name: 'Waves', type: 'int', kind: 'int', default: 64, factory: 64, min: 1, max: 1024 },
          {
            name: 'Grid',
            type: 'transform.Grid',
            kind: 'int',
            default: 'window',
            factory: 'window',
            choices: ['log', 'window'],
          },
          { name: 'PeriodMin', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' },
          { name: 'PeriodMax', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' },
          {
            name: 'Trend',
            type: 'transform.Trend',
            kind: 'int',
            default: 'ends',
            factory: 'ends',
            choices: ['mean', 'ends', 'fit'],
          },
        ],
        in: [{ name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[synapse.Wave]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Wavelet',
    description: 'The running spectrum of a series: fading wavelets that remember Cycles periods of the past.',
    variants: [
      {
        type: 'transform.Wavelet',
        conf: [
          {
            name: 'Waves',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 1,
            max: 1024,
          },
          { name: 'PeriodMin', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' },
          { name: 'PeriodMax', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' },
          { name: 'Cycles', type: 'quote.Double', kind: 'float64', default: 4, factory: 4, min: 0.5, max: 64 },
          {
            name: 'Trend',
            type: 'transform.Trend',
            kind: 'int',
            default: 'fit',
            factory: 'fit',
            choices: ['mean', 'fit'],
          },
        ],
        in: [{ name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[synapse.Wave]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Filter',
    description: 'Keeps the waves of a pass band (low, high, band pass or stop) without a shift of phase; the period ' +
      'may be linked.',
    variants: [
      {
        type: 'transform.Filter',
        conf: [
          {
            name: 'Pass',
            type: 'transform.Pass',
            kind: 'int',
            default: 'lowpass',
            factory: 'lowpass',
            choices: ['lowpass', 'highpass', 'bandpass', 'bandstop'],
          },
          { name: 'Period', type: 'quote.Period', kind: 'struct', default: '1m', factory: '1m' },
          { name: 'Upper', type: 'quote.Period', kind: 'struct', default: '5m', factory: '5m' },
          { name: 'Order', type: 'int', kind: 'int', default: 2, factory: 2, min: 0, max: 16 },
        ],
        in: [
          { name: 'In', type: '*synapse.Array[synapse.Wave]', kind: 'ptr' },
          { name: 'Period', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[synapse.Wave]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Restore',
    description: 'The price built back from waves: over the window (Fourier) or point by point (Wavelet), filtered ' +
      'waves Lag seconds back.',
    variants: [
      {
        type: 'transform.Restore',
        conf: [
          {
            name: 'Points',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 4096,
          },
          {
            name: 'Trend',
            type: 'transform.Trend',
            kind: 'int',
            default: 'ends',
            factory: 'ends',
            choices: ['mean', 'ends', 'fit'],
          },
          { name: 'Line', type: 'bool', kind: 'bool', default: true, factory: true },
          { name: 'Lag', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' },
        ],
        in: [
          { name: 'Waves', type: '*synapse.Array[synapse.Wave]', kind: 'ptr' },
          { name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Hann',
    description: 'The harmonics of Fourier weighed by the Hann window: a smoother spectrum for the chart and Dip, ' +
      'not for Restore.',
    variants: [
      {
        type: 'transform.Hann',
        conf: [],
        in: [{ name: 'In', type: '*synapse.Array[synapse.Wave]', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[synapse.Wave]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Dip',
    description: 'The period of the first dip of the spectrum from the long waves, in seconds (NaN while there is ' +
      'none).',
    variants: [
      {
        type: 'transform.Dip',
        conf: [{ name: 'Depth', type: 'quote.Double', kind: 'float64', default: 0, factory: 0, min: 0, max: 60 }],
        in: [{ name: 'In', type: '*synapse.Array[synapse.Wave]', kind: 'ptr' }],
        out: [{ name: 'Period', type: 'quote.Double', kind: 'float64' }],
      },
    ],
  },
  {
    group: 'transform',
    name: 'Peak',
    description: 'The largest and the smallest price of the last span of a series, its rise over and fall under its mean: the level of the noise.',
    variants: [
      {
        type: 'transform.Peak',
        conf: [{ name: 'Span', type: 'synapse.AutoPeriod', kind: 'struct', default: 'auto', factory: 'auto' }],
        in: [{ name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' }],
        out: [
          { name: 'Max', type: 'quote.Double', kind: 'float64' },
          { name: 'Min', type: 'quote.Double', kind: 'float64' },
          { name: 'Mean', type: 'quote.Double', kind: 'float64' },
          { name: 'Rise', type: 'quote.Double', kind: 'float64' },
          { name: 'Fall', type: 'quote.Double', kind: 'float64' },
          { name: 'Level', type: 'quote.Double', kind: 'float64' },
        ],
      },
    ],
  },
  {
    group: 'logic',
    name: 'Cross',
    description: 'The cross of the fast line over the slow one: 1 up, -1 down, 0 between the crosses.',
    variants: [
      {
        type: 'logic.Cross',
        conf: [],
        in: [
          { name: 'Fast', type: '*quote.Double', kind: 'ptr' },
          { name: 'Slow', type: '*quote.Double', kind: 'ptr' },
        ],
        out: [{ name: 'Signal', type: 'quote.Int', kind: 'int32' }],
      },
    ],
  },
  {
    group: 'cycles',
    name: 'Samples',
    description: 'Minimax as it is: the window of samples of the bid, by ticks or by bars, filled from the history.',
    variants: [
      {
        type: 'cycles.Samples',
        conf: [
          { name: 'Ticks', type: 'int', kind: 'int', default: 1, factory: 1, min: 0, max: 1048576 },
          {
            name: 'Clock',
            type: 'cycles.Clock',
            kind: 'int',
            default: 'clock',
            factory: 'clock',
            choices: ['clock', 'number'],
          },
          { name: 'Length', type: 'quote.Period', kind: 'struct', default: '10m', factory: '10m' },
          { name: 'Samples', type: 'int', kind: 'int', default: 4096, factory: 4096, min: 32, max: 65536 },
          { name: 'Least', type: 'quote.Double', kind: 'float64', default: 100, factory: 100, min: 1, max: 100 },
          { name: 'History', type: 'int', kind: 'int', default: 100000, factory: 100000, min: 0, max: 1048576 },
        ],
        in: [{ name: 'Tick', type: '*quote.Tick', kind: 'ptr' }],
        out: [{ name: 'Window', type: 'cycles.Window', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'cycles',
    name: 'Dip',
    description: 'Minimax as it is: the first dip of the averaged spectrum of the window as the period of the filter.',
    variants: [
      {
        type: 'cycles.Dip',
        conf: [
          {
            name: 'Method',
            type: 'cycles.Method',
            kind: 'int',
            default: 'fourier',
            factory: 'fourier',
            choices: ['fourier', 'wavelets'],
          },
          { name: 'Waves', type: 'int', kind: 'int', default: 64, factory: 64, min: 2 },
          { name: 'Cycles', type: 'quote.Double', kind: 'float64', default: 4, factory: 4, min: 0.5, max: 64 },
          { name: 'Memory', type: 'quote.Double', kind: 'float64', default: 2, factory: 2, min: 0, max: 1000 },
          { name: 'Refit', type: 'int', kind: 'int', default: 16, factory: 16, min: 1 },
          { name: 'Depth', type: 'quote.Double', kind: 'float64', default: 0, factory: 0, min: 0, max: 60 },
          { name: 'Change', type: 'quote.Double', kind: 'float64', default: 20, factory: 20, min: 0, max: 100 },
          { name: 'Period', type: 'quote.Double', kind: 'float64', default: 0, factory: 0, min: 0 },
        ],
        in: [{ name: 'Window', type: '*cycles.Window', kind: 'ptr' }],
        out: [
          { name: 'Period', type: 'quote.Double', kind: 'float64' },
          { name: 'Spectrum', type: 'cycles.Spectrum', kind: 'struct' },
        ],
      },
    ],
  },
  {
    group: 'cycles',
    name: 'Lowpass',
    description: 'Minimax as it is: a causal low-pass filter of the samples (Bessel, Butterworth or Chebyshev) at ' +
      'the period.',
    variants: [
      {
        type: 'cycles.Lowpass',
        conf: [
          {
            name: 'Family',
            type: 'cycles.Family',
            kind: 'int',
            default: 'bessel',
            factory: 'bessel',
            choices: ['bessel', 'butterworth', 'chebyshev', 'none'],
          },
          { name: 'Order', type: 'int', kind: 'int', default: 2, factory: 2, min: 1, max: 8 },
          { name: 'Glide', type: 'quote.Double', kind: 'float64', default: 2, factory: 2, min: 0, max: 100 },
        ],
        in: [
          { name: 'Window', type: '*cycles.Window', kind: 'ptr' },
          { name: 'Period', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [
          { name: 'Line', type: 'cycles.Line', kind: 'struct' },
          { name: 'Price', type: 'quote.Double', kind: 'float64' },
        ],
      },
    ],
  },
  {
    group: 'cycles',
    name: 'Noise',
    description: 'Minimax as it is: the band of the noise around the line, from the window less its long waves.',
    variants: [
      {
        type: 'cycles.Noise',
        conf: [
          { name: 'Band', type: 'quote.Double', kind: 'float64', default: 1.2, factory: 1.2, min: 0, max: 100 },
          { name: 'Restore', type: 'bool', kind: 'bool', default: true, factory: true },
        ],
        in: [
          { name: 'Window', type: '*cycles.Window', kind: 'ptr' },
          { name: 'Spectrum', type: '*cycles.Spectrum', kind: 'ptr' },
          { name: 'Line', type: '*cycles.Line', kind: 'ptr' },
        ],
        out: [{ name: 'Band', type: 'cycles.Band', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'trade',
    name: 'Trade',
    description: 'Holds one position by the signal: opens it on its side, closes the other side; stop loss and take ' +
      'profit in points.',
    variants: [
      {
        type: 'trade.Trade',
        conf: [
          { name: 'Lots', type: 'quote.Double', kind: 'float64', default: 0.1, factory: 0.1, min: 0.01 },
          { name: 'Stop', type: 'quote.Double', kind: 'float64', default: 350, factory: 350, min: 0 },
          { name: 'Take', type: 'quote.Double', kind: 'float64', default: 700, factory: 700, min: 0 },
        ],
        in: [{ name: 'Signal', type: '*quote.Int', kind: 'ptr' }, { name: 'Tick', type: '*quote.Tick', kind: 'ptr' }],
        out: [{ name: 'Position', type: 'trade.Position', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'trade',
    name: 'Trail',
    description: 'Moves the stop loss of the position after the price, Trail points behind it.',
    variants: [
      {
        type: 'trade.Trail',
        conf: [{ name: 'Trail', type: 'quote.Double', kind: 'float64', default: 200, factory: 200, min: 0 }],
        in: [
          { name: 'Position', type: '*trade.Position', kind: 'ptr' },
          { name: 'Tick', type: '*quote.Tick', kind: 'ptr' },
        ],
        out: [],
      },
    ],
  },
  {
    group: 'trade',
    name: 'Swing',
    description: 'Trades the band of the noise around the line by a Schmitt trigger, with stops and targets by the ' +
      'noise.',
    variants: [
      {
        type: 'trade.Swing',
        conf: [
          {
            name: 'Entry',
            type: 'trade.Entry',
            kind: 'int',
            default: 'breakout',
            factory: 'breakout',
            choices: ['breakout', 'return'],
          },
          { name: 'Lots', type: 'quote.Double', kind: 'float64', default: 1, factory: 1, min: 0.01 },
          {
            name: 'Stops',
            type: 'trade.Exit',
            kind: 'int',
            default: 'trailing',
            factory: 'trailing',
            choices: ['none', 'fixed', 'trailing'],
          },
          { name: 'Guard', type: 'quote.Double', kind: 'float64', default: 0.5, factory: 0.5, min: 0, max: 100 },
          { name: 'Stop', type: 'quote.Double', kind: 'float64', default: 300, factory: 300, min: 0 },
          {
            name: 'Takes',
            type: 'trade.Exit',
            kind: 'int',
            default: 'trailing',
            factory: 'trailing',
            choices: ['none', 'fixed', 'trailing'],
          },
          { name: 'Take', type: 'quote.Double', kind: 'float64', default: 2, factory: 2, min: 0, max: 100 },
          { name: 'Back', type: 'quote.Double', kind: 'float64', default: 0.25, factory: 0.25, min: 0, max: 100 },
          {
            name: 'Again',
            type: 'trade.Again',
            kind: 'int',
            default: 'inside',
            factory: 'inside',
            choices: ['inside', 'opposite', 'now'],
          },
        ],
        in: [
          { name: 'Tick', type: '*quote.Tick', kind: 'ptr' },
          { name: 'Line', type: '*cycles.Line', kind: 'ptr' },
          { name: 'Band', type: '*cycles.Band', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Position', type: 'trade.Position', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Const',
    description: 'A number of the configuration.',
    variants: [
      {
        type: 'math.Const',
        conf: [{ name: 'Value', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Add',
    description: 'A + B of numbers, or of series point by point.',
    variants: [
      {
        type: 'math.Add[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Add[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Add[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Sub',
    description: 'A - B of numbers, or of series point by point.',
    variants: [
      {
        type: 'math.Sub[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Sub[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Sub[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Mul',
    description: 'A * B of numbers, or of series point by point.',
    variants: [
      {
        type: 'math.Mul[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Mul[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Mul[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Div',
    description: 'A / B of numbers, or of series point by point; a division by zero gives infinity or NaN.',
    variants: [
      {
        type: 'math.Div[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Div[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Div[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Mod',
    description: 'The remainder of A / B with the sign of A.',
    variants: [
      {
        type: 'math.Mod[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Mod[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Mod[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 1, factory: 1 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Pow',
    description: 'A to the power of B.',
    variants: [
      {
        type: 'math.Pow[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 2, factory: 2 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Pow[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 2, factory: 2 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Pow[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 2, factory: 2 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Min',
    description: 'The smaller one of A and B.',
    variants: [
      {
        type: 'math.Min[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Min[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Min[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Max',
    description: 'The larger one of A and B.',
    variants: [
      {
        type: 'math.Max[synapse.Array[quote.Point],quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Max[quote.Double,quote.Double]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*quote.Double', kind: 'ptr' },
          { name: 'B', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
      {
        type: 'math.Max[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
        conf: [{ name: 'B', type: 'quote.Double', kind: 'float64', default: 0, factory: 0 }],
        in: [
          { name: 'A', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'B', type: '*synapse.Array[quote.Point]', kind: 'ptr', optional: true },
        ],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'math',
    name: 'Function',
    description: 'A function of In: sign, root, logarithms, exponent, rounding, sine and the like.',
    variants: [
      {
        type: 'math.Function[synapse.Array[quote.Point]]',
        conf: [
          {
            name: 'Function',
            type: 'math.Formula',
            kind: 'int',
            default: 'abs',
            factory: 'abs',
            choices: [
              'neg',
              'abs',
              'sign',
              'sqrt',
              'ln',
              'log',
              'exp',
              'floor',
              'ceil',
              'round',
              'trunc',
              'sin',
              'cos',
              'tan',
              'asin',
              'acos',
              'atan',
            ],
          },
        ],
        in: [{ name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'synapse.Array[quote.Point]', kind: 'struct' }],
      },
      {
        type: 'math.Function[quote.Double]',
        conf: [
          {
            name: 'Function',
            type: 'math.Formula',
            kind: 'int',
            default: 'abs',
            factory: 'abs',
            choices: [
              'neg',
              'abs',
              'sign',
              'sqrt',
              'ln',
              'log',
              'exp',
              'floor',
              'ceil',
              'round',
              'trunc',
              'sin',
              'cos',
              'tan',
              'asin',
              'acos',
              'atan',
            ],
          },
        ],
        in: [{ name: 'In', type: '*quote.Double', kind: 'ptr' }],
        out: [{ name: 'Out', type: 'quote.Double', kind: 'float64' }],
      },
    ],
  },
  {
    group: 'chart',
    name: 'Pane',
    description: 'A pane under the prices: Line, Curve and Spectrum linked to it draw in it together.',
    variants: [
      {
        type: 'chart.Pane',
        conf: [{ name: 'Title', type: 'string', kind: 'string', default: '', factory: '' }],
        in: [],
        out: [{ name: 'Pane', type: 'synapse.Pane', kind: 'struct' }],
      },
    ],
  },
  {
    group: 'chart',
    name: 'Line',
    description: 'Draws a number as a line over the prices or in the linked pane.',
    variants: [
      {
        type: 'chart.Line',
        conf: [
          { name: 'Title', type: 'string', kind: 'string', default: '', factory: '' },
          { name: 'Shown', type: 'bool', kind: 'bool', default: true, factory: true },
        ],
        in: [
          { name: 'In', type: '*quote.Double', kind: 'ptr' },
          { name: 'Pane', type: '*synapse.Pane', kind: 'ptr', optional: true },
        ],
        out: [],
      },
    ],
  },
  {
    group: 'chart',
    name: 'Curve',
    description: 'Draws a series as a whole line of the moment, over the prices or in the linked pane.',
    variants: [
      {
        type: 'chart.Curve',
        conf: [
          { name: 'Title', type: 'string', kind: 'string', default: '', factory: '' },
          {
            name: 'Points',
            type: 'synapse.AutoCount',
            kind: 'int',
            default: 'auto',
            factory: 'auto',
            min: 2,
            max: 4096,
          },
          { name: 'Shown', type: 'bool', kind: 'bool', default: true, factory: true },
        ],
        in: [
          { name: 'In', type: '*synapse.Array[quote.Point]', kind: 'ptr' },
          { name: 'Pane', type: '*synapse.Pane', kind: 'ptr', optional: true },
        ],
        out: [],
      },
    ],
  },
  {
    group: 'chart',
    name: 'Spectrum',
    description: 'Draws the amplitudes of waves in a pane by their periods and marks the linked period.',
    variants: [
      {
        type: 'chart.Spectrum',
        conf: [
          { name: 'Title', type: 'string', kind: 'string', default: '', factory: '' },
          { name: 'Shown', type: 'bool', kind: 'bool', default: true, factory: true },
        ],
        in: [
          { name: 'In', type: '*synapse.Array[synapse.Wave]', kind: 'ptr' },
          { name: 'Pane', type: '*synapse.Pane', kind: 'ptr', optional: true },
          { name: 'Period', type: '*quote.Double', kind: 'ptr', optional: true },
        ],
        out: [],
      },
    ],
  },
];

const SYNAPSE_SCHEMES = [
  { name: 'Minimax', modified: Date.UTC(2026, 10, 30, 21, 40), blocks: 8 },
  { name: 'Spectrum lab', modified: Date.UTC(2026, 10, 29, 18, 5), blocks: 3 },
  { name: 'Waves lab', modified: Date.UTC(2026, 11, 1, 11, 20), blocks: 12 },
];

// NOTE: The small parts of Minimax: the history of the bid over its span, its spectrum on the harmonics of the window,
// the first dip of the spectrum weighed by Hann as the period of the low-pass filter, the long waves restored to a
// smooth price over the prices, the rest (the noise) and the spectrum with the dip in the pane "Waves".
const SYNAPSE_WAVES = {
  blocks: [
    { id: 'bid1', block: 'market.Bid', type: 'market.Bid', conf: {}, x: 0, y: 215 },
    { id: 'history1', block: 'series.History', type: 'series.History[quote.Point]',
      conf: { Span: '10m', Capacity: 1024, Limit: 1048576 }, x: 284, y: 215 },
    { id: 'fourier1', block: 'transform.Fourier', type: 'transform.Fourier',
      conf: { Waves: 64, Grid: 'window', PeriodMin: '1s', PeriodMax: '10m', Trend: 'ends' }, x: 568, y: 137 },
    { id: 'hann1', block: 'transform.Hann', type: 'transform.Hann', conf: {}, x: 852, y: 92 },
    { id: 'dip1', block: 'transform.Dip', type: 'transform.Dip', conf: { Depth: 0 }, x: 1136, y: 98 },
    { id: 'filter1', block: 'transform.Filter', type: 'transform.Filter',
      conf: { Pass: 'lowpass', Period: '1m', Upper: '5m', Order: 2 }, x: 1420, y: 180 },
    { id: 'restore1', block: 'transform.Restore', type: 'transform.Restore',
      conf: { Points: 512, Trend: 'ends', Line: true }, x: 1704, y: 205 },
    { id: 'sub1', block: 'math.Sub', type: 'math.Sub[synapse.Array[quote.Point],synapse.Array[quote.Point]]',
      conf: { B: 0 }, x: 1988, y: 264 },
    { id: 'pane1', block: 'chart.Pane', type: 'chart.Pane', conf: { Title: 'Waves' }, x: 1136, y: 0 },
    { id: 'spectrum1', block: 'chart.Spectrum', type: 'chart.Spectrum',
      conf: { Title: 'Amplitude', Scale: 'decibel', Floor: -60 }, x: 1420, y: 24 },
    { id: 'noise1', block: 'chart.Curve', type: 'chart.Curve', conf: { Title: 'Noise', Points: 512 }, x: 2272, y: 161 },
    { id: 'smooth1', block: 'chart.Curve', type: 'chart.Curve', conf: { Title: 'Smooth price', Points: 512 },
      x: 1988, y: 130 },
  ],
  links: [
    { from: 'bid1.Out.Bid', to: 'history1.In.In' },
    { from: 'history1.Out.Out', to: 'fourier1.In.In' },
    { from: 'fourier1.Out.Out', to: 'hann1.In.In' },
    { from: 'hann1.Out.Out', to: 'dip1.In.In' },
    { from: 'fourier1.Out.Out', to: 'filter1.In.In' },
    { from: 'dip1.Out.Period', to: 'filter1.In.Period' },
    { from: 'filter1.Out.Out', to: 'restore1.In.Waves' },
    { from: 'history1.Out.Out', to: 'restore1.In.In' },
    { from: 'history1.Out.Out', to: 'sub1.In.A' },
    { from: 'restore1.Out.Out', to: 'sub1.In.B' },
    { from: 'restore1.Out.Out', to: 'smooth1.In.In' },
    { from: 'sub1.Out.Out', to: 'noise1.In.In' },
    { from: 'pane1.Out.Pane', to: 'noise1.In.Pane' },
    { from: 'hann1.Out.Out', to: 'spectrum1.In.In' },
    { from: 'pane1.Out.Pane', to: 'spectrum1.In.Pane' },
    { from: 'dip1.Out.Period', to: 'spectrum1.In.Period' },
  ],
};

const SYNAPSE_MINIMAX = {
  blocks: [
    { id: 'bid1', block: 'market.Bid', type: 'market.Bid', conf: {}, x: 40, y: 40 },
    { id: 'ask1', block: 'market.Ask', type: 'market.Ask', conf: {}, x: 40, y: 170 },
    { id: 'tick1', block: 'market.Tick', type: 'market.Tick', conf: {}, x: 40, y: 300 },
    { id: 'history1', block: 'series.History', type: 'series.History[quote.Point]',
      conf: { Span: '10m', Capacity: 1024, Limit: 1048576 }, x: 300, y: 40 },
    { id: 'history2', block: 'series.History', type: 'series.History[quote.Point]',
      conf: { Span: '10m', Capacity: 1024, Limit: 1048576 }, x: 300, y: 190 },
    { id: 'fourier1', block: 'transform.Fourier', type: 'transform.Fourier',
      conf: { Waves: 64, Grid: 'window', PeriodMin: '1s', PeriodMax: '10m', Trend: 'ends' }, x: 560, y: 0 },
    { id: 'wavelet1', block: 'transform.Wavelet', type: 'transform.Wavelet',
      conf: { Waves: 64, PeriodMin: '1s', PeriodMax: '10m', Cycles: 4, Trend: 'fit' }, x: 560, y: 150 },
    { id: 'spectrum1', block: 'chart.Spectrum', type: 'chart.Spectrum', conf: { Scale: 'decibel', Floor: -60 },
      x: 820, y: 0 },
  ],
  links: [
    { from: 'bid1.Out.Bid', to: 'history1.In.In' },
    { from: 'ask1.Out.Ask', to: 'history2.In.In' },
    { from: 'history1.Out.Out', to: 'fourier1.In.In' },
    { from: 'history1.Out.Out', to: 'wavelet1.In.In' },
    { from: 'fourier1.Out.Out', to: 'spectrum1.In.In' },
  ],
};

// NOTE: The standard schemes come with the program (pkg/synapse/standard): MA Cross as blocks.
const SYNAPSE_STANDARD = [{ name: 'MA Cross', key: 'ma-cross', robot: 'ma-cross',
  description: 'MA Cross robot built of blocks: bars of the bid, two simple moving averages, their cross, a trade ' +
    'with a stop loss and a take profit and a trailing stop.', blocks: 10 },
{ name: 'Minimax', key: 'minimax', robot: 'minimax',
  description: 'Minimax robot built of blocks: the window of samples, the first dip of its spectrum, the low-pass ' +
    'filter at that period, the band of the noise around the filtered line and the trade of the band with stops by ' +
    'the noise.', blocks: 6 }];

const SYNAPSE_MA_CROSS = {
  blocks: [
    { id: 'bid', block: 'market.Bid', type: 'market.Bid', conf: {}, x: 0, y: 120 },
    { id: 'tick', block: 'market.Tick', type: 'market.Tick', conf: {}, x: 0, y: 380 },
    {
      id: 'bars',
      block: 'series.Bars',
      type: 'series.Bars',
      conf: { Timeframe: 'chart', Capacity: 1024 },
      x: 260,
      y: 120,
    },
    { id: 'fast', block: 'average.SMA', type: 'average.SMA', conf: { Period: 12 }, x: 520, y: 120 },
    { id: 'slow', block: 'average.SMA', type: 'average.SMA', conf: { Period: 48 }, x: 520, y: 232 },
    { id: 'cross', block: 'logic.Cross', type: 'logic.Cross', conf: {}, x: 780, y: 150 },
    {
      id: 'fastline',
      block: 'chart.Line',
      type: 'chart.Line',
      conf: { Title: 'Fast average' },
      x: 780,
      y: 0,
    },
    {
      id: 'slowline',
      block: 'chart.Line',
      type: 'chart.Line',
      conf: { Title: 'Slow average' },
      x: 780,
      y: 270,
    },
    {
      id: 'trade',
      block: 'trade.Trade',
      type: 'trade.Trade',
      conf: { Lots: 0.1, Stop: 350, Take: 700 },
      x: 1040,
      y: 150,
    },
    { id: 'trail', block: 'trade.Trail', type: 'trade.Trail', conf: { Trail: 200 }, x: 1300, y: 250 },
  ],
  links: [
    { from: 'bid.Out.Bid', to: 'bars.In.In' },
    { from: 'bars.Out.Out', to: 'fast.In.In' },
    { from: 'bars.Out.Out', to: 'slow.In.In' },
    { from: 'fast.Out.Out', to: 'cross.In.Fast' },
    { from: 'slow.Out.Out', to: 'cross.In.Slow' },
    { from: 'fast.Out.Out', to: 'fastline.In.In' },
    { from: 'slow.Out.Out', to: 'slowline.In.In' },
    { from: 'cross.Out.Signal', to: 'trade.In.Signal' },
    { from: 'tick.Out.Tick', to: 'trade.In.Tick' },
    { from: 'trade.Out.Position', to: 'trail.In.Position' },
    { from: 'tick.Out.Tick', to: 'trail.In.Tick' },
  ],
};

// NOTE: The standard scheme Minimax: pkg/synapse/standard/schemes/minimax.json.
const SYNAPSE_STANDARD_MINIMAX = {
  blocks: [
    { id: 'tick', block: 'market.Tick', type: 'market.Tick', conf: {}, x: 0, y: 6 },
    {
      id: 'samples',
      block: 'cycles.Samples',
      type: 'cycles.Samples',
      conf: { Ticks: 1, Clock: 'clock', Length: '10m', Samples: 4096, Least: 100, History: 100000 },
      x: 284,
      y: 22,
    },
    {
      id: 'dip',
      block: 'cycles.Dip',
      type: 'cycles.Dip',
      conf: { Method: 'fourier', Waves: 64, Cycles: 4, Memory: 2, Refit: 16, Depth: 0, Change: 20, Period: 0 },
      x: 568,
      y: 65,
    },
    {
      id: 'lowpass',
      block: 'cycles.Lowpass',
      type: 'cycles.Lowpass',
      conf: { Family: 'bessel', Order: 2, Glide: 2 },
      x: 852,
      y: 17,
    },
    { id: 'noise', block: 'cycles.Noise', type: 'cycles.Noise', conf: { Band: 1.2, Restore: true }, x: 1136, y: 72 },
    {
      id: 'swing',
      block: 'trade.Swing',
      type: 'trade.Swing',
      conf: {
        Entry: 'breakout',
        Lots: 1,
        Stops: 'trailing',
        Guard: 0.5,
        Stop: 300,
        Takes: 'trailing',
        Take: 2,
        Back: 0.25,
        Again: 'inside',
      },
      x: 1420,
      y: 0,
    },
  ],
  links: [
    { from: 'tick.Out.Tick', to: 'samples.In.Tick' },
    { from: 'samples.Out.Window', to: 'dip.In.Window' },
    { from: 'samples.Out.Window', to: 'lowpass.In.Window' },
    { from: 'dip.Out.Period', to: 'lowpass.In.Period' },
    { from: 'samples.Out.Window', to: 'noise.In.Window' },
    { from: 'dip.Out.Spectrum', to: 'noise.In.Spectrum' },
    { from: 'lowpass.Out.Line', to: 'noise.In.Line' },
    { from: 'tick.Out.Tick', to: 'swing.In.Tick' },
    { from: 'lowpass.Out.Line', to: 'swing.In.Line' },
    { from: 'noise.Out.Band', to: 'swing.In.Band' },
  ],
};

// NOTE: The schemes of the sample files, as the server reads them.
const SYNAPSE_FOURIER_FILTER = JSON.parse(require('fs').readFileSync(require('path').join(__dirname, '..', '..', '..',
  'docs', 'scheme_samples', 'fourier-filter.msh'), 'utf8'));
const SYNAPSE_WAVELET_FILTER = JSON.parse(require('fs').readFileSync(require('path').join(__dirname, '..', '..', '..',
  'docs', 'scheme_samples', 'wavelet-filter.msh'), 'utf8'));

// NOTE: The test schemes are the files of docs/scheme_samples: pkg/synapse/standard names each after its file
// ("fourier-filter.msh" is "Fourier Filter") and tells it by its blocks and its file.
const SAMPLES_FOLDER = require('path').join(__dirname, '..', '..', '..', 'docs', 'scheme_samples');
const SYNAPSE_TESTS = require('fs').readdirSync(SAMPLES_FOLDER).filter((file) => file.endsWith('.msh')).sort()
  .map((file) => {
    const key = file.slice(0, -'.msh'.length);
    const scheme = JSON.parse(require('fs').readFileSync(require('path').join(SAMPLES_FOLDER, file), 'utf8'));
    const names = [...new Set(scheme.blocks.map((block) => block.block.slice(block.block.lastIndexOf('.') + 1)))];
    const name = key.split(/[-_ ]+/).filter(Boolean).map((word) => word[0].toUpperCase() + word.slice(1)).join(' ');
    return { name, key, robot: '', description: `Blocks: ${names.join(', ')}. File docs/scheme_samples/${file}.`,
      blocks: scheme.blocks.length, group: 'test', scheme };
  });
const SYNAPSE_BUILTIN = SYNAPSE_STANDARD.map((info) => Object.assign({ group: 'standard' }, info))
  .concat(SYNAPSE_TESTS.map(({ scheme, ...info }) => info));

// NOTE: A scheme that draws one pane of two spectra and two curves (the price of its history and the price restored
// from the filtered waves): the layout the sample wavelet-filter had before its restored price went over the prices.
// The scenes of a pane with many elements use it.
const paneBlock = (id, block, conf, x, y, type) => ({ id, block, type: type || block, conf, x, y });
const SYNAPSE_WAVES_PANE = {
  blocks: [
    paneBlock('bid', 'market.Bid', {}, 0, 233),
    paneBlock('history', 'series.History', { Span: '1m', Capacity: 'auto', Limit: 'auto' }, 284, 233,
      'series.History[quote.Point]'),
    paneBlock('wavelet', 'transform.Wavelet', { Waves: 'auto', PeriodMin: '1s', PeriodMax: '10m', Cycles: 8,
      Trend: 'fit' }, 568, 233),
    paneBlock('filter', 'transform.Filter', { Pass: 'lowpass', Period: '1m', Upper: '5m', Order: 2 }, 852, 297),
    paneBlock('restore', 'transform.Restore', { Points: 'auto', Trend: 'fit', Line: true, Lag: 'auto' }, 1136, 446),
    paneBlock('pane', 'chart.Pane', { Title: 'Waves' }, 852, 199),
    paneBlock('price', 'chart.Curve', { Title: 'Price', Points: 'auto', Shown: true }, 1136, 0),
    paneBlock('restored', 'chart.Curve', { Title: 'Restored price', Points: 'auto', Shown: true }, 1420, 332),
    paneBlock('spectrum', 'chart.Spectrum', { Title: 'Wavelet spectrum', Shown: true }, 1136, 134),
    paneBlock('filtered', 'chart.Spectrum', { Title: 'Filtered spectrum', Shown: true }, 1136, 290),
  ],
  links: [['bid.Out.Bid', 'history.In.In'], ['history.Out.Out', 'wavelet.In.In'], ['wavelet.Out.Out', 'filter.In.In'],
    ['filter.Out.Out', 'restore.In.Waves'], ['history.Out.Out', 'restore.In.In'], ['history.Out.Out', 'price.In.In'],
    ['restore.Out.Out', 'restored.In.In'], ['wavelet.Out.Out', 'spectrum.In.In'], ['filter.Out.Out', 'filtered.In.In'],
    ['pane.Out.Pane', 'price.In.Pane'], ['pane.Out.Pane', 'restored.In.Pane'], ['pane.Out.Pane', 'spectrum.In.Pane'],
    ['pane.Out.Pane', 'filtered.In.Pane']].map(([from, to]) => ({ from, to })),
};

const ROUTES = [
  ['GET', /^\/api\/synapse\/blocks$/, () => SYNAPSE_BLOCKS],
  ['PUT', /^\/api\/synapse\/blocks\/[^/]+\/defaults$/, () => SYNAPSE_BLOCKS],
  ['DELETE', /^\/api\/synapse\/blocks\/[^/]+\/defaults$/, () => SYNAPSE_BLOCKS],
  ['GET', /^\/api\/synapse\/schemes$/, () => SYNAPSE_SCHEMES],
  ['GET', /^\/api\/synapse\/schemes\/([^/]+)$/, (match) =>
    ({ Minimax: SYNAPSE_MINIMAX, 'Waves lab': SYNAPSE_WAVES,
      'waves-pane': SYNAPSE_WAVES_PANE, 'fourier-filter': SYNAPSE_FOURIER_FILTER,
      'wavelet-filter': SYNAPSE_WAVELET_FILTER })[decodeURIComponent(match[1])] ||
    { blocks: [], links: [] }],
  ['PUT', /^\/api\/synapse\/schemes\/[^/]+$/, () => ({ blocks: [], links: [] })],
  ['DELETE', /^\/api\/synapse\/schemes\/[^/]+$/, () => ({})],
  ['POST', /^\/api\/synapse\/parse$/, (match, query, body) => parseScheme(body)],
  ['GET', /^\/api\/synapse\/standard$/, () => SYNAPSE_BUILTIN],
  ['GET', /^\/api\/synapse\/standard\/([^/]+)$/, (match) => ({ 'MA Cross': SYNAPSE_MA_CROSS,
    Minimax: SYNAPSE_STANDARD_MINIMAX })[decodeURIComponent(match[1])] ||
    (SYNAPSE_TESTS.find((info) => info.name === decodeURIComponent(match[1])) || {}).scheme ||
    { status: 404, json: { error: `standard.Read failed: unknown scheme '${match[1]}'` } }],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/plots$/, (match, query) => plots(query)],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/spectra$/, () => ({ epoch: PLOT_EPOCH, time: DESK_TIME, robots: [] })],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/robots\/[^/]+\/state$/, () => schemeState()],
  ['POST', /^\/api\/ping$/, () => ({})],
  ['POST', /^\/api\/browser$/, () => ({})],
  ['GET', /^\/api\/about$/, () => ABOUT],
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
  ['GET', /^\/api\/import\/web$/, () => WEB],
  ['GET', /^\/api\/import\/web\/[^/]+\/symbols$/, () => WEB_SYMBOLS],
  ['POST', /^\/api\/import\/web\/[^/]+$/, () => ({ status: 202, json: webStatus('running', 'downloading') })],
  ['GET', /^\/api\/import\/jobs\/\d+$/, () => jobStatus('running')],
  ['POST', /^\/api\/import\/jobs\/\d+\/cancel$/, () => jobStatus('cancelled')],
  ['GET', /^\/api\/settings\/database$/, () => SETTINGS],
  ['GET', /^\/api\/settings\/metatrader$/, () => SETTINGS_METATRADER],
  ['PUT', /^\/api\/settings\/metatrader$/, (match, query, body) =>
    ({ metatrader: Object.assign({}, METATRADER, JSON.parse(body || '{}')), defaults: METATRADER })],
  ['GET', /^\/api\/settings\/log$/, () => SETTINGS_LOG],
  ['PUT', /^\/api\/settings\/log$/, (match, query, body) => {
    const logFile = Object.assign({}, SETTINGS_LOG.logFile, JSON.parse(body || '{}'));
    return { logFile, defaults: SETTINGS_LOG.defaults, active: logFile.enabled ? logFile.path : '' };
  }],
  ['POST', /^\/api\/log$/, () => ({ status: 204 })],
  ['POST', /^\/api\/desk\/import$/, () => ({ found: 2, added: 0, missing: 1, terminals: metatraderTerminals() })],
  ['PUT', /^\/api\/settings\/database$/, () => SETTINGS],
  ['GET', /^\/api\/database\/benchmark$/, () => ({ status: 404, json: { error: 'benchmark does not exist' } })],
  ['POST', /^\/api\/database\/benchmark$/, () => benchmarkStatus('running')],
  ['POST', /^\/api\/database\/benchmark\/cancel$/, () => benchmarkStatus('cancelled')],
  ['GET', /^\/api\/dictionary$/, () => DICTIONARY],
  ['POST', /^\/api\/dictionary\/reload$/, () => DICTIONARY],
  ['GET', /^\/api\/dictionary\/classify$/, (match, query) => classify(query.get('path'))],
  ['GET', /^\/api\/dictionary\/symbols\/([^/]+)$/, (match) => entriesOf(match[1])],
  ['POST', /^\/api\/dictionary\/symbols\/([^/]+)\/update$/, () => ({ added: 12, updated: 3 })],
  ['DELETE', /^\/api\/test\/providers\/[^/]+(\/symbols\/([^/]+))?$/, (match, query) =>
    ({ kept: query.get('files') === 'keep' ? `/home/user/.config/metabox/data/removed/test/dukascopy${match[2] ?
      `/${match[2].toLowerCase()}` : ''}` : '' })],
  ['GET', /^\/api\/desk\/kinds$/, () => DESK_KINDS],
  ['GET', /^\/api\/desk\/robots$/, () => DESK_ROBOTS],
  ['GET', /^\/api\/desk\/terminals$/, () => []],
  ['POST', /^\/api\/desk\/demo$/, () => ({ status: 404, json: { error: '404 page not found' } })],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/symbols\/([^/]+)$/, (match) =>
    symbolInfo('demo', decodeURIComponent(match[1]))],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/symbols\/([^/]+)\/quotes$/, (match, query) =>
    ({ body: readQuotes(decodeURIComponent(match[1]), query), fields: 'time,bid,ask' })],
  ['GET', /^\/api\/desk\/terminals\/[^/]+\/symbols\/([^/]+)\/candles$/, (match, query) =>
    ({ body: readCandles(decodeURIComponent(match[1]), query), fields: 'time,index,open,close,low,high' })],
  ['POST', /^\/api\/desk\/terminals$/, () => ({ status: 201, json: emulator() })],
  ['GET', /^\/api\/desk\/terminals\/[^/]+$/, () => emulator()],
  ['PUT', /^\/api\/desk\/terminals\/[^/]+$/, () => emulator()],
  ['DELETE', /^\/api\/desk\/terminals\/[^/]+$/, () => ({})],
  ['PUT', /^\/api\/desk\/terminals\/[^/]+\/robots\/[^/]+$/, () => emulator()],
  ['POST', /^\/api\/desk\/terminals\/[^/]+\/(start|pause|restart|step)$/, () => emulator()],
  ['PUT', /^\/api\/desk\/terminals\/[^/]+\/breaks$/, () => emulator()],
  ['POST', /^\/api\/desk\/terminals\/[^/]+\/trade$/, () => TRADE_DONE],
  ['POST', /^\/api\/desk\/terminals\/[^/]+\/robots$/, () => ({ status: 201, json: emulator() })],
  ['DELETE', /^\/api\/desk\/terminals\/[^/]+\/robots\/[^/]+$/, () => emulator()],
  ['POST', /^\/api\/desk\/terminals\/[^/]+\/robots\/[^/]+\/(start|stop)$/, () => emulator()],
  ['GET', /^\/api\/([^/]+)\/providers$/, (match) => PROVIDERS[match[1]] || []],
  ['POST', /^\/api\/([^/]+)\/providers$/, () => ({ name: 'created' })],
  ['GET', /^\/api\/[^/]+\/providers\/([^/]+)\/symbols\/([^/]+)$/, (match) =>
    symbolInfo(decodeURIComponent(match[1]), decodeURIComponent(match[2]))],
  ['POST', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/[^/]+\/folder$/, () => ({})],
  ['POST', /^\/api\/[^/]+\/providers\/[^/]+\/symbols$/, () =>
    ({ name: 'EURUSD', count: 125000, format: 'metatrader5-ticks', data: 'ticks' })],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/range$/, (match) =>
    readRange(decodeURIComponent(match[1]))],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/gaps$/, (match, query) =>
    readGaps(decodeURIComponent(match[1]), query)],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/quotes$/, (match, query) =>
    (query.get('step') ? reduceQuotes(decodeURIComponent(match[1]), query) :
      { body: readQuotes(decodeURIComponent(match[1]), query), fields: 'time,bid,ask' })],
  ['GET', /^\/api\/[^/]+\/providers\/[^/]+\/symbols\/([^/]+)\/candles$/, (match, query) =>
    ({ body: readCandles(decodeURIComponent(match[1]), query), fields: 'time,index,open,close,low,high' })],
];

// NOTE: Returns { status, json } or { status, body, fields }, or null when the request must hang
// (the long poll of /api/messages after its messages are delivered). body is the text the page sent.
function respond(method, url, overrides, delivered, body) {
  const key = `${method} ${url.pathname}`;
  for (const [pattern, value] of Object.entries(overrides || {})) {
    if (new RegExp(pattern).test(key)) {
      const result = typeof value === 'function' ? value(url.searchParams, body || '') : value;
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
      const result = handler(match, url.searchParams, body || '');
      return result && (result.status || result.body) ? Object.assign({ status: 200 }, result) :
        { status: 200, json: result };
    }
  }
  return { status: UNKNOWN_STATUS, json: { error: `no mock for ${key}` } };
}

module.exports = { respond, DATABASE_PLAN, databaseJob, SYNAPSE_MA_CROSS, SYNAPSE_STANDARD_MINIMAX, UNKNOWN_STATUS, benchmarkStatus, jobStatus, webStatus, emulator, demoTerminals, metatraderTerminals, metatraderMonitor, metatraderLink, bench, broke, stopped, pair, waiting, schemePanes, plots, SYNAPSE_WAVES_PANE, SYNAPSE_FOURIER_FILTER, SYNAPSE_WAVELET_FILTER, spectra, planFor,
  schemeRobot, schemeState, stateOf, parseScheme,
  MESSAGES, PROVIDERS, PLAN, SETTINGS, DEFAULTS };
