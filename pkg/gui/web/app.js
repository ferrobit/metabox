"use strict";

const PAGE_SIZE = 1000;
const CHART_PAGE_SIZE = 10000;
const MAX_RECORDS = 200000;
const LIVE_REDRAW = 500;
const INITIAL_CANDLES = 200;
const DEFAULT_TIMEFRAME = DEFAULTS.charts.timeframe;
const TICK_FIELDS = ["time", "bid", "ask"];
const CSV_DELIMITERS = [[",", "comma separated"], [";", "semicolon separated"], ["\t", "tab separated"]];
const CSV_COLORS = 6;
const CANDLE_FIELDS = ["time", "index", "open", "close", "low", "high"];
const TICK_STRIDE = TICK_FIELDS.length;
const CANDLE_STRIDE = CANDLE_FIELDS.length;
const EMPTY_SERIES = new Float64Array(0);
const PERIOD_UNITS = new Map([["ns", 1n], ["us", 1000n], ["µs", 1000n], ["μs", 1000n], ["ms", 1000000n],
  ["s", 1000000000n], ["m", 60000000000n], ["h", 3600000000000n], ["d", 86400000000000n], ["w", 604800000000000n]]);
const PERIOD_STEPS = [["w", 604800000000], ["d", 86400000000], ["h", 3600000000], ["m", 60000000], ["s", 1000000]];
const PERIOD_LIMIT = 9223372036854775807n;
const PERIOD_FRACTION = 18;
const PERIOD_PART = /^(\d*)(?:\.(\d*))?[ \t]*(\p{L}*)/u;
const CANDLE_STYLE_KEY = "metabox.candles.style";
const DEFAULT_CANDLE_STYLE = DEFAULTS.charts.candleStyle;
const CANDLE_STYLES = [
  ["gradient", "Gradient"],
  ["classic", "Classic"],
  ["hollow", "Hollow"],
  ["caps", "Wick Caps"],
  ["bars", "OHLC Bars"],
  ["neon", "Neon"],
  ["glass", "Glass"],
  ["capsule", "Capsule"],
  ["outline", "Outline"],
  ["pastel", "Pastel"],
  ["mono", "Monochrome"],
];
const LITTLE_ENDIAN = new Uint8Array(new Float64Array([1]).buffer)[7] === 0x3f;
const LAYOUT_KEY = "metabox.layout.v2";
const THEME_KEY = "metabox.theme.choice";
const OLD_THEME_KEY = "metabox.theme";
const SYSTEM_THEME = "system";
const DEFAULT_THEME_CHOICE = DEFAULTS.appearance.theme;
const DEFAULT_THEME = DEFAULTS.appearance.dark;
const DEFAULT_LIGHT_THEME = DEFAULTS.appearance.light;
const SIDEBAR_WIDTH = 304;
const PANEL_HEIGHT = 232;
const LOG_LIMIT = 500;
const SLOW_REQUEST = 15000;
const SIDE_PREFIX = "side:";
const WATERMARK_COMMANDS = ["view.palette", "view.home", "file.importDisk", "trade.newOrder", "view.sidebar",
  "view.panel"];
const OLD_SIDE_ID = "sidebar";
const BOTTOM_PANELS = [["positions", "Positions"], ["orders", "Orders"], ["history", "History"],
  ["journal", "Journal"], ["output", "Output"]];
const BOTTOM_IDS = BOTTOM_PANELS.map(([id]) => id);
const TAB_ICONS = { home: "home", chart: "graph-line", quotes: "table", robot: "robot", run: "beaker",
  scheme: SCHEME_ICON };
const OFFLINE_ICON = "debug-disconnect";

const ACCENTS = [
  ["None", ""],
  ["Blue", "#3794ff"],
  ["Green", "#2ea043"],
  ["Yellow", "#d29922"],
  ["Orange", "#e8803a"],
  ["Red", "#e5534b"],
  ["Purple", "#a371f7"],
  ["Teal", "#26a69a"],
];

const SIDES = {
  right: { label: "Split Right", direction: "right", position: "right" },
  down: { label: "Split Down", direction: "below", position: "bottom" },
  left: { label: "Split Left", direction: "left", position: "left" },
  up: { label: "Split Up", direction: "above", position: "top" },
};

const ICONS = { split: "split-horizontal", maximize: "chrome-maximize", restore: "chrome-restore",
  more: "ellipsis", close: "close", add: "add", import: "desktop-download", refresh: "refresh",
  chevron: "chevron-right" };

const DATA_KINDS = { ticks: ["pulse", "Ticks"], candles: ["graph", "Candles"] };
const INFO_REQUESTS = 4;
const infoQueue = { waiting: [], active: 0, epoch: 0 };
const compactCount = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 });

const state = {
  kind: "test",
  providers: [],
  infos: new Map(),
  collapsed: new Set(),
  selected: null,
  theme: DEFAULT_THEME,
  themeChoice: DEFAULT_THEME_CHOICE,
  candleStyle: DEFAULT_CANDLE_STYLE,
  logs: [],
};

const views = new Map();
const tabs = new Map();
const editorGroups = new WeakSet();
const byId = (id) => document.getElementById(id);
const systemDark = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;
const themeListeners = new Set();
let dock = null;
let saveTimer = 0;
let layoutFrozen = false;
let centerGroup = null;
let sweeping = false;

function storageGet(key) {
  try {
    return localStorage.getItem(key);
  } catch (error) {
    return null;
  }
}

function storageSet(key, value) {
  try {
    if (value === null) {
      localStorage.removeItem(key);
    } else {
      localStorage.setItem(key, value);
    }
  } catch (error) {
    return;
  }
}

function element(tag, className, text) {
  const result = document.createElement(tag);
  if (className) {
    result.className = className;
  }
  if (text !== undefined) {
    result.textContent = text;
  }
  return result;
}

function setIcon(button, icon) {
  const glyph = element("span", `codicon codicon-${ICONS[icon] || icon}`);
  button.replaceChildren(glyph);
}

function iconButton(icon, title, action) {
  const button = element("button", "icon-button");
  button.type = "button";
  setIcon(button, icon);
  button.title = title;
  button.setAttribute("aria-label", title);
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    action(event);
  });
  return button;
}

// NOTE: A request that hangs logs nothing by itself: after SLOW_REQUEST milliseconds it is named
// in the log, and so is its late answer, so that a stuck server shows up in metabox.log.
async function watchRequest(method, path, request) {
  const started = Date.now();
  const timer = setTimeout(() => log(`${method} ${path}: no answer for ${SLOW_REQUEST / 1000} s`, "error"),
    SLOW_REQUEST);
  try {
    return await request();
  } finally {
    clearTimeout(timer);
    const spent = Date.now() - started;
    if (spent >= SLOW_REQUEST) {
      log(`${method} ${path}: answered after ${(spent / 1000).toFixed(1)} s`);
    }
  }
}

async function api(method, path, body, contentType) {
  if (desk.handles(path)) {
    return desk.request(method, path);
  }
  const options = { method, headers: {} };
  if (body !== undefined) {
    options.body = body;
    options.headers["Content-Type"] = contentType || "application/json";
  }
  const response = await watchRequest(method, path, () => fetch(path, options));
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error || response.statusText);
  }
  return data;
}

function formatTime(micro) {
  const date = new Date(Math.floor(micro / 1000));
  const rest = String(micro % 1000).padStart(3, "0");
  return date.toISOString().replace("T", " ").slice(0, 23) + rest;
}

function formatPrice(value) {
  return value.toFixed(5);
}

function timeframeSeconds(timeframe) {
  const match = /^(mn|[smhdw])(\d+)$/i.exec(timeframe || "");
  const units = { s: 1, m: 60, h: 3600, d: 86400, w: 604800, mn: 2592000 };
  return match ? units[match[1].toLowerCase()] * Number(match[2]) : 60;
}

function formatSeconds(seconds, timeframe) {
  const text = new Date(seconds * 1000).toISOString().replace("T", " ");
  if (/^(d|w|mn)/.test(timeframe || "")) {
    return text.slice(0, 10);
  }
  return timeframe && timeframe.startsWith("s") ? text.slice(0, 19) : text.slice(0, 16);
}

// NOTE: A period typed by the user in microseconds, NaN when the text is not one: "1w2d", "1h30m", "1.5d", "90s",
// "250ms", spaces between the parts ("1d 12h"). Units: ns, us (µs), ms, s, m, h, d (24 hours), w (7 days); no
// months, their days differ. It reads a text to the nanosecond as ParsePeriod of pkg/market/quote does in Go: every
// field of a period (a scheme, a setting) reads its text here and writes it back by formatPeriodText.
function parsePeriod(text) {
  let rest = String(text ?? "").trim();
  const negative = rest.startsWith("-");
  if (negative || rest.startsWith("+")) {
    rest = rest.slice(1);
  }
  if (rest === "0") {
    return 0;
  } else if (rest === "") {
    return NaN;
  }
  let total = 0n;
  while (rest !== "") {
    const [token, whole, fraction = "", name] = PERIOD_PART.exec(rest);
    const unit = PERIOD_UNITS.get(name);
    if ((whole === "" && fraction === "") || !unit) {
      return NaN;
    }
    const digits = fraction.slice(0, PERIOD_FRACTION);
    total += BigInt(whole || "0") * unit + (digits ? BigInt(digits) * unit / 10n ** BigInt(digits.length) : 0n);
    if (total > PERIOD_LIMIT) {
      return NaN;
    }
    rest = rest.slice(token.length).replace(/^[ \t]+/, "");
  }
  return negative && total > 0n ? NaN : Number(total / 1000n);
}

// NOTE: A period in microseconds as a configuration writes it, the largest units first and no unit that is zero:
// 1w2d, 1h30m, 1h5s, 1m0.5s; below a second 250ms, 1.5ms, 7µs. MarshalText of Period in Go writes the same.
function formatPeriodText(micro) {
  let rest = Math.max(0, Math.floor(micro));
  if (rest === 0) {
    return "0s";
  } else if (rest < 1000) {
    return `${rest}µs`;
  } else if (rest < 1000000) {
    return `${(rest / 1000).toFixed(3).replace(/\.?0+$/, "")}ms`;
  }
  let result = "";
  for (const [name, size] of PERIOD_STEPS.slice(0, -1)) {
    if (rest >= size) {
      result += `${Math.floor(rest / size)}${name}`;
      rest %= size;
    }
  }
  if (rest > 0) {
    const fraction = String(rest % 1000000).padStart(6, "0").replace(/0+$/, "");
    result += `${Math.floor(rest / 1000000)}${fraction ? `.${fraction}` : ""}s`;
  }
  return result;
}

// NOTE: The check of a period typed by the user, as the server checks it: `period` in microseconds (null for auto,
// NaN when the text is not a period), `text` to keep ("1w3d" for "1w 3d") and `problem` ("" when none). Options:
// auto (the word "auto" is a value too), min and max (periods as text, as the catalog of blocks gives them).
function checkPeriod(text, options) {
  const settings = options || {};
  const value = String(text ?? "").trim();
  const period = settings.auto && value === "auto" ? null : parsePeriod(value);
  if (period === null) {
    return { period, text: value, problem: "" };
  } else if (Number.isNaN(period)) {
    return { period, text: value, problem: `a period like 30s, 10m, 1h30m, 2d or 1w${settings.auto ? ", or auto" : ""}` };
  } else if (typeof settings.min === "string" && period < parsePeriod(settings.min)) {
    return { period, text: value, problem: `at least ${settings.min}` };
  } else if (typeof settings.max === "string" && period > parsePeriod(settings.max)) {
    return { period, text: value, problem: `at most ${settings.max}` };
  }
  return { period, text: formatPeriodText(period), problem: "" };
}

// NOTE: A period in microseconds for a person, rounded to its two largest units: 2w 3d, 1d 5h, 1h 5m, 9m 59s, 0.3s.
// A value that rounds up to the next unit takes it: 59m 59.6s is 1h.
function formatPeriodShort(micro) {
  const value = Math.abs(micro);
  const seconds = Number((value / 1000000).toPrecision(3));
  if (seconds < 60) {
    return `${seconds}s`;
  }
  for (let index = PERIOD_STEPS.length - 2; index >= 0; index--) {
    const [name, size] = PERIOD_STEPS[index];
    const [small, step] = PERIOD_STEPS[index + 1];
    const count = Math.round(value / step);
    const ratio = size / step;
    if (index === 0 || count * step < PERIOD_STEPS[index - 1][1]) {
      return count % ratio ? `${Math.floor(count / ratio)}${name} ${count % ratio}${small}` : `${count / ratio}${name}`;
    }
  }
  return "";
}

// NOTE: A record of a series of candles or of ticks, as the stride of its mode lays it out.
function seriesRecord(data, candles, index) {
  const offset = index * (candles ? CANDLE_STRIDE : TICK_STRIDE);
  if (candles) {
    return { time: data[offset], open: data[offset + 2], close: data[offset + 3], low: data[offset + 4],
      high: data[offset + 5] };
  }
  return { time: data[offset], bid: data[offset + 1], ask: data[offset + 2] };
}

function seriesKey(time, candles, timeframe) {
  return candles ? formatSeconds(time / 1000, timeframe) : formatTime(Math.round(time * 1000));
}

function priceDigits(data, stride, first) {
  let result = 2;
  const count = Math.min(data.length / stride, 200);
  for (let index = 0; index < count; index++) {
    for (let column = first; column < stride; column++) {
      const text = String(data[index * stride + column]);
      const dot = text.indexOf(".");
      if (dot >= 0 && !text.includes("e")) {
        result = Math.max(result, Math.min(8, text.length - dot - 1));
      }
    }
  }
  return result;
}

async function apiSeries(path) {
  if (desk.handles(path)) {
    return desk.series(path);
  } else if (!LITTLE_ENDIAN) {
    throw new Error("binary quotes need a little-endian browser");
  }
  const response = await watchRequest("GET", path, () => fetch(path));
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.error || response.statusText);
  }
  const buffer = await response.arrayBuffer();
  if (buffer.byteLength % Float64Array.BYTES_PER_ELEMENT !== 0) {
    throw new Error(`unexpected response size (${buffer.byteLength} bytes)`);
  }
  return new Float64Array(buffer);
}

function joinSeries(head, tail) {
  const result = new Float64Array(head.length + tail.length);
  result.set(head);
  result.set(tail, head.length);
  return result;
}

// NOTE: A line of the window goes to the log file of the server too; a line that came from the
// server is there already.
function log(text, level, origin) {
  if (origin !== "server") {
    fetch("/api/log", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ level: level || "info", text: String(text) }) }).catch(() => {});
  }
  const now = new Date();
  state.logs.push({ time: now.toTimeString().slice(0, 8), text, level: level || "info" });
  if (state.logs.length > LOG_LIMIT) {
    state.logs.splice(0, state.logs.length - LOG_LIMIT);
  }
  const status = byId("status");
  status.textContent = text;
  status.title = text;
  status.classList.toggle("error", level === "error");
  eachView("output", (view) => view.render());
}

// NOTE: An error of the window goes to the log file too: the desktop window has no console. A
// failure while the error is written is dropped, so that it cannot raise the next error.
function logWindowError(text) {
  try {
    log(`Window error: ${text}`, "error");
  } catch (failure) {
    return;
  }
}

window.addEventListener("error", (event) => {
  const where = event.filename ? ` (${event.filename}:${event.lineno}:${event.colno})` : "";
  logWindowError(event.error && event.error.stack ? `${event.error.stack}${where}` : `${event.message}${where}`);
});
window.addEventListener("unhandledrejection", (event) => {
  const reason = event.reason;
  logWindowError(reason && reason.stack ? reason.stack : String(reason));
});

function eachView(name, callback) {
  for (const view of views.values()) {
    if (view.name === name) {
      callback(view);
    }
  }
}

function symbolPath(params) {
  return `/api/${params.kind}/providers/${encodeURIComponent(params.provider)}` +
    `/symbols/${encodeURIComponent(params.symbol)}`;
}

function sameSymbol(left, right) {
  return left && right && left.kind === right.kind && left.provider === right.provider &&
    left.symbol === right.symbol;
}

function panelName(panel) {
  const view = panel && views.get(panel.id);
  return view ? view.name : "";
}

function panelParams(panel) {
  const view = panel && views.get(panel.id);
  return (view && view.params) || (panel && panel.params) || {};
}

function isSymbolPanel(panel) {
  const name = panelName(panel);
  return name === "chart" || name === "quotes";
}

async function loadProviders() {
  try {
    state.providers = sortByName((await api("GET", `/api/${state.kind}/providers`)).map((provider) =>
      ({ ...provider, symbols: sortSymbols(provider.symbols) })), (provider) => desk.providerName(provider.name));
  } catch (error) {
    state.providers = [];
    log(error.message, "error");
  }
  resetSymbolInfos();
  renderNavigators();
}

function renderNavigators() {
  eachView("navigator", (view) => view.render());
}

function symbolKey(params) {
  return `${params.kind}/${params.provider}/${params.symbol}`;
}

// NOTE: A symbol is '<symbol>[@<import date>[-<number>]][.<timeframe>]'. It keeps the letters the dictionary
// spells it with; the date marks a database that was imported without merging, the timeframe marks candles.
const SYMBOL_PARTS = /^(.*?)(?:@(\d{4})(\d{2})(\d{2})(?:-(\d+))?)?(?:\.((?:mn|[smhdw])\d+))?$/i;

function symbolParts(symbol) {
  const match = SYMBOL_PARTS.exec(String(symbol || "")) || [];
  return { name: match[1] || "", date: match[2] ? `${match[2]}-${match[3]}-${match[4]}` : "",
    number: Number(match[5]) || 1, timeframe: (match[6] || "").toUpperCase() };
}

function symbolData(symbol) {
  return symbolParts(symbol).timeframe ? "candles" : "ticks";
}

// NOTE: The date of the import of a separate database, "" for the default database of a symbol.
function symbolVariant(symbol) {
  const parts = symbolParts(symbol);
  return parts.date === "" ? "" : parts.number > 1 ? `${parts.date} (${parts.number})` : parts.date;
}

function symbolBase(symbol) {
  const variant = symbolVariant(symbol);
  return variant ? `${symbolParts(symbol).name} - ${variant}` : symbolParts(symbol).name;
}

function symbolTimeframe(symbol) {
  return symbolParts(symbol).timeframe;
}

function symbolLabel(symbol) {
  return symbolData(symbol) === "candles" ? `${symbolBase(symbol)} ${symbolTimeframe(symbol)}` : symbolBase(symbol);
}

// NOTE: Symbols are listed in alphabetical order without regard to case, as catalog.CompareSymbols lists
// them on the server. The databases of one symbol go together: the default one first, then the separate
// ones by the date of the import; ticks go before candles, candles by the length of the timeframe.
function compareSymbols(left, right) {
  const one = symbolParts(left);
  const two = symbolParts(right);
  const length = (parts) => parts.timeframe ? timeframeSeconds(parts.timeframe) : 0;
  return compareText(one.name, two.name) || compareText(one.date, two.date) || one.number - two.number ||
    length(one) - length(two) || (left < right ? -1 : left > right ? 1 : 0);
}

function compareText(left, right) {
  const one = String(left || "").toUpperCase();
  const two = String(right || "").toUpperCase();
  return one < two ? -1 : one > two ? 1 : 0;
}

function sortSymbols(symbols) {
  return [...(symbols || [])].sort(compareSymbols);
}

function compareNames(left, right) {
  return compareText(left, right) || (left < right ? -1 : left > right ? 1 : 0);
}

// NOTE: Every list of names is in alphabetical order; the sections of a panel keep their own order.
function sortByName(items, nameOf = (item) => item.name) {
  return [...(items || [])].sort((left, right) => compareNames(nameOf(left), nameOf(right)));
}

function shortPath(path) {
  const separator = path.includes("\\") ? "\\" : "/";
  const parts = path.split(separator).filter((part) => part !== "");
  return parts.length > 3 ? `…${separator}${parts.slice(-3).join(separator)}` : path;
}

