"use strict";

const PAGE_SIZE = 1000;
const CHART_PAGE_SIZE = 10000;
const MAX_RECORDS = 200000;
const INITIAL_CANDLES = 200;
const DEFAULT_TIMEFRAME = "m1";
const TICK_FIELDS = ["time", "bid", "ask"];
const CANDLE_FIELDS = ["time", "index", "open", "close", "low", "high"];
const TICK_STRIDE = TICK_FIELDS.length;
const CANDLE_STRIDE = CANDLE_FIELDS.length;
const EMPTY_SERIES = new Float64Array(0);
const CANDLE_STYLE_KEY = "metabox.candles.style";
const DEFAULT_CANDLE_STYLE = "gradient";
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
const LAYOUT_KEY = "metabox.layout.v1";
const THEME_KEY = "metabox.theme";
const NAVIGATOR_WIDTH = 260;
const OUTPUT_HEIGHT = 150;
const LOG_LIMIT = 500;

const THEMES = [
  ["Arc+", "themeArcPlus"],
  ["Dark", "themeDark"],
  ["Light", "themeLight"],
  ["Visual Studio", "themeVisualStudio"],
  ["Abyss", "themeAbyss"],
  ["Dracula", "themeDracula"],
  ["Nord", "themeNord"],
  ["Monokai", "themeMonokai"],
  ["Catppuccin Mocha", "themeCatppuccinMocha"],
  ["GitHub Dark", "themeGithubDark"],
  ["GitHub Light", "themeGithubLight"],
  ["Solarized Light", "themeSolarizedLight"],
  ["Light (spaced)", "themeLightSpaced"],
  ["Abyss (spaced)", "themeAbyssSpaced"],
].filter(([, key]) => dockview[key]);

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

const ICONS = {
  split: '<svg viewBox="0 0 16 16"><path d="M2 2.5h12v11H2zM8 2.5v11" fill="none" stroke="currentColor"/></svg>',
  maximize: '<svg viewBox="0 0 16 16"><path d="M3 3h10v10H3z" fill="none" stroke="currentColor"/></svg>',
  restore: '<svg viewBox="0 0 16 16"><path d="M3 5h8v8H3zM5 5V3h8v8h-2" fill="none" stroke="currentColor"/></svg>',
  more: '<svg viewBox="0 0 16 16"><circle cx="3.5" cy="8" r="1.2"/><circle cx="8" cy="8" r="1.2"/>' +
    '<circle cx="12.5" cy="8" r="1.2"/></svg>',
  close: '<svg viewBox="0 0 16 16"><path d="M4 4l8 8M12 4l-8 8" stroke="currentColor" stroke-width="1.3"/></svg>',
  add: '<svg viewBox="0 0 16 16"><path d="M8 3v10M3 8h10" stroke="currentColor" stroke-width="1.3"/></svg>',
  import: '<svg viewBox="0 0 16 16"><path d="M8 2v8M4.5 6.5L8 10l3.5-3.5M3 13h10" fill="none" stroke="currentColor"' +
    ' stroke-width="1.3"/></svg>',
  refresh: '<svg viewBox="0 0 16 16"><path d="M13 8a5 5 0 1 1-1.5-3.5M13 2.5v3h-3" fill="none" stroke="currentColor"' +
    ' stroke-width="1.3"/></svg>',
  chevron: '<svg viewBox="0 0 16 16"><path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.3"/></svg>',
};

const state = {
  kind: "test",
  providers: [],
  collapsed: new Set(),
  selected: null,
  theme: "themeArcPlus",
  candleStyle: DEFAULT_CANDLE_STYLE,
  logs: [],
};

const views = new Map();
const tabs = new Map();
const byId = (id) => document.getElementById(id);
let dock = null;
let saveTimer = 0;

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

function iconButton(icon, title, action) {
  const button = element("button", "icon-button");
  button.innerHTML = ICONS[icon];
  button.title = title;
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    action(event);
  });
  return button;
}

async function api(method, path, body, contentType) {
  const options = { method, headers: {} };
  if (body !== undefined) {
    options.body = body;
    options.headers["Content-Type"] = contentType || "application/json";
  }
  const response = await fetch(path, options);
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

function formatSeconds(seconds, timeframe) {
  const text = new Date(seconds * 1000).toISOString().replace("T", " ");
  if (/^(d|w|mn)/.test(timeframe || "")) {
    return text.slice(0, 10);
  }
  return timeframe && timeframe.startsWith("s") ? text.slice(0, 19) : text.slice(0, 16);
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
  if (!LITTLE_ENDIAN) {
    throw new Error("binary quotes need a little-endian browser");
  }
  const response = await fetch(path);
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

function log(text, level) {
  const now = new Date();
  state.logs.push({ time: now.toTimeString().slice(0, 8), text, level: level || "info" });
  if (state.logs.length > LOG_LIMIT) {
    state.logs.splice(0, state.logs.length - LOG_LIMIT);
  }
  const status = byId("status");
  status.textContent = text;
  status.classList.toggle("error", level === "error");
  eachView("output", (view) => view.render());
}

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
    state.providers = await api("GET", `/api/${state.kind}/providers`);
  } catch (error) {
    state.providers = [];
    log(error.message, "error");
  }
  renderNavigators();
}

function renderNavigators() {
  eachView("navigator", (view) => view.render());
  byId("status-kind").textContent = state.kind === "test" ? "Test data" : "Real-time";
}

function switchKind(kind) {
  state.kind = kind;
  loadProviders();
}

