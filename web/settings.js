"use strict";

const SETTINGS_SECTIONS = [
  { id: "appearance", label: "Appearance", build: buildAppearanceSettings },
  { id: "charts", label: "Charts", build: buildChartSettings },
  { id: "keyboard", label: "Keyboard", build: buildKeyboardSettings },
];
const SETTINGS_SECTION_KEY = "metabox.settings.section";
const PREVIEW_CANDLES = 140;
const PREVIEW_VISIBLE = 48;

const settings = { dialog: null, nav: null, page: null, section: "", preview: null, observer: null, seed: 1 };

function openSettings(section) {
  if (!settings.dialog) {
    createSettingsDialog();
  }
  showSettingsSection(section || storageGet(SETTINGS_SECTION_KEY) || SETTINGS_SECTIONS[0].id);
  if (!settings.dialog.open) {
    settings.dialog.showModal();
  }
}

function createSettingsDialog() {
  const dialog = element("dialog", "settings-dialog");
  dialog.id = "settings-dialog";
  const form = element("form", "settings-form");
  form.method = "dialog";
  const header = element("div", "settings-header");
  header.append(element("h2", "", "Settings"));
  const body = element("div", "settings-body");
  const nav = element("nav", "settings-nav");
  nav.setAttribute("role", "tablist");
  nav.setAttribute("aria-orientation", "vertical");
  for (const section of SETTINGS_SECTIONS) {
    const button = element("button", "settings-nav-item", section.label);
    button.type = "button";
    button.dataset.section = section.id;
    button.setAttribute("role", "tab");
    button.addEventListener("click", () => showSettingsSection(section.id));
    nav.append(button);
  }
  nav.addEventListener("keydown", (event) => {
    const index = SETTINGS_SECTIONS.findIndex((section) => section.id === settings.section);
    const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
    if (step) {
      event.preventDefault();
      const next = SETTINGS_SECTIONS[(index + step + SETTINGS_SECTIONS.length) % SETTINGS_SECTIONS.length];
      showSettingsSection(next.id);
      nav.querySelector(`[data-section="${next.id}"]`).focus();
    }
  });
  const page = element("div", "settings-page");
  page.setAttribute("role", "tabpanel");
  body.append(nav, page);
  const menu = element("menu");
  const close = element("button", "primary", "Close");
  close.value = "close";
  menu.append(close);
  form.append(header, body, menu);
  dialog.append(form);
  dialog.addEventListener("close", disposeSettingsPreview);
  document.body.append(dialog);
  Object.assign(settings, { dialog, nav, page });
}

function showSettingsSection(id) {
  const section = SETTINGS_SECTIONS.find((item) => item.id === id) || SETTINGS_SECTIONS[0];
  settings.section = section.id;
  storageSet(SETTINGS_SECTION_KEY, section.id);
  for (const button of settings.nav.children) {
    const active = button.dataset.section === section.id;
    button.classList.toggle("active", active);
    button.setAttribute("aria-selected", String(active));
    button.tabIndex = active ? 0 : -1;
  }
  disposeSettingsPreview();
  settings.page.replaceChildren(element("h3", "settings-title", section.label));
  section.build(settings.page);
}

function settingsRow(title, description, control) {
  const row = element("div", "settings-row");
  const text = element("div", "settings-text");
  text.append(element("div", "settings-label", title));
  if (description) {
    text.append(element("div", "settings-description", description));
  }
  row.append(text, control);
  return row;
}

function settingsSelect(options, value, onChange) {
  const select = element("select", "settings-select");
  for (const [key, label] of options) {
    const option = element("option", "", label);
    option.value = key;
    select.append(option);
  }
  select.value = value;
  select.addEventListener("change", () => onChange(select.value));
  return select;
}

function buildAppearanceSettings(page) {
  page.append(settingsRow("Color Theme", "Colors of the window, panels, menus and charts.",
    settingsSelect(THEMES.map(([label, key]) => [key, label]), state.theme, (key) => {
      applyTheme(key);
      drawSettingsPreview();
    })));
}

function buildChartSettings(page) {
  const styles = settingsSelect(CANDLE_STYLES, state.candleStyle, (key) => {
    applyCandleStyle(key);
    drawSettingsPreview();
  });
  const cycle = (step) => {
    const index = CANDLE_STYLES.findIndex(([key]) => key === state.candleStyle);
    const next = CANDLE_STYLES[(index + step + CANDLE_STYLES.length) % CANDLE_STYLES.length][0];
    styles.value = next;
    applyCandleStyle(next);
    drawSettingsPreview();
  };
  const previous = element("button", "settings-button", "‹");
  previous.type = "button";
  previous.title = "Previous style";
  previous.addEventListener("click", () => cycle(-1));
  const next = element("button", "settings-button", "›");
  next.type = "button";
  next.title = "Next style";
  next.addEventListener("click", () => cycle(1));
  const control = element("div", "settings-inline");
  control.append(previous, styles, next);
  page.append(settingsRow("Candle Style", "How candles are drawn on every chart. The change applies at once.",
    control));
  const preview = element("div", "settings-preview");
  const toolbar = element("div", "settings-preview-bar");
  const caption = element("span", "settings-description", "Preview with random M15 candles. Wheel to zoom, drag to move.");
  const shuffle = element("button", "settings-button", "New Data");
  shuffle.type = "button";
  shuffle.addEventListener("click", () => {
    settings.seed += 1;
    settings.previewData = null;
    drawSettingsPreview(true);
  });
  toolbar.append(caption, shuffle);
  const host = element("div", "settings-chart");
  preview.append(toolbar, host);
  page.append(preview);
  settings.preview = { host, chart: null };
  settings.observer = new ResizeObserver(() => settings.preview && settings.preview.chart &&
    settings.preview.chart.resize());
  settings.observer.observe(host);
  requestAnimationFrame(() => drawSettingsPreview(true));
}