// NOTE: A file time is shown in the time of this computer, unlike quotes, which are in UTC.
function formatMoment(text) {
  const date = new Date(text);
  if (Number.isNaN(date.getTime()) || date.getFullYear() < 1970) {
    return DASH;
  }
  const pad = (value) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ` +
    `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

async function openSymbolFolder(params) {
  try {
    await api("POST", `${symbolPath(params)}/folder`);
  } catch (error) {
    log(`The folder of ${params.symbol} did not open: ${error.message}`, "error");
  }
}

// NOTE: The server reads these numbers from the headers of the data files without locking the
// database, so they are approximate while the database is written.
const REMOVE_MODES = [
  { key: "delete", icon: "trash", title: "Delete All Files", text: "The data is erased from the disk for good." },
  { key: "keep", icon: "archive", title: "Remove from the List Only",
    text: "The files stay: their folder moves to “removed” in the data folder." },
];

// NOTE: Test data is removed with a question: all files (the default) or only the entry of the list.
// `target` is a symbol ({ kind, provider, symbol }) or a whole provider ({ kind, provider }).
function openRemoveDialog(target) {
  const whole = !target.symbol;
  const name = whole ? desk.providerName(target.provider) : target.symbol;
  const listed = (state.providers || []).find((item) => item.name === target.provider);
  const info = whole ? null : state.infos.get(symbolKey(target));
  const database = info && info.database;
  const path = whole ? `/api/${target.kind}/providers/${encodeURIComponent(target.provider)}` : symbolPath(target);
  const gone = (params) => params.kind === target.kind && params.provider === target.provider &&
    (whole || sameSymbol(params, target));
  formDialog({ title: whole ? "Delete Provider" : "Delete Symbol", icon: "trash", submit: "Delete",
    submitIcon: "trash", danger: true, lead: { icon: "trash", tone: "down", title: name,
      text: whole ? `Test data provider · ${listed ? listed.symbols.length : 0} symbols` :
        `${desk.providerName(target.provider)} · ${database ? `${(Number(info.count) || 0).toLocaleString("en-US")} ` +
          `records · ${formatBytes(Number(database.diskSize) || 0)} on disk` : "test data"}` },
    build: (context) => {
      const note = menuNote("warning", "");
      const paint = () => {
        const keep = mode.value === "keep";
        context.submit.lastChild.textContent = keep ? "Remove" : "Delete";
        note.lastChild.textContent = keep ? "Nothing is erased. To bring the data back, move the folder back by hand." :
          whole ? "Every symbol of this provider is erased. This cannot be undone." : "This cannot be undone.";
      };
      const mode = optionCards(REMOVE_MODES, "delete", paint);
      mode.classList.add("two");
      context.body.append(group("trash", whole ? "What to do with the provider" : "What to do with the symbol",
        mode));
      context.side.append(note);
      context.mode = mode;
      paint();
    },
    onSubmit: (context) => api("DELETE", `${path}${context.mode.value === "keep" ? "?files=keep" : ""}`)
      .then((result) => {
        for (const panel of [...dock.panels]) {
          if (isSymbolPanel(panel) && gone(panelParams(panel))) {
            panel.api.close();
          }
        }
        if (state.selected && gone(state.selected)) {
          state.selected = null;
        }
        const known = whole ? desk.provider(target.provider) : null;
        if (known && known.origin === "user") {
          desk.removeProvider(known.id);
        }
        log(result.kept ? `${name} removed from the list. Its files are in ${result.kept}.` :
          `${name} deleted with all its files.`);
        return loadProviders();
      }) });
}

function databaseFacts(params, database) {
  const fact = (label, title, ...values) => {
    const cell = element("dd", "");
    cell.title = title;
    cell.append(...values);
    return [element("dt", "", label), cell];
  };
  const files = Number(database.files) || 0;
  const packed = Number(database.packed) || 0;
  const data = Number(database.dataSize) || 0;
  const stored = Number(database.diskSize) || 0;
  const folder = element("button", "link-button data-folder");
  folder.type = "button";
  folder.append(icon("folder-opened"), element("span", "", shortPath(database.path)));
  folder.addEventListener("click", () => openSymbolFolder(params));
  const compressing = database.compression !== "none";
  const filter = Number(database.filter) || 0;
  const codec = compressing ? `${String(database.compression).toUpperCase()} · ${database.compressionLevel}` :
    "none";
  const mixed = files !== 0 && packed !== (compressing ? files : 0);
  const ratio = data !== 0 && stored !== 0 ? data / stored : 0;
  const saved = ratio > 1 ? ` · saves ${Math.round((1 - 1 / ratio) * 100)}%` : "";
  return [
    ...fact("Folder", `Open the folder ${database.path}`, folder),
    ...fact("Compression", "New and changed files are stored with this codec; a file keeps its codec until it is " +
      "written again.", codec + (mixed ? ` · ${packed} of ${files} files packed` : "")),
    ...fact("Filter", "Lays out a page before it is compressed. The database keeps the filter it was created " +
      "with (Settings → Database → Filters).", `${filterLabel(filter)} · ${filter}`),
    ...fact("Ratio", `${data.toLocaleString("en-US")} bytes of records take ${stored.toLocaleString("en-US")} ` +
      "bytes on disk.", ratio === 0 ? DASH : `×${ratio.toFixed(2)}${saved}`),
    ...fact("Size", `On disk. ${(Number(database.fileSize) || 0).toLocaleString("en-US")} bytes by file size: ` +
      "a file that is not packed is sparse and takes less on disk.",
    formatBytes(stored) + (ratio > 1 ? ` · ${formatBytes(data)} unpacked` : "")),
    ...fact("Files", "Data files of the database.", String(files)),
    ...fact("Changed", "The latest change of a data file, in the time of this computer.",
      formatMoment(database.modified)),
    ...fact("Format", `Database ${database.uuid}`,
      `version ${database.version}${database.type ? ` · ${database.type}` : ""} · ${database.recordSize} bytes ` +
      "per record"),
  ];
}

function resetSymbolInfos() {
  infoQueue.epoch++;
  infoQueue.waiting.length = 0;
  state.infos.clear();
}

function requestSymbolInfo(params) {
  const key = symbolKey(params);
  if (!state.infos.has(key)) {
    state.infos.set(key, null);
    infoQueue.waiting.push({ kind: params.kind, provider: params.provider, symbol: params.symbol });
    pumpSymbolInfos();
  }
}

function pumpSymbolInfos() {
  while (infoQueue.active < INFO_REQUESTS && infoQueue.waiting.length !== 0) {
    const params = infoQueue.waiting.shift();
    const epoch = infoQueue.epoch;
    infoQueue.active++;
    api("GET", symbolPath(params)).catch(() => ({ failed: true })).then((info) => {
      infoQueue.active--;
      if (epoch === infoQueue.epoch) {
        state.infos.set(symbolKey(params), info);
        eachView("navigator", (view) => view.paintInfo(params));
      }
      pumpSymbolInfos();
    });
  }
}

class NavigatorView {
  constructor() {
    this.element = element("div", "side-body navigator");
    this.kind = "all";
    this.rows = new Map();
    this.scroll = element("div", "side-scroll data-scroll");
    this.summary = element("div", "data-summary");
    const toolbar = element("div", "data-toolbar");
    this.testRun = actionButton("New Test Run", "beaker", () => runCommand("tester.newRun"), "primary");
    toolbar.append(this.testRun,
      actionButton("Import Data", "desktop-download", () => runCommand("file.importDisk")));
    this.filter = element("input", "input compact");
    this.filter.type = "search";
    this.filter.placeholder = "Filter symbols and providers";
    this.filter.spellcheck = false;
    this.filter.addEventListener("input", () => this.render());
    const filterRow = element("div", "side-filter data-filter");
    filterRow.append(this.filter);
    this.tree = element("ul", "tree");
    this.none = element("div", "empty-state");
    this.none.append(element("p", "", "No symbol matches the filter."),
      actionButton("Clear Filter", "clear-all", () => this.clearFilter()));
    this.detail = element("div", "data-section");
    this.runs = element("div", "data-section");
    this.scroll.append(this.summary, toolbar, filterRow, this.tree, this.none, this.detail, this.runs);
    this.empty = element("div", "empty-state data-empty");
    const text = element("div", "data-empty-text");
    text.append(element("strong", "", "No test data yet"), element("p", "", "Import quotes from a file, " +
      "an archive or a folder. They are stored per provider and feed the charts and the tester."));
    this.empty.append(iconTile("database"), text,
      actionButton("Import Test Data…", "desktop-download", () => runCommand("file.importDisk"), "primary"),
      actionButton("New Provider…", "new-folder", () => runCommand("file.newProvider")));
    this.element.append(this.scroll, this.empty);
    this.actions = [
      iconButton("import", "Import Test Data… (Ctrl+Alt+F)", () => runCommand("file.importDisk")),
      iconButton("new-folder", "New Provider… (Ctrl+Alt+N)", () => runCommand("file.newProvider")),
      iconButton("refresh", "Refresh (Ctrl+Alt+R)", () => loadProviders()),
      iconButton("collapse-all", "Collapse All", () => {
        state.providers.forEach((provider) => state.collapsed.add(`${state.kind}/${provider.name}`));
        renderNavigators();
      }),
    ];
    this.observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        const row = entry.isIntersecting && this.rows.get(entry.target.dataset.key);
        if (row) {
          this.observer.unobserve(entry.target);
          requestSymbolInfo(row.params);
        }
      }
    }, { root: this.scroll });
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => navigatorMenu()));
    this.stop = [desk.on("runs", () => this.renderRuns()), desk.on("providers", () => this.render()),
      desk.on("demo", () => this.render())];
    this.render();
  }

  clearFilter() {
    this.kind = "all";
    this.filter.value = "";
    this.render();
  }

  render() {
    const blank = state.providers.length === 0;
    this.testRun.hidden = !desk.demo;
    this.empty.hidden = !blank;
    this.scroll.hidden = blank;
    this.observer.disconnect();
    this.rows.clear();
    if (blank) {
      return;
    }
    const text = this.filter.value.trim().toLowerCase();
    const filtered = text !== "" || this.kind !== "all";
    const items = [];
    for (const provider of state.providers) {
      const named = text !== "" && `${provider.name} ${desk.providerName(provider.name)}`.toLowerCase().includes(text);
      const symbols = provider.symbols.filter((symbol) => (this.kind === "all" || symbolData(symbol) === this.kind) &&
        (text === "" || named || symbol.toLowerCase().includes(text)));
      if (!filtered || symbols.length !== 0 || (named && this.kind === "all")) {
        items.push(this.providerItem(provider, symbols, filtered));
      }
    }
    this.tree.replaceChildren(...items);
    this.none.hidden = items.length !== 0;
    this.renderSummary();
    this.renderDetail();
    this.renderRuns();
  }

  providerItem(provider, symbols, filtered) {
    const key = `${state.kind}/${provider.name}`;
    const collapsed = !filtered && state.collapsed.has(key);
    const item = element("li", collapsed ? "collapsed" : "");
    const row = element("div", "tree-row provider");
    const chevron = element("span", "chevron");
    chevron.append(icon("chevron-right"));
    const known = desk.provider(provider.name);
    const actions = element("span", "tree-actions");
    if (provider.symbols.length !== 0) {
      actions.append(...demoOnly(iconButton("beaker", "New Test Run on This Provider…", () =>
        openRunDialog({ provider: provider.name }))));
    }
    actions.append(iconButton("import", "Import Test Data…", () => openDiskDialog(provider.name)));
    row.title = known ? `${known.name} · ${known.markets.join(", ")}` : provider.name;
    row.append(chevron, icon((known && PROVIDER_ICONS[known.kind]) || "database", "tree-icon"),
      element("span", "tree-label", desk.providerName(provider.name)),
      element("span", "tree-about", known ? known.markets.join(", ") : ""), actions,
      element("span", "side-count", filtered ? `${symbols.length} / ${provider.symbols.length}` :
        String(provider.symbols.length)));
    row.addEventListener("click", () => toggleProvider(key));
    row.addEventListener("contextmenu", (event) => menus.context(event, () => providerMenu(provider.name, key)));
    const list = element("ul");
    for (const symbol of symbols) {
      list.append(this.symbolRow({ kind: state.kind, provider: provider.name, symbol }, collapsed));
    }
    if (provider.symbols.length === 0) {
      list.append(element("li", "tree-row none", "no symbols yet"));
    }
    item.append(row, list);
    return item;
  }

  symbolRow(params, collapsed) {
    const data = symbolData(params.symbol);
    const key = symbolKey(params);
    const entry = element("li", `tree-row symbol ${data}`);
    const count = element("span", "tree-count number");
    const actions = element("span", "tree-actions");
    actions.append(
      ...demoOnly(iconButton("beaker", "Test a Robot on This Symbol…", () =>
        openRunDialog({ provider: params.provider, symbol: params.symbol }))),
      iconButton("table", "Open Quotes Table", () => openSymbol("quotes", params)),
      iconButton("split", "Open Chart to the Side", () => openSymbol("chart", params, { fresh: true, side: "right" })));
    const variant = symbolVariant(params.symbol);
    const name = symbolParts(params.symbol).name;
    // NOTE: The tree is narrow: the mark next to the name is "default" or the date of a separate import.
    const mark = element("span", "tree-about", variant || "default");
    entry.title = variant ? `${name} - ${variant}: a separate database, imported ${variant}` :
      `${name}: the default database of the symbol`;
    entry.append(icon(DATA_KINDS[data][0], "tree-icon"), element("span", "tree-label", name),
      pill(data === "candles" ? symbolTimeframe(params.symbol) : "ticks"), mark, actions, count);
    entry.tabIndex = 0;
    entry.dataset.key = key;
    if (sameSymbol(state.selected, params)) {
      entry.classList.add("selected");
    }
    entry.addEventListener("click", () => openSymbol("chart", params));
    entry.addEventListener("keydown", (event) => {
      if (event.key === "Enter" && event.target === entry) {
        openSymbol("chart", params);
      }
    });
    entry.addEventListener("contextmenu", (event) => menus.context(event, () => symbolMenu(params)));
    this.rows.set(key, { params, entry, count });
    this.paintRow(key);
    if (!collapsed && !state.infos.has(key)) {
      this.observer.observe(entry);
    }
    return entry;
  }

  paintRow(key) {
    const row = this.rows.get(key);
    const info = state.infos.get(key);
    if (!row) {
      return;
    }
    const unit = symbolData(row.params.symbol);
    const known = info && !info.failed;
    row.count.textContent = known ? compactCount.format(Number(info.count) || 0) : info ? DASH : "";
    row.entry.title = known ? `${row.params.symbol} · ${(Number(info.count) || 0).toLocaleString("en-US")} ${unit}` :
      row.params.symbol;
  }

  paintInfo(params) {
    this.paintRow(symbolKey(params));
    this.renderSummary();
    if (sameSymbol(state.selected, params)) {
      this.renderDetail();
    }
  }

  renderSummary() {
    const totals = { ticks: 0, candles: 0, records: 0, read: 0 };
    for (const provider of state.providers) {
      for (const symbol of provider.symbols) {
        const info = state.infos.get(`${state.kind}/${provider.name}/${symbol}`);
        totals[symbolData(symbol)]++;
        if (info && !info.failed) {
          totals.records += Number(info.count) || 0;
          totals.read++;
        }
      }
    }
    const series = totals.ticks + totals.candles;
    const stat = (label, value, title, kind) => {
      const box = element(kind ? "button" : "div", "data-stat");
      const caption = element("span", "data-stat-label");
      if (kind) {
        box.type = "button";
        box.classList.add(kind);
        box.classList.toggle("active", this.kind === kind);
        box.setAttribute("aria-pressed", String(this.kind === kind));
        box.addEventListener("click", () => {
          this.kind = this.kind === kind ? "all" : kind;
          this.render();
        });
        caption.append(element("span", "data-dot"));
      }
      caption.append(label);
      box.title = title;
      box.append(caption, element("span", "data-stat-value", value));
      return box;
    };
    const share = element("div", "data-share");
    for (const kind of ["ticks", "candles"]) {
      const part = element("span", kind);
      part.style.flexGrow = String(totals[kind]);
      share.append(part);
    }
    share.title = `${totals.ticks} tick series, ${totals.candles} candle series`;
    const blank = state.providers.filter((provider) => provider.symbols.length === 0).length;
    this.summary.replaceChildren(
      stat("Providers", String(state.providers.length), blank ? `${blank} without symbols` :
        "All providers have symbols"),
      stat("Ticks", String(totals.ticks), this.kind === "ticks" ? "Show all series" : "Show only tick series", "ticks"),
      stat("Candles", String(totals.candles), this.kind === "candles" ? "Show all series" :
        "Show only candle series", "candles"),
      stat("Records", totals.read === 0 ? "…" : compactCount.format(totals.records) +
        (totals.read < series ? "+" : ""), `${totals.records.toLocaleString("en-US")} records in ${totals.read} of ` +
        `${series} series. A series is counted when its row is shown.`),
      share);
  }

  renderDetail() {
    const selected = state.selected;
    const body = element("div", "data-detail");
    const head = sideSection("Symbol", "", "data.symbol", body);
    this.detail.replaceChildren(head, body);
    if (!selected || selected.kind !== state.kind || !state.providers.some((provider) =>
      provider.name === selected.provider && provider.symbols.includes(selected.symbol))) {
      body.append(element("p", "data-hint", "Open a symbol to see its records and timeframes here."));
      return;
    }
    requestSymbolInfo(selected);
    const info = state.infos.get(symbolKey(selected));
    const known = info && !info.failed;
    const data = symbolData(selected.symbol);
    const provider = desk.provider(selected.provider);
    const title = element("div", "data-detail-text");
    title.append(element("span", "data-detail-title", symbolBase(selected.symbol)),
      element("span", "data-detail-about", provider ? `${provider.name} · ${provider.markets.join(", ")}` :
        selected.provider));
    const top = element("div", "data-detail-head");
    top.append(iconTile(DATA_KINDS[data][0], data === "candles" ? "up" : ""), title);
    const frames = element("dd", "");
    for (const name of known ? info.intervals || [] : []) {
      frames.append(pill(String(name).toUpperCase()));
    }
    const facts = element("dl", "data-facts");
    facts.append(element("dt", "", "Stored as"), element("dd", "", data === "candles" ?
      `${symbolTimeframe(selected.symbol)} candles` : "ticks (bid and ask)"),
    element("dt", "", "Database"), element("dd", "", symbolVariant(selected.symbol) ?
      `separate, imported ${symbolVariant(selected.symbol)}` : "default"),
    element("dt", "", "Records"), element("dd", "number", known ? (Number(info.count) || 0).toLocaleString("en-US") :
      info ? "not available" : "…"),
    element("dt", "", "Timeframes"), frames);
    if (known && info.database) {
      facts.append(...databaseFacts(selected, info.database));
    }
    const actions = element("div", "data-detail-actions");
    actions.append(
      ...demoOnly(actionButton("Test Run", "beaker", () => openRunDialog({ provider: selected.provider,
        symbol: selected.symbol }), "compact primary")),
      actionButton("Chart", "graph-line", () => openSymbol("chart", selected), "compact"),
      actionButton("Quotes", "table", () => openSymbol("quotes", selected), "compact"),
      actionButton("Delete", "trash", () => openRemoveDialog(selected), "compact ghost"));
    body.append(top, facts, actions);
  }

  renderRuns() {
    if (!desk.demo) {
      this.runs.replaceChildren();
      return;
    }
    const body = element("div", "list");
    const head = sideSection("Last test runs", desk.model.runs.length, "data.runs", body);
    const demo = pill("demo");
    demo.title = "Test runs are demo data for now.";
    head.children[1].after(demo);
    for (const run of desk.model.runs.slice(0, 3)) {
      body.append(runRow(run));
    }
    if (desk.model.runs.length === 0) {
      body.append(element("p", "data-hint", "No test runs yet. Start one with New Test Run."));
    } else {
      const more = element("button", "link-button data-more", "All Test Runs");
      more.type = "button";
      more.append(icon("arrow-right"));
      more.addEventListener("click", () => showSide("tester"));
      body.append(more);
    }
    this.runs.replaceChildren(head, body);
  }

  dispose() {
    this.observer.disconnect();
    this.stop.forEach((stop) => stop());
  }
}

function toggleProvider(key) {
  if (state.collapsed.has(key)) {
    state.collapsed.delete(key);
  } else {
    state.collapsed.add(key);
  }
  renderNavigators();
}

function navigatorMenu() {
  return [
    { label: "Import Test Data…", action: () => runCommand("file.importDisk") },
    { label: "Import from Web…", action: () => runCommand("file.importWeb") },
    { label: "Upload Quotes File…", action: () => runCommand("file.importSymbol") },
    { label: "New Provider…", action: () => runCommand("file.newProvider") },
    "-",
    { label: "Collapse All", action: () => {
      state.providers.forEach((provider) => state.collapsed.add(`${state.kind}/${provider.name}`));
      renderNavigators();
    } },
    { label: "Expand All", action: () => {
      state.collapsed.clear();
      renderNavigators();
    } },
    { label: "Refresh", action: () => loadProviders() },
  ];
}

function providerMenu(provider, key) {
  return [
    { label: "Import Test Data…", action: () => openDiskDialog(provider) },
    { label: "Upload Quotes File…", action: () => openImportDialog(provider) },
    ...demoOnly({ label: "New Test Run…", action: () => openRunDialog({ provider }) }),
    "-",
    { label: state.collapsed.has(key) ? "Expand" : "Collapse", action: () => toggleProvider(key) },
    { label: "Provider Details…", action: () => openSettings("providers") },
    { label: "Copy Name", action: () => copyText(desk.providerName(provider)) },
    "-",
    { label: "Refresh", action: () => loadProviders() },
    "-",
    { label: "Delete Provider…", action: () => openRemoveDialog({ kind: state.kind, provider }) },
  ];
}

function symbolMenu(params) {
  return [
    { label: "Open Chart", action: () => openSymbol("chart", params) },
    { label: "Open Quotes Table", action: () => openSymbol("quotes", params) },
    ...demoOnly({ label: "New Test Run…", action: () => openRunDialog({ provider: params.provider,
      symbol: params.symbol }) }),
    "-",
    { label: "Open Chart to the Side", submenu: Object.entries(SIDES).map(([side, info]) => ({
      label: info.label.replace("Split ", ""),
      action: () => openSymbol("chart", params, { fresh: true, side }),
    })) },
    { label: "Open Quotes to the Side", submenu: Object.entries(SIDES).map(([side, info]) => ({
      label: info.label.replace("Split ", ""),
      action: () => openSymbol("quotes", params, { fresh: true, side }),
    })) },
    { label: "Open in Floating Window", action: () => openSymbol("chart", params, { fresh: true, floating: true }) },
    "-",
    { label: "Copy Name", action: () => copyText(params.symbol) },
    "-",
    { label: "Delete…", action: () => openRemoveDialog(params) },
  ];
}

function copyText(text) {
  if (navigator.clipboard) {
    navigator.clipboard.writeText(text).then(() => log(`Copied “${text}”.`), () => log("Clipboard is not available.", "error"));
  }
}