class NavigatorView {
  constructor() {
    this.name = "navigator";
    this.element = element("div", "view navigator");
    this.kinds = element("div", "segmented");
    for (const [kind, label] of [["test", "Test data"], ["realtime", "Real-time"]]) {
      const button = element("button", "segment", label);
      button.dataset.kind = kind;
      button.addEventListener("click", () => switchKind(kind));
      this.kinds.append(button);
    }
    this.toolbar = element("div", "view-toolbar");
    this.addButton = iconButton("add", "New provider…", () => runCommand("file.newProvider"));
    this.importButton = iconButton("import", "Import symbol…", () => runCommand("file.importSymbol"));
    this.toolbar.append(element("span", "view-caption", "Providers"), this.addButton, this.importButton,
      iconButton("refresh", "Refresh", () => loadProviders()));
    this.tree = element("ul", "tree");
    this.empty = element("p", "empty");
    this.element.append(this.kinds, this.toolbar, this.tree, this.empty);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => navigatorMenu()));
  }

  init(parameters) {
    this.id = parameters.api.id;
    views.set(this.id, this);
    this.render();
  }

  render() {
    const realtime = state.kind === "realtime";
    for (const button of this.kinds.children) {
      button.classList.toggle("active", button.dataset.kind === state.kind);
    }
    this.addButton.disabled = realtime;
    this.importButton.disabled = realtime || state.providers.length === 0;
    this.empty.textContent = state.providers.length !== 0 ? "" :
      realtime ? "Real-time quotes are not implemented yet." :
      "No providers yet. Right-click here or use File → New provider.";
    this.tree.replaceChildren();
    for (const provider of state.providers) {
      const key = `${state.kind}/${provider.name}`;
      const collapsed = state.collapsed.has(key);
      const item = element("li", collapsed ? "collapsed" : "");
      const row = element("div", "tree-row provider");
      const chevron = element("span", "chevron");
      chevron.innerHTML = ICONS.chevron;
      row.append(chevron, element("span", "tree-label", provider.name),
        element("span", "tree-count", String(provider.symbols.length)));
      row.addEventListener("click", () => toggleProvider(key));
      row.addEventListener("contextmenu", (event) => menus.context(event, () => providerMenu(provider.name, key)));
      const list = element("ul");
      for (const symbol of provider.symbols) {
        const params = { kind: state.kind, provider: provider.name, symbol };
        const entry = element("li", "tree-row symbol", symbol);
        entry.tabIndex = 0;
        if (sameSymbol(state.selected, params)) {
          entry.classList.add("selected");
        }
        entry.addEventListener("click", () => openSymbol("chart", params));
        entry.addEventListener("keydown", (event) => {
          if (event.key === "Enter") {
            openSymbol("chart", params);
          }
        });
        entry.addEventListener("contextmenu", (event) => menus.context(event, () => symbolMenu(params)));
        list.append(entry);
      }
      if (provider.symbols.length === 0) {
        list.append(element("li", "tree-row none", "no symbols"));
      }
      item.append(row, list);
      this.tree.append(item);
    }
  }

  dispose() {
    views.delete(this.id);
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
  const realtime = state.kind === "realtime";
  return [
    { label: "New Provider…", action: () => runCommand("file.newProvider"), disabled: realtime },
    { label: "Import Symbol…", action: () => runCommand("file.importSymbol"),
      disabled: realtime || state.providers.length === 0 },
    { label: "Import from Disk…", action: () => runCommand("file.importDisk"),
      disabled: realtime || state.providers.length === 0 },
    "-",
    { label: "Test Data", checked: !realtime, action: () => switchKind("test") },
    { label: "Real-time", checked: realtime, action: () => switchKind("realtime") },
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
    { label: "Import Symbol…", action: () => openImportDialog(provider), disabled: state.kind === "realtime" },
    { label: "Import from Disk…", action: () => openDiskDialog(provider), disabled: state.kind === "realtime" },
    { label: "New Provider…", action: () => runCommand("file.newProvider"), disabled: state.kind === "realtime" },
    "-",
    { label: state.collapsed.has(key) ? "Expand" : "Collapse", action: () => toggleProvider(key) },
    { label: "Copy Name", action: () => copyText(provider) },
    "-",
    { label: "Refresh", action: () => loadProviders() },
  ];
}