function buildKeyboardSettings(page) {
  const table = element("table", "settings-keys");
  for (const item of commands.filter((entry) => entry.shortcut)) {
    const row = element("tr");
    row.append(element("td", "", `${item.category}: ${item.label}`), element("td", "settings-key", item.shortcut));
    table.append(row);
  }
  page.append(element("p", "settings-description", "Shortcuts work everywhere except inside text fields."), table);
}

function previewCandles(seed) {
  let value = seed * 7919 % 2147483647 || 1;
  const random = () => (value = value * 16807 % 2147483647) / 2147483647;
  const result = new Float64Array(PREVIEW_CANDLES * CANDLE_STRIDE);
  const start = Date.UTC(2024, 0, 2, 8, 0);
  let price = 1.08 + random() * 0.04;
  const middle = price;
  let volatility = 0.0008;
  let trend = 0;
  for (let index = 0; index < PREVIEW_CANDLES; index++) {
    volatility = Math.min(0.0024, Math.max(0.0004, volatility * (0.8 + random() * 0.4)));
    if (random() < 0.08) {
      trend = (random() - 0.5) * 0.0005;
    }
    const open = price;
    price = open + trend + (middle - open) * 0.03 + (random() - 0.5) * volatility * 2;
    const high = Math.max(open, price) + random() * volatility * 0.8;
    const low = Math.min(open, price) - random() * volatility * 0.8;
    result.set([start + index * 900000, index, open, price, low, high], index * CANDLE_STRIDE);
  }
  return result;
}

function drawSettingsPreview(reset = false) {
  const preview = settings.preview;
  if (!preview || !preview.host.isConnected || typeof echarts === "undefined") {
    return;
  }
  if (!preview.chart) {
    preview.chart = echarts.init(preview.host, null, { renderer: "canvas",
      devicePixelRatio: window.devicePixelRatio || 1 });
  }
  if (!settings.previewData) {
    settings.previewData = previewCandles(settings.seed);
  }
  const data = settings.previewData;
  const colors = SymbolView.prototype.palette.call({ element: preview.host });
  const label = (value) => {
    const index = Math.round(value);
    return index < 0 || index >= PREVIEW_CANDLES || Math.abs(value - index) > 1e-6 ? "" :
      formatSeconds(data[index * CANDLE_STRIDE] / 1000, "m15").slice(11);
  };
  const option = {
    backgroundColor: "transparent",
    animation: false,
    textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
    grid: { left: 8, right: 60, top: 10, bottom: 28 },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross", animation: false, label: { backgroundColor: colors.border,
        formatter: (params) => params.axisDimension === "x" ? label(params.value) : Number(params.value).toFixed(5) } },
      backgroundColor: colors.background,
      borderColor: colors.border,
      textStyle: { color: colors.text, fontFamily: colors.mono, fontSize: 12 },
      formatter: (items) => {
        if (!items.length) {
          return "";
        }
        const offset = items[0].dataIndex * CANDLE_STRIDE;
        const [open, close, low, high] = data.slice(offset + 2, offset + 6);
        return `${label(data[offset + 1])}<br>Open ${open.toFixed(5)}<br>High ${high.toFixed(5)}<br>` +
          `Low ${low.toFixed(5)}<br>Close ${close.toFixed(5)}`;
      },
    },
    xAxis: { type: "value", scale: true, minInterval: 1, min: (extent) => extent.min - 0.5,
      max: (extent) => extent.max + 0.5, axisLine: { lineStyle: { color: colors.grid } },
      axisLabel: { color: colors.text, hideOverlap: true, formatter: label }, splitLine: { show: false } },
    yAxis: { type: "value", scale: true, position: "right", axisLabel: { color: colors.text,
      formatter: (value) => value.toFixed(4) }, splitLine: { lineStyle: { color: colors.grid } } },
    dataZoom: [{ type: "inside", xAxisIndex: 0, filterMode: "filter", minValueSpan: 10 }],
    series: [{ type: "custom", dimensions: CANDLE_FIELDS, data, animation: false, clip: true,
      encode: { x: "index", y: ["open", "close", "low", "high"], tooltip: ["open", "close", "low", "high"] },
      renderItem: candleRenderer(state.candleStyle, colors) }],
  };
  if (reset) {
    option.dataZoom[0].startValue = PREVIEW_CANDLES - PREVIEW_VISIBLE;
    option.dataZoom[0].endValue = PREVIEW_CANDLES - 1;
  } else {
    delete option.dataZoom;
  }
  preview.chart.setOption(option, { notMerge: reset, lazyUpdate: false });
}

function disposeSettingsPreview() {
  if (settings.observer) {
    settings.observer.disconnect();
    settings.observer = null;
  }
  if (settings.preview && settings.preview.chart) {
    settings.preview.chart.dispose();
  }
  settings.preview = null;
}