class SymbolView {
  constructor(name) {
    this.name = name;
    this.info = null;
    this.data = EMPTY_SERIES;
    this.mode = "ticks";
    this.timeframe = DEFAULT_TIMEFRAME;
    this.digits = 5;
    this.done = false;
    this.loading = false;
    this.reloading = false;
    this.chart = null;
    this.pending = [];
    this.detail = null;
    this.redrawn = 0;
    this.redrawTimer = 0;
    this.link = null;
    this.opening = false;
    this.attempt = "";
    this.element = element("div", `view symbol-view ${name}`);
    const toolbar = element("div", "view-toolbar");
    this.modes = element("div", "segmented series-modes");
    this.modeButtons = {};
    for (const [mode, label] of [["ticks", "Ticks"], ["candles", "Candles"]]) {
      const button = element("button", "segment", label);
      button.type = "button";
      button.addEventListener("click", () => this.setMode(mode));
      this.modeButtons[mode] = button;
      this.modes.append(button);
    }
    this.interval = element("select", "series-interval");
    this.interval.title = "Candle interval";
    this.interval.addEventListener("change", () => this.setTimeframe(this.interval.value));
    this.from = element("input", "series-from");
    this.from.type = "text";
    this.from.spellcheck = false;
    this.from.placeholder = "YYYY-MM-DD HH:MM:SS";
    this.from.title = "Time of the first record to show, UTC";
    this.from.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        this.load(this.fromValue());
      }
    });
    const go = element("button", "text-button", "Go");
    go.addEventListener("click", () => this.load(this.fromValue()));
    go.type = "button";
    this.next = element("button", "text-button", "Next Page");
    this.next.type = "button";
    this.next.addEventListener("click", () => this.load(this.nextKey(), this.nextIndex()));
    this.badge = element("span", "series-badge");
    this.readout = element("span", "readout");
    toolbar.append(this.modes, this.interval);
    if (name === "chart") {
      this.indicatorButton = element("button", "text-button");
      this.indicatorButton.type = "button";
      this.indicatorButton.title = "Add an indicator to the chart or to a pane below it";
      this.indicatorButton.append(icon("pulse"), "Indicators");
      this.indicatorButton.addEventListener("click", () => openIndicatorPicker(this.study, this.indicatorButton));
      this.smoothing = element("select", "series-smoothing");
      this.smoothing.title = "Smoothing of prices and indicator lines. Ticks drawn as steps are not smoothed";
      SMOOTHING_LABELS.forEach((label, level) => {
        const option = element("option", "", label);
        option.value = String(level);
        this.smoothing.append(option);
      });
      this.smoothing.value = String(chartOptions.smoothing);
      this.smoothing.addEventListener("change", () => setChartOption("smoothing", Number(this.smoothing.value)));
      const marks = iconButton("eye", "Marks: trades, signals, robot notes", () => menus.dropdown(marks, chartMarkItems));
      const options = iconButton("settings-gear", "Chart options",
        () => menus.dropdown(options, () => chartOptionItems(this.study)));
      this.robotButton = element("button", "text-button");
      this.robotButton.type = "button";
      this.robotButton.title = "Attach a trading robot to this chart";
      this.robotButton.append(icon("robot"), "Robot");
      this.robotButton.addEventListener("click", () => this.strip.attach());
      toolbar.append(this.indicatorButton, this.robotButton, this.smoothing, marks, options,
        element("span", "toolbar-spacer"));
    }
    toolbar.append(element("span", "view-caption", "From UTC"), this.from, go, this.next, this.badge);
    if (name !== "chart") {
      toolbar.append(this.readout);
    }
    this.element.append(toolbar);
    if (name === "chart") {
      this.host = element("div", "chart-canvas");
      this.strip = new RobotStrip(this);
      this.element.append(this.strip.element, this.host);
      this.study = new ChartStudy(this);
      this.observer = new ResizeObserver(() => {
        cancelAnimationFrame(this.resizeFrame);
        this.resizeFrame = requestAnimationFrame(() => {
          this.study.resize();
          this.refine(this.study.range());
        });
      });
      this.observer.observe(this.host);
    } else {
      const wrap = element("div", "table-wrap");
      this.table = element("table", "quotes-table");
      this.rows = element("tbody");
      wrap.append(this.table);
      this.element.append(wrap);
    }
    this.element.addEventListener("contextmenu", (event) => {
      if (event.target.closest("input, select")) {
        return;
      }
      if (this.chart) {
        this.chart.dispatchAction({ type: "hideTip" });
      }
      menus.context(event, () => this.menu());
    });
    this.updateControls();
  }

  init(parameters) {
    this.id = parameters.api.id;
    this.api = parameters.api;
    this.params = parameters.params;
    views.set(this.id, this);
    applyAccent(this.element, this.params.accent);
    if (this.params.kind === "live") {
      this.stopLive = desk.on("quotes", (changed) => this.onLive(changed));
      this.stopLink = desk.on("terminals", () => this.followLink());
      this.link = desk.link(this.params.provider);
      this.showLink(true);
    }
    if (this.study) {
      this.study.restore(this.params.indicators);
      // NOTE: A chart of test data follows its bench: the replay moves a cursor and brings deals.
      const follow = (changed) => {
        const stand = desk.bench(this.params);
        if (stand && changed.some((item) => item.terminal === stand.id)) {
          this.schedule();
        }
        this.strip.update();
      };
      this.stopMarks = [desk.on("trade", () => this.schedule()), desk.on("robots", () => this.schedule()),
        desk.on("quotes", follow), desk.on("terminals", () => this.strip.update()),
        desk.on("robots", () => this.strip.update()), desk.on("trade", () => this.strip.update()),
        desk.on("plots", (id) => this.followPlots(id)), desk.on("urgent", (id) => this.hurry(id))];
      this.robotButton.hidden = this.params.kind !== "live" && this.params.kind !== "test";
      this.strip.update();
    }
    this.open();
  }

  // NOTE: The window of a tick chart is a place on its packed axis: with the pauses switched on or
  // off the chart is read again.
  syncOptions() {
    this.smoothing.value = String(chartOptions.smoothing);
    if (this.detail && this.detail.packed !== chartOptions.pauses) {
      this.reload();
      return;
    }
    this.draw(false);
  }

  get offline() {
    return !!this.link && !this.link.online && !this.link.pending;
  }

  // NOTE: What the connection of the terminal and its symbol were when the chart was opened last: the chart is
  // opened again only when one of them has changed.
  linkKey() {
    return `${!!this.link && this.link.online}/${!!desk.quote(this.params.provider, this.params.symbol)}`;
  }

  // NOTE: The view of a terminal follows its connection, so nothing is reloaded by hand. A view opened before
  // the terminal told its symbols (a start of the program: the connector comes back some seconds later) is
  // opened when they are there. A view whose terminal is connected again reads its history when it has none,
  // else the records that came while the terminal was away.
  followLink() {
    const before = this.link;
    this.link = desk.link(this.params.provider);
    if (this.disposed) {
      return;
    }
    const changed = !before || before.online !== this.link.online || before.pending !== this.link.pending ||
      before.label !== this.link.label;
    if (changed || before.note !== this.link.note) {
      this.showLink(changed);
    }
    const quote = desk.quote(this.params.provider, this.params.symbol);
    if (!this.info) {
      if (quote && !this.opening && this.linkKey() !== this.attempt) {
        this.open();
      }
    } else if (this.link.online && before && !before.online && !this.loading && this.done) {
      if (this.count === 0) {
        this.done = false;
        this.reload();
      } else if (quote && quote.info.source) {
        this.extend();
      }
    }
  }

  // NOTE: A view whose terminal is not connected says so in three places: its tab (icon and hint), the badge of
  // its toolbar and, on a chart, a pill next to the title; an empty chart tells the reason in words. The reason
  // may change every second (the time the connector is silent): the hints take it, a chart with records is
  // drawn again only when the connection itself has changed.
  showLink(changed) {
    this.element.classList.toggle("offline", this.offline);
    markTab(this.id);
    this.updateControls();
    if (!this.study) {
      return;
    }
    const mark = this.host.querySelector(".chart-link");
    if (mark) {
      mark.title = this.linkTitle();
    }
    if (this.info && this.count > 0) {
      if (changed) {
        this.schedule();
      }
    } else if (this.chart) {
      this.draw(false);
    }
  }

  linkTitle() {
    return this.offline ? `${this.link.label} · ${this.link.name}: ${this.link.note}` : "";
  }

  // NOTE: What a chart without records says instead of them. A chart that waits for its terminal has a picture
  // with the reason instead (`ChartStudy.renderWaiting`).
  emptyText() {
    if (this.offline) {
      return "";
    } else if (this.info) {
      return "No records";
    }
    return this.opening || (this.link && this.link.pending) ? "" : "Symbol is not available";
  }

  onLive(changed) {
    const quote = changed.find((item) => item.terminal === this.params.provider &&
      item.symbol === this.params.symbol);
    if (!quote || !this.info || this.loading || !this.done) {
      return;
    } else if (quote.info.source) {
      this.extend();
    } else if (!this.candles) {
      this.pending.push(quote.time, quote.bid, quote.ask);
      this.schedule();
    }
  }

  // NOTE: The history of a terminal emulator is test data that grows with the clock of the terminal.
  // New records are read from it instead of the sampled quote, so the ticks and candles of the chart
  // are exactly those the terminal has played, at any speed of the replay.
  async extend() {
    const stride = this.stride;
    let page = null;
    this.loading = true;
    try {
      page = await this.fetchPage(this.nextKey(), this.nextIndex());
    } catch (error) {
      log(`${this.params.symbol}: ${error.message}`, "error");
    } finally {
      this.loading = false;
    }
    if (this.disposed || page === null || page.length === 0) {
      return;
    }
    let data = joinSeries(this.data, page);
    if (data.length > MAX_RECORDS * stride) {
      data = data.subarray(data.length - MAX_RECORDS * stride);
    }
    this.data = data;
    if (this.name !== "chart") {
      this.appendRows(page.length / stride);
      return;
    }
    if (document.hidden) {
      return;
    }
    // NOTE: One redraw per answer of the server: the desk asks an emulator once a second, which is
    // rarer than LIVE_REDRAW, and never while the window is hidden.
    const zoom = this.chart && !chartOptions.follow ? this.chart.getOption().dataZoom[0] : null;
    this.updateControls();
    this.study.draw(false, true);
    if (zoom && this.chart) {
      this.chart.dispatchAction({ type: "dataZoom", startValue: zoom.startValue, endValue: zoom.endValue });
    }
  }

  // NOTE: The robots of the terminal of this chart have new points of their lines.
  followPlots(id) {
    const stand = desk.bench(this.params);
    if ((stand && stand.id === id) || (this.params.kind === "live" && this.params.provider === id)) {
      this.schedule();
    }
  }

  // NOTE: What the user has just done by hand to the terminal of this chart (a step of the replay, a moved
  // breakpoint) is shown at once: it does not wait for its turn as the ticks of a feed do.
  hurry(id) {
    const stand = desk.bench(this.params);
    if (this.disposed || document.hidden || !((stand && stand.id === id) ||
      (this.params.kind === "live" && this.params.provider === id))) {
      return;
    }
    clearTimeout(this.redrawTimer);
    this.redrawTimer = 0;
    this.strip.update();
    this.flush();
  }

  // NOTE: Ticks and events of the desk are collected and shown at most once per LIVE_REDRAW: a redraw
  // builds every series again, so one per tick of a fast feed would keep a core busy. Nothing is drawn
  // while the window is hidden.
  schedule() {
    if (this.redrawTimer || this.disposed) {
      return;
    }
    this.redrawTimer = setTimeout(() => {
      this.redrawTimer = 0;
      if (document.hidden) {
        document.addEventListener("visibilitychange", () => this.schedule(), { once: true });
      } else {
        this.flush();
      }
    }, Math.max(0, LIVE_REDRAW - (performance.now() - this.redrawn)));
  }

  flush() {
    this.redrawn = performance.now();
    const fresh = this.pending.splice(0);
    const live = fresh.length !== 0 && !!this.info && !this.candles && !this.loading && this.done;
    if (live) {
      let data = joinSeries(this.data, new Float64Array(fresh));
      if (data.length > MAX_RECORDS * TICK_STRIDE) {
        data = data.subarray(data.length - MAX_RECORDS * TICK_STRIDE);
      }
      this.data = data;
    }
    if (this.name !== "chart") {
      if (live) {
        this.appendRows(fresh.length / TICK_STRIDE);
      }
      return;
    }
    const zoom = live && this.chart && !chartOptions.follow ? this.chart.getOption().dataZoom[0] : null;
    if (live) {
      this.updateControls();
    }
    this.study.draw(false, true);
    if (zoom && this.chart) {
      this.chart.dispatchAction({ type: "dataZoom", startValue: zoom.startValue, endValue: zoom.endValue });
    }
  }

  update(event) {
    Object.assign(this.params, event.params);
    applyAccent(this.element, this.params.accent);
  }

  get candles() {
    return this.mode === "candles";
  }

  get stride() {
    return this.candles ? CANDLE_STRIDE : TICK_STRIDE;
  }

  get count() {
    return this.data.length / this.stride;
  }

  // NOTE: The whole history of a tick chart with a level of detail (web/series.js), else null.
  get span() {
    return this.detail ? this.detail.span : null;
  }

  refine(zoom) {
    if (this.detail && zoom) {
      this.detail.refine(zoom.startValue, zoom.endValue);
    }
  }

  get pageSize() {
    return this.name === "chart" ? CHART_PAGE_SIZE : PAGE_SIZE;
  }

  // NOTE: A terminal that is not connected and has not told this symbol yet is not asked: the view waits for it
  // (followLink) instead of failing.
  async open() {
    if (this.opening) {
      return;
    }
    this.opening = true;
    this.attempt = this.linkKey();
    const waits = this.params.kind === "live" && !this.link.online &&
      !desk.quote(this.params.provider, this.params.symbol);
    try {
      this.info = waits ? null : await api("GET", symbolPath(this.params));
    } catch (error) {
      this.info = null;
      log(`${this.params.symbol}: ${error.message}`, "error");
    } finally {
      this.opening = false;
    }
    if (this.disposed) {
      return;
    } else if (!this.info) {
      this.updateControls();
      this.render(true);
      return;
    }
    const intervals = this.info.intervals || [];
    if (this.info.data === "candles") {
      this.mode = "candles";
      this.timeframe = this.info.timeframe;
    } else {
      this.mode = this.params.mode === "candles" ? "candles" : "ticks";
      this.timeframe = intervals.includes(this.params.timeframe) ? this.params.timeframe :
        DEFAULT_TIMEFRAME;
    }
    this.interval.replaceChildren(...intervals.map((name) => {
      const option = element("option", "", name.toUpperCase());
      option.value = name;
      return option;
    }));
    this.badge.title = this.info.data === "candles" ? "Candle database" : "Tick database";
    this.reload();
  }

  setMode(mode) {
    if (!this.info || this.info.data === "candles" || mode === this.mode) {
      return;
    }
    this.mode = mode;
    this.remember();
    this.reload();
  }

  setTimeframe(timeframe) {
    if (!this.info || timeframe === this.timeframe) {
      return;
    }
    this.timeframe = timeframe;
    this.remember();
    this.reload();
  }

  remember() {
    this.params.mode = this.mode;
    this.params.timeframe = this.timeframe;
    if (this.api && this.api.updateParameters) {
      this.api.updateParameters({ mode: this.mode, timeframe: this.timeframe });
    }
  }

  reload() {
    this.pending.length = 0;
    this.data = EMPTY_SERIES;
    this.reloading = true;
    if (this.detail) {
      this.detail.close();
    }
    // NOTE: A tick chart of a database asks for the ticks its window can show, see web/series.js. A
    // table and a live chart read records page by page.
    this.detail = this.name === "chart" && !this.candles && this.params.kind !== "live" && this.info &&
      this.info.data === "ticks" ? new TickDetail(this) : null;
    this.updateControls();
    if (this.table) {
      this.table.innerHTML = this.candles ?
        "<thead><tr><th>Time (UTC)</th><th>Open</th><th>High</th><th>Low</th><th>Close</th></tr></thead>" :
        "<thead><tr><th>Time (UTC)</th><th>Bid</th><th>Ask</th><th>Spread</th></tr></thead>";
      this.table.append(this.rows);
    }
    this.loadLatest();
  }

  // NOTE: A chart opens with the last month of the history, not with its first records. Candles are
  // read as one page, so short candles reach less far back: a page of them ends at the last record.
  async latestKey() {
    if (this.name !== "chart" || !this.candles || this.params.kind === "live" || !this.info.count) {
      return 0;
    }
    const path = `${symbolPath(this.params)}/range`;
    const range = await seriesCache.get(`${seriesVersion(this.params, this.info)} ${path}`, () => api("GET", path));
    const last = this.info.data === "candles" ? range.last : range.last / 1000000;
    const reach = Math.min(CHART_MONTH / 1000, (this.pageSize - 1) * timeframeSeconds(this.timeframe));
    return Math.max(0, Math.floor(last - reach));
  }

  async loadLatest() {
    const mode = this.mode;
    const timeframe = this.timeframe;
    let from = 0;
    try {
      from = await this.latestKey();
    } catch (error) {
      log(`${this.params.symbol}: ${error.message}`, "error");
    }
    if (mode === this.mode && timeframe === this.timeframe && !this.disposed) {
      await this.load(from, 0, from > 0);
    }
  }

  updateControls() {
    const stored = this.info ? this.info.data : "";
    this.modes.hidden = stored !== "ticks";
    for (const [mode, button] of Object.entries(this.modeButtons)) {
      button.classList.toggle("active", mode === this.mode);
    }
    this.interval.hidden = !this.info || !this.candles;
    this.interval.disabled = this.interval.options.length < 2;
    this.interval.value = this.timeframe;
    this.badge.classList.toggle("live", !!this.info && this.params.kind === "live" && !this.candles &&
      !this.offline);
    this.badge.classList.toggle("offline", this.offline);
    if (this.offline) {
      this.badge.textContent = this.link.label.toLowerCase();
      this.badge.title = this.linkTitle();
    } else if (!this.info) {
      this.badge.textContent = "";
    } else if (this.detail) {
      this.badge.textContent = this.detail.label();
      this.badge.title = this.detail.title();
    } else if (this.params.kind === "live") {
      this.badge.textContent = this.candles ? "candles from ticks" : "live ticks";
      this.badge.title = this.candles ? "Candles made of the ticks of the terminal" : "Ticks of the terminal as they come";
    } else if (stored === "candles") {
      this.badge.textContent = `candles ${this.info.timeframe.toUpperCase()}`;
    } else {
      this.badge.textContent = this.candles ? "candles from ticks" : "ticks";
    }
  }

  fromValue() {
    const text = this.from.value.trim().replace(" ", "T");
    if (!text) {
      return 0;
    }
    const millis = Date.parse(/T/.test(text) ? `${text}Z` : `${text}T00:00:00Z`);
    if (Number.isNaN(millis)) {
      return 0;
    }
    return this.candles ? Math.floor(millis / 1000) : millis * 1000;
  }

  timeAt(index) {
    return this.data[index * this.stride];
  }

  nextKey() {
    if (this.detail) {
      return this.detail.nextKey();
    } else if (this.count === 0) {
      return 0;
    }
    const last = this.timeAt(this.count - 1);
    return this.candles ? Math.floor(last / 1000) + 1 : Math.round(last * 1000) + 1;
  }

  nextIndex() {
    return this.count === 0 ? 0 : this.data[(this.count - 1) * CANDLE_STRIDE + 1] + 1;
  }

  pagePath(from, index = 0) {
    const base = `${symbolPath(this.params)}/${this.candles ? "candles" : "quotes"}?from=${from}` +
      `&count=${this.pageSize}`;
    return this.candles ? `${base}&timeframe=${encodeURIComponent(this.timeframe)}&index=${index}` :
      base;
  }

  async fetchPage(from, index) {
    const mode = this.mode;
    const timeframe = this.timeframe;
    const page = await cachedSeries(this.pagePath(from, index), seriesVersion(this.params, this.info));
    if (page.length % this.stride !== 0) {
      throw new Error(`unexpected response size (${page.byteLength} bytes)`);
    }
    return mode === this.mode && timeframe === this.timeframe ? page : null;
  }

  async load(from, index = 0, latest = false) {
    this.latest = latest;
    if (!this.info) {
      return;
    } else if (this.detail) {
      await this.detail.open(from);
      return;
    }
    this.loading = true;
    let page = EMPTY_SERIES;
    try {
      page = await this.fetchPage(from, index);
      if (page === null) {
        return;
      }
      const what = this.candles ? `${this.timeframe.toUpperCase()} candles` : "ticks";
      const count = page.length / this.stride;
      log(count === 0 ? `${this.params.symbol}: no ${what} after this time.` :
        `${this.params.symbol}: ${count} ${what} from ${this.formatKey(page[0])}.`);
    } catch (error) {
      page = EMPTY_SERIES;
      log(`${this.params.symbol}: ${error.message}`, "error");
    } finally {
      this.loading = false;
    }
    this.data = page;
    this.done = this.count < this.pageSize;
    this.next.disabled = this.done;
    this.digits = priceDigits(this.data, this.stride, this.candles ? 2 : 1);
    this.render(true);
  }

  async append() {
    if (this.loading || this.done || this.count === 0) {
      return;
    }
    this.loading = true;
    let page = EMPTY_SERIES;
    try {
      page = await this.fetchPage(this.nextKey(), this.nextIndex());
    } catch (error) {
      log(`${this.params.symbol}: ${error.message}`, "error");
    } finally {
      this.loading = false;
    }
    if (page === null) {
      return;
    }
    this.done = page.length / this.stride < this.pageSize;
    this.next.disabled = this.done;
    if (page.length === 0) {
      return;
    }
    const zoom = this.chart ? this.chart.getOption().dataZoom[0] : null;
    let data = joinSeries(this.data, page);
    if (data.length > MAX_RECORDS * this.stride) {
      data = data.subarray(data.length - MAX_RECORDS * this.stride);
    }
    this.data = data;
    this.render(false);
    if (zoom) {
      this.chart.dispatchAction({ type: "dataZoom", startValue: zoom.startValue, endValue: zoom.endValue });
    }
  }

  formatKey(time) {
    return seriesKey(time, this.candles, this.timeframe);
  }

  record(index) {
    return seriesRecord(this.data, this.candles, index);
  }

  render(reset) {
    this.reloading = false;
    this.updateControls();
    if (this.name === "chart") {
      this.draw(reset);
      return;
    }
    this.rows.replaceChildren(this.rowsOf(0));
  }

  rowsOf(first) {
    const fragment = document.createDocumentFragment();
    const digits = this.digits;
    for (let index = first; index < this.count; index++) {
      const record = this.record(index);
      const row = element("tr");
      const cells = this.candles ?
        [this.formatKey(record.time), record.open.toFixed(digits), record.high.toFixed(digits),
          record.low.toFixed(digits), record.close.toFixed(digits)] :
        [this.formatKey(record.time), record.bid.toFixed(digits), record.ask.toFixed(digits),
          Math.round((record.ask - record.bid) * 10 ** digits)];
      for (const text of cells) {
        row.append(element("td", "", String(text)));
      }
      fragment.append(row);
    }
    return fragment;
  }

  // NOTE: A live table gets only the rows of the new ticks; the oldest rows leave when the limit is passed.
  appendRows(added) {
    this.updateControls();
    this.rows.append(this.rowsOf(Math.max(0, this.count - added)));
    while (this.rows.childElementCount > this.count) {
      this.rows.firstElementChild.remove();
    }
  }

  palette() {
    const style = getComputedStyle(this.element);
    const value = (name, fallback) => style.getPropertyValue(name).trim() || fallback;
    return {
      text: value("--muted", "#8b8b8b"), grid: value("--grid", "rgba(128,128,128,0.15)"),
      bid: chartOptions.bidColor || value("--bid", "#4fc1ff"),
      ask: chartOptions.askColor || value("--ask", "#f48771"),
      mid: chartOptions.midColor || chartOptions.bidColor || value("--bid", "#4fc1ff"),
      up: value("--up", "#26a69a"), down: value("--down", "#ef5350"),
      rise: chartOptions.upColor || value("--up", "#26a69a"),
      fall: chartOptions.downColor || value("--down", "#ef5350"),
      background: value("--mb-card", "#252526"), border: value("--border-strong", "#444"),
      strong: value("--text", "#cccccc"), accent: value("--mb-accent", "#0078d4"),
      warning: value("--warning-color", "#cca700"), error: value("--error-color", "#f14c4c"),
      success: value("--success-color", "#2ea043"),
      font: value("--font", "system-ui, sans-serif"), mono: value("--mono", "monospace"),
    };
  }

  draw(reset = true) {
    if (this.study) {
      this.study.draw(reset);
    }
  }

  menu() {
    const other = this.name === "chart" ? "quotes" : "chart";
    const items = [
      { label: "Reload", action: () => this.open() },
      { label: other === "chart" ? "Open Chart" : "Open Quotes Table", action: () => openSymbol(other, this.params) },
    ];
    if (this.params.kind === "live") {
      const target = { terminal: this.params.provider, symbol: this.params.symbol };
      items.unshift({ label: "New Order…", shortcut: keybindings.label("trade.newOrder"),
        action: () => openOrderDialog(target) },
        { label: "Attach Robot…", action: () => openAttachDialog(target) }, "-");
    } else {
      items.push(...demoOnly({ label: "New Test Run…", action: () => openRunDialog({ provider: this.params.provider,
        symbol: this.params.symbol }) }));
      if (this.strip && this.params.kind === "test") {
        items.unshift({ label: "Attach Robot…", action: () => this.strip.attach() }, "-");
      }
    }
    if (this.info && this.info.data === "ticks") {
      items.push({ label: this.candles ? "Show Ticks" : "Show Candles",
        action: () => this.setMode(this.candles ? "ticks" : "candles") });
    }
    if (this.candles) {
      items.push({ label: "Candle Style", submenu: candleStyleItems });
    }
    if (this.study) {
      items.push("-", { label: "Add Indicator…", action: () => openIndicatorPicker(this.study, this.indicatorButton) },
        { label: "Chart Options", submenu: () => chartOptionItems(this.study) });
    }
    items.push("-", ...panelLayoutItems(dock.getPanel(this.id)));
    return items;
  }

  dispose() {
    this.disposed = true;
    clearTimeout(this.redrawTimer);
    if (this.detail) {
      this.detail.close();
    }
    if (this.stopLive) {
      this.stopLive();
    }
    if (this.stopLink) {
      this.stopLink();
    }
    if (this.observer) {
      this.observer.disconnect();
    }
    for (const stop of this.stopMarks || []) {
      stop();
    }
    if (this.strip) {
      this.strip.dispose();
    }
    if (this.study) {
      this.study.dispose();
    }
    this.chart = null;
    views.delete(this.id);
  }
}

class OutputView {
  constructor() {
    this.name = "output";
    this.element = element("div", "view output");
    this.list = element("div", "output-list");
    this.element.append(this.list);
    this.element.addEventListener("contextmenu", (event) => {
      const row = event.target.closest(".output-line");
      const selected = this.selectedText();
      menus.context(event, () => [
        { label: "Copy", shortcut: "Ctrl+C", disabled: selected === "",
          action: () => this.copy(selected) },
        { label: "Copy Line", disabled: !row, action: () => this.copy(row.textContent) },
        { label: "Copy All", disabled: state.logs.length === 0,
          action: () => this.copy(state.logs.map((line) => `${line.time} ${line.text}`).join("\n")) },
        "-",
        { label: "Clear Output", action: () => {
          state.logs = [];
          eachView("output", (view) => view.render());
        } },
        "-",
        ...panelLayoutItems(dock.getPanel(this.id)),
      ]);
    });
  }

  init(parameters) {
    this.id = parameters.api.id;
    views.set(this.id, this);
    this.render();
  }

  render() {
    const fragment = document.createDocumentFragment();
    for (const line of state.logs) {
      const row = element("div", `output-line ${line.level}`);
      row.append(element("span", "output-time", line.time), " ", element("span", "", line.text));
      fragment.append(row);
    }
    this.list.replaceChildren(fragment);
    this.list.scrollTop = this.list.scrollHeight;
  }

  selectedText() {
    const selection = this.element.ownerDocument.getSelection();
    if (!selection || selection.isCollapsed || !this.list.contains(selection.anchorNode) ||
        !this.list.contains(selection.focusNode)) {
      return "";
    }
    return selection.toString();
  }

  // NOTE: The copied text is not repeated in the log: it may be the whole output. The clipboard of
  // the window of the view is taken, because a popped out view has its own focused document.
  copy(text) {
    const clipboard = this.element.ownerDocument.defaultView.navigator.clipboard;
    const count = text.split("\n").length;
    const lines = count === 1 ? "1 line" : `${count} lines`;
    if (!clipboard) {
      log("Clipboard is not available.", "error");
      return;
    }
    clipboard.writeText(text).then(() => log(`Copied ${lines} of the output.`),
      (error) => log(`Clipboard is not available: ${error.message}`, "error"));
  }

  dispose() {
    views.delete(this.id);
  }
}

// NOTE: A view and its tab are made in any order: whichever comes second marks the tab.
function markTab(id) {
  const tab = tabs.get(id);
  const view = views.get(id);
  if (tab && view && view.link) {
    tab.setOffline(view.offline, view.linkTitle());
  }
}

class TabView {
  constructor() {
    this.element = element("div", "mb-tab");
    this.icon = element("span", "mb-tab-icon codicon");
    this.label = element("span", "mb-tab-label");
    this.close = iconButton("close", "Close (Ctrl+Alt+W)", () => this.api.close());
    this.close.classList.add("mb-tab-close");
    this.close.addEventListener("pointerdown", (event) => event.stopPropagation());
    this.element.append(this.icon, this.label, this.close);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => tabMenu(dock.getPanel(this.api.id))));
    this.element.addEventListener("auxclick", (event) => {
      if (event.button === 1) {
        this.api.close();
      }
    });
  }

  init(parameters) {
    this.api = parameters.api;
    const [kind, name] = parameters.api.id.split(":");
    const glyph = kind === "side" && SIDE_VIEWS[name] ? SIDE_VIEWS[name].icon : TAB_ICONS[kind];
    this.glyph = glyph;
    this.icon.hidden = !glyph;
    if (glyph) {
      this.icon.classList.add(`codicon-${glyph}`);
    }
    this.label.textContent = parameters.title || parameters.api.title || "";
    if (kind === "side") {
      this.element.title = this.label.textContent;
    }
    this.subscription = parameters.api.onDidTitleChange((event) => {
      this.label.textContent = event.title;
    });
    tabs.set(parameters.api.id, this);
    applyAccent(this.element, parameters.params && parameters.params.accent);
    markTab(parameters.api.id);
  }

  // NOTE: The tab of a view whose terminal is not connected: the icon of a broken connection in the warning
  // color and the reason as a hint.
  setOffline(offline, title) {
    if (!this.glyph) {
      return;
    }
    this.element.classList.toggle("offline", offline);
    this.icon.classList.toggle(`codicon-${this.glyph}`, !offline);
    this.icon.classList.toggle(`codicon-${OFFLINE_ICON}`, offline);
    this.element.title = title;
  }

  update(event) {
    if (event.params && "accent" in event.params) {
      applyAccent(this.element, event.params.accent);
    }
  }

  dispose() {
    if (this.subscription) {
      this.subscription.dispose();
    }
    if (tabs.get(this.api.id) === this) {
      tabs.delete(this.api.id);
    }
  }
}