function symbolMenu(params) {
  return [
    { label: "Open Chart", action: () => openSymbol("chart", params) },
    { label: "Open Quotes Table", action: () => openSymbol("quotes", params) },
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
    this.chart = null;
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
    this.from = element("input");
    this.from.type = "datetime-local";
    this.from.step = "0.001";
    this.from.title = "First record time (UTC)";
    this.from.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        this.load(this.fromValue());
      }
    });
    const go = element("button", "text-button", "Go");
    go.addEventListener("click", () => this.load(this.fromValue()));
    this.next = element("button", "text-button", "Next page");
    this.next.addEventListener("click", () => this.load(this.nextKey(), this.nextIndex()));
    this.badge = element("span", "series-badge");
    this.readout = element("span", "readout");
    toolbar.append(this.modes, this.interval, element("span", "view-caption", "From"), this.from, go,
      this.next, this.badge, this.readout);
    this.element.append(toolbar);
    if (name === "chart") {
      this.host = element("div", "chart-canvas");
      this.element.append(this.host);
      this.observer = new ResizeObserver(() => this.chart && this.chart.resize());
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
    this.open();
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

  get pageSize() {
    return this.name === "chart" ? CHART_PAGE_SIZE : PAGE_SIZE;
  }

  async open() {
    try {
      this.info = await api("GET", symbolPath(this.params));
    } catch (error) {
      this.info = null;
      log(`${this.params.symbol}: ${error.message}`, "error");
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
    this.badge.title = `${this.info.count.toLocaleString()} ${this.info.data === "candles" ?
      "candles" : "ticks"} stored`;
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
    this.data = EMPTY_SERIES;
    this.updateControls();
    if (this.table) {
      this.table.innerHTML = this.candles ?
        "<thead><tr><th>Time (UTC)</th><th>Open</th><th>High</th><th>Low</th><th>Close</th></tr></thead>" :
        "<thead><tr><th>Time (UTC)</th><th>Bid</th><th>Ask</th><th>Spread</th></tr></thead>";
      this.table.append(this.rows);
    }
    this.load(0);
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
    if (!this.info) {
      this.badge.textContent = "";
    } else if (stored === "candles") {
      this.badge.textContent = `candles ${this.info.timeframe.toUpperCase()}`;
    } else {
      this.badge.textContent = this.candles ? "candles from ticks" : "ticks";
    }
  }

  fromValue() {
    if (!this.from.value) {
      return 0;
    }
    const millis = Date.parse(this.from.value + "Z");
    if (Number.isNaN(millis)) {
      return 0;
    }
    return this.candles ? Math.floor(millis / 1000) : millis * 1000;
  }

  timeAt(index) {
    return this.data[index * this.stride];
  }

  nextKey() {
    if (this.count === 0) {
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
    const page = await apiSeries(this.pagePath(from, index));
    if (page.length % this.stride !== 0) {
      throw new Error(`unexpected response size (${page.byteLength} bytes)`);
    }
    return mode === this.mode && timeframe === this.timeframe ? page : null;
  }

  async load(from, index = 0) {
    if (!this.info) {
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
    const zoom = this.chart.getOption().dataZoom[0];
    let data = joinSeries(this.data, page);
    if (data.length > MAX_RECORDS * this.stride) {
      data = data.subarray(data.length - MAX_RECORDS * this.stride);
    }
    this.data = data;
    this.render(false);
    this.chart.dispatchAction({ type: "dataZoom", startValue: zoom.startValue, endValue: zoom.endValue });
  }

  formatKey(time) {
    return this.candles ? formatSeconds(time / 1000, this.timeframe) : formatTime(Math.round(time * 1000));
  }

  record(index) {
    const offset = index * this.stride;
    const data = this.data;
    if (this.candles) {
      return { time: data[offset], open: data[offset + 2], close: data[offset + 3], low: data[offset + 4],
        high: data[offset + 5] };
    }
    return { time: data[offset], bid: data[offset + 1], ask: data[offset + 2] };
  }

  render(reset) {
    this.updateControls();
    if (this.name === "chart") {
      this.draw(reset);
      return;
    }
    const fragment = document.createDocumentFragment();
    const digits = this.digits;
    for (let index = 0; index < this.count; index++) {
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
    this.rows.replaceChildren(fragment);
  }

  palette() {
    const style = getComputedStyle(this.element);
    const value = (name, fallback) => style.getPropertyValue(name).trim() || fallback;
    return {
      text: value("--muted", "#8b8b8b"), grid: value("--grid", "rgba(128,128,128,0.15)"),
      bid: value("--bid", "#4fc1ff"), ask: value("--ask", "#f48771"),
      up: value("--up", "#26a69a"), down: value("--down", "#ef5350"),
      background: value("--bar", "#252526"), border: value("--border", "#444"),
      font: value("--font", "system-ui, sans-serif"), mono: value("--mono", "monospace"),
    };
  }

  candleLabel(value) {
    const first = this.count === 0 ? 0 : this.data[1];
    const index = Math.round(value) - first;
    if (index < 0 || index >= this.count || Math.abs(value - Math.round(value)) > 1e-6) {
      return "";
    }
    return formatSeconds(this.timeAt(index) / 1000, this.timeframe);
  }

  draw(reset = true) {
    if (!this.host || !this.host.isConnected || typeof echarts === "undefined") {
      return;
    }
    if (!this.chart) {
      this.chart = echarts.init(this.host, null, { renderer: "canvas",
        devicePixelRatio: window.devicePixelRatio || 1 });
      this.chart.on("datazoom", () => {
        const zoom = this.chart.getOption().dataZoom[0];
        if (zoom.end >= 99.5) {
          this.append();
        }
      });
    }
    const colors = this.palette();
    const candles = this.candles;
    const axisLine = { lineStyle: { color: colors.grid } };
    const option = {
      backgroundColor: "transparent",
      animation: true,
      animationDuration: 300,
      animationDurationUpdate: 0,
      textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
      grid: { left: 8, right: 64, top: 12, bottom: 44 },
      tooltip: {
        trigger: "axis",
        axisPointer: { type: "cross", animation: false, label: { backgroundColor: colors.border,
          formatter: (params) => params.axisDimension === "x" && candles ?
            this.candleLabel(params.value) : params.axisDimension === "x" ?
            this.formatKey(params.value) : Number(params.value).toFixed(this.digits) } },
        backgroundColor: colors.background,
        borderColor: colors.border,
        textStyle: { color: colors.text, fontFamily: colors.mono, fontSize: 12 },
        formatter: (items) => this.tooltip(items),
      },
      xAxis: candles ? {
        type: "value",
        scale: true,
        minInterval: 1,
        min: (extent) => extent.min - 0.5,
        max: (extent) => extent.max + 0.5,
        axisLine,
        axisLabel: { color: colors.text, hideOverlap: true, formatter: (value) => this.candleLabel(value) },
        splitLine: { show: false },
      } : {
        type: "time",
        axisLine,
        axisLabel: { color: colors.text, hideOverlap: true },
        splitLine: { show: true, lineStyle: { color: colors.grid } },
      },
      yAxis: {
        type: "value",
        scale: true,
        position: "right",
        axisLabel: { color: colors.text, formatter: (value) => value.toFixed(this.digits) },
        splitLine: { lineStyle: { color: colors.grid } },
      },
      dataZoom: [
        { type: "inside", xAxisIndex: 0, filterMode: "filter", zoomOnMouseWheel: true,
          moveOnMouseMove: true, preventDefaultMouseMove: true, minValueSpan: candles ? 10 : undefined },
        { type: "slider", xAxisIndex: 0, height: 18, bottom: 8, borderColor: colors.border,
          textStyle: { color: colors.text }, showDetail: false },
      ],
      series: candles ? [{
        name: "candles",
        type: "custom",
        dimensions: CANDLE_FIELDS,
        encode: { x: "index", y: ["open", "close", "low", "high"], tooltip: ["open", "close", "low", "high"] },
        data: this.data,
        renderItem: candleRenderer(state.candleStyle, colors),
        clip: true,
        animation: false,
      }] : [
        { name: "bid", type: "line", showSymbol: false, sampling: "minmax", dimensions: TICK_FIELDS,
          encode: { x: "time", y: "bid" }, data: this.data, animation: false,
          lineStyle: { width: 1.25, color: colors.bid }, itemStyle: { color: colors.bid } },
        { name: "ask", type: "line", showSymbol: false, sampling: "minmax", dimensions: TICK_FIELDS,
          encode: { x: "time", y: "ask" }, data: this.data, animation: false,
          lineStyle: { width: 1.25, color: colors.ask }, itemStyle: { color: colors.ask } },
      ],
      graphic: this.count === 0 ? [{ type: "text", left: 12, top: 12,
        style: { text: this.info ? "No records" : "Symbol is not available", fill: colors.text } }] : [],
    };
    if (reset && candles && this.count > INITIAL_CANDLES) {
      const first = this.data[1];
      option.dataZoom[0].startValue = first;
      option.dataZoom[0].endValue = first + INITIAL_CANDLES - 1;
    }
    this.chart.setOption(option, { notMerge: reset, lazyUpdate: false });
  }

  tooltip(items) {
    if (!items.length || items[0].dataIndex >= this.count) {
      return "";
    }
    const record = this.record(items[0].dataIndex);
    const digits = this.digits;
    const time = this.formatKey(record.time);
    if (this.candles) {
      const change = record.close - record.open;
      this.readout.textContent = `${time}  O ${record.open.toFixed(digits)}  ` +
        `H ${record.high.toFixed(digits)}  L ${record.low.toFixed(digits)}  C ${record.close.toFixed(digits)}`;
      return `${time}<br>Open ${record.open.toFixed(digits)}<br>` +
        `High ${record.high.toFixed(digits)}<br>Low ${record.low.toFixed(digits)}<br>` +
        `Close ${record.close.toFixed(digits)}<br>Change ${change >= 0 ? "+" : ""}${change.toFixed(digits)}`;
    }
    const spread = Math.round((record.ask - record.bid) * 10 ** digits);
    this.readout.textContent = `${time}  bid ${record.bid.toFixed(digits)}  ask ${record.ask.toFixed(digits)}`;
    return `${time}<br>Bid ${record.bid.toFixed(digits)}<br>Ask ${record.ask.toFixed(digits)}<br>Spread ${spread}`;
  }

  menu() {
    const other = this.name === "chart" ? "quotes" : "chart";
    const items = [
      { label: "Reload", action: () => this.open() },
      { label: other === "chart" ? "Open Chart" : "Open Quotes Table", action: () => openSymbol(other, this.params) },
    ];
    if (this.info && this.info.data === "ticks") {
      items.push({ label: this.candles ? "Show Ticks" : "Show Candles",
        action: () => this.setMode(this.candles ? "ticks" : "candles") });
    }
    if (this.candles) {
      items.push({ label: "Candle Style", submenu: candleStyleItems });
    }
    items.push("-", ...panelLayoutItems(dock.getPanel(this.id)));
    return items;
  }

  dispose() {
    if (this.observer) {
      this.observer.disconnect();
    }
    if (this.chart) {
      this.chart.dispose();
      this.chart = null;
    }
    views.delete(this.id);
  }
}

class OutputView {
  constructor() {
    this.name = "output";
    this.element = element("div", "view output");
    this.list = element("div", "output-list");
    this.element.append(this.list);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => [
      { label: "Clear Output", action: () => {
        state.logs = [];
        eachView("output", (view) => view.render());
      } },
      "-",
      ...panelLayoutItems(dock.getPanel(this.id)),
    ]));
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
      row.append(element("span", "output-time", line.time), element("span", "", line.text));
      fragment.append(row);
    }
    this.list.replaceChildren(fragment);
    this.list.scrollTop = this.list.scrollHeight;
  }

  dispose() {
    views.delete(this.id);
  }
}

class WelcomeView {
  constructor() {
    this.name = "welcome";
    this.element = element("div", "view welcome");
    const box = element("div", "welcome-box");
    box.append(element("h1", "", "metabox"), element("p", "welcome-lead", "Quotes database viewer"));
    const start = element("div", "welcome-section");
    start.append(element("h2", "", "Start"));
    for (const [label, command] of [["New provider…", "file.newProvider"], ["Import symbol…", "file.importSymbol"],
        ["Show all commands", "view.palette"]]) {
      const link = element("button", "link-button", label);
      link.addEventListener("click", () => runCommand(command));
      start.append(link);
    }
    const keys = element("div", "welcome-section");
    keys.append(element("h2", "", "Keyboard"));
    const table = element("table", "keys");
    for (const command of commands.filter((item) => item.shortcut)) {
      const row = element("tr");
      row.append(element("td", "", `${command.category}: ${command.label}`), element("td", "", command.shortcut));
      table.append(row);
    }
    keys.append(table);
    const tips = element("div", "welcome-section");
    tips.append(element("h2", "", "Layout"),
      element("p", "", "Drag a tab to any edge of a panel to split it, or onto the tab strip to stack it."),
      element("p", "", "Right-click a tab for split, maximize, floating window and color commands."),
      element("p", "", "The layout and theme are saved in this browser."));
    box.append(start, keys, tips);
    this.element.append(box);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () =>
      panelLayoutItems(dock.getPanel(this.id))));
  }

  init(parameters) {
    this.id = parameters.api.id;
    views.set(this.id, this);
  }

  dispose() {
    views.delete(this.id);
  }
}