class HeaderActions {
  constructor() {
    this.element = element("div", "header-actions");
  }

  init(props) {
    this.group = props.group;
    this.groupApi = props.api;
    this.maximize = iconButton("maximize", "Maximize group", () => toggleMaximize(this.group.activePanel));
    this.extra = element("span", "view-actions");
    this.owner = null;
    this.windowButtons = element("span", "popout-controls");
    this.windowButtons.hidden = true;
    for (const [name, title] of [["minimize", "Minimize"], ["maximize", "Maximize"], ["close", "Close Window"]]) {
      const button = element("button", `window-control window-${name}`);
      button.type = "button";
      button.title = title;
      button.setAttribute("aria-label", title);
      button.dataset.window = name;
      button.append(element("span", `codicon codicon-chrome-${name}`));
      button.addEventListener("click", (event) => {
        event.stopPropagation();
        const controls = popouts.controls(this.group);
        if (controls) {
          controls.post(name);
        }
      });
      this.windowButtons.append(button);
    }
    this.element.append(this.extra,
      iconButton("split", "Split Right (Ctrl+\\)", () => splitPanel(this.group.activePanel, "right")),
      this.maximize,
      iconButton("more", "More actions…", (event) => {
        const rect = event.currentTarget.getBoundingClientRect();
        menus.context({ preventDefault() {}, stopPropagation() {}, target: event.currentTarget, clientX: rect.left,
          clientY: rect.bottom }, () => tabMenu(this.group.activePanel));
      }),
      this.windowButtons);
    this.refresh();
    this.subscription = dock.onDidMaximizedGroupChange ? dock.onDidMaximizedGroupChange(() => this.refresh()) : null;
  }

  // NOTE: The buttons of a side bar view sit in the header of its group while its tab is the open one.
  refresh() {
    const maximized = this.group.api.isMaximized();
    setIcon(this.maximize, maximized ? "restore" : "maximize");
    this.maximize.title = maximized ? "Restore group" : "Maximize group";
    this.maximize.hidden = this.group.api.location.type === "popout";
    const controls = popouts.controls(this.group);
    this.windowButtons.hidden = !controls;
    if (controls) {
      const button = this.windowButtons.querySelector("[data-window=maximize]");
      button.firstChild.className = `codicon codicon-chrome-${controls.maximized ? "restore" : "maximize"}`;
      button.title = controls.maximized ? "Restore" : "Maximize";
    }
    const panel = this.group.activePanel;
    const owner = panel && isSidePanel(panel) ? views.get(panel.id) || null : null;
    if (owner !== this.owner) {
      this.owner = owner;
      this.extra.replaceChildren(...(owner ? owner.actions : []));
    }
  }

  dispose() {
    if (this.subscription) {
      this.subscription.dispose();
    }
  }
}

// NOTE: An editor area without tabs shows the sign of the program and the commands to start with, as
// in VS Code. A small area drops the sign first, then the commands (container queries of style.css).
class Watermark {
  constructor() {
    this.element = element("div", "watermark");
    const sign = element("img", "watermark-sign");
    sign.src = "icon.svg";
    sign.alt = "";
    sign.draggable = false;
    const list = element("div", "watermark-commands");
    for (const id of WATERMARK_COMMANDS) {
      const item = command(id);
      const row = element("button", "watermark-row");
      row.type = "button";
      row.append(element("span", "watermark-label", item.label.replace("…", "")),
        keybindings.keyLabel(id, "keycap"));
      row.addEventListener("click", () => runCommand(id));
      list.append(row);
    }
    this.element.append(sign, list);
  }

  init() {
  }
}

function applyAccent(target, accent) {
  if (accent) {
    target.style.setProperty("--accent", accent);
    target.classList.add("accented");
  } else {
    target.style.removeProperty("--accent");
    target.classList.remove("accented");
  }
}

function setAccent(panel, accent) {
  if (!panel) {
    return;
  }
  panel.api.updateParameters({ accent });
  const tab = tabs.get(panel.id);
  if (tab) {
    applyAccent(tab.element, accent);
  }
  const view = views.get(panel.id);
  if (view) {
    applyAccent(view.element, accent);
  }
  scheduleSave();
}

function panelLayoutItems(panel) {
  if (!panel) {
    return [];
  }
  const accent = panelParams(panel).accent || "";
  const canSplit = isSymbolPanel(panel) || panel.group.panels.length > 1;
  const maximized = panel.api.isMaximized();
  const floating = panel.api.location && panel.api.location.type === "floating";
  const popout = panel.api.location && panel.api.location.type === "popout";
  return [
    ...Object.keys(SIDES).map((side) => ({ label: SIDES[side].label, disabled: !canSplit,
      shortcut: side === "right" ? keybindings.label("window.splitRight") :
        side === "down" ? keybindings.label("window.splitDown") : "",
      action: () => splitPanel(panel, side) })),
    "-",
    { label: maximized ? "Restore Group" : "Maximize Group", shortcut: keybindings.label("window.maximize"),
      action: () => toggleMaximize(panel) },
    { label: floating ? "Dock Floating Window" : "Move to Floating Window",
      action: () => floating ? dockPanel(panel) : floatPanel(panel) },
    { label: popout ? "Move to Main Window" : "Move to New Window", hidden: !popouts.supported(),
      action: () => popout ? popouts.dockBack(panel) : popouts.detach(panel) },
    "-",
    { label: "Color", submenu: ACCENTS.map(([label, color]) => ({ label, checked: accent === color,
      swatch: color || "currentColor", action: () => setAccent(panel, color) })) },
  ];
}

function tabMenu(panel) {
  if (!panel) {
    return [{ label: "No panel", disabled: true }];
  }
  const group = panel.group;
  const items = [
    { label: "Close", shortcut: keybindings.label("window.close"), action: () => panel.api.close() },
    { label: "Close Others", disabled: group.panels.length < 2, action: () => closeOthers(panel) },
    { label: "Close All in Group", action: () => closeGroup(group) },
    "-",
    ...panelLayoutItems(panel),
  ];
  if (isSymbolPanel(panel)) {
    const params = panelParams(panel);
    const other = panelName(panel) === "chart" ? "quotes" : "chart";
    items.push("-", { label: other === "chart" ? "Open Chart" : "Open Quotes Table",
      action: () => openSymbol(other, params) }, { label: "Reload", action: () => views.get(panel.id).load(0) });
  }
  return items;
}

function closeOthers(panel) {
  for (const other of [...panel.group.panels]) {
    if (other !== panel) {
      other.api.close();
    }
  }
}

function closeGroup(group) {
  for (const panel of [...group.panels]) {
    panel.api.close();
  }
}

function toggleMaximize(panel) {
  if (!panel) {
    return;
  }
  if (panel.api.isMaximized()) {
    panel.api.exitMaximized();
  } else {
    panel.api.maximize();
  }
  refreshHeaders();
}

function refreshHeaders() {
  for (const node of document.querySelectorAll(".header-actions")) {
    if (node.actions) {
      node.actions.refresh();
    }
  }
}

function floatPanel(panel) {
  if (!panel) {
    return;
  }
  const rect = byId("dock").getBoundingClientRect();
  dock.addFloatingGroup(panel, { position: { left: Math.max(40, rect.width / 2 - 300), top: 60 },
    width: 600, height: 380 });
}

function dockPanel(panel) {
  const target = editorGroup(panel.group);
  if (target) {
    panel.api.moveTo({ group: target });
  } else {
    panel.api.moveTo({ group: panel.group, position: "right" });
  }
}

function splitPanel(panel, side) {
  if (!panel) {
    return;
  }
  const info = SIDES[side];
  if (isSymbolPanel(panel)) {
    const params = { ...panelParams(panel) };
    addSymbolPanel(panelName(panel), params, { referencePanel: panel, direction: info.direction });
  } else if (panel.group.panels.length > 1) {
    panel.api.moveTo({ group: panel.group, position: info.position });
  } else {
    log(`“${panel.title}” is the only panel in its group: drag another tab here to split it.`);
  }
}

const SIDE_DROPS = { left: "left", right: "right", top: "above", bottom: "below" };

function sideId(view) {
  return SIDE_PREFIX + view;
}

function isSidePanel(panel) {
  return panel.id.startsWith(SIDE_PREFIX);
}

function sidePanels() {
  return dock.panels.filter(isSidePanel);
}

// NOTE: A side bar is a group in the grid that holds views of the side bar and nothing else. Its
// views are panels like any other: they are dragged to other groups, split and floated.
function isSideGroup(group) {
  return group.api.location.type === "grid" && group.panels.length !== 0 && group.panels.every(isSidePanel);
}

function sideGroups() {
  return dock.groups.filter(isSideGroup);
}

// NOTE: With a view: the side bar that view joins when it is shown anew. The inspector of a scheme stands at
// the right edge of the window, across the charts from the other views: it does not join their side bar, and
// they do not join its one.
function sideGroup(view) {
  const apart = (group) => group.panels.some((panel) => panel.id === sideId(INSPECTOR_VIEW));
  const groups = sideGroups().filter((group) => view === undefined || apart(group) === (view === INSPECTOR_VIEW));
  return groups.find((group) => group.api.isVisible) || groups[0] || null;
}

function sideOpen() {
  return sideGroups().some((group) => group.api.isVisible);
}

// NOTE: Dockview does not report a group that was hidden or shown as a change of the layout.
function setGroupVisible(group, visible) {
  if (group.api.isVisible !== visible) {
    group.api.setVisible(visible);
    scheduleSave();
    refreshHeaders();
    syncGroups();
  }
}

// NOTE: The side bar that is the whole left column of the window, if there is one.
function leftSideGroup() {
  const frame = byId("dock").getBoundingClientRect();
  return sideGroups().find((group) => {
    const rect = group.element.getBoundingClientRect();
    return rect.width !== 0 && rect.left - frame.left < 2 && frame.height - rect.height < 2;
  }) || null;
}

function isChromePanel(panel) {
  return isSidePanel(panel) || BOTTOM_IDS.includes(panel.id);
}

function bottomGroup() {
  return dock.groups.find((group) => group.api.location.type === "grid" &&
    group.panels.some((panel) => BOTTOM_IDS.includes(panel.id))) || null;
}

function isEditorGroup(group) {
  return group.api.location.type === "grid" && !group.panels.some(isChromePanel);
}

function editorGroup(exclude) {
  const active = dock.activePanel;
  if (active && active.group !== exclude && isEditorGroup(active.group)) {
    return active.group;
  }
  return dock.groups.find((group) => group !== exclude && isEditorGroup(group)) || null;
}

function editorPosition() {
  const group = editorGroup(null);
  if (group) {
    return { referenceGroup: group };
  }
  const bottom = bottomGroup();
  if (bottom) {
    return { referenceGroup: bottom, direction: "above" };
  }
  const side = sideGroup();
  if (side) {
    return { referenceGroup: side, direction: "right" };
  }
  return undefined;
}

function symbolTitle(name, params) {
  const owner = params.kind === "live" ? terminalName(params.provider) : desk.providerName(params.provider);
  return name === "chart" ? `${symbolLabel(params.symbol)} · ${owner}` : `${symbolLabel(params.symbol)} quotes`;
}

function addSymbolPanel(name, params, position, floating) {
  const id = `${name}:${params.kind}/${params.provider}/${params.symbol}:` +
    `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  const options = { id, component: name, tabComponent: "tab", title: symbolTitle(name, params),
    params: { kind: params.kind, provider: params.provider, symbol: params.symbol, accent: params.accent || "" } };
  if (floating) {
    options.floating = { width: 640, height: 400 };
  } else if (position) {
    options.position = position;
  }
  return dock.addPanel(options);
}

function openSymbol(name, params, options) {
  const settings = options || {};
  state.selected = { kind: params.kind, provider: params.provider, symbol: params.symbol };
  renderNavigators();
  if (!settings.fresh) {
    for (const panel of dock.panels) {
      if (panelName(panel) === name && sameSymbol(panelParams(panel), params)) {
        const before = panelWave.front();
        panel.api.setActive();
        return panelWave.play(panel, before);
      }
    }
  }
  if (settings.floating) {
    return addSymbolPanel(name, params, undefined, true);
  }
  if (settings.side) {
    const reference = editorGroup(null);
    const direction = SIDES[settings.side].direction;
    return addSymbolPanel(name, params, reference ? { referenceGroup: reference, direction } : { direction });
  }
  return addSymbolPanel(name, params, editorPosition());
}

// NOTE: A page that is open already gets the wave (panelWave): nothing else may tell where it is. A page that is
// opened anew shows itself.
function openPage(id, component, title, params) {
  const existing = dock.getPanel(id);
  if (existing) {
    const before = panelWave.front();
    existing.api.setActive();
    return panelWave.play(existing, before);
  }
  return dock.addPanel({ id, component, tabComponent: "tab", title, params: params || {},
    position: editorPosition() });
}

function openRobot(id) {
  const worker = desk.instance(id);
  return worker ? openPage(`robot:${id}`, "robot", desk.instanceTitle(worker), { instance: id }) : null;
}

function openRun(id) {
  return openPage(`run:${id}`, "run", `Run #${id}`, { run: id });
}

function showUnique(id) {
  return BOTTOM_IDS.includes(id) ? showBottom(id) : openPage("home", "home", "Home");
}

function sideShown(view) {
  const panel = dock.getPanel(sideId(view));
  return !!panel && panel.api.isVisible && panel.group.api.isVisible;
}

function sideView() {
  const panel = sidePanels().find((item) => item.api.isVisible && item.group.api.isVisible);
  return panel ? panel.id.slice(SIDE_PREFIX.length) : "";
}

function addSidePanel(view, position) {
  return dock.addPanel({ id: sideId(view), component: "side", tabComponent: "tab", title: SIDE_VIEWS[view].title,
    params: { view }, position });
}

// NOTE: A command or a link shows a view with showSide: the wave runs over it (panelWave), also when it was in
// front already; with the option waveStill only then. raiseSide only puts the view in its place.
function showSide(name) {
  const before = panelWave.front();
  return panelWave.play(raiseSide(name), before);
}

function raiseSide(name) {
  const view = SIDE_VIEWS[name] ? name : SIDE_VIEWS[storageGet(SIDE_VIEW_KEY)] ? storageGet(SIDE_VIEW_KEY) :
    "market";
  const existing = dock.getPanel(sideId(view));
  if (existing) {
    setGroupVisible(existing.group, true);
    existing.api.setActive();
    return existing;
  }
  if (view !== INSPECTOR_VIEW) {
    storageSet(SIDE_VIEW_KEY, view);
  }
  const group = sideGroup(view);
  if (group) {
    setGroupVisible(group, true);
    return addSidePanel(view, { referenceGroup: group });
  }
  const panel = addSidePanel(view, dock.groups.length === 0 ? undefined :
    { direction: view === INSPECTOR_VIEW ? "right" : "left" });
  panel.api.group.api.setSize({ width: SIDEBAR_WIDTH });
  syncGroups();
  return panel;
}

// NOTE: The inspector comes up with the scheme of that robot: the chips of the robots of schemes on a chart
// open it.
function showInspector(robot) {
  const panel = showSide(INSPECTOR_VIEW);
  const view = views.get(panel.id);
  if (view && robot) {
    view.choose(robot);
  }
  return panel;
}

// NOTE: A view of the side bar goes where its button of the activity bar was dropped: among the tabs of
// a group (center), next to the group (an edge) or, without a group, to an edge of the whole dock.
function placeSide(view, group, zone) {
  if (!SIDE_VIEWS[view]) {
    return null;
  }
  let panel = dock.getPanel(sideId(view));
  if (!group) {
    if (panel) {
      panel.api.close();
    }
    panel = addSidePanel(view, { direction: SIDE_DROPS[zone] });
    if (zone === "left" || zone === "right") {
      panel.api.group.api.setSize({ width: SIDEBAR_WIDTH });
    }
  } else if (!panel) {
    panel = addSidePanel(view, zone === "center" ? { referenceGroup: group } :
      { referenceGroup: group, direction: SIDE_DROPS[zone] });
  } else if (panel.group !== group || (zone !== "center" && group.panels.length > 1)) {
    panel.api.moveTo({ group, position: zone });
  }
  storageSet(SIDE_VIEW_KEY, view);
  setGroupVisible(panel.group, true);
  panel.api.setActive();
  scheduleSave();
  refreshHeaders();
  syncGroups();
  return panel;
}

// NOTE: With a name: the view is shown, or put away when it is the one in front. A view alone in its
// side bar is hidden with it and keeps its place, a view among other tabs is closed. Without a name
// every side bar is hidden or shown again.
function toggleSide(name) {
  if (name) {
    const panel = dock.getPanel(sideId(name));
    if (!sideShown(name)) {
      showSide(name);
    } else if (isSideGroup(panel.group) && panel.group.panels.length === 1) {
      setGroupVisible(panel.group, false);
    } else {
      panel.api.close();
    }
    return;
  }
  const groups = sideGroups();
  if (groups.length === 0) {
    raiseSide("");
    return;
  }
  const visible = sideOpen();
  for (const group of groups) {
    setGroupVisible(group, !visible);
  }
}

function addBottomPanel(id, position) {
  const title = BOTTOM_PANELS.find(([key]) => key === id)[1];
  return dock.addPanel({ id, component: id, tabComponent: "tab", title, position });
}

function showBottom(id) {
  const before = panelWave.front();
  return panelWave.play(raiseBottom(id), before);
}

function raiseBottom(id) {
  const existing = dock.getPanel(id);
  if (existing) {
    existing.api.setActive();
    return existing;
  }
  const group = bottomGroup();
  if (group) {
    return addBottomPanel(id, { referenceGroup: group });
  }
  // NOTE: The panel must lie under every editor column but not under a side bar at the left edge:
  // that side bar is taken out, the panel is added at the bottom edge, then the side bar comes back.
  const hidden = sideGroups().filter((group) => !group.api.isVisible);
  hidden.forEach((group) => group.api.setVisible(true));
  const side = leftSideGroup();
  const names = side ? side.panels.map((item) => item.id.slice(SIDE_PREFIX.length)) : [];
  const shown = side && side.activePanel ? side.activePanel.id.slice(SIDE_PREFIX.length) : "";
  const width = side ? side.api.width : 0;
  const closed = hidden.includes(side);
  for (const item of side ? [...side.panels] : []) {
    item.api.close();
  }
  const editor = side ? null : editorGroup(null);
  const panel = addBottomPanel(id, editor ? { referenceGroup: editor, direction: "below" } :
    dock.groups.length === 0 ? undefined : { direction: "below" });
  panel.api.group.api.setSize({ height: PANEL_HEIGHT });
  if (names.length !== 0) {
    names.forEach((view, index) => addSidePanel(view, index === 0 ? { direction: "left" } :
      { referencePanel: sideId(names[0]) }));
    dock.getPanel(sideId(shown || names[0])).api.setActive();
    dock.getPanel(sideId(names[0])).group.api.setSize({ width: width || SIDEBAR_WIDTH });
    if (closed) {
      dock.getPanel(sideId(names[0])).group.api.setVisible(false);
    }
    panel.api.setActive();
  }
  hidden.filter((group) => group !== side).forEach((group) => group.api.setVisible(false));
  syncGroups();
  return panel;
}

function toggleBottom() {
  const group = bottomGroup();
  if (group) {
    for (const panel of [...group.panels]) {
      if (BOTTOM_IDS.includes(panel.id)) {
        panel.api.close();
      }
    }
    return;
  }
  for (const [id] of BOTTOM_PANELS) {
    raiseBottom(id);
  }
  dock.getPanel("positions").api.setActive();
}

function toggleUnique(id) {
  const existing = dock.getPanel(id);
  if (existing && existing.api.isGroupActive && existing.api.isActive) {
    existing.api.close();
  } else {
    showUnique(id);
  }
}

function syncGroups() {
  for (const group of dock.groups) {
    const side = group.panels.length !== 0 && group.panels.every(isSidePanel);
    const bottom = group.panels.some((panel) => BOTTOM_IDS.includes(panel.id));
    group.element.classList.toggle("side-group", side);
    group.element.classList.toggle("bottom-group", bottom);
    group.element.classList.toggle("empty-group", group.panels.length === 0);
    if (group.locked) {
      group.locked = false;
    }
  }
  if (typeof workbench !== "undefined") {
    workbench.refresh();
  }
}

// NOTE: The editor area never collapses. Dockview keeps every group that lost its last tab
// (closeEmptyGroups: false), and after each change of the layout the empty groups are removed here,
// except the last group of editors: when no group of the grid holds only editors any more (the last
// tab was closed, dragged into the bottom panel or floated), it stays in its place with its size and
// shows the watermark. A group that once held editors counts as one, so a side view dropped into the
// empty area and taken away again does not collapse it either.
function sweepGroups(event) {
  if (sweeping) {
    return;
  }
  const editors = dock.groups.filter((group) => isEditorGroup(group) && group.panels.length !== 0);
  editors.forEach((group) => editorGroups.add(group));
  const empty = dock.groups.filter((group) => group.panels.length === 0);
  if (event.kind === "load") {
    empty.forEach((group) => editorGroups.add(group));
  }
  centerGroup = editors.length !== 0 ? null : [centerGroup, ...empty].find((group) => empty.includes(group) &&
    isEditorGroup(group) && editorGroups.has(group)) || null;
  sweeping = true;
  try {
    for (const group of empty) {
      if (group !== centerGroup) {
        dock.removeGroup(group);
      }
    }
  } finally {
    sweeping = false;
  }
}

function defaultLayout() {
  dock.clear();
  const side = addSidePanel("market");
  dock.addPanel({ id: "home", component: "home", tabComponent: "tab", title: "Home",
    position: { referencePanel: side.id, direction: "right" } });
  BOTTOM_PANELS.forEach(([id], index) => addBottomPanel(id, index === 0 ?
    { referencePanel: "home", direction: "below" } : { referencePanel: BOTTOM_IDS[0] }));
  side.api.group.api.setSize({ width: SIDEBAR_WIDTH });
  dock.getPanel(BOTTOM_IDS[0]).api.group.api.setSize({ height: PANEL_HEIGHT });
  dock.getPanel(BOTTOM_IDS[0]).api.setActive();
  dock.getPanel("home").api.setActive();
  syncGroups();
}

// NOTE: Until 2026-11-29 the side bar was one locked panel that swapped its view. A layout saved
// then is read as the same layout with that view as an ordinary panel.
function migrateLayout(layout) {
  const old = layout && layout.panels ? layout.panels[OLD_SIDE_ID] : null;
  if (!old) {
    return layout;
  }
  const view = old.params && SIDE_VIEWS[old.params.view] ? old.params.view : "market";
  const id = sideId(view);
  delete layout.panels[OLD_SIDE_ID];
  layout.panels[id] = { id, contentComponent: "side", tabComponent: "tab", title: SIDE_VIEWS[view].title,
    params: { view } };
  const rename = (data) => {
    data.views = data.views.map((name) => name === OLD_SIDE_ID ? id : name);
    data.activeView = data.activeView === OLD_SIDE_ID ? id : data.activeView;
    delete data.locked;
  };
  const walk = (node) => {
    if (node.type === "leaf") {
      rename(node.data);
    } else {
      node.data.forEach(walk);
    }
  };
  walk(layout.grid.root);
  for (const group of [...(layout.floatingGroups || []), ...(layout.popoutGroups || [])]) {
    rename(group.data);
  }
  return layout;
}

function restoreLayout() {
  const saved = storageGet(LAYOUT_KEY);
  if (saved) {
    try {
      dock.fromJSON(popouts.adapt(migrateLayout(JSON.parse(saved))));
      if (dock.panels.length !== 0) {
        syncGroups();
        return;
      }
    } catch (error) {
      console.warn("metabox: saved layout ignored", error);
    }
  }
  defaultLayout();
}

function saveLayout() {
  clearTimeout(saveTimer);
  try {
    storageSet(LAYOUT_KEY, JSON.stringify(dock.toJSON()));
  } catch (error) {
    console.warn("metabox: layout not saved", error);
  }
}

function scheduleSave() {
  clearTimeout(saveTimer);
  if (!layoutFrozen) {
    saveTimer = setTimeout(saveLayout, 300);
  }
}

function resetLayout() {
  storageSet(LAYOUT_KEY, null);
  defaultLayout();
  log("Layout reset.");
}

function themeLabel(key) {
  const found = themes.find(key);
  return found ? found.label : key;
}

function systemTheme() {
  return systemDark && !systemDark.matches ? DEFAULT_LIGHT_THEME : DEFAULT_THEME;
}

// NOTE: Until the user picks a theme the window follows the light or dark mode of the system.
// Before the choice was stored, every start wrote the old default theme under OLD_THEME_KEY: that
// value is not a choice of the user, any other one is.
function storedTheme() {
  const stored = storageGet(THEME_KEY);
  if (stored) {
    return stored;
  }
  const old = storageGet(OLD_THEME_KEY);
  storageSet(OLD_THEME_KEY, null);
  if (old && old !== DEFAULT_THEME) {
    storageSet(THEME_KEY, old);
    return old;
  }
  return DEFAULT_THEME_CHOICE;
}

function onTheme(listener) {
  themeListeners.add(listener);
  return () => themeListeners.delete(listener);
}

// NOTE: A key that is not known yet (a shipped VS Code theme on the first start) stays stored:
// it is applied when the theme files are read.
function applyTheme(key) {
  const system = key === SYSTEM_THEME;
  const entry = themes.find(system ? systemTheme() : key) || themes.find(systemTheme()) ||
    themes.find(DEFAULT_THEME);
  const theme = entry.dock;
  state.theme = entry.key;
  state.themeChoice = system ? SYSTEM_THEME : entry.key;
  themes.paint(entry);
  document.body.className = themes.bodyClass(entry);
  byId("status-theme-label").textContent = system ? `${entry.label} (System)` : entry.label;
  byId("status-theme").title = system ? `Color theme: ${entry.label}, follows the ${entry.scheme} mode of the ` +
    "system" : `Color theme: ${entry.label}`;
  if (system) {
    storageSet(THEME_KEY, null);
  } else if (entry.key === key) {
    storageSet(THEME_KEY, state.theme);
  }
  if (window.metaboxGui && window.metaboxGui.post) {
    window.metaboxGui.post(`theme:${system ? "system" : entry.scheme}`);
  }
  for (const listener of themeListeners) {
    listener();
  }
  if (dock) {
    dock.updateOptions({ theme });
    requestAnimationFrame(() => {
      eachView("chart", (view) => view.draw(false));
      for (const view of views.values()) {
        if (view.recolor) {
          view.recolor();
        }
      }
    });
  }
}