class TabView {
  constructor() {
    this.element = element("div", "mb-tab");
    this.label = element("span", "mb-tab-label");
    this.close = iconButton("close", "Close (Ctrl+Alt+W)", () => this.api.close());
    this.close.classList.add("mb-tab-close");
    this.close.addEventListener("pointerdown", (event) => event.stopPropagation());
    this.element.append(this.label, this.close);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => tabMenu(dock.getPanel(this.api.id))));
    this.element.addEventListener("auxclick", (event) => {
      if (event.button === 1) {
        this.api.close();
      }
    });
  }

  init(parameters) {
    this.api = parameters.api;
    this.label.textContent = parameters.title || parameters.api.title || "";
    this.subscription = parameters.api.onDidTitleChange((event) => {
      this.label.textContent = event.title;
    });
    tabs.set(parameters.api.id, this);
    applyAccent(this.element, parameters.params && parameters.params.accent);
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
    this.element.append(
      iconButton("split", "Split Right (Ctrl+\\)", () => splitPanel(this.group.activePanel, "right")),
      this.maximize,
      iconButton("more", "More actions…", (event) => {
        const rect = event.currentTarget.getBoundingClientRect();
        menus.context({ preventDefault() {}, stopPropagation() {}, clientX: rect.left, clientY: rect.bottom },
          () => tabMenu(this.group.activePanel));
      }));
    this.refresh();
    this.subscription = dock.onDidMaximizedGroupChange ? dock.onDidMaximizedGroupChange(() => this.refresh()) : null;
  }

  refresh() {
    const maximized = this.group.api.isMaximized();
    this.maximize.innerHTML = maximized ? ICONS.restore : ICONS.maximize;
    this.maximize.title = maximized ? "Restore group" : "Maximize group";
  }

  dispose() {
    if (this.subscription) {
      this.subscription.dispose();
    }
  }
}