function parseColor(text) {
  const value = String(text || "").trim();
  let match = /^#([0-9a-f]{3})$/i.exec(value);
  if (match) {
    return match[1].split("").map((digit) => parseInt(digit + digit, 16));
  }
  match = /^#([0-9a-f]{6})/i.exec(value);
  if (match) {
    return [0, 2, 4].map((offset) => parseInt(match[1].slice(offset, offset + 2), 16));
  }
  match = /^rgba?\(\s*([\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)/i.exec(value);
  return match ? match.slice(1, 4).map(Number) : null;
}

function hexColor(color) {
  const source = parseColor(color) || [0, 0, 0];
  return `#${source.map((value) => Math.round(value).toString(16).padStart(2, "0")).join("")}`;
}

function mixColor(color, target, amount) {
  const source = parseColor(color);
  const other = parseColor(target);
  if (!source || !other) {
    return color;
  }
  return `rgb(${source.map((value, index) => Math.round(value + (other[index] - value) * amount)).join(",")})`;
}

function alphaColor(color, alpha) {
  const source = parseColor(color);
  return source ? `rgba(${source.join(",")},${alpha})` : color;
}

function candleTone(style, colors, color) {
  const base = style === "mono" ? colors.text : style === "pastel" ? mixColor(color, "#ffffff", 0.35) : color;
  const result = { color: base, wick: base };
  if (style === "gradient" || style === "capsule") {
    result.wick = mixColor(base, colors.text, 0.3);
    result.fill = new echarts.graphic.LinearGradient(0, 0, 0, 1, [
      { offset: 0, color: mixColor(base, "#ffffff", 0.22) },
      { offset: 1, color: mixColor(base, "#000000", 0.22) },
    ]);
  } else if (style === "glass") {
    result.wick = mixColor(base, colors.text, 0.2);
    result.fill = new echarts.graphic.LinearGradient(0, 0, 1, 0, [
      { offset: 0, color: mixColor(base, "#ffffff", 0.45) },
      { offset: 0.38, color: mixColor(base, "#ffffff", 0.12) },
      { offset: 0.4, color: base },
      { offset: 1, color: mixColor(base, "#000000", 0.3) },
    ]);
  } else if (style === "neon") {
    result.fill = alphaColor(base, 0.2);
  } else if (style === "pastel") {
    result.wick = alphaColor(base, 0.7);
  }
  return result;
}

function candleRenderer(style, colors) {
  const ratio = window.devicePixelRatio || 1;
  const pixel = 1 / ratio;
  const line = Math.max(1, Math.round(ratio)) / ratio;
  const snap = (value) => Math.round(value * ratio) / ratio;
  const crisp = (value) => (Math.floor(value * ratio) + 0.5) / ratio;
  const tone = { up: candleTone(style, colors, colors.rise || colors.up),
    down: candleTone(style, colors, colors.fall || colors.down) };
  const glow = (color) => style === "neon" ? { shadowBlur: 6, shadowColor: color } : {};
  const stroke = (color) => ({ stroke: color, lineWidth: line, ...glow(color) });
  const segment = (x1, y1, x2, y2, color) => ({ type: "line", silent: true, shape: { x1, y1, x2, y2 },
    style: stroke(color) });
  return (params, api) => {
    const index = api.value("index");
    const open = api.value("open");
    const close = api.value("close");
    const side = close >= open ? tone.up : tone.down;
    const band = api.size([1, 0])[0];
    const width = Math.max(pixel, snap(Math.min(band * 0.72, 48)));
    const left = snap(api.coord([index, open])[0] - width / 2);
    const middle = crisp(left + width / 2 - pixel / 2);
    const high = snap(api.coord([index, api.value("high")])[1]);
    const low = snap(api.coord([index, api.value("low")])[1]);
    const yOpen = snap(api.coord([index, open])[1]);
    const yClose = snap(api.coord([index, close])[1]);
    const top = Math.min(yOpen, yClose);
    const bottom = Math.max(yOpen, yClose, top + line);
    const wickColor = side.wick;
    if (width < 3) {
      return segment(middle, high, middle, Math.max(low, high + line), side.color);
    }
    if (style === "bars") {
      const tick = Math.max(2, Math.round(width / 2));
      return { type: "group", children: [segment(middle, high, middle, low, side.color),
        segment(middle - tick, crisp(yOpen), middle, crisp(yOpen), side.color),
        segment(middle, crisp(yClose), middle + tick, crisp(yClose), side.color)] };
    }
    const children = [segment(middle, high, middle, top, wickColor),
      segment(middle, bottom, middle, low, wickColor)];
    if (style === "caps" && width >= 5) {
      const cap = Math.max(2, Math.round(width * 0.3));
      children.push(segment(middle - cap, crisp(high), middle + cap, crisp(high), side.color),
        segment(middle - cap, crisp(low), middle + cap, crisp(low), side.color));
    }
    const body = { type: "rect", shape: { x: left, y: top, width, height: bottom - top } };
    const hollow = style === "outline" || style === "neon" ||
      ((style === "hollow" || style === "mono") && side === tone.up);
    if (hollow) {
      body.shape = { x: crisp(left), y: crisp(top), width: width - pixel,
        height: Math.max(bottom - top - pixel, 0) };
      body.style = { fill: side.fill || "transparent", ...stroke(side.color) };
    } else if (style === "gradient" || style === "glass") {
      body.shape.r = width >= 6 ? Math.min(2.5, width / 5) : 0;
      body.style = { fill: side.fill, stroke: width >= 4 ? side.color : null, lineWidth: line };
    } else if (style === "capsule") {
      body.shape.r = Math.min(width / 2, (bottom - top) / 2);
      body.style = { fill: side.fill };
    } else if (style === "pastel") {
      body.shape.r = width >= 6 ? 1.5 : 0;
      body.style = { fill: side.color };
    } else {
      body.style = { fill: side.color };
    }
    children.push(body);
    return { type: "group", children };
  };
}

function applyCandleStyle(key) {
  state.candleStyle = CANDLE_STYLES.some(([name]) => name === key) ? key : DEFAULT_CANDLE_STYLE;
  storageSet(CANDLE_STYLE_KEY, state.candleStyle);
  eachView("chart", (view) => view.candles && view.draw(false));
}

function candleStyleItems() {
  return CANDLE_STYLES.map(([key, label]) => ({ label, checked: state.candleStyle === key,
    action: () => applyCandleStyle(key) }));
}

function themeItems() {
  const item = (entry) => ({ label: entry.label, checked: state.themeChoice === entry.key,
    action: () => applyTheme(entry.key) });
  const list = sortByName(themes.list(), (entry) => entry.label);
  const added = list.filter((entry) => entry.origin === "user");
  return [{ label: "System Default", checked: state.themeChoice === SYSTEM_THEME,
    action: () => applyTheme(SYSTEM_THEME) }, "-", ...list.filter((entry) => entry.origin !== "user").map(item), ...(added.length ? ["-"] : []),
    ...added.map(item), "-", { label: "Manage Themes…", action: () => openSettings("appearance") }];
}

function themeCommands() {
  return [{ id: "theme.system", category: "Theme", label: "System Default", run: () => applyTheme(SYSTEM_THEME) },
    ...themes.list().map((entry) => ({ id: `theme.${entry.key}`, category: "Theme", label: entry.label,
      run: () => applyTheme(entry.key) }))];
}

// NOTE: Runs when the list of themes changes: a shipped theme file is read, a theme is added or removed.
function syncThemes() {
  const wanted = storageGet(THEME_KEY) || DEFAULT_THEME_CHOICE;
  for (let index = commands.length - 1; index >= 0; index--) {
    if (commands[index].category === "Theme") {
      commands.splice(index, 1);
    }
  }
  commands.push(...themeCommands());
  applyTheme(wanted === SYSTEM_THEME || themes.find(wanted) ? wanted :
    themes.find(state.themeChoice) ? state.themeChoice : DEFAULT_THEME_CHOICE);
}

function fillImportProviders(select, wanted) {
  const existing = state.providers.map((item) => item.name);
  const catalog = desk.model.catalog.filter((item) => !existing.includes(item.id));
  const stored = document.createElement("optgroup");
  stored.label = "With test data";
  stored.append(...existing.map((name) => new Option(desk.providerName(name), name)));
  const other = document.createElement("optgroup");
  other.label = "From the catalog, created on import";
  other.append(...catalog.map((item) => new Option(item.name, item.id)));
  select.replaceChildren(...[stored, other].filter((group) => group.children.length !== 0));
  const selected = typeof wanted === "string" ? wanted : state.selected && state.selected.kind === state.kind ?
    state.selected.provider : "";
  if (selected && [...select.options].some((option) => option.value === selected)) {
    select.value = selected;
  }
}

async function ensureDataProvider(name) {
  if (!state.providers.some((item) => item.name === name)) {
    await api("POST", `/api/${state.kind}/providers`, JSON.stringify({ name }));
    log(`Provider ${desk.providerName(name)} created.`);
    await loadProviders();
  }
}

// NOTE: The provider of a file is known from its format, unless the user names another one.
function detectedProvider() {
  const match = detection.matches[detection.selected];
  return match && match.info.providerId ? match.info.providerId : "";
}

function selectProviderOption(select, id) {
  if (![...select.options].some((option) => option.value === id)) {
    select.append(new Option(desk.providerName(id), id));
  }
  select.value = id;
}

function paintImportProvider() {
  const auto = byId("import-provider-auto").checked;
  const select = byId("import-provider");
  const provider = detectedProvider();
  select.querySelectorAll("option[data-auto]").forEach((option) => option.remove());
  select.disabled = auto;
  if (auto && provider) {
    selectProviderOption(select, provider);
  } else if (auto) {
    const waiting = new Option("Detected from the file", "");
    waiting.dataset.auto = "true";
    select.prepend(waiting);
    select.value = "";
  }
}

function openImportDialog(provider) {
  fillImportProviders(byId("import-provider"), provider);
  byId("import-provider-auto").checked = !(typeof provider === "string" && provider !== "");
  byId("import-separate").checked = false;
  byId("import-name").value = "";
  byId("import-file").value = "";
  byId("import-error").textContent = "";
  detection.token++;
  detection.matches = [];
  detection.selected = -1;
  detection.status = "idle";
  detection.symbol = "";
  detection.guess = "";
  renderDetection();
  paintImportProvider();
  resetImportDatabase("import-dialog");
  byId("import-dialog").showModal();
}

const IMPORT_HEAD_SIZE = 1024;

const detection = { token: 0, matches: [], selected: -1, status: "idle", symbol: "", guess: "" };

function symbolName(text) {
  return String(text || "").replace(/[^A-Za-z0-9._-]+/g, "-").replace(/^[^A-Za-z0-9]+/, "")
    .replace(/-+$/, "").slice(0, 64);
}

function fileSymbol(name) {
  return symbolName(name.replace(/\.[^.]*$/, "").replace(/^\d{2}_[a-z0-9]+_/, "").split(/[_\s]/)[0]);
}

// NOTE: The fields of one line of a delimited file. A delimiter inside double quotes is text.
function csvFields(line, delimiter) {
  const fields = [];
  let start = 0;
  let quoted = false;
  for (let index = 0; index <= line.length; index++) {
    if (line[index] === '"') {
      quoted = !quoted;
    } else if (index === line.length || (line[index] === delimiter && !quoted)) {
      fields.push(line.slice(start, index));
      start = index + 1;
    }
  }
  return fields;
}

function csvDelimiter(line) {
  let result = CSV_DELIMITERS[0];
  for (const item of CSV_DELIMITERS) {
    if (csvFields(line, item[0]).length > csvFields(line, result[0]).length) {
      result = item;
    }
  }
  return result;
}

// NOTE: The example of a format is its sample file from docs (web/samples.js, named by the server
// in info.sample). Every column has its own color, as Rainbow CSV paints it, the header line is
// bold, the margin counts the lines, and a field names its column in the tooltip.
function sampleBlock(info) {
  const lines = info.sample ? FORMAT_SAMPLES[info.sample] : null;
  if (!lines || lines.length === 0) {
    return null;
  }
  const [delimiter, delimiterName] = csvDelimiter(lines[0]);
  const names = info.header ? csvFields(lines[0], delimiter) : [];
  const code = element("pre", "sample-code");
  code.tabIndex = 0;
  lines.forEach((line, row) => {
    const node = element("div", `sample-line${info.header && row === 0 ? " sample-head" : ""}`);
    csvFields(line, delimiter).forEach((field, column) => {
      if (column > 0) {
        node.append(element("span", "csv-delimiter", delimiter));
      }
      const part = element("span", `csv-${column % CSV_COLORS}`, field);
      part.title = `Column ${column + 1}${names[column] ? `: ${names[column]}` : ""}`;
      node.append(part);
    });
    code.append(node);
  });
  const copy = iconButton("copy", "Copy the example", async () => {
    try {
      await navigator.clipboard.writeText(`${lines.join("\n")}\n`);
      log(`Example ${info.sample} is copied.`);
    } catch (error) {
      getSelection().selectAllChildren(code);
    }
  });
  const bar = element("div", "sample-bar");
  const decoded = /\.(hcc|hcs|tkc)$/i.test(info.sample) ? ", decoded from the binary file" : "";
  bar.append(icon("file"), element("span", "sample-name", info.sample),
    element("span", "sample-note", `${lines.length} lines, ${delimiterName}${decoded}`), copy);
  const root = element("div", "sample");
  root.append(bar, code);
  return root;
}

function formatCard(info, options) {
  const card = element(options && options.selectable ? "label" : "div", "format-card");
  if (options && options.selectable) {
    const radio = document.createElement("input");
    radio.type = "radio";
    radio.name = "import-format";
    radio.checked = options.checked;
    radio.addEventListener("change", options.onSelect);
    card.append(radio);
    card.classList.toggle("selected", options.checked);
  }
  const body = element("div", "format-body");
  const head = element("div", "format-head");
  head.append(element("span", "format-provider", info.provider), element("span", "format-badge", info.version));
  if (info.data) {
    head.append(element("span", `format-badge format-data format-${info.data}`, info.data));
  }
  for (const kind of info.kinds || []) {
    head.append(element("span", "format-badge format-kind", kind));
  }
  body.append(head, element("div", "format-title", info.title));
  const site = document.createElement("a");
  site.href = info.website;
  site.target = "_blank";
  site.rel = "noopener";
  site.textContent = info.website.replace(/^https?:\/\//, "");
  site.addEventListener("click", (event) => event.stopPropagation());
  const facts = element("dl", "format-facts");
  for (const [label, value] of [["Markets", info.markets], ["Time", info.timeFormat],
    ["Time zone", info.timeZone], ["Delimiter", info.delimiter], ["Header", info.header ? "yes" : "no"],
    ["Format", `${info.format} ${info.version}`]]) {
    facts.append(element("dt", "", label), element("dd", "", value));
  }
  body.append(site, element("p", "format-description", info.description), facts);
  if (options && options.symbol) {
    body.append(element("div", "format-symbol", `Symbol in file: ${options.symbol}`));
  }
  if (options && options.documents && info.documents && info.documents.length) {
    const links = element("div", "format-links");
    info.documents.forEach((url, index) => {
      const link = document.createElement("a");
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener";
      link.textContent = `Documentation ${index + 1}`;
      links.append(link);
    });
    body.append(links);
  }
  card.append(body);
  return card;
}

function renderDetection() {
  const target = byId("import-formats");
  target.replaceChildren();
  if (detection.status === "idle") {
    target.append(element("p", "hint", "Choose a file: its format is detected automatically."));
  } else if (detection.status === "busy") {
    target.append(element("p", "hint", "Detecting format…"));
  } else if (detection.status === "error") {
    target.append(alertBox("error", detection.error));
  } else if (detection.matches.length === 0) {
    target.append(alertBox("error", "Unknown file format. See Help → Supported Import Formats."));
  } else {
    if (detection.matches.length > 1) {
      target.append(element("p", "hint", "Several formats fit this file. Choose one:"));
    }
    detection.matches.forEach((match, index) => {
      target.append(formatCard(match.info, {
        selectable: detection.matches.length > 1,
        checked: index === detection.selected,
        symbol: match.symbol,
        onSelect: () => selectDetected(index),
      }));
    });
  }
}

function selectDetected(index) {
  detection.selected = index;
  const match = detection.matches[index];
  const input = byId("import-name");
  const file = byId("import-file").files[0];
  const symbol = symbolName(match && match.symbol) || symbolName(detection.guess) ||
    (file ? fileSymbol(file.name) : "");
  if (symbol && (input.value === "" || input.value === detection.symbol)) {
    input.value = symbol;
    detection.symbol = symbol;
  }
  renderDetection();
  paintImportProvider();
}

async function detectImportFormat() {
  const file = byId("import-file").files[0];
  const token = ++detection.token;
  detection.matches = [];
  detection.selected = -1;
  detection.guess = "";
  detection.status = file ? "busy" : "idle";
  byId("import-error").textContent = "";
  renderDetection();
  if (!file) {
    return;
  }
  try {
    const head = await file.slice(0, IMPORT_HEAD_SIZE).arrayBuffer();
    const [matches, guess] = await Promise.all([
      api("POST", `/api/import/detect?file=${encodeURIComponent(file.name)}`, head, "application/octet-stream"),
      classifyFileName(file.name),
    ]);
    if (token !== detection.token) {
      return;
    }
    detection.guess = guess;
    detection.matches = matches;
    detection.status = "done";
    if (matches.length === 1) {
      selectDetected(0);
      log(`Detected format: ${matches[0].info.title} (${matches[0].info.version}).`);
    } else {
      renderDetection();
    }
  } catch (error) {
    if (token === detection.token) {
      detection.status = "error";
      detection.error = error.message;
      renderDetection();
    }
  }
}

// NOTE: The formats are a list on the left and one format in detail on the right.
// NOTE: The formats of one provider stand together under its name, providers and formats in alphabetical order.
function renderFormats(list) {
  const caption = (info) => desk.provider(info.providerId) ? desk.providerName(info.providerId) : info.provider;
  const formats = [...list].sort((left, right) => compareNames(caption(left), caption(right)) ||
    compareNames(left.title, right.title));
  const nav = element("nav", "side-nav");
  nav.setAttribute("role", "tablist");
  nav.setAttribute("aria-orientation", "vertical");
  const detail = element("div", "formats-detail");
  const show = (index) => {
    for (const [position, button] of [...nav.querySelectorAll(".side-nav-item")].entries()) {
      button.classList.toggle("active", position === index);
      button.setAttribute("aria-selected", String(position === index));
    }
    const sample = sampleBlock(formats[index]);
    detail.replaceChildren(formatCard(formats[index], { documents: true }),
      ...(sample ? [group("file-code", "Example", sample)] : []));
    detail.scrollTop = 0;
  };
  let provider = "";
  for (const [index, info] of formats.entries()) {
    if (caption(info) !== provider) {
      provider = caption(info);
      nav.append(element("div", "side-nav-caption", provider));
    }
    const button = sideNavItem(info.data === "candles" ? "graph" : "pulse", info.title);
    button.title = info.title;
    button.addEventListener("click", () => show(index));
    nav.append(button);
  }
  nav.addEventListener("keydown", (event) => {
    const buttons = [...nav.querySelectorAll(".side-nav-item")];
    const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
    const index = buttons.indexOf(document.activeElement);
    if (step && index >= 0) {
      event.preventDefault();
      const next = (index + step + buttons.length) % buttons.length;
      show(next);
      buttons[next].focus();
    }
  });
  byId("formats-list").replaceChildren(splitPane(nav, detail, "formats"));
  show(0);
}

async function openFormatsDialog() {
  const list = byId("formats-list");
  list.replaceChildren(element("p", "hint dialog-note", "Loading…"));
  byId("formats-count").textContent = "";
  byId("formats-dialog").showModal();
  try {
    const formats = await api("GET", "/api/import/formats");
    byId("formats-count").textContent = `${formats.length} formats`;
    if (formats.length === 0) {
      list.replaceChildren(element("p", "hint dialog-note", "The server reports no import formats."));
    } else {
      renderFormats(formats);
    }
  } catch (error) {
    list.replaceChildren(alertBox("error", error.message));
  }
}

async function submitImport(event) {
  if (event.submitter && event.submitter.value === "cancel") {
    return;
  }
  event.preventDefault();
  const kind = state.kind;
  const provider = byId("import-provider-auto").checked ? detectedProvider() : byId("import-provider").value;
  const name = byId("import-name").value;
  const file = byId("import-file").files[0];
  const match = detection.matches[detection.selected];
  if (!match) {
    byId("import-error").textContent = detection.matches.length > 1 ? "Choose the file format." :
      "The file format is not recognized.";
    return;
  } else if (!provider) {
    byId("import-error").textContent = "The provider of this format is not known: choose a provider.";
    return;
  }
  const button = event.submitter;
  try {
    button.disabled = true;
    byId("import-error").textContent = "Importing…";
    await ensureDataProvider(provider);
    const query = new URLSearchParams({ name, file: file.name, format: match.info.format,
      version: match.info.version });
    const database = importDatabaseSettings("import-dialog");
    if (database) {
      query.set("database", JSON.stringify(database));
    }
    if (byId("import-separate").checked) {
      query.set("separate", "true");
    }
    const result = await api("POST", `/api/${kind}/providers/${encodeURIComponent(provider)}/symbols?${query}`,
      file, "text/csv");
    byId("import-dialog").close();
    log(`Imported ${result.count} ${result.data === "candles" ? "candles" : "quotes"} into ` +
      `${desk.providerName(provider)} · ${symbolLabel(result.name)} (${match.info.title}).`);
    await loadProviders();
    openSymbol("chart", { kind, provider, symbol: result.name });
  } catch (error) {
    byId("import-error").textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

const DICTIONARY_TABS = [
  ["currency", "Currencies", "credit-card"],
  ["metal", "Metals", "ruby"],
  ["crypto", "Crypto", "circuit-board"],
  ["future", "Futures", "calendar"],
  ["cfd", "CFDs", "arrow-swap"],
  ["stock", "Stocks", "graph-line"],
  ["rules", "Rules", "regex"],
];
const DICTIONARY_ROWS = 500;
const DICTIONARY_COLUMNS = {
  currency: [["symbol", "Code"], ["name", "Name"], ["origin", "Origin"]],
  metal: [["symbol", "Code"], ["name", "Name"], ["origin", "Origin"]],
  crypto: [["symbol", "Asset"], ["name", "Name"], ["aliases", "Aliases"], ["quote", "Quote asset"],
    ["origin", "Origin"]],
  future: [["symbol", "Root"], ["name", "Name"], ["exchange", "Exchange"], ["origin", "Origin"]],
  cfd: [["symbol", "Symbol"], ["name", "Name"], ["aliases", "Aliases"], ["origin", "Origin"]],
  stock: [["symbol", "Ticker"], ["name", "Name"], ["exchange", "Exchange"], ["origin", "Origin"]],
};
const RULE_TITLES = [
  ["extensions", "File extensions removed before recognition"],
  ["stopwords", "Words that are never a symbol"],
  ["suffixes", "Broker suffixes removed from a symbol"],
  ["months", "Futures month codes, January to December"],
];

const dictionary = { info: null, tab: "currency", entries: {}, filter: "", checkTimer: 0, checkToken: 0 };

async function openDictionaryDialog() {
  byId("dictionary-error").textContent = "";
  byId("dictionary-dialog").showModal();
  await loadDictionary(false);
}

async function loadDictionary(reload) {
  try {
    dictionary.info = await api(reload ? "POST" : "GET", reload ? "/api/dictionary/reload" : "/api/dictionary");
    dictionary.entries = {};
    byId("dictionary-path").textContent = `Categories, lists and rules are read from ${dictionary.info.path ||
      "the built-in defaults"}.`;
    if (reload) {
      log("Symbol dictionary reloaded.");
    }
    await showDictionaryTab(dictionary.tab);
    checkDictionaryPath();
  } catch (error) {
    byId("dictionary-error").textContent = error.message;
  }
}

function dictionarySummary(tab) {
  return dictionary.info && dictionary.info.categories.find((item) => item.category === tab);
}

function renderDictionaryTabs() {
  byId("dictionary-tabs").replaceChildren(element("div", "side-nav-caption", "Categories"),
    ...DICTIONARY_TABS.map(([key, title, glyph]) => {
    const summary = dictionarySummary(key);
    const button = sideNavItem(glyph, title, summary ? summary.count : null);
    button.classList.toggle("active", key === dictionary.tab);
    button.setAttribute("aria-selected", String(key === dictionary.tab));
    button.addEventListener("click", () => showDictionaryTab(key));
    return button;
  }));
}

async function showDictionaryTab(tab) {
  dictionary.tab = tab;
  dictionary.filter = "";
  renderDictionaryTabs();
  const page = byId("dictionary-page");
  if (tab === "rules") {
    page.replaceChildren(dictionaryRules());
    return;
  }
  if (!dictionary.entries[tab]) {
    page.replaceChildren(element("p", "hint", "Loading…"));
    try {
      dictionary.entries[tab] = (await api("GET", `/api/dictionary/symbols/${tab}`))
        .sort((left, right) => compareText(left.symbol, right.symbol));
    } catch (error) {
      page.replaceChildren(alertBox("error", error.message));
      return;
    }
  }
  if (dictionary.tab === tab) {
    page.replaceChildren(dictionaryToolbar(tab), element("div", "dictionary-table-wrap"),
      element("p", "hint dictionary-shown"));
    renderDictionaryTable();
  }
}

function formatUpdated(text) {
  if (!text || text.startsWith("0001-")) {
    return "never";
  }
  return new Date(text).toLocaleString();
}

function dictionaryToolbar(tab) {
  const summary = dictionarySummary(tab);
  const bar = element("div", "dictionary-toolbar");
  const facts = element("div", "dictionary-facts");
  facts.append(element("span", "", `${summary.count} entries`));
  if (summary.downloadable) {
    facts.append(element("span", "", `Updated: ${formatUpdated(summary.updated)}`));
    summary.sources.forEach((source) => {
      const link = document.createElement("a");
      link.href = source;
      link.target = "_blank";
      link.rel = "noopener";
      link.textContent = new URL(source, location.href).hostname;
      link.title = source;
      facts.append(link);
    });
  } else {
    facts.append(element("span", "", "Built-in list: edit the dictionary file to change it."));
  }
  const filter = document.createElement("input");
  filter.type = "search";
  filter.placeholder = "Filter";
  filter.spellcheck = false;
  filter.addEventListener("input", () => {
    dictionary.filter = filter.value.trim().toLowerCase();
    renderDictionaryTable();
  });
  filter.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
    }
  });
  bar.append(facts, filter);
  if (summary.downloadable) {
    const button = element("button", "dictionary-update", "Update");
    button.type = "button";
    button.title = "Download the list again and merge it with the dictionary";
    button.addEventListener("click", () => updateDictionary(tab, button));
    bar.append(button);
  }
  return bar;
}

function entryText(entry, key) {
  const value = entry[key];
  if (Array.isArray(value)) {
    return value.join(", ");
  } else if (key === "quote") {
    return value ? "yes" : "";
  }
  return value || "";
}

function renderDictionaryTable() {
  const tab = dictionary.tab;
  const wrap = document.querySelector("#dictionary-page .dictionary-table-wrap");
  if (!wrap || !dictionary.entries[tab]) {
    return;
  }
  const columns = DICTIONARY_COLUMNS[tab];
  const entries = dictionary.entries[tab].filter((entry) => !dictionary.filter ||
    columns.some(([key]) => entryText(entry, key).toLowerCase().includes(dictionary.filter)));
  const table = element("table", "dictionary-table");
  const head = element("tr");
  columns.forEach(([, title]) => head.append(element("th", "", title)));
  table.append(element("thead"));
  table.firstChild.append(head);
  const body = element("tbody");
  entries.slice(0, DICTIONARY_ROWS).forEach((entry) => {
    const row = element("tr", `origin-${entry.origin}`);
    columns.forEach(([key]) => row.append(element("td", `column-${key}`, entryText(entry, key))));
    body.append(row);
  });
  table.append(body);
  wrap.replaceChildren(table);
  const shown = document.querySelector("#dictionary-page .dictionary-shown");
  shown.textContent = entries.length > DICTIONARY_ROWS ?
    `Showing ${DICTIONARY_ROWS} of ${entries.length}. Use the filter to narrow the list.` :
    `${entries.length} shown.`;
}

function dictionaryRules() {
  const rules = dictionary.info.rules;
  const result = element("div", "dictionary-rules");
  RULE_TITLES.forEach(([key, title]) => {
    const block = element("section", "dictionary-rule");
    block.append(element("h3", "", title));
    const value = rules[key];
    const list = element("div", "dictionary-words");
    (Array.isArray(value) ? value : String(value || "").split("")).forEach((word) =>
      list.append(element("code", "", word)));
    block.append(list);
    result.append(block);
  });
  result.append(element("p", "hint", "Rules are read from the dictionary file. Edit it and press Reload File."));
  return result;
}

async function updateDictionary(tab, button) {
  button.disabled = true;
  button.textContent = "Updating…";
  byId("dictionary-error").textContent = "";
  try {
    const report = await api("POST", `/api/dictionary/symbols/${tab}/update`);
    log(`Symbol dictionary (${tab}): ${report.added} added, ${report.removed} removed, ${report.total} total.`);
    dictionary.info = await api("GET", "/api/dictionary");
    dictionary.entries = {};
    await showDictionaryTab(tab);
    checkDictionaryPath();
  } catch (error) {
    byId("dictionary-error").textContent = error.message;
    button.disabled = false;
    button.textContent = "Update";
  }
}

function scheduleDictionaryCheck() {
  clearTimeout(dictionary.checkTimer);
  dictionary.checkTimer = setTimeout(checkDictionaryPath, 200);
}

async function checkDictionaryPath() {
  const path = byId("dictionary-check").value.trim();
  const target = byId("dictionary-result");
  const token = ++dictionary.checkToken;
  if (!path) {
    target.replaceChildren(element("p", "hint", "Paste a file path to see how it is recognized."));
    return;
  }
  try {
    const candidates = await api("GET", `/api/dictionary/classify?path=${encodeURIComponent(path)}`);
    if (token !== dictionary.checkToken) {
      return;
    }
    if (candidates.length === 0) {
      target.replaceChildren(alertBox("error", "No symbol recognized."));
      return;
    }
    target.replaceChildren(...candidates.map((candidate, index) => {
      const item = element("div", index === 0 ? "dictionary-candidate best" : "dictionary-candidate");
      item.append(element("strong", "", candidate.symbol));
      item.append(element("span", "format-badge format-kind", candidate.category));
      item.append(element("span", "format-badge", `score ${candidate.score}`));
      const details = [candidate.name, candidate.exchange, `found in: ${candidate.parts.join(", ")}`];
      item.append(element("span", "hint", details.filter(Boolean).join(" · ")));
      return item;
    }));
  } catch (error) {
    if (token === dictionary.checkToken) {
      target.replaceChildren(alertBox("error", error.message));
    }
  }
}

async function classifyFileName(name) {
  try {
    const candidates = await api("GET", `/api/dictionary/classify?path=${encodeURIComponent(name)}`);
    return candidates.length ? candidates[0].symbol : "";
  } catch (error) {
    return "";
  }
}

const DISK_PATH_KEY = "metabox.import.path";
const DISK_SOURCE_KEY = "metabox.import.source";
const DISK_POLL = 500;
const DISK_COMPLETE_DELAY = 150;
const DISK_ENTRIES = 500;
const SYMBOL_PATTERN = /^[A-Za-z0-9][A-Za-z0-9._-]{0,63}(@[0-9]{8}(-[0-9]{1,3})?(\.[A-Za-z0-9]{1,8})?)?$/;
const DATABASE_FORMAT = "series";
const DISK_SOURCES = {
  file: { label: "File", icon: "file", text: "One CSV, text or MetaTrader 5 file, or series.toml of a database.",
    choose: "chooseFile", placeholder: "/home/user/quotes/EURUSD_Ticks.csv",
    hint: "One file with ticks or candles: CSV or text, plain or compressed (gz, bz2, xz, zst), or a " +
      "MetaTrader 5 history file (hcc, hcs, tkc). The format is detected from the first kilobyte, the symbol " +
      "from the file name or, for MetaTrader 5 files, from the file header. The file series.toml imports " +
      `the ${APP_NAME} database of its folder.` },
  archive: { label: "Archive", icon: "file-zip", text: "zip, 7z, rar or tar with many symbols.",
    choose: "chooseFile", placeholder: "/home/user/quotes.zip",
    hint: "A zip, 7z, rar or tar archive. It may hold many symbols and nested archives: it is read on the " +
      "server in one pass, symbols are recognized by the dictionary." },
  folder: { label: "Folder", icon: "folder", text: "Files and archives, read recursively.",
    choose: "chooseFolder", placeholder: "/home/user/quotes",
    hint: "A folder with files and archives of many symbols, read recursively on the server. Existing " +
      "symbols of the provider are extended, new ones are created. MetaTrader 5: choose " +
      "Bases/<server>/history (M1 bars, hcc or hcs) or Bases/<server>/ticks (ticks, tkc) of the terminal. " +
      `${APP_NAME} databases (folders with series.toml: the data folder of another computer, a provider ` +
      "or one symbol) are read as they are, with their provider, symbol and timeframe." },
  download: { label: "Web", icon: "cloud-download", text: "Archives straight from the provider's site.",
    choose: "", placeholder: "",
    hint: "Archives are downloaded from the site of the provider and imported one by one." },
};
const WEB_KEEP_KEY = "metabox.web.keep";
const WEB_DATA_KEY = "metabox.web.data";
const WEB_FROM_KEY = "metabox.web.from";
const WEB_PARALLEL_KEY = "metabox.web.parallel";
const WEB_THREADS_KEY = "metabox.web.threads";
const WEB_RETRIES_KEY = "metabox.web.retries";
const WEB_STOP_KEY = "metabox.web.stop";
const WEB_STAGES = { listing: "Reading the list of archives of", downloading: "Waiting for", importing: "Importing" };
const WEB_FILE_COLUMNS = ["", "", "web-file-number web-file-size", "web-file-number web-file-speed", "", ""];
const WEB_FILE_STATES = { idle: "free", loading: "downloading", queued: "waits for import", importing: "importing",
  imported: "imported", failed: "failed", missing: "no archive" };
const web = { sources: [], folder: "", symbols: [], picked: new Set(), token: 0, loading: false };

const DISK_STEPS = ["browse", "plan", "progress"];
const disk = { source: "folder", plan: null, rows: [], job: 0, timer: 0, auto: false, completeTimer: 0,
  completeToken: 0, steps: null };

function formatBytes(value) {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let index = 0;
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024;
    index++;
  }
  return `${index === 0 ? value : value.toFixed(1)} ${units[index]}`;
}

function joinPath(folder, name) {
  return folder.endsWith("/") ? folder + name : `${folder}/${name}`;
}

function parentPath(path) {
  const index = path.lastIndexOf("/");
  return index <= 0 ? "/" : path.slice(0, index);
}

function showDiskStep(step) {
  byId("disk-browse").hidden = step !== "browse";
  byId("disk-plan").hidden = step !== "plan";
  byId("disk-progress").hidden = step !== "progress";
  byId("disk-scan").hidden = step !== "browse" || disk.source === "download";
  byId("disk-auto").hidden = step !== "browse";
  byId("disk-back").hidden = step !== "plan";
  byId("disk-run").hidden = step !== "plan";
  byId("disk-stop").hidden = step !== "progress";
  byId("disk-owner").hidden = step !== "browse" || disk.source === "download";
  byId("disk-merge").hidden = step !== "browse" || disk.source === "download";
  byId("disk-error").textContent = "";
  disk.steps.set(DISK_STEPS.indexOf(step));
  if (typeof updateDiskDatabaseTab === "function") {
    updateDiskDatabaseTab();
  }
}

// NOTE: "" asks the server to file every symbol under the provider of its file format.
function diskProvider() {
  return byId("disk-provider-auto").checked ? "" : byId("disk-provider").value;
}

function renderDiskProvider() {
  const auto = byId("disk-provider-auto").checked;
  const select = byId("disk-provider");
  select.querySelectorAll("option[data-auto]").forEach((option) => option.remove());
  select.disabled = auto;
  if (auto) {
    const waiting = new Option("Detected from the files", "");
    waiting.dataset.auto = "true";
    select.prepend(waiting);
    select.value = "";
  } else if (select.value === "" && select.options.length !== 0) {
    select.selectedIndex = 0;
  }
  const name = select.value;
  const known = desk.provider(name);
  const info = byId("disk-provider-info");
  if (auto) {
    info.replaceChildren(iconTile("wand"), element("strong", "", "Recognized during the import"),
      element("span", "provider-about", "Files of Dukascopy go to Dukascopy, files of Binance to Binance and so " +
        `on, a ${APP_NAME} database to its own provider. A provider that has no test data yet is created by the ` +
        "import."));
  } else if (known) {
    info.replaceChildren(...providerFacts(known));
  } else {
    info.replaceChildren(iconTile("organization"), element("strong", "", name), pill("Custom"),
      element("span", "provider-about", "This provider is not in the catalog. Add it in Settings → Providers " +
        "to keep its website and markets."));
  }
}

function setDiskSource(source) {
  disk.source = DISK_SOURCES[source] ? source : "folder";
  storageSet(DISK_SOURCE_KEY, disk.source);
  const info = DISK_SOURCES[disk.source];
  const gui = window.metaboxGui;
  for (const button of byId("disk-sources").children) {
    button.classList.toggle("active", button.dataset.source === disk.source);
    button.setAttribute("aria-checked", String(button.dataset.source === disk.source));
  }
  byId("disk-path-icon").className = `codicon codicon-${info.icon}`;
  const download = disk.source === "download";
  byId("disk-local").hidden = download;
  byId("disk-download").hidden = !download;
  byId("disk-hint").textContent = info.hint;
  byId("disk-path").placeholder = info.placeholder;
  byId("disk-path-label").textContent = `${info.label} on the server`;
  byId("disk-browse-button").hidden = !(gui && gui[info.choose]);
  byId("disk-upload").hidden = disk.source !== "file";
  byId("disk-typing").hidden = !!(gui && gui[info.choose]);
  byId("disk-auto").replaceChildren(icon("cloud-download"), download ? "Download and Import" : "Import");
  byId("disk-scan").hidden = download || byId("disk-browse").hidden;
  byId("disk-owner").hidden = download || byId("disk-browse").hidden;
  byId("disk-merge").hidden = download || byId("disk-browse").hidden;
  byId("disk-error").textContent = "";
  if (download) {
    loadWebSources();
  }
}

function webSource() {
  return web.sources.find((item) => item.id === byId("web-source").value) || null;
}

// NOTE: The list of websites comes once, the list of symbols every time the page opens: it also
// tells what the databases hold now.
async function loadWebSources() {
  try {
    if (web.sources.length === 0) {
      const record = await api("GET", "/api/import/web");
      web.sources = record.sources;
      web.folder = record.folder;
      byId("web-source").replaceChildren(...web.sources.map((item) => new Option(item.title, item.id)));
      const keep = storageGet(WEB_KEEP_KEY);
      byId("web-keep").checked = keep === "true" || keep === "false" ? keep === "true" : DEFAULTS.import.keep;
      byId("web-from").value = storageGet(WEB_FROM_KEY) || "";
      const parallel = storageGet(WEB_PARALLEL_KEY);
      byId("web-parallel").checked = parallel === "true" || parallel === "false" ? parallel === "true" :
        DEFAULTS.import.parallel;
      byId("web-threads").value = String(storageGet(WEB_THREADS_KEY) || DEFAULTS.import.threads);
      byId("web-threads").value = String(webThreads());
      const retries = storageGet(WEB_RETRIES_KEY);
      byId("web-retries").value = String(retries === null || retries === "" ? DEFAULTS.import.retries : retries);
      byId("web-retries").value = String(webRetries());
      const stop = storageGet(WEB_STOP_KEY);
      byId("web-stop").checked = stop === "true" || stop === "false" ? stop === "true" : DEFAULTS.import.stopOnError;
    }
    renderWebSource();
    await loadWebSymbols();
  } catch (error) {
    byId("disk-error").textContent = error.message;
  }
}

function renderWebSource() {
  const source = webSource();
  const data = byId("web-data");
  const wanted = data.value || storageGet(WEB_DATA_KEY) || DEFAULTS.import.data;
  const kinds = source ? source.data : [];
  data.replaceChildren(...kinds.map((name) => new Option(name === "candles" ?
    `${source.timeframe.toUpperCase()} candles` : "Ticks", name)));
  data.value = kinds.includes(wanted) ? wanted : kinds[0] || "";
  byId("web-about").textContent = source ? `${source.about} The symbols go to the provider ` +
    `${desk.providerName(source.providerId)}. Each archive is downloaded once: the database marks ` +
    "every archive it took in full. A month that is not over yet is downloaded again." : "";
  renderWebFolder();
  renderWebThreads();
}

// NOTE: The limits of the number of threads are those of the field, the server checks the same.
function webThreads() {
  const field = byId("web-threads");
  const value = Math.round(Number(field.value) || DEFAULTS.import.threads);
  return Math.min(Math.max(value, Number(field.min)), Number(field.max));
}

// NOTE: 0 is a valid number of retries, so an empty field is the only one that takes the default.
function webRetries() {
  const field = byId("web-retries");
  const value = field.value === "" ? DEFAULTS.import.retries : Math.round(Number(field.value) || 0);
  return Math.min(Math.max(value, Number(field.min)), Number(field.max));
}

function renderWebThreads() {
  const source = webSource();
  const parallel = byId("web-parallel").checked;
  const threads = parallel ? webThreads() : 1;
  const retries = webRetries();
  byId("web-threads").disabled = !parallel;
  const speed = !source ? "" : threads === 1 ? "One archive at a time." :
    source.parts ? `${source.title} gives an archive in many files: ${threads} of them are downloaded ` +
      "at once, the archives one after another." :
      `Up to ${threads} archives are downloaded at once, ahead of the import. The database takes them ` +
      "one by one in date order.";
  const failure = !source ? "" : `${retries === 0 ? "An archive that fails is not downloaded again" :
    `An archive that fails is downloaded again up to ${retries} ${retries === 1 ? "time" : "times"}`}; ` +
    (byId("web-stop").checked ? "then the import stops." : "then it counts as failed and the import goes on.");
  byId("web-threads-hint").textContent = [speed, failure].filter(Boolean).join(" ");
}

function renderWebFolder() {
  const source = webSource();
  const folder = source ? joinPath(web.folder, source.providerId) : web.folder;
  byId("web-folder").textContent = byId("web-keep").checked ? `The archives stay in ${folder}.` :
    `Every archive is deleted right after its import. While it is read it lies in ${folder}.`;
}

async function loadWebSymbols() {
  const source = webSource();
  if (!source) {
    return;
  }
  const token = ++web.token;
  web.loading = true;
  web.symbols = [];
  renderWebSymbols();
  try {
    const symbols = await api("GET", `/api/import/web/${source.id}/symbols?kind=${state.kind}` +
      `&data=${byId("web-data").value}`);
    if (token !== web.token) {
      return;
    }
    web.symbols = [...symbols].sort((left, right) => compareSymbols(left.name, right.name));
    web.picked = new Set(symbols.filter((item) => item.local).map((item) => item.name));
  } catch (error) {
    if (token !== web.token) {
      return;
    }
    byId("disk-error").textContent = error.message;
  }
  web.loading = false;
  renderWebSymbols();
}

function pickWebSymbols(filter) {
  web.picked = new Set(web.symbols.filter(filter).map((item) => item.name));
  renderWebSymbols();
}

function renderWebSymbols() {
  const table = byId("web-symbols");
  const head = element("tr");
  ["", "Symbol", "Name", "On the site since", "In database"].forEach((title) => head.append(element("th", "", title)));
  const top = element("thead");
  const body = element("tbody");
  const filter = byId("web-filter").value.trim().toUpperCase();
  const shown = web.symbols.filter((item) => item.name.includes(filter) || item.title.toUpperCase().includes(filter));
  for (const item of shown) {
    const row = element("tr");
    const check = document.createElement("input");
    check.type = "checkbox";
    check.checked = web.picked.has(item.name);
    check.setAttribute("aria-label", item.name);
    const toggle = () => {
      if (check.checked) {
        web.picked.add(item.name);
      } else {
        web.picked.delete(item.name);
      }
      renderWebCount();
    };
    check.addEventListener("change", toggle);
    row.addEventListener("click", (event) => {
      if (event.target !== check) {
        check.checked = !check.checked;
        toggle();
      }
    });
    const cell = element("td", "web-symbol-check");
    cell.append(check);
    const local = element("td", item.local ? "web-local" : "muted", !item.local ? "—" :
      item.last ? `up to ${new Date(item.last * 1000).toISOString().slice(0, 10)}` : "yes");
    row.append(cell, element("td", "column-symbol", item.name), element("td", "", item.title),
      element("td", "", item.since), local);
    body.append(row);
  }
  if (shown.length === 0) {
    const cell = element("td", "hint", web.loading ? "Reading the list of symbols from the site…" :
      web.symbols.length === 0 ? "The site gave no symbols." : "No symbol matches the filter.");
    cell.colSpan = 5;
    const row = element("tr");
    row.append(cell);
    body.append(row);
  }
  top.append(head);
  table.replaceChildren(top, body);
  renderWebCount();
}

function renderWebCount() {
  byId("web-count").textContent = web.symbols.length === 0 ? "" :
    `${web.picked.size} of ${web.symbols.length} selected`;
}

async function startWebDownload() {
  const source = webSource();
  const symbols = web.symbols.filter((item) => web.picked.has(item.name)).map((item) => item.name);
  const from = Number(byId("web-from").value) || 0;
  if (!source || symbols.length === 0) {
    byId("disk-error").textContent = "Select at least one symbol.";
    return;
  }
  storageSet(WEB_KEEP_KEY, String(byId("web-keep").checked));
  storageSet(WEB_DATA_KEY, byId("web-data").value);
  storageSet(WEB_FROM_KEY, from ? String(from) : "");
  const parallel = byId("web-parallel").checked;
  storageSet(WEB_PARALLEL_KEY, String(parallel));
  storageSet(WEB_THREADS_KEY, String(webThreads()));
  storageSet(WEB_RETRIES_KEY, String(webRetries()));
  storageSet(WEB_STOP_KEY, String(byId("web-stop").checked));
  try {
    const status = await api("POST", `/api/import/web/${source.id}`, JSON.stringify({ kind: state.kind,
      data: byId("web-data").value, symbols, from, keep: byId("web-keep").checked,
      threads: parallel ? webThreads() : 1, retries: webRetries(), stopOnError: byId("web-stop").checked }));
    disk.job = status.id;
    disk.auto = true;
    byId("disk-errors").replaceChildren();
    showDiskStep("progress");
    log(`Download of ${symbols.length} ${symbols.length === 1 ? "symbol" : "symbols"} from ${source.title} started.`);
    renderDiskJob(status);
    disk.timer = setTimeout(pollDiskJob, DISK_POLL);
  } catch (error) {
    byId("disk-error").textContent = error.message;
  }
}

function openDiskDialog(provider, source) {
  const running = disk.job && disk.timer;
  fillImportProviders(byId("disk-provider"), provider);
  if (!running) {
    byId("disk-provider-auto").checked = !(typeof provider === "string" && provider !== "");
    byId("disk-separate").checked = false;
  }
  renderDiskProvider();
  resetImportDatabase("disk-dialog");
  byId("disk-dialog").showModal();
  if (running) {
    showDiskStep("progress");
    return;
  }
  byId("disk-path").value = storageGet(DISK_PATH_KEY) || "";
  showDiskStep("browse");
  setDiskSource((typeof source === "string" && source) || storageGet(DISK_SOURCE_KEY) || DEFAULTS.import.source);
}

async function browseDiskPath() {
  const gui = window.metaboxGui;
  const choose = DISK_SOURCES[disk.source].choose;
  if (!gui || !gui[choose]) {
    return;
  }
  const current = byId("disk-path").value.trim();
  const path = await gui[choose](choose === "chooseFolder" || !current ? current : parentPath(current));
  if (path) {
    byId("disk-path").value = path;
    byId("disk-error").textContent = "";
  }
}

function scheduleDiskComplete() {
  clearTimeout(disk.completeTimer);
  disk.completeTimer = setTimeout(completeDiskPath, DISK_COMPLETE_DELAY);
}

async function completeDiskPath() {
  const value = byId("disk-path").value;
  const token = ++disk.completeToken;
  if (!value.startsWith("/")) {
    return;
  }
  try {
    const folder = await api("GET", `/api/files?path=${encodeURIComponent(value.endsWith("/") ? value :
      parentPath(value))}`);
    if (token === disk.completeToken) {
      byId("disk-path-list").replaceChildren(...folder.entries.slice(0, 200).map((entry) =>
        new Option(entry.database ? `${APP_NAME} database` : entry.kind === "directory" ? "folder" :
          formatBytes(entry.size), joinPath(folder.path, entry.name))));
    }
  } catch (error) {
    return;
  }
}

function diskSource() {
  const path = byId("disk-path").value.trim();
  if (!path) {
    byId("disk-error").textContent = `Enter the path of the ${DISK_SOURCES[disk.source].label.toLowerCase()}.`;
    byId("disk-path").focus();
    return "";
  }
  storageSet(DISK_PATH_KEY, path);
  return path;
}

async function startDiskAuto() {
  if (disk.source === "download") {
    await startWebDownload();
    return;
  }
  const path = diskSource();
  const provider = diskProvider();
  if (path) {
    try {
      if (provider) {
        await ensureDataProvider(provider);
      }
    } catch (error) {
      byId("disk-error").textContent = error.message;
      return;
    }
    await runDiskJob({ kind: state.kind, provider, root: path, auto: true,
      separate: byId("disk-separate").checked }, path);
  }
}

async function scanDiskPath() {
  const path = diskSource();
  if (!path) {
    return;
  }
  const button = byId("disk-scan");
  button.disabled = true;
  button.textContent = "Reading…";
  byId("disk-error").textContent = "";
  try {
    const provider = diskProvider();
    if (provider) {
      await ensureDataProvider(provider);
    }
    disk.plan = await api("POST", "/api/import/scan", JSON.stringify({ kind: state.kind, provider, path }));
    showDiskStep("plan");
    renderDiskPlan();
  } catch (error) {
    byId("disk-error").textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = "Preview";
  }
}

function diskTarget(symbol, group) {
  const target = String(symbol || "").trim();
  if (!SYMBOL_PATTERN.test(target)) {
    return { target: "", text: "enter a valid name", className: "error" };
  } else if (group && group.data === "candles" && !group.timeframe) {
    return { target: "", text: "timeframe is not detected", className: "error" };
  }
  const suffix = group && group.data === "candles" ? `.${group.timeframe}` : "";
  const database = target.toLowerCase().endsWith(suffix.toLowerCase()) ? target : target + suffix;
  const existing = (group && disk.plan.stored && disk.plan.stored[group.provider]) || disk.plan.symbols || [];
  const stored = existing.find((name) => name.toLowerCase() === database.toLowerCase());
  if (stored && byId("disk-separate").checked) {
    return { target, text: `${symbolLabel(stored)} (exists: a separate database with the import date)`,
      className: "disk-new" };
  } else if (stored) {
    return { target, text: `${symbolLabel(stored)} (existing, data is added)`, className: "disk-existing" };
  }
  return { target, text: `${symbolLabel(database)} (new)`, className: "disk-new" };
}

function renderDiskPlan() {
  const plan = disk.plan;
  const count = (base) => plan.groups.filter((group) => (group.format === DATABASE_FORMAT) === base)
    .reduce((sum, group) => sum + group.files.length, 0);
  const files = count(false);
  const databases = count(true);
  const found = [plan.files || !plan.databases ? `${plan.files} files` : "",
    plan.databases ? `${plan.databases} ${APP_NAME} databases` : ""].filter(Boolean).join(", ");
  const taken = [files || !databases ? `${files} files` : "", databases ? `${databases} databases` : ""]
    .filter(Boolean).join(" and ");
  const owner = !plan.databases ? "by the format of every file" : !plan.files ? "the one of every database" :
    "by the format of every file, the one of every database";
  byId("disk-summary").textContent = `${plan.root}: ${found}, ${formatBytes(plan.size)}. ` +
    `${taken} in ${plan.groups.length} groups, ${plan.skipped.length} skipped. ` +
    `Provider: ${plan.provider ? desk.providerName(plan.provider) : owner}. ` +
    `A symbol that exists: ${byId("disk-separate").checked ? "a separate database with the import date" :
      "the data is added to it"}.`;
  const table = byId("disk-groups");
  table.replaceChildren();
  const head = element("tr");
  ["", "Symbol", "Database", "Provider", "Category", "Format", "Files", "Size", "Score"].forEach((title) =>
    head.append(element("th", "", title)));
  table.append(element("thead"));
  table.firstChild.append(head);
  const body = element("tbody");
  disk.rows = plan.groups.map((group, index) => {
    const row = element("tr");
    const check = document.createElement("input");
    check.type = "checkbox";
    check.checked = group.symbol !== "";
    const symbol = document.createElement("input");
    symbol.type = "text";
    symbol.value = group.symbol;
    symbol.spellcheck = false;
    symbol.className = "disk-symbol";
    if (group.alternatives && group.alternatives.length) {
      const list = document.createElement("datalist");
      list.id = `disk-alternatives-${index}`;
      group.alternatives.forEach((value) => list.append(new Option(value)));
      symbol.setAttribute("list", list.id);
      row.append(list);
    }
    const target = element("td", "disk-target");
    const update = () => {
      const result = diskTarget(symbol.value, group);
      target.textContent = result.text;
      target.className = `disk-target ${result.className}`;
      if (result.target === "") {
        check.checked = false;
      }
    };
    symbol.addEventListener("input", update);
    symbol.addEventListener("change", () => {
      check.checked = diskTarget(symbol.value, group).target !== "";
    });
    symbol.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
      }
    });
    update();
    const cells = [check, symbol];
    cells.forEach((item) => {
      const cell = element("td");
      cell.append(item);
      row.append(cell);
    });
    const count = element("td", "", String(group.files.length));
    count.title = group.files.slice(0, 30).map((file) => file.path).join("\n") +
      (group.files.length > 30 ? `\n… ${group.files.length - 30} more` : "");
    const format = group.data === "candles" ? `${group.title} · candles ${(group.timeframe || "?").toUpperCase()}` :
      `${group.title} · ticks`;
    const owner = element("td", "", desk.providerName(group.provider || plan.provider));
    owner.title = group.provider || plan.provider;
    row.append(target, owner, element("td", "", group.category || "?"), element("td", "", format), count,
      element("td", "", formatBytes(group.size)), element("td", "", String(group.score)));
    body.append(row);
    return { group, check, symbol };
  });
  table.append(body);
  const skipped = byId("disk-skipped");
  skipped.hidden = plan.skipped.length === 0;
  skipped.querySelector("summary").textContent = `${plan.skipped.length} skipped ` +
    `${plan.databases ? "files and databases" : "files"}`;
  const list = skipped.querySelector("ul");
  list.replaceChildren(...plan.skipped.map((file) =>
    element("li", "", `${file.path} (${formatBytes(file.size)}): ${file.reason}`)));
  updateDiskDatabaseTab();
}

async function startDiskImport() {
  const groups = disk.rows.filter((row) => row.check.checked).map((row) => ({
    provider: row.group.provider || disk.plan.provider,
    symbol: diskTarget(row.symbol.value, row.group).target,
    format: row.group.format,
    version: row.group.version,
    files: row.group.files.map((file) => file.path),
  }));
  if (groups.length === 0 || groups.some((group) => group.symbol === "")) {
    byId("disk-error").textContent = groups.length === 0 ? "Select at least one group." :
      "Every selected group needs a valid symbol name.";
    return;
  }
  await runDiskJob({ kind: disk.plan.kind, provider: disk.plan.provider, root: disk.plan.root, groups,
    separate: byId("disk-separate").checked }, disk.plan.root);
}

async function runDiskJob(request, root) {
  const database = importDatabaseSettings("disk-dialog");
  if (database) {
    request.database = database;
  }
  try {
    const status = await api("POST", "/api/import/run", JSON.stringify(request));
    disk.job = status.id;
    disk.auto = !!request.auto;
    byId("disk-errors").replaceChildren();
    showDiskStep("progress");
    log(`Import from ${root} started.`);
    renderDiskJob(status);
    disk.timer = setTimeout(pollDiskJob, DISK_POLL);
  } catch (error) {
    byId("disk-error").textContent = error.message;
  }
}

async function pollDiskJob() {
  try {
    const status = await api("GET", `/api/import/jobs/${disk.job}`);
    renderDiskJob(status);
    if (status.state === "running") {
      disk.timer = setTimeout(pollDiskJob, DISK_POLL);
      return;
    }
    disk.timer = 0;
    const loaded = status.download ? `${status.download.fetched} archives downloaded` +
      `${status.download.speed > 0 ? ` at ${formatBytes(status.download.speed)}/s` : ""}, ` : "";
    const records = [status.ticks ? `${status.ticks.toLocaleString()} ticks` : "",
      status.candles ? `${status.candles.toLocaleString()} candles` : ""].filter(Boolean).join(", ") || "no records";
    const text = `Import ${status.state}: ${loaded}${status.done - status.skipped} files, ${status.skipped} skipped, ` +
      `${status.failed} failed, ${records} into ` +
      `${sortSymbols(status.symbols).map(symbolLabel).join(", ") || "no symbols"}` +
      `${(status.providers || []).length ? ` of ${status.providers.map(desk.providerName).join(", ")}` : ""}.`;
    (status.replaced || []).forEach((line) => log(`Replaced ${line}`));
    log(text, status.state === "done" && status.failed === 0 ? undefined : "error");
    status.ignored.forEach((line) => log(`Skipped ${line}`));
    await loadProviders();
  } catch (error) {
    disk.timer = setTimeout(pollDiskJob, DISK_POLL * 4);
    byId("disk-error").textContent = error.message;
  }
}

// NOTE: One row per database the import writes: what was recognized and where it goes. The row of
// the file that is read now turns; it stands at the end until its first file is done.
function diskEntryRow(entry, running) {
  const row = element("tr", running ? "running" : "");
  const state = element("td", "disk-entry-state");
  const failed = entry.failed > 0;
  state.append(running ? icon("loading", "codicon-modifier-spin") : icon(!failed ? "pass" :
    entry.failed >= entry.files ? "error" : "warning", !failed ? "tone-success" :
    entry.failed >= entry.files ? "tone-error" : "tone-warning"));
  const provider = element("td", "", desk.providerName(entry.provider));
  provider.title = `Provider folder: ${entry.provider}`;
  const data = element("td", "disk-entry-data");
  const [glyph, label] = DATA_KINDS[entry.data] || DATA_KINDS.ticks;
  data.append(icon(glyph), label);
  const files = element("td", "disk-entry-number", failed ? `${entry.files} (${entry.failed} failed)` :
    entry.files ? String(entry.files) : "");
  files.classList.toggle("tone-error", failed);
  row.append(state, element("td", "column-symbol", symbolLabel(entry.symbol)), provider,
    element("td", "", entry.title || entry.format), data, files,
    element("td", "disk-entry-number", entry.records ? entry.records.toLocaleString() : ""));
  return row;
}

function renderDiskEntries(status) {
  const entries = status.entries || [];
  const active = status.active && status.active.symbol ? status.active : null;
  const same = (entry) => !!active && entry.provider === active.provider && entry.symbol === active.symbol &&
    entry.format === active.format;
  const rows = entries.map((entry) => (same(entry) ?
    diskEntryRow({ ...entry, records: entry.records + active.records }, true) : diskEntryRow(entry, false)));
  if (active && !entries.some(same)) {
    rows.push(diskEntryRow(active, true));
  }
  const table = byId("disk-entries");
  const head = element("tr");
  ["", "Symbol", "Provider", "Format", "Data", "Files", "Records"].forEach((title, index) =>
    head.append(element("th", index > 4 ? "disk-entry-number" : "", title)));
  const top = element("thead");
  const body = element("tbody");
  top.append(head);
  body.append(...rows);
  table.replaceChildren(top, body);
  byId("disk-entries-wrap").hidden = rows.length === 0;
  const more = byId("disk-entries-more");
  more.hidden = entries.length < DISK_ENTRIES;
  more.textContent = `The first ${DISK_ENTRIES} databases are listed, the numbers above count them all.`;
  const turning = table.querySelector("tr.running");
  if (turning) {
    turning.scrollIntoView({ block: "nearest" });
  }
}

function renderDiskJob(status) {
  const bar = byId("disk-bar");
  const running = status.state === "running";
  if (disk.auto && running) {
    bar.removeAttribute("value");
  } else {
    bar.max = Math.max(status.files, 1);
    bar.value = running ? status.done : bar.max;
  }
  const title = status.state.charAt(0).toUpperCase() + status.state.slice(1);
  byId("disk-state").textContent = title;
  renderDiskEntries(status);
  if (status.download) {
    renderWebJob(status);
  } else {
    const symbols = sortSymbols(status.symbols).map(symbolLabel);
    byId("disk-status").replaceChildren(
      tile("Files", disk.auto ? status.done.toLocaleString() : `${status.done} of ${status.files}`),
      tile("Read", formatBytes(status.bytes)),
      ...recordTiles(status, ""),
      tile("Skipped", status.skipped.toLocaleString(), "files"),
      tile("Failed", status.failed.toLocaleString(), "files", status.failed ? "failed" : ""),
      tile("Symbols", symbols.length.toLocaleString(), symbols.join(", ")));
    byId("disk-current").textContent = status.current || (status.error ? status.error : "");
    byId("web-files-wrap").hidden = true;
  }
  const errors = [...status.errors.map((text) => element("li", "error", text)),
    ...(status.replaced || []).map((text) => element("li", "hint", `replaced ${text}`)),
    ...status.ignored.map((text) => element("li", "hint", `skipped ${text}`))];
  byId("disk-errors").replaceChildren(...errors);
  byId("disk-errors").hidden = errors.length === 0;
  byId("disk-stop").hidden = status.state !== "running";
}

// NOTE: Every tile is there from the start, so no tile moves while the job runs; a download shows
// the records of its kind only.
function recordTiles(status, data) {
  return [...(data !== "candles" ? [tile("Ticks", (status.ticks || 0).toLocaleString())] : []),
    ...(data !== "ticks" ? [tile("Candles", (status.candles || 0).toLocaleString())] : [])];
}

// NOTE: A download counts archives, not files: the bar waits while the import waits for the list.
// The list of the site is read while the archives listed already are downloaded, so the number of
// archives grows until the listing ends.
function renderWebJob(status) {
  const info = status.download;
  const bar = byId("disk-bar");
  const running = status.state === "running";
  if (running && (info.archives === 0 || info.stage === "listing")) {
    bar.removeAttribute("value");
  } else {
    bar.max = Math.max(info.archives, 1);
    bar.value = running ? info.finished : bar.max;
  }
  const kept = [info.listing ? `listing ${info.listing}…` : "",
    info.present ? `${info.present} in the database` : "",
    info.reused ? `${info.reused} from the folder` : ""].filter(Boolean).join(", ");
  byId("disk-status").replaceChildren(
    tile("Archives", `${info.finished} of ${info.archives}`, kept),
    tile("Downloaded", formatBytes(info.received), info.threads > 1 ? `${info.threads} threads` : "one thread"),
    tile("Speed", info.speed > 0 ? `${formatBytes(info.speed)}/s` : "—", "average"),
    tile("Queue", (info.queued || 0).toLocaleString(), "archives wait for import"),
    ...recordTiles(status, info.data || ""),
    tile("Failed", status.failed.toLocaleString(), "archives", status.failed ? "failed" : ""),
    tile("No archive", (info.missing || 0).toLocaleString(), "periods the site lists"));
  const stage = WEB_STAGES[info.stage];
  const subject = info.archive || info.symbol || info.listing || "the site";
  byId("disk-current").textContent = stage ? `${stage} ${subject}` :
    status.error || (running ? "" : info.keep ? `The archives are in ${info.folder}.` : "");
  renderWebFiles(running ? info.active || [] : [], running ? info.slots || info.threads || 1 : 0, info.retries || 0);
}

// NOTE: As in pacman, but the table does not shrink: a row for every archive that is downloaded at
// once, in the order of the import. A downloaded archive keeps its row until the next archive
// needs it: then the rows below move up and the new archive comes at the bottom.
function renderWebFiles(files, slots, retries) {
  byId("web-files-wrap").hidden = slots === 0;
  const head = element("tr");
  ["Archive", "State", "Size", "Speed", "", ""].forEach((title, index) =>
    head.append(element("th", WEB_FILE_COLUMNS[index], title)));
  const top = element("thead");
  const body = element("tbody");
  for (const file of files) {
    body.append(webFileRow(file, retries));
  }
  for (let index = files.length; index < slots; index++) {
    body.append(webFileRow(null, retries));
  }
  top.append(head);
  byId("web-files").replaceChildren(top, body);
}

function webFileRow(file, retries) {
  const state = file ? file.state || "loading" : "idle";
  const loading = state === "loading";
  const retrying = loading && file.attempt > 0;
  const done = state === "queued" || state === "importing" || state === "imported";
  const percent = done ? 100 : loading ? (file.size > 0 ? Math.min(100, Math.floor(file.loaded * 100 / file.size)) :
    -1) : 0;
  const bar = document.createElement("progress");
  bar.max = 100;
  if (percent < 0) {
    bar.removeAttribute("value");
  } else {
    bar.value = percent;
  }
  const cell = element("td", "web-file-bar");
  cell.append(bar);
  const size = !file ? "" : loading && file.size > 0 ? `${formatBytes(file.loaded)} of ${formatBytes(file.size)}` :
    file.loaded > 0 ? formatBytes(file.loaded) : "";
  const row = element("tr", `web-file-${state}`);
  row.append(element("td", "column-symbol web-file-name", file ? file.archive : "—"),
    element("td", retrying ? "web-file-state retry" : "web-file-state", retrying ?
      `retry ${file.attempt} of ${retries}` : WEB_FILE_STATES[state] || state),
    element("td", WEB_FILE_COLUMNS[2], size),
    element("td", WEB_FILE_COLUMNS[3], file && file.speed > 0 ? `${formatBytes(file.speed)}/s` : ""), cell,
    element("td", "web-file-number web-file-percent", file && percent >= 0 && (loading || done) ? `${percent}%` : ""));
  return row;
}

async function stopDiskImport() {
  try {
    await api("POST", `/api/import/jobs/${disk.job}/cancel`);
  } catch (error) {
    byId("disk-error").textContent = error.message;
  }
}

function setAllTerminals(status) {
  for (const item of [...desk.model.terminals]) {
    desk.setTerminalStatus(item.id, status);
  }
}

// NOTE: The import looks for terminal64.exe in the search paths of Settings → MetaTrader; the status bar tells
// what it found. New terminals are added stopped: Connect starts one with the connector expert.
function importSummary(result) {
  const found = `${result.found} ${result.found === 1 ? "terminal" : "terminals"}`;
  const missing = result.missing ? `, ${result.missing} listed no longer found` : "";
  return result.found === 0 && !result.missing ? "No MetaTrader terminals found: check the search paths in " +
    "Settings → MetaTrader." : `Found ${found}, ${result.added} new${missing}.`;
}

async function importTerminals() {
  log("Looking for MetaTrader terminals…");
  try {
    log(importSummary(await desk.importTerminals()));
  } catch (error) {
    log(`Import of terminals failed: ${error.message}`, "error");
  }
}

function confirmCloseAll() {
  if (desk.model.positions.length === 0) {
    log("There are no open positions.");
    return;
  }
  confirmDialog({ title: "Close All Positions", icon: "close-all", tone: "warning", danger: true,
    label: "Close All", question: `Close ${desk.model.positions.length} open positions at market?`,
    text: "Every position on every connected terminal is closed at the current price. Robots keep running " +
      "and may open new ones.", action: () => desk.closeAll() });
}