class Watermark {
  constructor() {
    this.element = element("div", "watermark");
    this.element.append(element("div", "watermark-title", "metabox"),
      element("div", "", "Ctrl+B  Navigator"), element("div", "", "F1  Command palette"),
      element("div", "", "Ctrl+Alt+O  Output"));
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
  return [
    ...Object.keys(SIDES).map((side) => ({ label: SIDES[side].label, disabled: !canSplit,
      shortcut: side === "right" ? "Ctrl+\\" : side === "down" ? "Ctrl+Alt+\\" : "",
      action: () => splitPanel(panel, side) })),
    "-",
    { label: maximized ? "Restore Group" : "Maximize Group", shortcut: "Ctrl+Alt+M",
      action: () => toggleMaximize(panel) },
    { label: floating ? "Dock Floating Window" : "Move to Floating Window",
      action: () => floating ? dockPanel(panel) : floatPanel(panel) },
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
    { label: "Close", shortcut: "Ctrl+Alt+W", action: () => panel.api.close() },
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

function editorGroup(exclude) {
  const active = dock.activePanel;
  const preferred = ["chart", "quotes", "welcome"];
  if (active && preferred.includes(panelName(active)) && active.group !== exclude &&
      active.api.location.type === "grid") {
    return active.group;
  }
  for (const group of dock.groups) {
    if (group !== exclude && group.api.location.type === "grid" &&
        group.panels.some((panel) => preferred.includes(panelName(panel)))) {
      return group;
    }
  }
  return null;
}

function editorPosition() {
  const group = editorGroup(null);
  if (group) {
    return { referenceGroup: group };
  }
  if (dock.getPanel("navigator")) {
    return { referencePanel: "navigator", direction: "right" };
  }
  return undefined;
}

function symbolTitle(name, params) {
  return name === "chart" ? `${params.symbol} · ${params.provider}` : `${params.symbol} quotes`;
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
        panel.api.setActive();
        return panel;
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

function showUnique(id) {
  const existing = dock.getPanel(id);
  if (existing) {
    existing.api.setActive();
    return existing;
  }
  if (id === "navigator") {
    const panel = dock.addPanel({ id, component: "navigator", tabComponent: "tab", title: "Navigator",
      position: { direction: "left" } });
    panel.api.group.api.setSize({ width: NAVIGATOR_WIDTH });
    return panel;
  }
  if (id === "output") {
    const panel = dock.addPanel({ id, component: "output", tabComponent: "tab", title: "Output",
      position: { direction: "below" } });
    panel.api.group.api.setSize({ height: OUTPUT_HEIGHT });
    return panel;
  }
  return dock.addPanel({ id, component: "welcome", tabComponent: "tab", title: "Welcome",
    position: editorPosition() });
}

function toggleUnique(id) {
  const existing = dock.getPanel(id);
  if (existing && existing.api.isGroupActive && existing.api.isActive) {
    existing.api.close();
  } else {
    showUnique(id);
  }
}

function defaultLayout() {
  dock.clear();
  dock.addPanel({ id: "navigator", component: "navigator", tabComponent: "tab", title: "Navigator" });
  dock.addPanel({ id: "welcome", component: "welcome", tabComponent: "tab", title: "Welcome",
    position: { referencePanel: "navigator", direction: "right" } });
  dock.addPanel({ id: "output", component: "output", tabComponent: "tab", title: "Output",
    position: { referencePanel: "welcome", direction: "below" } });
  dock.getPanel("navigator").api.group.api.setSize({ width: NAVIGATOR_WIDTH });
  dock.getPanel("output").api.group.api.setSize({ height: OUTPUT_HEIGHT });
}

function restoreLayout() {
  const saved = storageGet(LAYOUT_KEY);
  if (saved) {
    try {
      dock.fromJSON(JSON.parse(saved));
      if (dock.panels.length !== 0) {
        return;
      }
    } catch (error) {
      console.warn("metabox: saved layout ignored", error);
    }
  }
  defaultLayout();
}

function scheduleSave() {
  clearTimeout(saveTimer);
  saveTimer = setTimeout(() => {
    try {
      storageSet(LAYOUT_KEY, JSON.stringify(dock.toJSON()));
    } catch (error) {
      console.warn("metabox: layout not saved", error);
    }
  }, 300);
}

function resetLayout() {
  storageSet(LAYOUT_KEY, null);
  defaultLayout();
  log("Layout reset.");
}

function themeLabel(key) {
  const found = THEMES.find(([, themeKey]) => themeKey === key);
  return found ? found[0] : key;
}

function applyTheme(key) {
  const theme = dockview[key] || dockview.themeArcPlus;
  state.theme = dockview[key] ? key : "themeArcPlus";
  document.body.className = `${theme.className} scheme-${theme.colorScheme || "dark"}`;
  byId("status-theme").textContent = themeLabel(state.theme);
  storageSet(THEME_KEY, state.theme);
  if (dock) {
    dock.updateOptions({ theme });
    requestAnimationFrame(() => eachView("chart", (view) => view.draw(false)));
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
  const tone = { up: candleTone(style, colors, colors.up), down: candleTone(style, colors, colors.down) };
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
  return THEMES.map(([label, key]) => ({ label, checked: state.theme === key, action: () => applyTheme(key) }));
}

function openProviderDialog() {
  if (state.kind === "realtime") {
    log("Providers for real-time data are not supported yet.", "error");
    return;
  }
  byId("provider-name").value = "";
  byId("provider-error").textContent = "";
  byId("provider-dialog").showModal();
}

function openImportDialog(provider) {
  if (state.kind === "realtime" || state.providers.length === 0) {
    log("Create a test data provider first.", "error");
    return;
  }
  const select = byId("import-provider");
  select.replaceChildren(...state.providers.map((item) => new Option(item.name)));
  if (typeof provider === "string") {
    select.value = provider;
  } else if (state.selected && state.selected.kind === state.kind) {
    select.value = state.selected.provider;
  }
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
    target.append(element("p", "error", detection.error));
  } else if (detection.matches.length === 0) {
    target.append(element("p", "error", "Unknown file format. See Help → Supported Import Formats."));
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

async function openFormatsDialog() {
  const list = byId("formats-list");
  list.replaceChildren(element("p", "hint", "Loading…"));
  byId("formats-dialog").showModal();
  try {
    const formats = await api("GET", "/api/import/formats");
    list.replaceChildren(...formats.map((info) => formatCard(info, { documents: true })));
  } catch (error) {
    list.replaceChildren(element("p", "error", error.message));
  }
}

async function submitProvider(event) {
  if (event.submitter && event.submitter.value === "cancel") {
    return;
  }
  event.preventDefault();
  try {
    const result = await api("POST", `/api/${state.kind}/providers`,
      JSON.stringify({ name: byId("provider-name").value }));
    byId("provider-dialog").close();
    log(`Provider ${result.name || byId("provider-name").value} created.`);
    await loadProviders();
  } catch (error) {
    byId("provider-error").textContent = error.message;
  }
}

async function submitImport(event) {
  if (event.submitter && event.submitter.value === "cancel") {
    return;
  }
  event.preventDefault();
  const kind = state.kind;
  const provider = byId("import-provider").value;
  const name = byId("import-name").value;
  const file = byId("import-file").files[0];
  const match = detection.matches[detection.selected];
  if (!match) {
    byId("import-error").textContent = detection.matches.length > 1 ? "Choose the file format." :
      "The file format is not recognized.";
    return;
  }
  const button = event.submitter;
  try {
    button.disabled = true;
    byId("import-error").textContent = "Importing…";
    const query = new URLSearchParams({ name, file: file.name, format: match.info.format,
      version: match.info.version });
    const database = importDatabaseSettings("import-dialog");
    if (database) {
      query.set("database", JSON.stringify(database));
    }
    const result = await api("POST", `/api/${kind}/providers/${encodeURIComponent(provider)}/symbols?${query}`,
      file, "text/csv");
    byId("import-dialog").close();
    log(`Imported ${result.count} ${result.data === "candles" ? "candles" : "quotes"} into ` +
      `${provider}/${result.name} (${match.info.title}).`);
    await loadProviders();
    openSymbol("chart", { kind, provider, symbol: result.name });
  } catch (error) {
    byId("import-error").textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

const DICTIONARY_TABS = [
  ["currency", "Currencies"],
  ["metal", "Metals"],
  ["crypto", "Crypto"],
  ["future", "Futures"],
  ["cfd", "CFDs"],
  ["stock", "Stocks"],
  ["rules", "Rules"],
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
    byId("dictionary-path").textContent = `File: ${dictionary.info.path || "built-in defaults"}`;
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
  byId("dictionary-tabs").replaceChildren(...DICTIONARY_TABS.map(([key, title]) => {
    const summary = dictionarySummary(key);
    const button = element("button", key === dictionary.tab ? "dictionary-tab active" : "dictionary-tab");
    button.type = "button";
    button.setAttribute("role", "tab");
    button.setAttribute("aria-selected", String(key === dictionary.tab));
    button.append(element("span", "", title));
    if (summary) {
      button.append(element("span", "dictionary-count", String(summary.count)));
    }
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
      dictionary.entries[tab] = await api("GET", `/api/dictionary/symbols/${tab}`);
    } catch (error) {
      page.replaceChildren(element("p", "error", error.message));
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
      target.replaceChildren(element("p", "error", "No symbol recognized."));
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
      target.replaceChildren(element("p", "error", error.message));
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
const DISK_POLL = 500;
const SYMBOL_PATTERN = /^[a-z0-9][a-z0-9._-]{0,63}$/;

const disk = { folder: null, selected: null, plan: null, rows: [], job: 0, timer: 0, auto: false };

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

function showDiskStep(step) {
  byId("disk-browse").hidden = step !== "browse";
  byId("disk-plan").hidden = step !== "plan";
  byId("disk-progress").hidden = step !== "progress";
  byId("disk-scan").hidden = step !== "browse";
  byId("disk-auto").hidden = step !== "browse";
  byId("disk-back").hidden = step !== "plan";
  byId("disk-run").hidden = step !== "plan";
  byId("disk-stop").hidden = step !== "progress";
  byId("disk-provider").disabled = step !== "browse";
  byId("disk-error").textContent = "";
  if (typeof updateDiskDatabaseTab === "function") {
    updateDiskDatabaseTab();
  }
}

function openDiskDialog(provider) {
  if (state.kind === "realtime" || state.providers.length === 0) {
    log("Create a test data provider first.", "error");
    return;
  }
  const select = byId("disk-provider");
  select.replaceChildren(...state.providers.map((item) => new Option(item.name)));
  if (typeof provider === "string") {
    select.value = provider;
  } else if (state.selected && state.selected.kind === state.kind) {
    select.value = state.selected.provider;
  }
  resetImportDatabase("disk-dialog");
  byId("disk-dialog").showModal();
  if (disk.job && disk.timer) {
    showDiskStep("progress");
    return;
  }
  showDiskStep("browse");
  loadDiskFolder(storageGet(DISK_PATH_KEY) || "");
}

async function loadDiskFolder(path) {
  try {
    const folder = await api("GET", `/api/files?path=${encodeURIComponent(path)}`);
    disk.folder = folder;
    disk.selected = null;
    storageSet(DISK_PATH_KEY, folder.path);
    byId("disk-path").value = folder.path;
    byId("disk-error").textContent = "";
    renderDiskFolder();
  } catch (error) {
    if (path && !disk.folder) {
      storageSet(DISK_PATH_KEY, null);
      await loadDiskFolder("");
      return;
    }
    byId("disk-error").textContent = error.message;
  }
}

function renderDiskFolder() {
  const folder = disk.folder;
  const crumbs = byId("disk-crumbs");
  crumbs.replaceChildren();
  const parts = folder.path.split("/").filter(Boolean);
  const root = element("button", "disk-crumb", "/");
  root.type = "button";
  root.addEventListener("click", () => loadDiskFolder("/"));
  crumbs.append(root);
  parts.forEach((part, index) => {
    const button = element("button", "disk-crumb", part);
    button.type = "button";
    button.addEventListener("click", () => loadDiskFolder(`/${parts.slice(0, index + 1).join("/")}`));
    crumbs.append(button);
  });
  const list = byId("disk-list");
  list.replaceChildren();
  if (folder.entries.length === 0) {
    list.append(element("p", "hint disk-empty", "This folder is empty."));
  }
  folder.entries.forEach((entry) => {
    const path = joinPath(folder.path, entry.name);
    const row = element("div", `disk-entry disk-${entry.kind}`);
    row.setAttribute("role", "option");
    row.append(element("span", "disk-icon", entry.kind === "directory" ? "▸" : entry.kind === "archive" ? "▣" : "·"));
    row.append(element("span", "disk-name", entry.name));
    row.append(element("span", "disk-size", entry.kind === "directory" ? "" : formatBytes(entry.size)));
    row.append(element("span", "disk-date", new Date(entry.modified).toLocaleDateString()));
    if (disk.selected && disk.selected.path === path) {
      row.classList.add("selected");
    }
    row.addEventListener("click", () => {
      disk.selected = { path, kind: entry.kind };
      renderDiskFolder();
    });
    row.addEventListener("dblclick", () => {
      if (entry.kind === "directory") {
        loadDiskFolder(path);
      } else {
        disk.selected = { path, kind: entry.kind };
        renderDiskFolder();
      }
    });
    list.append(row);
  });
  byId("disk-selection").textContent = disk.selected ?
    `Import: ${disk.selected.path}` : `Import: ${folder.path} (the whole folder)`;
}

function diskSource() {
  return disk.selected ? disk.selected.path : disk.folder && disk.folder.path;
}

async function startDiskAuto() {
  const path = diskSource();
  if (path) {
    await runDiskJob({ kind: state.kind, provider: byId("disk-provider").value, root: path, auto: true }, path);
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
    disk.plan = await api("POST", "/api/import/scan", JSON.stringify({ kind: state.kind,
      provider: byId("disk-provider").value, path }));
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
  const target = String(symbol || "").trim().toLowerCase();
  if (!SYMBOL_PATTERN.test(target)) {
    return { target: "", text: "enter a valid name", className: "error" };
  } else if (group && group.data === "candles" && !group.timeframe) {
    return { target: "", text: "timeframe is not detected", className: "error" };
  }
  const suffix = group && group.data === "candles" ? `.${group.timeframe}` : "";
  const database = target.endsWith(suffix) ? target : target + suffix;
  if (disk.plan.symbols.includes(database)) {
    return { target, text: `${database} (existing, data is added)`, className: "disk-existing" };
  }
  return { target, text: `${database} (new)`, className: "disk-new" };
}

function renderDiskPlan() {
  const plan = disk.plan;
  const files = plan.groups.reduce((sum, group) => sum + group.files.length, 0);
  byId("disk-summary").textContent = `${plan.root}: ${plan.files} files, ${formatBytes(plan.size)}. ` +
    `${files} files in ${plan.groups.length} groups, ${plan.skipped.length} skipped.`;
  const table = byId("disk-groups");
  table.replaceChildren();
  const head = element("tr");
  ["", "Symbol", "Database", "Category", "Format", "Files", "Size", "Score"].forEach((title) =>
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
      symbol.value = symbol.value.toUpperCase();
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
    row.append(target, element("td", "", group.category || "?"), element("td", "", format), count,
      element("td", "", formatBytes(group.size)), element("td", "", String(group.score)));
    body.append(row);
    return { group, check, symbol };
  });
  table.append(body);
  const skipped = byId("disk-skipped");
  skipped.hidden = plan.skipped.length === 0;
  skipped.querySelector("summary").textContent = `${plan.skipped.length} skipped files`;
  const list = skipped.querySelector("ul");
  list.replaceChildren(...plan.skipped.map((file) =>
    element("li", "", `${file.path} (${formatBytes(file.size)}): ${file.reason}`)));
  updateDiskDatabaseTab();
}

async function startDiskImport() {
  const groups = disk.rows.filter((row) => row.check.checked).map((row) => ({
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
  await runDiskJob({ kind: disk.plan.kind, provider: disk.plan.provider, root: disk.plan.root, groups },
    disk.plan.root);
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
    const text = `Import ${status.state}: ${status.done - status.skipped} files, ${status.skipped} skipped, ` +
      `${status.failed} failed, ${status.ticks.toLocaleString()} ticks, ` +
      `${status.candles.toLocaleString()} candles into ` +
      `${status.symbols.join(", ") || "no symbols"}.`;
    log(text, status.state === "done" && status.failed === 0 ? undefined : "error");
    status.ignored.forEach((line) => log(`Skipped ${line}`));
    await loadProviders();
  } catch (error) {
    disk.timer = setTimeout(pollDiskJob, DISK_POLL * 4);
    byId("disk-error").textContent = error.message;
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
  const counts = disk.auto ? `${status.done} files` : `${status.done} of ${status.files} files`;
  const skipped = status.skipped ? `, ${status.skipped} skipped` : "";
  const failed = status.failed ? `, ${status.failed} failed` : "";
  const symbols = status.symbols.length ? ` Symbols: ${status.symbols.join(", ")}.` : "";
  byId("disk-status").textContent = `${status.state}: ${counts}${skipped}${failed}, ` +
    `${formatBytes(status.bytes)} read, ${status.ticks.toLocaleString()} ticks, ` +
    `${status.candles.toLocaleString()} candles.${symbols}`;
  byId("disk-current").textContent = status.current || (status.error ? status.error : "");
  byId("disk-errors").replaceChildren(...status.errors.map((text) => element("li", "error", text)),
    ...status.ignored.map((text) => element("li", "hint", `skipped ${text}`)));
  byId("disk-stop").hidden = status.state !== "running";
}

async function stopDiskImport() {
  try {
    await api("POST", `/api/import/jobs/${disk.job}/cancel`);
  } catch (error) {
    byId("disk-error").textContent = error.message;
  }
}

const commands = [
  { id: "file.newProvider", category: "File", label: "New Provider…", shortcut: "Ctrl+Alt+N",
    run: openProviderDialog },
  { id: "file.importSymbol", category: "File", label: "Import Symbol…", shortcut: "Ctrl+Alt+I",
    run: openImportDialog },
  { id: "file.importDisk", category: "File", label: "Import from Disk…", shortcut: "Ctrl+Alt+F",
    run: openDiskDialog },
  { id: "file.refresh", category: "File", label: "Refresh Providers", shortcut: "Ctrl+Alt+R",
    run: loadProviders },
  { id: "file.settings", category: "File", label: "Settings…", shortcut: "Ctrl+,", run: () => openSettings() },
  { id: "view.palette", category: "View", label: "Command Palette…", shortcut: "F1", run: openPalette },
  { id: "view.navigator", category: "View", label: "Toggle Navigator", shortcut: "Ctrl+B",
    run: () => toggleUnique("navigator") },
  { id: "view.output", category: "View", label: "Toggle Output", shortcut: "Ctrl+Alt+O",
    run: () => toggleUnique("output") },
  { id: "view.welcome", category: "View", label: "Welcome", run: () => showUnique("welcome") },
  { id: "view.resetLayout", category: "View", label: "Reset Layout", run: resetLayout },
  { id: "view.nextTheme", category: "View", label: "Next Theme", shortcut: "Ctrl+Alt+T", run: () => {
    const index = THEMES.findIndex(([, key]) => key === state.theme);
    applyTheme(THEMES[(index + 1) % THEMES.length][1]);
  } },
  { id: "window.splitRight", category: "Window", label: "Split Right", shortcut: "Ctrl+\\",
    run: () => splitPanel(dock.activePanel, "right") },
  { id: "window.splitDown", category: "Window", label: "Split Down", shortcut: "Ctrl+Alt+\\",
    run: () => splitPanel(dock.activePanel, "down") },
  { id: "window.splitLeft", category: "Window", label: "Split Left", run: () => splitPanel(dock.activePanel, "left") },
  { id: "window.splitUp", category: "Window", label: "Split Up", run: () => splitPanel(dock.activePanel, "up") },
  { id: "window.maximize", category: "Window", label: "Maximize / Restore Group", shortcut: "Ctrl+Alt+M",
    run: () => toggleMaximize(dock.activePanel) },
  { id: "window.float", category: "Window", label: "Move to Floating Window", run: () => floatPanel(dock.activePanel) },
  { id: "window.close", category: "Window", label: "Close Panel", shortcut: "Ctrl+Alt+W",
    run: () => dock.activePanel && dock.activePanel.api.close() },
  { id: "window.closeOthers", category: "Window", label: "Close Other Panels in Group",
    run: () => dock.activePanel && closeOthers(dock.activePanel) },
  { id: "window.closeAll", category: "Window", label: "Close All Panels", run: () => dock.closeAllGroups() },
  { id: "tools.dictionary", category: "Tools", label: "Symbol Dictionary…", shortcut: "Ctrl+Alt+D",
    run: openDictionaryDialog },
  ...THEMES.map(([label, key]) => ({ id: `theme.${key}`, category: "Theme", label, run: () => applyTheme(key) })),
  { id: "help.formats", category: "Help", label: "Supported Import Formats…", run: openFormatsDialog },
  { id: "help.about", category: "Help", label: "About metabox", run: () =>
    log("metabox: quotes database viewer. UI layout by dockview 8.8.3 (MIT).") },
];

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
  return { label: label || item.label, shortcut: item.shortcut, action: item.run };
}

function menubarEntries() {
  return [
    { label: "File", items: () => [
      commandItem("file.newProvider"),
      commandItem("file.importSymbol"),
      commandItem("file.importDisk"),
      "-",
      commandItem("file.refresh"),
      "-",
      commandItem("file.settings"),
    ] },
    { label: "View", items: () => [
      commandItem("view.palette"),
      "-",
      { label: "Navigator", shortcut: "Ctrl+B", checked: !!dock.getPanel("navigator"),
        action: () => toggleUnique("navigator") },
      { label: "Output", shortcut: "Ctrl+Alt+O", checked: !!dock.getPanel("output"),
        action: () => toggleUnique("output") },
      commandItem("view.welcome"),
      "-",
      { label: "Theme", submenu: themeItems },
      { label: "Candle Style", submenu: candleStyleItems },
      commandItem("view.nextTheme"),
      "-",
      commandItem("view.resetLayout"),
    ] },
    { label: "Tools", items: () => [
      commandItem("tools.dictionary"),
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
      commandItem("view.welcome", "Welcome and Shortcuts"),
      commandItem("help.formats"),
      "-",
      commandItem("help.about"),
    ] },
  ];
}

function parseShortcut(text) {
  const parts = text.split("+");
  const key = parts.pop() || "+";
  return { ctrl: parts.includes("Ctrl"), alt: parts.includes("Alt"), shift: parts.includes("Shift"), key };
}

function matchShortcut(event, text) {
  const shortcut = parseShortcut(text);
  if (event.ctrlKey !== shortcut.ctrl || event.altKey !== shortcut.alt || event.shiftKey !== shortcut.shift) {
    return false;
  }
  if (shortcut.key.length === 1 && /[A-Z]/.test(shortcut.key)) {
    return event.code === `Key${shortcut.key}`;
  }
  if (shortcut.key === "\\") {
    return event.code === "Backslash" || event.key === "\\";
  }
  return event.key === shortcut.key;
}

function handleShortcut(event) {
  if (menus.isOpen() || document.querySelector("dialog[open]")) {
    return;
  }
  if (matchShortcut(event, "Ctrl+Shift+P")) {
    event.preventDefault();
    openPalette();
    return;
  }
  for (const item of commands) {
    if (item.shortcut && matchShortcut(event, item.shortcut)) {
      event.preventDefault();
      item.run();
      return;
    }
  }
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
  palette.items = commands.filter((item) => `${item.category}: ${item.label}`.toLowerCase().includes(query));
  palette.active = Math.min(palette.active, Math.max(0, palette.items.length - 1));
  const list = byId("palette-list");
  list.replaceChildren(...palette.items.map((item, index) => {
    const row = element("li", index === palette.active ? "active" : "");
    row.append(element("span", "palette-category", `${item.category}: `), element("span", "", item.label),
      element("span", "palette-key", item.shortcut || ""));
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
    theme: dockview[state.theme] || dockview.themeArcPlus,
    defaultTabComponent: "tab",
    createComponent: (options) => {
      switch (options.name) {
        case "navigator":
          return new NavigatorView();
        case "chart":
          return new SymbolView("chart");
        case "quotes":
          return new SymbolView("quotes");
        case "output":
          return new OutputView();
        default:
          return new WelcomeView();
      }
    },
    createTabComponent: () => new TabView(),
    createRightHeaderActionComponent: () => {
      const actions = new HeaderActions();
      actions.element.actions = actions;
      return actions;
    },
    createWatermarkComponent: () => new Watermark(),
  });
  dock = component.api;
  dock.onDidLayoutChange(() => {
    scheduleSave();
    refreshHeaders();
  });
  dock.onDidActivePanelChange(() => refreshHeaders());
}

function start() {
  state.theme = storageGet(THEME_KEY) || "themeArcPlus";
  state.candleStyle = CANDLE_STYLES.some(([key]) => key === storageGet(CANDLE_STYLE_KEY)) ?
    storageGet(CANDLE_STYLE_KEY) : DEFAULT_CANDLE_STYLE;
  applyTheme(state.theme);
  createMenubar(byId("menubar"), menubarEntries());
  createDock();
  restoreLayout();
  byId("palette-button").addEventListener("click", openPalette);
  byId("palette-input").addEventListener("input", () => {
    palette.active = 0;
    renderPalette();
  });
  byId("palette-input").addEventListener("keydown", paletteKeys);
  byId("palette-input").addEventListener("blur", () => setTimeout(closePalette, 100));
  byId("status-theme").addEventListener("click", (event) => {
    const rect = event.currentTarget.getBoundingClientRect();
    menus.context({ preventDefault() {}, stopPropagation() {}, clientX: rect.left, clientY: rect.top - 4 },
      themeItems);
  });
  byId("status-kind").addEventListener("click", () => switchKind(state.kind === "test" ? "realtime" : "test"));
  byId("provider-form").addEventListener("submit", submitProvider);
  byId("import-form").addEventListener("submit", submitImport);
  byId("import-file").addEventListener("change", detectImportFormat);
  byId("disk-up").addEventListener("click", () => disk.folder && disk.folder.parent &&
    loadDiskFolder(disk.folder.parent));
  byId("disk-home").addEventListener("click", () => loadDiskFolder(disk.folder ? disk.folder.home : ""));
  byId("disk-path").addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      loadDiskFolder(byId("disk-path").value.trim());
    }
  });
  byId("disk-scan").addEventListener("click", scanDiskPath);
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
  log("metabox started.");
  loadProviders();
}

start();