const commands = [
  { id: "trade.newOrder", category: "Trade", label: "New Order…", run: () => openOrderDialog() },
  { id: "trade.closeAll", category: "Trade", label: "Close All Positions…", run: confirmCloseAll },
  { id: "robots.attach", category: "Robots", label: "Attach Robot…",
    run: () => openAttachDialog() },
  { id: "robots.startAll", category: "Robots", label: "Start All Robots", run: () => desk.setAllRobots("running") },
  { id: "robots.stopAll", category: "Robots", label: "Stop All Robots", run: () => desk.setAllRobots("stopped") },
  { id: "tester.newRun", category: "Tester", label: "New Test Run…", demo: true,
    run: () => openRunDialog() },
  { id: "terminals.add", category: "Terminals", label: "Add Terminal…", run: () => openTerminalDialog() },
  { id: "terminals.import", category: "Terminals", label: "Import Terminals from System",
    run: importTerminals },
  { id: "terminals.connectAll", category: "Terminals", label: "Connect All Terminals",
    run: () => setAllTerminals("connected") },
  { id: "terminals.disconnectAll", category: "Terminals", label: "Disconnect All Terminals",
    run: () => setAllTerminals("disconnected") },
  { id: "terminals.providers", category: "Terminals", label: "Provider Catalog…",
    run: () => openSettings("providers") },
  { id: "file.importDisk", category: "Data", label: "Import Test Data…",
    run: openDiskDialog },
  { id: "file.importWeb", category: "Data", label: "Import from Web…",
    run: () => openDiskDialog("", "download") },
  { id: "file.importSymbol", category: "Data", label: "Upload Quotes File…",
    run: openImportDialog },
  { id: "file.newProvider", category: "Data", label: "New Data Provider…",
    run: () => openProviderEditor("", { data: true }) },
  { id: "file.refresh", category: "Data", label: "Refresh Test Data",
    run: loadProviders },
  { id: "file.settings", category: "File", label: "Settings…", run: () => openSettings() },
  { id: "file.demo", category: "File", label: "Toggle Demo Mode", run: () => desk.setDemo(!desk.demo) },
  { id: "view.palette", category: "View", label: "Command Palette…",
    run: openPalette },
  { id: "view.sidebar", category: "View", label: "Toggle Side Bar", run: () => toggleSide() },
  { id: "view.panel", category: "View", label: "Toggle Panel", run: toggleBottom },
  { id: "view.market", category: "View", label: "Show Market Watch",
    run: () => showSide("market") },
  { id: "view.robots", category: "View", label: "Show Robots", run: () => showSide("robots") },
  { id: "view.tester", category: "View", label: "Show Tester", run: () => showSide("tester") },
  { id: "view.data", category: "View", label: "Show Test Data", run: () => showSide("data") },
  { id: "view.terminals", category: "View", label: "Show Terminals",
    run: () => showSide("terminals") },
  { id: "view.blocks", category: "View", label: "Show Blocks", run: () => showSide("blocks") },
  { id: "view.schemes", category: "View", label: "Show Schemes",
    run: () => showSide("schemes") },
  { id: "view.inspector", category: "View", label: "Show Inspector",
    run: () => showSide(INSPECTOR_VIEW) },
  { id: "robots.newScheme", category: "Scheme", label: "New Scheme…", run: () => openNewSchemeDialog() },
  { id: "robots.openScheme", category: "Scheme", label: "Open Scheme File…", run: () => openSchemeFile() },
  { id: "robots.saveScheme", category: "Scheme", label: "Save Scheme to File…",
    run: () => currentScheme() && currentScheme().saveFile() },
  { id: "robots.loadScheme", category: "Scheme", label: "Load Scheme from File…",
    run: () => activeScheme() && activeScheme().loadFile() },
  { id: "robots.arrangeScheme", category: "Scheme", label: "Arrange Scheme",
    run: () => activeScheme() && activeScheme().arrange() },
  ...BOTTOM_PANELS.map(([id, title]) => ({ id: `view.${id}`, category: "View", label: `Show ${title}`,
    run: () => showBottom(id) })),
  { id: "view.home", category: "View", label: "Home", run: () => showUnique("home") },
  { id: "view.resetLayout", category: "View", label: "Reset Layout", run: resetLayout },
  { id: "view.nextTheme", category: "View", label: "Next Theme", run: () => {
    const list = themes.list();
    applyTheme(list[(list.findIndex((entry) => entry.key === state.theme) + 1) % list.length].key);
  } },
  { id: "chart.addIndicator", category: "Chart", label: "Add Indicator…", run: () => {
    const view = activeChart();
    if (view) {
      openIndicatorPicker(view.study, view.indicatorButton);
    } else {
      log("Open a chart first: indicators are added to the active chart.", "error");
    }
  } },
  { id: "chart.smoothing", category: "Chart", label: "Next Smoothing Level",
    run: () => setChartOption("smoothing", (chartOptions.smoothing + 1) % SMOOTHING_LABELS.length) },
  { id: "chart.marks", category: "Chart", label: "Toggle Marks on Charts", run: () => {
    const shown = chartOptions.trades || chartOptions.signals || chartOptions.notes;
    for (const name of ["trades", "signals", "notes"]) {
      setChartOption(name, !shown);
    }
  } },
  { id: "window.splitRight", category: "Window", label: "Split Right",
    run: () => splitPanel(dock.activePanel, "right") },
  { id: "window.splitDown", category: "Window", label: "Split Down",
    run: () => splitPanel(dock.activePanel, "down") },
  { id: "window.splitLeft", category: "Window", label: "Split Left", run: () => splitPanel(dock.activePanel, "left") },
  { id: "window.splitUp", category: "Window", label: "Split Up", run: () => splitPanel(dock.activePanel, "up") },
  { id: "window.maximize", category: "Window", label: "Maximize / Restore Group",
    run: () => toggleMaximize(dock.activePanel) },
  { id: "window.float", category: "Window", label: "Move to Floating Window", run: () => floatPanel(dock.activePanel) },
  { id: "window.close", category: "Window", label: "Close Panel",
    run: () => dock.activePanel && dock.activePanel.api.close() },
  { id: "window.closeOthers", category: "Window", label: "Close Other Panels in Group",
    run: () => dock.activePanel && closeOthers(dock.activePanel) },
  { id: "window.closeAll", category: "Window", label: "Close All Editors", run: closeEditors },
  { id: "window.browser", category: "Window", label: "Open in Browser", run: openInBrowser },
  { id: "tools.dictionary", category: "Tools", label: "Symbol Dictionary…",
    run: openDictionaryDialog },
  { id: "tools.database", category: "Tools", label: "Database Settings…", run: () => openSettings("database") },
  { id: "view.themes", category: "View", label: "Color Themes…", run: () => openSettings("appearance") },
  { id: "help.formats", category: "Help", label: "Supported Import Formats…", run: openFormatsDialog },
  { id: "help.keyboard", category: "Help", label: "Keyboard Shortcuts…",
    run: () => openSettings("keyboard") },
  { id: "help.about", category: "Help", label: `About ${APP_NAME}`, run: openAboutDialog },
  { id: "debug.startPause", category: "Debug", label: "Start or Pause Replay", when: "replayChart",
    run: () => withReplay((strip) => strip.togglePlay()) },
  { id: "debug.step", category: "Debug", label: "Step One Tick", when: "replayChart",
    run: () => withReplay((strip) => strip.step(1)) },
  { id: "debug.stepMany", category: "Debug", label: `Step ${STEP_MANY} Ticks`, when: "replayChart",
    run: () => withReplay((strip) => strip.step(STEP_MANY)) },
  { id: "debug.restart", category: "Debug", label: "Restart Replay", when: "replayChart",
    run: () => withReplay((strip, item) => desk.restartTerminal(item.id)) },
  { id: "debug.startFromHere", category: "Debug", label: "Start From Here", when: "replayChart",
    run: () => withReplay((strip) => strip.setPicking(strip.picking === "start" ? "" : "start")) },
  { id: "debug.breakpoints", category: "Debug", label: "Set Breakpoints", when: "replayChart",
    run: () => withReplay((strip) => strip.setPicking(strip.picking === "break" ? "" : "break")) },
  { id: "debug.fromBeginning", category: "Debug", label: "Start From the Beginning of the Data", when: "replayChart",
    run: () => withReplay((strip, item) => desk.setReplayStart(item.id, 0)) },
  { id: "debug.removeBreakpoints", category: "Debug", label: "Remove All Breakpoints", when: "replayChart",
    run: () => withReplay((strip, item) => desk.setBreaks(item.id, [])) },
  { id: "debug.attachRobot", category: "Debug", label: "Attach Robot to the Chart…", run: () => {
    const view = activeChart();
    if (view) {
      view.strip.attach();
    } else {
      log("Open a chart first: the robot is attached to the active chart.", "error");
    }
  } },
  { id: "debug.editTerminal", category: "Debug", label: "Edit Replay Terminal…", when: "replayChart",
    run: () => withReplay((strip, item) => openTerminalDialog(item.id)) },
  { id: "debug.removeTerminal", category: "Debug", label: "Remove Replay Terminal…", when: "replayChart",
    run: () => withReplay((strip, item) => confirmRemoveTerminal(item.id)) },
  { id: "scheme.undo", category: "Scheme", label: "Undo", when: "schemeFocus && !inputFocus",
    run: () => withScheme((view) => view.history.undo()) },
  { id: "scheme.redo", category: "Scheme", label: "Redo",
    when: "schemeFocus && !inputFocus", run: () => withScheme((view) => view.history.redo()) },
  { id: "scheme.delete", category: "Scheme", label: "Delete Selected",
    when: "schemeFocus && !inputFocus", run: () => withScheme((view) => view.removeSelected()) },
  { id: "scheme.rename", category: "Scheme", label: "Rename Block",
    when: "schemeFocus && !inputFocus", run: () => withScheme((view) => view.renameSelected()) },
  { id: "scheme.selectAll", category: "Scheme", label: "Select All",
    when: "schemeFocus && !inputFocus", run: () => withScheme((view) => view.selectAll()) },
];

const COMMAND_ICONS = { Trade: "arrow-swap", Robots: "robot", Tester: "beaker", Terminals: "plug", Data: "database",
  File: "file", View: "layout", Chart: "graph-line", Window: "multiple-windows", Tools: "tools", Help: "question",
  Scheme: "type-hierarchy", Debug: "debug-alt" };

function commandIcon(item) {
  return item.icon || COMMAND_ICONS[item.category] || "symbol-event";
}

// NOTE: The replay is driven on a chart of test data with its own terminal (the robot strip): the active
// panel when it is such a chart, else the first such chart.
function replayStrip() {
  const usable = (view) => view && view.strip && view.params && view.params.kind === "test" &&
    view.strip.terminal && view.strip.terminal.remote ? view.strip : null;
  let found = usable(dock && dock.activePanel ? views.get(dock.activePanel.id) : null);
  eachView("chart", (view) => {
    found = found || usable(view);
  });
  return found;
}

function withReplay(action) {
  const strip = replayStrip();
  if (strip) {
    action(strip, strip.terminal);
  } else {
    log("Open a chart of test data with a robot: the replay is driven there.", "error");
  }
}

keybindings.context("replayChart", () => !!replayStrip());

function activeChart() {
  const active = dock.activePanel ? views.get(dock.activePanel.id) : null;
  let found = active && active.study ? active : null;
  eachView("chart", (view) => {
    found = found || view;
  });
  return found;
}

// NOTE: The server starts the system browser on its own address: the desktop window cannot open
// a page outside itself, and the browser draws the same desk.
async function openInBrowser() {
  try {
    await api("POST", "/api/browser");
    log("The desk is opened in the system browser.");
  } catch (error) {
    log(`The system browser did not start: ${error.message}`, "error");
  }
}

function closeEditors() {
  for (const panel of [...dock.panels]) {
    if (!isChromePanel(panel)) {
      panel.api.close();
    }
  }
}

function command(id) {
  return commands.find((item) => item.id === id);
}

function runCommand(id) {
  const item = command(id);
  if (item) {
    item.run();
  }
}

function commandItem(id, label) {
  const item = command(id);
  return { label: label || item.label, shortcut: keybindings.label(id), disabled: !!item.demo && !desk.demo,
    action: item.run };
}

// NOTE: Ten menus in the order of desktop programs: File, Edit, View, then the menus of the desk, then Tools,
// Window, Help. A command stands in one menu only; what cannot run now is disabled, not hidden.
function menubarEntries() {
  const side = (id, view) => ({ label: SIDE_VIEWS[view].title, shortcut: keybindings.label(id),
    checked: sideShown(view), action: () => showSide(view) });
  const unless = (usable, ...ids) => ids.map((id) => id === "-" ? id :
    Object.assign(commandItem(id), usable ? {} : { disabled: true }));
  return [
    { label: "File", items: () => [
      commandItem("robots.newScheme"),
      commandItem("robots.openScheme"),
      ...unless(currentScheme(), "robots.saveScheme"),
      ...unless(activeScheme(), "robots.loadScheme"),
      "-",
      commandItem("file.importDisk"),
      commandItem("file.importWeb"),
      commandItem("file.importSymbol"),
      commandItem("file.newProvider"),
      "-",
      commandItem("file.refresh"),
    ] },
    { label: "Edit", items: () => [
      ...unless(activeScheme(), "scheme.undo", "scheme.redo", "-", "scheme.delete", "scheme.rename"),
      ...unless(currentScheme(), "scheme.selectAll"),
      "-",
      ...unless(activeScheme(), "robots.arrangeScheme"),
    ] },
    { label: "View", items: () => [
      commandItem("view.palette"),
      "-",
      { label: "Side Bar", shortcut: keybindings.label("view.sidebar"), checked: sideOpen(),
        action: () => toggleSide() },
      { label: "Panel", shortcut: keybindings.label("view.panel"), checked: !!bottomGroup(), action: toggleBottom },
      "-",
      side("view.market", "market"),
      side("view.robots", "robots"),
      side("view.tester", "tester"),
      side("view.data", "data"),
      side("view.terminals", "terminals"),
      side("view.schemes", "schemes"),
      side("view.blocks", "blocks"),
      side("view.inspector", INSPECTOR_VIEW),
      "-",
      ...BOTTOM_PANELS.map(([id, title]) => ({ label: title, shortcut: keybindings.label(`view.${id}`),
        checked: !!dock.getPanel(id), action: () => showBottom(id) })),
      "-",
      commandItem("view.resetLayout"),
    ] },
    { label: "Chart", items: () => [
      commandItem("chart.addIndicator"),
      "-",
      { label: "Candle Style", submenu: candleStyleItems },
      ...chartOptionItems(activeChart() ? activeChart().study : null),
    ] },
    { label: "Trade", items: () => [
      commandItem("trade.newOrder"),
      commandItem("trade.closeAll"),
      "-",
      commandItem("terminals.add"),
      commandItem("terminals.import"),
      commandItem("terminals.connectAll"),
      commandItem("terminals.disconnectAll"),
    ] },
    { label: "Robots", items: () => [
      commandItem("robots.attach"),
      commandItem("debug.attachRobot"),
      "-",
      commandItem("robots.startAll"),
      commandItem("robots.stopAll"),
    ] },
    { label: "Tester", items: () => [
      commandItem("tester.newRun"),
      "-",
      ...unless(replayStrip(), "debug.startPause", "debug.step", "debug.stepMany", "debug.restart", "-",
        "debug.startFromHere", "debug.fromBeginning", "-", "debug.breakpoints", "debug.removeBreakpoints", "-",
        "debug.editTerminal", "debug.removeTerminal"),
    ] },
    { label: "Tools", items: () => [
      commandItem("tools.dictionary"),
      commandItem("terminals.providers"),
      commandItem("tools.database"),
      "-",
      { label: "Demo Mode", checked: desk.demo, action: command("file.demo").run },
      commandItem("window.browser"),
      "-",
      { label: "Theme", submenu: themeItems },
      commandItem("help.keyboard"),
      commandItem("file.settings"),
    ] },
    { label: "Window", items: () => [
      ...["window.splitRight", "window.splitDown", "window.splitLeft", "window.splitUp"].map((id) => commandItem(id)),
      "-",
      commandItem("window.maximize"),
      commandItem("window.float"),
      "-",
      { label: "Color", submenu: () => ACCENTS.map(([label, color]) => ({ label, swatch: color || "currentColor",
        checked: dock.activePanel && panelParams(dock.activePanel).accent === color,
        action: () => setAccent(dock.activePanel, color) })) },
      "-",
      commandItem("window.close"),
      commandItem("window.closeOthers"),
      commandItem("window.closeAll"),
    ] },
    { label: "Help", items: () => [
      commandItem("view.home"),
      commandItem("help.formats"),
      "-",
      commandItem("help.about"),
    ] },
  ];
}

function handleShortcut(event) {
  if (menus.isOpen() || document.querySelector("dialog[open]")) {
    return;
  }
  keybindings.dispatch(event);
}

const palette = { items: [], active: 0 };

function openPalette() {
  menus.closeAll();
  const box = byId("palette");
  box.hidden = false;
  byId("palette-input").value = "";
  renderPalette();
  byId("palette-input").focus();
}

function closePalette() {
  byId("palette").hidden = true;
}

function renderPalette() {
  const query = byId("palette-input").value.trim().toLowerCase();
  palette.items = commands.filter((item) => (!item.demo || desk.demo) &&
    `${item.category}: ${item.label}`.toLowerCase().includes(query));
  palette.active = Math.min(palette.active, Math.max(0, palette.items.length - 1));
  const list = byId("palette-list");
  list.replaceChildren(...palette.items.map((item, index) => {
    const row = element("li", index === palette.active ? "active" : "");
    row.append(element("span", "palette-category", `${item.category}: `), element("span", "", item.label),
      element("span", "palette-key", keybindings.label(item.id)));
    row.addEventListener("pointerdown", (event) => {
      event.preventDefault();
      closePalette();
      item.run();
    });
    return row;
  }));
  if (palette.items.length === 0) {
    list.append(element("li", "palette-none", "No matching commands"));
  }
}

function paletteKeys(event) {
  if (event.key === "Escape") {
    closePalette();
  } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    const count = palette.items.length;
    if (count !== 0) {
      palette.active = (palette.active + (event.key === "ArrowDown" ? 1 : count - 1)) % count;
      renderPalette();
    }
  } else if (event.key === "Enter") {
    const item = palette.items[palette.active];
    closePalette();
    if (item) {
      item.run();
    }
  } else {
    return;
  }
  event.preventDefault();
}

function createDock() {
  const container = byId("dock");
  const component = new dockview.DockviewComponent(container, {
    theme: (themes.find(state.theme) || themes.find(DEFAULT_THEME)).dock,
    defaultTabComponent: "tab",
    createComponent: (options) => {
      switch (options.name) {
        case "side":
          return new SidePanel();
        case "positions":
        case "orders":
        case "history":
        case "journal":
          return new TradeView(options.name);
        case "robot":
          return new RobotView();
        case "run":
          return new RunView();
        case "scheme":
          return new SchemeView();
        case "chart":
          return new SymbolView("chart");
        case "quotes":
          return new SymbolView("quotes");
        case "output":
          return new OutputView();
        default:
          return new HomeView();
      }
    },
    createTabComponent: () => new TabView(),
    createRightHeaderActionComponent: () => {
      const actions = new HeaderActions();
      actions.element.actions = actions;
      return actions;
    },
    createWatermarkComponent: () => new Watermark(),
    closeEmptyGroups: false,
    popoutUrl: popouts.POPOUT_URL,
  });
  dock = component.api;
  dock.onDidMutateLayout(sweepGroups);
  dock.onDidLayoutChange(() => {
    scheduleSave();
    refreshHeaders();
    syncGroups();
    popouts.refresh();
  });
  dock.onDidActivePanelChange(() => {
    refreshHeaders();
    popouts.refresh();
  });
  dock.onDidPopoutGroupPositionChange(scheduleSave);
  dock.onDidPopoutGroupSizeChange(() => {
    scheduleSave();
    refreshHeaders();
  });
  popouts.attach();
  // NOTE: The windows of dock groups close with the page and hand their tabs back to the main
  // window; the layout saved just before keeps them for the next start.
  window.addEventListener("beforeunload", () => {
    saveLayout();
    layoutFrozen = true;
  });
}

// NOTE: Without the demo its terminals, robots and test runs are gone: the panels that showed them are
// closed, and the charts draw their marks again, because the demo invents signals and notes.
function syncDemo() {
  for (const panel of [...dock.panels]) {
    const params = panelParams(panel);
    const orphan = isSymbolPanel(panel) ? params.kind === "live" && !desk.terminal(params.provider) :
      panel.id.startsWith("robot:") ? !desk.instance(params.instance) :
        panel.id.startsWith("run:") && !desk.model.runs.some((run) => run.id === params.run);
    if (orphan) {
      panel.api.close();
    }
  }
  eachView("chart", (view) => view.schedule());
  renderStatus();
  log(desk.demo ? "The demo mode is on: generated terminals, robots and test runs are shown." :
    "The demo mode is off: only the data of the server is shown.");
}

function renderStatus() {
  byId("status-demo").hidden = !desk.demo;
  const summary = desk.summary();
  byId("status-remote-label").textContent = summary.terminals === 0 ? "No terminals" :
    `${summary.connected} of ${summary.terminals} terminals`;
  byId("status-robots-label").textContent = summary.robots === 0 ? "No robots" :
    `${summary.running} of ${summary.robots} robots running`;
  byId("status-account").hidden = summary.terminals === 0;
  byId("status-equity").textContent = `Equity ${money(summary.equity)}`;
  const profit = byId("status-profit");
  profit.textContent = money(summary.profit, true);
  profit.className = summary.profit >= 0 ? "status-up" : "status-down";
}

function start() {
  themes.start();
  themes.on(syncThemes);
  commands.push(...themeCommands());
  state.themeChoice = storedTheme();
  state.candleStyle = CANDLE_STYLES.some(([key]) => key === storageGet(CANDLE_STYLE_KEY)) ?
    storageGet(CANDLE_STYLE_KEY) : DEFAULT_CANDLE_STYLE;
  applyTheme(state.themeChoice);
  if (systemDark) {
    systemDark.addEventListener("change", () => {
      if (state.themeChoice === SYSTEM_THEME) {
        applyTheme(SYSTEM_THEME);
      }
    });
  }
  createMenubar(byId("menubar"), menubarEntries());
  createDock();
  restoreLayout();
  byId("brand").addEventListener("click", () => showUnique("home"));
  byId("palette-button").addEventListener("click", openPalette);
  byId("palette-input").addEventListener("input", () => {
    palette.active = 0;
    renderPalette();
  });
  byId("palette-input").addEventListener("keydown", paletteKeys);
  byId("palette-input").addEventListener("blur", () => setTimeout(closePalette, 100));
  byId("toggle-sidebar").addEventListener("click", () => toggleSide());
  byId("toggle-panel").addEventListener("click", toggleBottom);
  byId("status-theme").addEventListener("click", (event) => {
    const rect = event.currentTarget.getBoundingClientRect();
    menus.context({ preventDefault() {}, stopPropagation() {}, clientX: rect.left, clientY: rect.top - 4 },
      themeItems);
  });
  byId("status-remote").addEventListener("click", () => showSide("terminals"));
  byId("status-robots").addEventListener("click", () => showSide("robots"));
  byId("status-account").addEventListener("click", () => showBottom("positions"));
  byId("status-demo").addEventListener("click", () => openSettings("misc"));
  for (const name of ["quotes", "trade", "robots", "terminals"]) {
    desk.on(name, renderStatus);
  }
  desk.on("demo", syncDemo);
  renderStatus();
  byId("import-form").addEventListener("submit", submitImport);
  byId("import-file").addEventListener("change", detectImportFormat);
  for (const [source, info] of Object.entries(DISK_SOURCES)) {
    const button = element("button", "option-card");
    button.type = "button";
    button.dataset.source = source;
    button.setAttribute("role", "radio");
    button.append(icon(info.icon), element("span", "option-title", info.label),
      element("span", "option-text", info.text));
    button.addEventListener("click", () => setDiskSource(source));
    byId("disk-sources").append(button);
  }
  disk.steps = stepList(["Source", "Preview", "Import"]);
  byId("disk-steps").replaceWith(disk.steps);
  byId("dictionary-body").append(splitPane(byId("dictionary-tabs"), byId("dictionary-main"), "dictionary"));
  byId("import-provider-auto").addEventListener("change", paintImportProvider);
  byId("import-provider-new").addEventListener("click", () => openProviderEditor("", { onSave: (record) => {
    byId("import-provider-auto").checked = false;
    fillImportProviders(byId("import-provider"), record.id);
    paintImportProvider();
  } }));
  byId("disk-provider").addEventListener("change", renderDiskProvider);
  byId("disk-provider-auto").addEventListener("change", renderDiskProvider);
  byId("disk-provider-new").addEventListener("click", () => openProviderEditor("", { onSave: (record) => {
    byId("disk-provider-auto").checked = false;
    fillImportProviders(byId("disk-provider"), record.id);
    renderDiskProvider();
  } }));
  byId("disk-browse-button").addEventListener("click", browseDiskPath);
  byId("disk-upload").addEventListener("click", () => {
    const provider = diskProvider();
    byId("disk-dialog").close();
    openImportDialog(provider);
  });
  byId("disk-path").addEventListener("input", scheduleDiskComplete);
  byId("disk-path").addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      startDiskAuto();
    }
  });
  byId("disk-scan").addEventListener("click", scanDiskPath);
  byId("web-source").addEventListener("change", () => {
    renderWebSource();
    loadWebSymbols();
  });
  byId("web-data").addEventListener("change", loadWebSymbols);
  byId("web-keep").addEventListener("change", renderWebFolder);
  byId("web-parallel").addEventListener("change", renderWebThreads);
  byId("web-threads").addEventListener("input", renderWebThreads);
  byId("web-threads").addEventListener("change", () => {
    byId("web-threads").value = String(webThreads());
    renderWebThreads();
  });
  byId("web-retries").addEventListener("input", renderWebThreads);
  byId("web-retries").addEventListener("change", () => {
    byId("web-retries").value = String(webRetries());
    renderWebThreads();
  });
  byId("web-stop").addEventListener("change", renderWebThreads);
  byId("web-filter").addEventListener("input", renderWebSymbols);
  byId("web-pick-local").addEventListener("click", () => pickWebSymbols((item) => item.local));
  byId("web-pick-all").addEventListener("click", () => pickWebSymbols(() => true));
  byId("web-pick-none").addEventListener("click", () => pickWebSymbols(() => false));
  byId("disk-auto").addEventListener("click", startDiskAuto);
  byId("disk-back").addEventListener("click", () => showDiskStep("browse"));
  byId("disk-run").addEventListener("click", startDiskImport);
  byId("disk-stop").addEventListener("click", stopDiskImport);
  byId("dictionary-reload").addEventListener("click", () => loadDictionary(true));
  byId("dictionary-check").addEventListener("input", scheduleDictionaryCheck);
  byId("dictionary-check").addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      checkDictionaryPath();
    }
  });
  document.addEventListener("keydown", handleShortcut);
  document.addEventListener("contextmenu", (event) => {
    if (!event.target.closest("input, textarea")) {
      event.preventDefault();
    }
  });
  log(desk.demo ? `${APP_NAME} started. The trading desk shows demo data.` :
    `${APP_NAME} started. The demo mode is off: the trading desk shows only the data of the server.`);
  loadProviders();
}

start();
