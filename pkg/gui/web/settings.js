"use strict";

const SETTINGS_SECTIONS = [
  { id: "appearance", label: "Appearance", icon: "paintcan", build: buildAppearanceSettings },
  { id: "interface", label: "Interface", icon: "layout", build: buildInterfaceSettings },
  { id: "charts", label: "Charts", icon: "graph-line", build: buildChartSettings },
  { id: "schemes", label: "Schemes", icon: "type-hierarchy-sub", build: buildSchemeSettings },
  { id: "providers", label: "Providers", icon: "organization", build: buildProviderSettings },
  { id: "terminals", label: "Terminals", icon: "plug", build: buildTerminalSettings },
  { id: "metatrader", label: "MetaTrader", icon: "vm-connect", build: buildMetaTraderSettings },
  { id: "database", label: "Database", icon: "database", build: buildDatabaseSettings },
  { id: "keyboard", label: "Keyboard", icon: "keyboard", build: buildKeyboardSettings },
  { id: "misc", label: "Miscellaneous", icon: "ellipsis", build: buildMiscSettings },
];
const DEMO_PARTS = [
  ["vm", "MetaTrader demo terminals of the server: generated ticks, robots of the server trade on them"],
  ["plug", "Sample terminals of brokers and exchanges with their live quotes"],
  ["robot", "The library of sample robots and the robots attached to these terminals"],
  ["arrow-swap", "Positions, orders, deals and journal lines of these terminals"],
  ["beaker", "The tester: test runs and their reports"],
  ["graph-line", "Signals, robot notes and preview trades on the charts of test data"],
  ["debug-disconnect", "A connection to a real terminal or to an API in Add Terminal"],
];
const REAL_PARTS = [
  ["database", "Test data: providers, symbols, import, the symbol dictionary and the database settings"],
  ["graph-line", "Charts and quote tables of the test data with their indicators"],
  ["vm", "Terminal emulators: quotes replayed from test data, their orders, positions and deals"],
  ["robot", "Robots of the server attached to a terminal emulator"],
  ["paintcan", "Themes, chart settings and the layout of the window"],
];
const KEY_FILTERS = [["all", "All"], ["bound", "With Keys"], ["changed", "Changed"], ["conflicts", "Conflicts"]];
const KEY_COLUMNS = [["keys-command", "Command"], ["keys-keys", "Keys"], ["keys-when", "When"],
  ["keys-source", "Source"], ["keys-actions", ""]];
const PROVIDER_FILTERS = [["all", "All"], ["data", "With test data"], ["live", "Live trading"], ["user", "Added by you"]];
const SETTINGS_SECTION_KEY = "metabox.settings.section";
const BENCHMARK_SIZE_KEY = "metabox.benchmark.size";
const PREVIEW_CANDLES = 420;
const PREVIEW_VISIBLE = 48;

const settings = { dialog: null, nav: null, page: null, section: "", preview: null, observer: null, seed: 1,
  formats: null, providerFilter: "all", providerQuery: "", watch: [],
  keys: { query: "", filter: "all", record: false, strokes: [], selected: null, editing: null } };

function openSettings(section) {
  if (!settings.dialog) {
    createSettingsDialog();
  }
  if (!settings.dialog.open) {
    databaseSettings.opened = Date.now();
  }
  showSettingsSection(section || storageGet(SETTINGS_SECTION_KEY) || SETTINGS_SECTIONS[0].id);
  if (!settings.dialog.open) {
    settings.dialog.showModal();
  }
}

function createSettingsDialog() {
  const dialog = element("dialog", "settings-dialog resizable");
  dialog.id = "settings-dialog";
  dialog.dataset.icon = "settings-gear";
  dialog.dataset.remember = "off";
  const form = element("form", "settings-form");
  form.method = "dialog";
  const nav = element("nav", "side-nav settings-nav");
  nav.setAttribute("role", "tablist");
  nav.setAttribute("aria-orientation", "vertical");
  for (const section of SETTINGS_SECTIONS) {
    const button = sideNavItem(section.icon, section.label);
    button.dataset.section = section.id;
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
  const body = element("div", "dialog-body flush settings-body");
  body.append(splitPane(nav, page, "settings"));
  const menu = element("menu");
  const close = element("button", "primary", "Close");
  close.value = "close";
  menu.append(close);
  form.append(element("h2", "", "Settings"), body, menu);
  dialog.append(form);
  dialog.addEventListener("close", disposeSettingsPreview);
  dialog.addEventListener("close", stopSettingsWatch);
  document.body.append(dialog);
  Object.assign(settings, { dialog, nav, page });
}

function showSettingsSection(id) {
  const section = SETTINGS_SECTIONS.find((item) => item.id === id) || SETTINGS_SECTIONS[0];
  settings.section = section.id;
  storageSet(SETTINGS_SECTION_KEY, section.id);
  dialogs.setTitle(settings.dialog, "Settings", section.label);
  for (const button of settings.nav.children) {
    const active = button.dataset.section === section.id;
    button.classList.toggle("active", active);
    button.setAttribute("aria-selected", String(active));
    button.tabIndex = active ? 0 : -1;
  }
  disposeSettingsPreview();
  stopSettingsWatch();
  const title = element("h3", "settings-title");
  title.append(icon(section.icon), element("span", "", section.label));
  settings.page.replaceChildren(title);
  section.build(settings.page);
}

function stopSettingsWatch() {
  for (const stop of settings.watch.splice(0)) {
    stop();
  }
}

function settingsButton(label, action, className) {
  const button = element("button", `settings-button${className ? ` ${className}` : ""}`, label);
  button.type = "button";
  button.addEventListener("click", action);
  return button;
}

function leaveSettings(action) {
  settings.dialog.close();
  action();
}

function settingsCaption(name, title) {
  const head = element("h4", "group-head settings-subtitle");
  head.append(icon(name), element("span", "group-title", title), element("span", "group-line"));
  return head;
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

function settingsSwitch(checked, onChange) {
  const control = element("button", "switch");
  control.type = "button";
  control.setAttribute("role", "switch");
  control.setAttribute("aria-checked", String(checked));
  control.addEventListener("click", () => {
    const next = control.getAttribute("aria-checked") !== "true";
    control.setAttribute("aria-checked", String(next));
    onChange(next);
  });
  return control;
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

const THEME_ORIGINS = { builtin: "built-in theme", bundled: `VS Code theme shipped with ${APP_NAME}`,
  user: "VS Code theme added by you" };
const THEME_QUOTES = [["EURUSD", "1.08398", "+0.12%", "up"], ["XAUUSD", "2644.19", `${MINUS}0.57%`, "down"],
  ["BTCUSDT", "94856.4", "+0.08%", "up"], ["US500", "5985.1", "+0.40%", "up"], ["EURJPY", "164.020", `${MINUS}0.07%`,
    "down"]];
const THEME_DEALS = [["EURUSD", "Buy", "0.10", "+20.60", "up"], ["XAUUSD", "Sell", "0.05", `${MINUS}28.95`, "down"]];
const THEME_CANDLE_COUNT = 44;

function themeSwatch(entry) {
  const box = element("span", "theme-swatch");
  for (const [name, value] of Object.entries(themes.preview(entry))) {
    box.style.setProperty(`--swatch-${name}`, value);
  }
  const main = element("span", "theme-swatch-main");
  main.append(element("span", "theme-swatch-tab"), element("span", "theme-swatch-line"),
    element("span", "theme-swatch-line short"), element("span", "theme-swatch-accent"));
  box.append(element("span", "theme-swatch-side"), main, element("span", "theme-swatch-status"));
  return box;
}

// NOTE: The same candles on every start: the preview must not jump when a theme is clicked.
function themeCandles() {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", `0 0 ${THEME_CANDLE_COUNT * 10} 100`);
  svg.setAttribute("preserveAspectRatio", "none");
  svg.classList.add("theme-window-candles");
  const shape = (name, attributes, className) => {
    const node = document.createElementNS("http://www.w3.org/2000/svg", name);
    for (const [key, value] of Object.entries(attributes)) {
      node.setAttribute(key, String(value));
    }
    node.setAttribute("class", className);
    svg.append(node);
  };
  for (const level of [25, 50, 75]) {
    shape("line", { x1: 0, x2: THEME_CANDLE_COUNT * 10, y1: level, y2: level }, "grid");
  }
  let seed = 7;
  let price = 0;
  const closes = [];
  for (let index = 0; index < THEME_CANDLE_COUNT; index++) {
    seed = (seed * 1103515245 + 12345) % 2147483648;
    price += seed / 2147483648 - 0.5 + Math.sin(index / 6) * 0.3;
    closes.push(price);
  }
  const [low, high] = [Math.min(0, ...closes), Math.max(0, ...closes)];
  const level = (value) => 90 - (value - low) / (high - low) * 80;
  let smooth = level(0);
  const average = [];
  closes.forEach((close, index) => {
    const [open, last] = [level(index === 0 ? 0 : closes[index - 1]), level(close)];
    const [top, bottom] = [Math.min(open, last), Math.max(open, last)];
    const kind = last <= open ? "up" : "down";
    shape("line", { x1: index * 10 + 5, x2: index * 10 + 5, y1: top - 4, y2: bottom + 4 }, kind);
    shape("rect", { x: index * 10 + 2, y: top, width: 6, height: Math.max(1.5, bottom - top) }, kind);
    smooth = smooth * 0.8 + last * 0.2;
    average.push(`${index * 10 + 5},${smooth.toFixed(1)}`);
  });
  shape("polyline", { points: average.join(" ") }, "average");
  return svg;
}

function themeWindow() {
  const box = element("div", "theme-window");
  box.setAttribute("aria-hidden", "true");
  box.inert = true;
  const cells = (className, values) => {
    const row = element("div", className);
    for (const [text, kind] of values) {
      row.append(element("span", kind || "", text));
    }
    return row;
  };
  const title = element("div", "theme-window-title");
  const search = element("span", "theme-window-search");
  search.append(icon("search"), "Search commands");
  title.append(icon("graph-line", "theme-window-brand"), element("strong", "", APP_NAME), element("span", "", "File"),
    element("span", "", "View"), element("span", "", "Trade"), search);
  const activity = element("div", "theme-window-activity");
  ["graph-line", "robot", "beaker", "database"].forEach((name, index) =>
    activity.append(icon(name, index === 0 ? "active" : "")));
  const side = element("div", "theme-window-side");
  side.append(element("div", "theme-window-caption", "Market Watch"));
  THEME_QUOTES.forEach(([symbol, bid, change, kind], index) => side.append(cells(
    index === 1 ? "theme-window-row selected" : "theme-window-row",
    [[symbol], [bid, "number"], [change, `number ${kind}`]])));
  const actions = element("div", "theme-window-actions");
  const input = element("input", "input compact");
  input.value = "0.10";
  input.tabIndex = -1;
  actions.append(input, actionButton("Buy", "arrow-up", () => {}, "compact primary"),
    actionButton("Close", "", () => {}, "compact"));
  side.append(actions);
  const tabs = element("div", "theme-window-tabs");
  const tab = element("span", "theme-window-tab active");
  tab.append(icon("graph-line"), "EURUSD · M15");
  tabs.append(element("span", "theme-window-tab", "Home"), tab, element("span", "theme-window-tab", "Robots"));
  const chart = element("div", "theme-window-chart");
  const legend = cells("theme-window-legend", [["EURUSD", "strong"], ["M15"], ["1.08398", "number"],
    ["+0.12%", "number up"]]);
  legend.append(pill("ticks"), pill("running", "ok"), pill("error", "bad"));
  chart.append(themeCandles(), legend);
  const panel = element("div", "theme-window-panel");
  panel.append(cells("theme-window-deal head", [["Symbol"], ["Type"], ["Volume"], ["Profit"]]));
  for (const [symbol, type, volume, profit, kind] of THEME_DEALS) {
    panel.append(cells("theme-window-deal", [[symbol, "strong"], [type, kind], [volume, "number"],
      [profit, `number ${kind}`]]));
  }
  const main = element("div", "theme-window-main");
  main.append(tabs, chart, panel);
  const status = element("div", "theme-window-status");
  const remote = element("span", "remote");
  remote.append(icon("plug"), "3 of 4 terminals");
  const name = element("span", "name");
  status.append(remote, element("span", "", "Equity 45,921.97"), element("span", "up", "+221.97"), name);
  box.append(title, activity, side, main, status);
  box.setName = (text) => {
    name.textContent = text;
  };
  return box;
}

function buildAppearanceSettings(page) {
  const zone = element("div", "theme-zone");
  const picker = element("input", "");
  picker.type = "file";
  picker.accept = ".json,.jsonc,application/json";
  picker.multiple = true;
  picker.hidden = true;
  const notice = element("div", "theme-notice");
  const grid = element("div", "theme-grid");
  const about = element("div", "settings-description theme-about");
  const preview = themeWindow();
  const choose = (key) => applyTheme(key);
  const remove = (entry) => {
    const active = state.themeChoice === entry.key;
    const removed = themes.remove(entry.key);
    if (!removed) {
      return;
    }
    const undo = element("button", "link-button", "Undo");
    undo.type = "button";
    undo.addEventListener("click", () => {
      const key = removed.restore();
      notice.replaceChildren();
      if (active) {
        choose(key);
      }
    });
    notice.replaceChildren(alertBox("info", `Theme “${removed.label}” is removed.`, undo));
  };
  const card = (entry) => {
    const system = entry.key === SYSTEM_THEME;
    const active = state.themeChoice === entry.key;
    const box = element("div", active ? "theme-card active" : system ? "theme-card system" : "theme-card");
    const pick = element("button", "theme-pick");
    pick.type = "button";
    pick.title = system ? `System Default: ${entry.theme.label} now, follows the light or dark mode of the system` :
      `${entry.label}: ${entry.scheme}, ${THEME_ORIGINS[entry.origin]}`;
    pick.setAttribute("aria-pressed", String(active));
    const label = element("span", "theme-name");
    label.append(icon(active ? "pass-filled" : system ? "color-mode" : entry.origin === "builtin" ?
      "circle-large-outline" : "json"), element("span", "", entry.label));
    pick.append(themeSwatch(system ? entry.theme : entry), label);
    pick.addEventListener("click", () => choose(entry.key));
    box.append(pick);
    if (entry.origin === "user") {
      box.append(iconButton("trash", `Remove ${entry.label}`, () => remove(entry)));
    }
    return box;
  };
  const render = () => {
    const list = themes.list();
    const current = themes.find(state.theme) || list[0];
    const system = { key: SYSTEM_THEME, label: "System", origin: "system", theme: current };
    grid.replaceChildren(card(system), ...sortByName(list, (entry) => entry.label).map(card));
    const active = grid.querySelector(".theme-card.active");
    if (active && grid.scrollHeight > grid.clientHeight) {
      grid.scrollTop = Math.max(0, active.offsetTop - grid.offsetTop - active.offsetHeight);
    }
    preview.setName(current.label);
    about.textContent = (state.themeChoice === SYSTEM_THEME ? `System Default: the system is in ${current.scheme} ` +
      "mode, so the window uses " : "") + `${current.label}: ${current.scheme}, ${THEME_ORIGINS[current.origin]}` +
      (current.file ? ` (${current.file}, ${current.colors} colors).` : ".");
  };
  const addFiles = async (files) => {
    const errors = [];
    let last = null;
    for (const file of files) {
      try {
        last = await themes.addFile(file);
      } catch (error) {
        errors.push(error.message);
      }
    }
    notice.replaceChildren(...errors.map((text) => alertBox("error", text)));
    if (last) {
      choose(last.key);
    }
  };
  picker.addEventListener("change", () => {
    addFiles([...picker.files]);
    picker.value = "";
  });
  zone.addEventListener("dragover", (event) => {
    event.preventDefault();
    zone.classList.add("drop");
  });
  zone.addEventListener("dragleave", () => zone.classList.remove("drop"));
  zone.addEventListener("drop", (event) => {
    event.preventDefault();
    zone.classList.remove("drop");
    addFiles([...event.dataTransfer.files]);
  });
  const add = actionButton("Add Theme…", "add", () => picker.click(), "settings-button");
  add.title = "A color theme of Visual Studio Code: the .json file from the folder “themes” of its extension";
  zone.append(settingsRow("Color Theme", "Colors of the window, panels, menus and charts. System Default follows the " +
    "light or dark mode of the system until a theme is picked. A color theme file of VS Code (.json) can be added " +
    "with the button or dropped here.", add), picker, grid, notice,
  settingsCaption("eye", "Preview"), preview, about);
  page.append(zone);
  settings.watch.push(themes.on(render), onTheme(render));
  render();
}

// NOTE: The switches of the wave over a panel (INTERFACE_SWITCHES of workbench.js) are kept in this browser like
// the options of the charts. The small window shows the wave of a row: with the button of the row and when its
// switch goes on. Fields: the history of every field and the values of dialogs (fields.js).
function buildInterfaceSettings(page) {
  const stage = themeWindow();
  stage.classList.add("wave-stage");
  const name = () => stage.setName((themes.find(state.theme) || themes.list()[0]).label);
  const play = (part, from) => panelWave.run(stage.querySelector(part), from);
  const row = ([name, label, about, part, from]) => {
    const control = settingsSwitch(interfaceOptions[name], (value) => {
      setInterfaceOption(name, value);
      if (value && part) {
        play(part, from);
      }
    });
    control.dataset.option = name;
    control.setAttribute("aria-label", label);
    const box = element("div", "settings-inline settings-inline-end");
    box.append(...(part ? [iconButton("play", "Show in the Preview", () => play(part, from))] : []), control);
    return settingsRow(label, about, box);
  };
  page.append(element("p", "settings-description", "The wave shows where to look when a command or a link brings " +
    "a panel up. A page that is opened anew and a panel under the pointer get none. Fields remember what is " +
    "typed in them. A change applies at once."),
  settingsCaption("layout-sidebar-left", "Panels"), ...INTERFACE_SWITCHES.map(row),
  settingsCaption("eye", "Preview"), stage, settingsCaption("history", "Fields"), ...fieldSettings());
  settings.watch.push(onTheme(name));
  name();
}

function fieldSettings() {
  const memory = settingsSwitch(interfaceOptions.dialogMemory, (value) => setInterfaceOption("dialogMemory", value));
  memory.dataset.option = "dialogMemory";
  memory.setAttribute("aria-label", "Remember Dialog Values");
  const clear = settingsButton("Clear", () => {
    fields.clear();
    paint();
  });
  const about = element("div", "settings-description");
  const paint = () => {
    const kept = fields.count();
    about.textContent = `Forgets every value typed in a field and every value of a dialog. Kept now: ${kept.fields} ` +
      `${kept.fields === 1 ? "field" : "fields"}, ${kept.dialogs} ${kept.dialogs === 1 ? "dialog" : "dialogs"}.`;
    clear.disabled = kept.fields === 0 && kept.dialogs === 0;
  };
  const row = settingsRow("Clear History", "", clear);
  row.querySelector(".settings-text").append(about);
  paint();
  return [settingsRow("Field History", "Every field keeps this many of the values typed in it: a click in the field " +
    "lists them, typing narrows the list, Enter or a click takes one. Off: fields keep nothing.",
  settingsSlider(fields.limit(), 0, FIELD_HISTORY_MOST, 1, (value) => value === 0 ? "Off" : String(value),
    (value) => setInterfaceOption("fieldHistory", value))),
  settingsRow("Remember Dialog Values", "A dialog opens with the values its fields, lists and switches had when it " +
    "was closed. A value the dialog takes from what it is opened for stays; Settings and the dialogs that edit a " +
    "terminal, a provider, a robot or a block show what they edit.", memory), row];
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
  const previous = iconButton("previous", "Previous style", () => cycle(-1));
  const next = iconButton("next", "Next style", () => cycle(1));
  const control = element("div", "settings-inline");
  control.append(previous, styles, next);
  page.append(settingsRow("Candle Style", "How candles are drawn on every chart. The change applies at once.",
    control));
  const check = (name) => {
    const control = element("button", "switch");
    control.type = "button";
    control.setAttribute("role", "switch");
    control.setAttribute("aria-checked", String(chartOptions[name]));
    control.addEventListener("click", () => {
      setChartOption(name, !chartOptions[name]);
      control.setAttribute("aria-checked", String(chartOptions[name]));
    });
    return control;
  };
  const swatches = [];
  const color = ([name, label, key]) => {
    const control = element("div", "settings-inline");
    const input = element("input", "swatch");
    input.type = "color";
    input.title = label;
    const reset = settingsButton("Theme Color", () => change(""));
    const change = (value) => {
      setChartOption(name, value);
      swatches.forEach((sync) => sync());
      drawSettingsPreview();
    };
    swatches.push(() => {
      input.value = hexColor(SymbolView.prototype.palette.call({ element: document.body })[key]);
      reset.disabled = !chartOptions[name];
    });
    input.addEventListener("input", () => change(input.value));
    control.append(input, reset);
    return settingsRow(label, "", control);
  };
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
  page.append(preview, settingsCaption("settings-gear", "Behavior"),
    settingsRow("Drag Multiplier", "A drag moves the time scale this many times farther than the mouse went. " +
      "1×: the chart follows the mouse.", settingsSlider(dragMultiplier(), 1, DRAG_MOST, 1, (value) => `${value}×`,
      (value) => setChartOption("dragMultiplier", value))),
    settingsRow("Smoothing", "Ticks drawn as lines are averaged, candles become Heikin-Ashi, indicator lines are " +
      "rounded. Ticks drawn as steps stay as they came.",
      settingsSelect(SMOOTHING_LABELS.map((label, level) => [String(level), label]), String(chartOptions.smoothing),
        (level) => setChartOption("smoothing", Number(level)))),
    settingsRow("Follow the Latest Price", "A live chart keeps its right edge on the newest tick.", check("follow")),
    ...CHART_BEHAVIORS.map(([name, label, about]) => settingsRow(label, about, check(name))),
    settingsRow("Tooltip near the Cursor", "The legend in the corner shows the same values without it.",
      check("tooltip")),
    settingsCaption("graph-line", "Prices of a Tick Chart"),
    settingsRow("Price", "Bid and Ask: the two prices of every tick. Middle Price only: one line halfway " +
      "between them.", settingsSelect(PRICE_MODES, chartOptions.prices, (value) => setChartOption("prices", value))),
    settingsRow("Shape", "Steps: a price stands until the next tick comes, nothing is smoothed. Lines: straight " +
      "from tick to tick, Smoothing rounds them.",
    settingsSelect(PRICE_SHAPES, chartOptions.shape, (value) => setChartOption("shape", value))),
    settingsCaption("symbol-color", "Colors"),
    element("p", "settings-description", "A color set here stays with every theme. Theme Color gives it back to " +
      "the theme."),
    ...PRICE_COLORS.map(color),
    settingsCaption("paintcan", "Decorations"),
    element("p", "settings-description", "Each one costs a little drawing time. Switch off what you do not need: " +
      "the chart gets lighter."),
    ...CHART_DECORATIONS.map(([name, label, about]) => settingsRow(label, about, check(name))),
    settingsCaption("tag", "Marks"),
    ...CHART_OPTION_LABELS.map(([name, label]) => settingsRow(label, "", check(name))),
    settingsCaption("play", "Animation"),
    ...settingsSpeed("Speed", "How smoothly lines and marks appear and move. Slow: as in the old versions. " +
      "Normal: twice as fast. Fast: four times. Custom: the times below.", ANIMATION_TIMES, "animationSpeed",
    chartSpeed, (value) => `${value} ms`),
    settingsRow("Easing", "How an animation starts and stops.", settingsSelect(ANIMATION_EASINGS,
      animationEasing(), (value) => setChartOption("animationEasing", value))),
    settingsCaption("pulse", "Market Watch"),
    ...settingsSpeed("Quote Highlight", "A row lights up when its price changes. Slow: as in the old versions. " +
      "Normal: twice as fast. Fast: four times. Custom: the times below.", FLASH_TIMES, "flashSpeed",
    () => chartOptions.flashSpeed, (value) => `${value.toFixed(2)} s`));
  swatches.forEach((sync) => sync());
  settings.preview = { host, chart: null };
  settings.observer = new ResizeObserver(() => settings.preview && settings.preview.chart &&
    settings.preview.chart.resize());
  settings.observer.observe(host);
  requestAnimationFrame(() => drawSettingsPreview(true));
}

// NOTE: The page follows the Keyboard Shortcuts editor of VS Code: one row per key of a command and one
// row for a command without keys, a search by the name and by the keys (Record Keys puts the pressed keys
// into the search), keys are pressed into a field under the row. The rules live in `keybindings`.
function buildKeyboardSettings(page) {
  const state = settings.keys;
  state.editing = null;
  const intro = element("p", "settings-description", "Every command and the keys that run it. Double-click a " +
    "row or press Enter to give the command other keys, Delete takes them away. A change applies at once.");
  const toolbar = element("div", "provider-toolbar keys-toolbar");
  const search = element("input", "input");
  search.type = "search";
  search.value = state.query;
  search.setAttribute("aria-label", "Search keyboard shortcuts");
  const record = element("button", "button keys-record");
  record.type = "button";
  record.append(icon("record-keys"), element("span", "", "Record Keys"));
  record.title = "Search by the keys you press (Alt+K)";
  const filters = element("div", "segmented compact");
  for (const [key, label] of KEY_FILTERS) {
    const button = element("button", "segment", label);
    button.type = "button";
    button.dataset.filter = key;
    button.addEventListener("click", () => {
      state.filter = key;
      paint();
    });
    filters.append(button);
  }
  const resetAll = settingsButton("Reset All", () => {
    const old = keybindings.resetAll();
    const undo = element("button", "link-button", "Undo");
    undo.type = "button";
    undo.addEventListener("click", () => {
      notice.replaceChildren();
      keybindings.restore(old);
    });
    notice.replaceChildren(alertBox("info", `${old.length === 1 ? "Your rule is" : `All ${old.length} rules of yours ` +
      "are"} removed: every command has its default keys again.`, undo));
  });
  resetAll.prepend(icon("discard"));
  toolbar.append(inputWithIcon("search", search), record, filters, resetAll);
  const count = element("p", "settings-description keys-count");
  const notice = element("div", "keys-notice");
  const wrap = element("div", "keys-table-wrap");
  const table = element("table", "keys-table");
  const head = element("tr");
  for (const [className, label] of KEY_COLUMNS) {
    head.append(element("th", className, label));
  }
  const thead = element("thead");
  thead.append(head);
  const body = element("tbody");
  table.append(thead, body);
  wrap.append(table);
  page.append(intro, toolbar, count, notice, wrap);
  const toggleRecord = (on) => {
    state.record = on;
    state.strokes = [];
    record.classList.toggle("active", on);
    record.setAttribute("aria-pressed", String(on));
    search.placeholder = on ? "Press the keys to find" : "Search commands and keys";
    search.focus();
  };
  const select = (row, focus) => {
    state.selected = { command: row.entry.command, key: row.entry.key };
    for (const item of body.querySelectorAll(".keys-row")) {
      const active = item.row === row;
      item.classList.toggle("selected", active);
      item.tabIndex = active ? 0 : -1;
      if (active && focus) {
        item.focus();
      }
    }
  };
  const edit = (row, mode) => {
    state.selected = { command: row.entry.command, key: row.entry.key };
    state.editing = { command: row.entry.command, key: row.entry.key, mode };
    paint();
  };
  const finish = (selected) => {
    state.editing = null;
    if (selected) {
      state.selected = selected;
    }
    paint();
    const current = body.querySelector(".keys-row.selected");
    if (current) {
      current.focus();
    }
  };
  const sameKeys = (key) => {
    state.query = `"${key}"`;
    state.filter = "all";
    search.value = state.query;
    paint();
  };
  const actions = { select, edit, finish, sameKeys, remove: (row) => {
    state.selected = { command: row.entry.command, key: "" };
    keybindings.remove(row.entry);
  }, reset: (row) => {
    state.selected = { command: row.entry.command, key: "" };
    keybindings.reset(row.entry.command);
  } };
  const paint = () => {
    const all = keyRows();
    const query = keysQuery(state.query);
    const rows = all.filter((row) => keyRowShown(row, state.filter) && keyRowMatches(row, query));
    for (const button of filters.children) {
      button.classList.toggle("active", button.dataset.filter === state.filter);
    }
    const changed = commands.filter((item) => keybindings.changed(item.id)).length;
    const clashes = all.filter((row) => keybindings.conflicts(row.entry).length > 0).length;
    resetAll.disabled = changed === 0;
    const parts = [rows.length === all.length ? `${commands.length} commands, ${all.filter((row) => row.entry.key)
      .length} keys` : `${rows.length} of ${all.length} rows`];
    if (changed) {
      parts.push(`${changed} changed by you`);
    }
    if (clashes) {
      parts.push(`${clashes} with the same keys as another command`);
    }
    count.textContent = parts.join(" · ");
    const selected = state.selected && (rows.find((row) => row.entry.command === state.selected.command &&
      row.entry.key === state.selected.key) || rows.find((row) => row.entry.command === state.selected.command));
    body.replaceChildren();
    for (const row of rows) {
      const item = keysRow(row, actions);
      item.classList.toggle("selected", row === selected);
      item.tabIndex = row === (selected || rows[0]) ? 0 : -1;
      body.append(item);
      if (state.editing && row.entry.command === state.editing.command && row.entry.key === state.editing.key) {
        body.append(keysDefine(row, state.editing.mode, actions));
      }
    }
    if (rows.length === 0) {
      const empty = element("tr", "keys-empty");
      const cell = element("td", "", state.query ? "No command matches the search." :
        "No command is in this list.");
      cell.colSpan = KEY_COLUMNS.length;
      empty.append(cell);
      body.append(empty);
    }
    if (selected) {
      state.selected = { command: selected.entry.command, key: selected.entry.key };
    }
    const capture = body.querySelector(".keys-capture");
    if (capture) {
      capture.focus({ preventScroll: true });
      capture.closest("tr").scrollIntoView({ block: "nearest" });
    }
  };
  search.addEventListener("input", () => {
    state.query = search.value;
    state.strokes = [];
    paint();
  });
  search.addEventListener("keydown", (event) => {
    const stroke = keybindings.strokeOf(event);
    if (stroke === "Alt+K") {
      event.preventDefault();
      toggleRecord(!state.record);
      return;
    } else if (!state.record) {
      if (event.key === "ArrowDown") {
        event.preventDefault();
        const first = body.querySelector(".keys-row.selected") || body.querySelector(".keys-row");
        if (first) {
          first.focus();
        }
      }
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (stroke) {
      state.strokes = state.strokes.length < 2 ? [...state.strokes, stroke] : [stroke];
      state.query = `"${state.strokes.join(" ")}"`;
      search.value = state.query;
      paint();
    }
  });
  record.addEventListener("click", () => toggleRecord(!state.record));
  toggleRecord(state.record);
  if (!state.record) {
    search.blur();
  }
  paint();
  settings.watch.push(keybindings.on(paint));
}

function keyRows() {
  const result = [];
  const entries = keybindings.rules();
  for (const item of commands) {
    const own = entries.filter((entry) => entry.command === item.id);
    if (own.length === 0) {
      own.push({ key: "", command: item.id, when: item.when || "",
        source: keybindings.removed(item.id) ? "user" : "" });
    }
    result.push(...own.map((entry) => ({ item, entry, title: `${item.category}: ${item.label}` })));
  }
  return result.sort((left, right) => left.title.localeCompare(right.title));
}

function keysQuery(text) {
  const trimmed = text.trim();
  const quoted = /^"([^"]*)"?$/.exec(trimmed);
  if (quoted) {
    return { exact: quoted[1].trim() ? keybindings.normalize(quoted[1]) || "-" : "", words: [] };
  }
  return { exact: "", words: trimmed.toLowerCase().split(/\s+/).filter(Boolean) };
}

function keyRowShown(row, filter) {
  return filter === "bound" ? !!row.entry.key : filter === "changed" ? keybindings.changed(row.item.id) :
    filter === "conflicts" ? keybindings.conflicts(row.entry).length > 0 : true;
}

function keyRowMatches(row, query) {
  const key = row.entry.key;
  if (query.exact) {
    return key === query.exact || key.startsWith(`${query.exact} `);
  }
  const text = `${row.title} ${row.item.id} ${row.entry.when}`.toLowerCase();
  const parts = key.toLowerCase().split(/[+ ]/);
  return query.words.every((word) => text.includes(word) || key !== "" && keyWordMatches(word, parts));
}

function keyWordMatches(word, parts) {
  const tokens = word.split("+").filter(Boolean).map(keybindings.token);
  return tokens.length > 0 && tokens.every((part) => parts.includes(part));
}

function keysRow(row, actions) {
  const { item, entry } = row;
  const result = element("tr", "keys-row");
  result.row = row;
  const name = element("td", "keys-command");
  name.title = `${row.title}\n${item.id}`;
  name.append(icon(commandIcon(item), "keys-glyph"), element("span", "keys-category", `${item.category}: `),
    element("span", "keys-label", item.label));
  const keys = element("td", "keys-keys");
  if (entry.key) {
    keys.append(keybindings.caps(entry.key));
    const others = keybindings.conflicts(entry);
    if (others.length) {
      const warning = iconButton("warning", `The same keys run ${others.map((other) =>
        commandTitle(other.command)).join(", ")}: the rule added last wins. Click to see them all.`,
      () => actions.sameKeys(entry.key));
      warning.classList.add("keys-warning");
      keys.append(warning);
    }
  }
  const when = element("td", "keys-when", entry.when);
  when.title = entry.when;
  const source = element("td", "keys-source");
  if (entry.source === "user") {
    source.append(entry.key ? pill("User", "accent") : pill("Removed", "warn"));
  } else if (entry.source === "default") {
    source.append(element("span", "keys-none", "Default"));
  }
  const buttons = element("td", "keys-actions");
  buttons.append(iconButton("edit", entry.key ? "Change Keys (Enter)" : "Add Keys (Enter)",
    () => actions.edit(row, "change")));
  if (entry.key) {
    buttons.append(iconButton("add", "Add Other Keys", () => actions.edit(row, "add")),
      iconButton("close", "Remove Keys (Delete)", () => actions.remove(row)));
  }
  if (keybindings.changed(item.id)) {
    buttons.append(iconButton("discard", "Reset to Default", () => actions.reset(row)));
  }
  result.append(name, keys, when, source, buttons);
  result.addEventListener("click", () => actions.select(row, true));
  result.addEventListener("dblclick", () => actions.edit(row, "change"));
  result.addEventListener("keydown", (event) => {
    if (event.target !== result) {
      return;
    }
    const step = event.key === "ArrowDown" ? "nextElementSibling" : event.key === "ArrowUp" ?
      "previousElementSibling" : "";
    if (step) {
      event.preventDefault();
      let next = result[step];
      while (next && !next.row) {
        next = next[step];
      }
      if (next) {
        actions.select(next.row, true);
      }
    } else if (event.key === "Enter") {
      event.preventDefault();
      actions.edit(row, "change");
    } else if (event.key === "Delete" && entry.key) {
      event.preventDefault();
      actions.remove(row);
    }
  });
  return result;
}

function keysNote(name, text) {
  const note = element("div", `keys-note ${name}`);
  note.append(icon(name), element("span", "", text));
  return note;
}

function commandTitle(id) {
  const item = command(id);
  return item ? `${item.category}: ${item.label}` : id;
}

function keysDefine(row, mode, actions) {
  const { item, entry } = row;
  const result = element("tr", "keys-define");
  const cell = element("td");
  cell.colSpan = KEY_COLUMNS.length;
  const box = element("div", "keys-define-box");
  const head = element("div", "keys-define-head");
  const what = element("span", "keys-define-title");
  what.append(mode === "add" ? "Press other keys for " : "Press the keys for ",
    element("strong", "", row.title.replace(/…$/, "")), ", then Enter");
  head.append(icon("keyboard"), what);
  const capture = element("div", "keys-capture");
  capture.tabIndex = 0;
  capture.setAttribute("role", "textbox");
  capture.setAttribute("aria-label", `Keys for ${row.title}`);
  const save = element("button", "button primary compact", "Save");
  save.type = "button";
  const cancel = element("button", "button compact", "Cancel");
  cancel.type = "button";
  const line = element("div", "keys-define-line");
  line.append(capture, save, cancel);
  const hint = element("div", "keys-define-hint", "Enter saves, Escape cancels. Two combinations one after " +
    "another make a chord, as Ctrl+K Ctrl+S.");
  const verdict = element("div", "keys-define-result");
  box.append(head, line, verdict, hint);
  cell.append(box);
  result.append(cell);
  let strokes = [];
  const show = (held) => {
    const key = strokes.join(" ");
    capture.replaceChildren();
    if (key) {
      capture.append(keybindings.caps(key, "large"));
    } else if (held && held.length) {
      capture.append(keybindings.caps(`${held.join("+")}+…`, "large"));
    } else {
      capture.append(element("span", "keys-placeholder", "Waiting for keys…"));
    }
    save.disabled = !key;
    verdict.replaceChildren();
    if (!key) {
      return;
    }
    const candidate = { key, command: item.id, when: entry.when || item.when || "" };
    const others = keybindings.conflicts(candidate, mode === "change" ? entry : null);
    if (key === entry.key && mode === "change" || mode === "add" && keybindings.keysOf(item.id).includes(key)) {
      verdict.append(keysNote("info", "The command has these keys already."));
    } else if (others.length) {
      verdict.append(alertBox("warning", `${others.length === 1 ? "One more command runs" : `${others.length} more ` +
        "commands run"} on these keys: ${others.map((other) => commandTitle(other.command)).join(", ")}. The ` +
        "rule added last wins."));
    } else {
      verdict.append(keysNote("pass", "No other command uses these keys."));
    }
    if (keybindings.reserved(key)) {
      verdict.append(alertBox("warning", "A web browser keeps these keys for itself: they work in the window of " +
        `${APP_NAME} only.`));
    }
  };
  const accept = () => {
    const key = keybindings.normalize(strokes.join(" "));
    if (!key) {
      return;
    }
    const selected = { command: item.id, key };
    if (mode === "add") {
      keybindings.add(item.id, key);
    } else {
      keybindings.change(entry, key);
    }
    actions.finish(selected);
  };
  capture.addEventListener("keydown", (event) => {
    event.preventDefault();
    event.stopPropagation();
    const held = keybindings.modifiersOf(event);
    if (held.length === 0 && event.key === "Enter") {
      accept();
      return;
    } else if (held.length === 0 && event.key === "Escape") {
      actions.finish(null);
      return;
    }
    const stroke = keybindings.strokeOf(event);
    if (stroke) {
      strokes = strokes.length < 2 ? [...strokes, stroke] : [stroke];
      show();
    } else if (strokes.length === 0) {
      show(held);
    }
  });
  capture.addEventListener("keyup", (event) => {
    if (strokes.length === 0) {
      show(keybindings.modifiersOf(event));
    }
  });
  box.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      actions.finish(null);
    }
  });
  save.addEventListener("click", accept);
  cancel.addEventListener("click", () => actions.finish(null));
  show();
  return result;
}

function settingsFacts(parts) {
  const list = element("ul", "settings-facts");
  for (const [name, text] of parts) {
    const item = element("li");
    item.append(icon(name), element("span", "", text));
    list.append(item);
  }
  return list;
}

// NOTE: The demo is switched in the model (desk.setDemo); the workbench follows its event. The two lists
// say what the switch takes away and what stays, because that is what it is used for: to see what works.
// NOTE: The switches of the scheme editor (SCHEME_SWITCHES of synapse.js) are kept in this browser like the
// options of the charts; every open scheme takes a change at once.
function buildSchemeSettings(page) {
  const row = (name) => {
    const [, label, about] = SCHEME_SWITCHES.find((entry) => entry[0] === name);
    const control = element("button", "switch");
    control.type = "button";
    control.dataset.option = name;
    control.setAttribute("role", "switch");
    control.setAttribute("aria-label", label);
    control.setAttribute("aria-checked", String(schemeOptions[name]));
    control.addEventListener("click", () => {
      setSchemeOption(name, !schemeOptions[name]);
      control.setAttribute("aria-checked", String(schemeOptions[name]));
    });
    return settingsRow(label, about, control);
  };
  page.append(element("p", "settings-description", "How the scheme editor draws the blocks and the links of every " +
    "scheme. A change applies at once."),
  settingsCaption("link", "Links"), row("labels"), row("thick"), row("legend"),
  settingsCaption("circuit-board", "Blocks"), row("shapes"), row("shadows"),
  settingsCaption("comment", "Hints"), row("hints"));
}

function buildMiscSettings(page) {
  const control = element("button", "switch");
  control.type = "button";
  control.setAttribute("role", "switch");
  control.addEventListener("click", () => desk.setDemo(!desk.demo));
  const state = pill("");
  const demo = settingsCaption("beaker", "Generated by the Demo");
  demo.children[1].after(state);
  const paint = () => {
    control.setAttribute("aria-checked", String(desk.demo));
    state.textContent = desk.demo ? "shown" : "hidden";
  };
  const files = element("div", "database-settings");
  files.append(element("p", "settings-description", "Loading…"));
  Promise.all([api("GET", "/api/settings/log"), api("GET", "/api/settings/metatrader")]).then(([record, wine]) => {
    if (files.isConnected) {
      renderLogSettings(files, record, wine.metatrader, wine.defaults);
    }
  }).catch((error) => {
    files.replaceChildren(alertBox("error", error.message));
  });
  page.append(settingsRow("Demo Mode", "Fills the desk with generated terminals, quotes, robots, test runs and " +
    "trades, so that every part of the window can be tried. Switch it off to see only what the server really " +
    "does. The change applies at once.", control), files,
    demo, settingsFacts(DEMO_PARTS),
    settingsCaption("server-process", "Real with or without the Demo"), settingsFacts(REAL_PARTS));
  paint();
  settings.watch.push(desk.on("demo", paint));
}

function renderLogSettings(body, record, wine, wineDefaults) {
  let saved = record;
  let queue = Promise.resolve();
  const state = pill("");
  const status = element("p", "error settings-status");
  const wineStatus = element("p", "error settings-status");
  const path = element("input", "settings-path");
  path.type = "text";
  path.spellcheck = false;
  path.setAttribute("aria-label", "Log file");
  const enabled = settingsSwitch(record.logFile.enabled, () => save());
  const paint = () => {
    enabled.setAttribute("aria-checked", String(saved.logFile.enabled));
    path.value = saved.logFile.path;
    path.placeholder = saved.defaults.path;
    path.title = saved.logFile.path;
    state.textContent = saved.active ? "writing" : "off";
    state.title = saved.active || "";
  };
  const save = () => {
    queue = queue.then(async () => {
      try {
        saved = await api("PUT", "/api/settings/log", JSON.stringify({
          enabled: enabled.getAttribute("aria-checked") === "true", path: path.value.trim() }));
        status.textContent = "";
        paint();
      } catch (error) {
        status.textContent = error.message;
      }
    });
    return queue;
  };
  path.addEventListener("change", save);
  const reset = settingsButton("Default", () => {
    path.value = saved.defaults.path;
    save();
  });
  const file = element("div", "settings-inline");
  file.append(path, reset);
  const debug = settingsSwitch(wine.wineDebug, (value) => {
    queue = queue.then(async () => {
      try {
        const result = await api("PUT", "/api/settings/metatrader", JSON.stringify({ ...wine, wineDebug: value }));
        wine = result.metatrader;
        wineStatus.textContent = "";
      } catch (error) {
        wineStatus.textContent = error.message;
      }
      debug.setAttribute("aria-checked", String(wine.wineDebug));
    });
  });
  const caption = settingsCaption("output", "Log File");
  caption.children[1].after(state);
  body.replaceChildren(caption, settingsRow("Write Log File", `${APP_NAME} writes the lines of Output, the ` +
    `messages of the server and the details of the starts of the terminals to a file. ${byDefault(record.defaults.enabled)}`,
    enabled),
  settingsRow("Log File", "Where the log goes: by default metabox.log next to the program. A file over 16 MB " +
    "becomes metabox.log.old at the next start.", file), status,
  settingsCaption("debug", "Wine"),
  settingsRow("Wine Debug Mode", "Runs MetaEditor and the MetaTrader 5 terminals with the debug output of Wine " +
    "(WINEDEBUG=+process,+loaddll,warn+all): the programs started, the libraries loaded, warnings and errors go " +
    `to Output and the log file. Makes them slower and the log long. ${byDefault(wineDefaults.wineDebug)}`, debug),
  wineStatus);
  paint();
}

function byDefault(value) {
  return value ? "On by default." : "Off by default.";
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
    dragWindow(preview.chart, () => [preview.chart.getModel().getComponent("grid", 0).coordinateSystem.getRect()]);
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
    dataZoom: [{ type: "inside", xAxisIndex: 0, filterMode: "filter", minValueSpan: 10, moveOnMouseMove: false }],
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
  disposeBenchmark();
  if (settings.observer) {
    settings.observer.disconnect();
    settings.observer = null;
  }
  if (settings.preview && settings.preview.chart) {
    settings.preview.chart.dispose();
  }
  settings.preview = null;
}

const MEGABYTE = 1 << 20;
const DATABASE_PAGE_SIZES = [128 << 10, 256 << 10, 512 << 10, MEGABYTE, 2 * MEGABYTE, 4 * MEGABYTE, 8 * MEGABYTE, 16 * MEGABYTE,
  32 * MEGABYTE, 64 * MEGABYTE];
const DATABASE_JOURNAL_SIZES = [16, 32, 64, 128, 256, 512, 1024].map((size) => size * MEGABYTE);
const BENCHMARK_DATA_SIZES = [64, 256, 512, 1024, 2048].map((size) => size * MEGABYTE);
const BENCHMARK_POLL = 300;
const BENCHMARK_COLORS = ["#c77ce0", "#9b7cf0", "#4e9af1", "#3fb6c8", "#3fb68b", "#f0a33a", "#d0587e"];
const COMPRESSION_LABELS = { none: "None", s2: "S2 (fast)", zstd: "Zstandard (compact)",
  misa77: "misa77 (fastest reading)", misa77ec: "misa77ec (compact, fast reading)" };
// NOTE: Levels of every codec from the fastest to the smallest: the label and what the level does.
const COMPRESSION_LEVELS = {
  s2: {
    fastest: ["Fastest", "S2 Encode: the quickest writes."],
    better: ["Better", "S2 EncodeBetter: pages a few percent smaller, writes a little slower."],
    best: ["Best", "S2 EncodeBest: the smallest S2 pages, writes 12 to 18 times slower."],
  },
  zstd: {
    fastest: ["Fastest (≈ level 1)", "About Zstandard level 1: the quickest Zstandard writes."],
    default: ["Default (≈ level 3)", "About Zstandard level 3: the usual balance of size and speed."],
    better: ["Better (≈ level 7)", "About Zstandard level 7: a little slower than Default and not always " +
      "smaller."],
    best: ["Best (≈ level 11)", "About Zstandard level 11: the smallest pages, writes about three times slower."],
  },
  misa77: {
    fastest: ["Fastest (level 1)", "misa77 level 1: the quickest misa77 writes, the biggest pages."],
    default: ["Default (level 3)", "misa77 level 3: the usual balance of size and speed."],
    better: ["Better (level 5)", "misa77 level 5: smaller pages, writes several times slower."],
    best: ["Best (level 6)", "misa77 level 6: the smallest misa77 pages, read the fastest of all codecs, " +
      "writes a few MB a second."],
  },
  misa77ec: {
    fastest: ["Fastest (level 11)", "misa77 level 11 with Huffman codes: the quickest misa77ec writes."],
    better: ["Better (level 12)", "misa77 level 12: smaller pages, writes about five times slower."],
    best: ["Best (level 13)", "misa77 level 13: the smallest pages of all codecs, read several times faster " +
      "than Zstandard, writes a few MB a second."],
  },
};
const FILTER_LABELS = { 0: "None", 1: "Columns of differences", 2: "Time column, rows of differences" };
const FILTER_ICONS = { 0: "circle-slash", 1: "table", 2: "list-ordered" };
const FILTER_ABOUT = {
  0: "Records go to the compressor as they are, one after another.",
  1: "Every field becomes a column: first all times, then every other field in the order of the record. Each " +
    "value is replaced by its difference from the value before it in the column. Neighbouring prices differ by " +
    "a few points, so the columns are full of small repeating numbers, and these pack well.",
  2: "Times become a column of differences first. Then the other fields follow record by record, in the order of " +
    "the record, each as its difference from the same field of the record before. The fields of one record stay " +
    "side by side.",
};
// NOTE: Fields of a record in the order of its structure: the letter of a cell, its name and the color token.
const FILTER_FIELDS = {
  ticks: { title: "Ticks", noun: "tick", records: 4, fields: [["T", "time", "--csv-0"], ["A", "ask", "--ask"],
    ["B", "bid", "--bid"]] },
  candles: { title: "Candles", noun: "candle", records: 3, fields: [["T", "time", "--csv-0"], ["O", "open", "--csv-1"],
    ["H", "high", "--csv-2"], ["L", "low", "--csv-3"], ["C", "close", "--csv-4"], ["K", "tick volume", "--csv-5"],
    ["S", "spread", "--muted"], ["V", "volume", "--link"]] },
};

const databaseSettings = { record: null, benchmark: null, opened: 0 };

async function loadDatabaseSettings() {
  databaseSettings.record = await api("GET", "/api/settings/database");
  return databaseSettings.record;
}

function formatMegabytes(value) {
  if (value % MEGABYTE === 0) {
    return `${value / MEGABYTE} MB`;
  }
  return value % 1024 === 0 ? `${value / 1024} KB` : formatBytes(value);
}

function sizeOptions(sizes, current) {
  const values = sizes.includes(current) || !current ? sizes : [...sizes, current].sort((a, b) => a - b);
  return values.map((value) => [String(value), formatMegabytes(value)]);
}

function prefetchOptions(cores, current) {
  const result = [["-1", "Auto"], ["0", "Off"]];
  for (let count = 1; count <= Math.max(2 * cores, 16, current); count++) {
    result.push([String(count), `${count} ${count === 1 ? "page" : "pages"} ahead`]);
  }
  return result;
}

function settingsSlider(value, min, max, step, format, onChange) {
  const root = element("div", "settings-inline");
  const input = element("input", "slider");
  input.type = "range";
  Object.assign(input, { min, max, step });
  input.value = value;
  const text = element("span", "slider-value", format(Number(input.value)));
  input.addEventListener("input", () => {
    text.textContent = format(Number(input.value));
    onChange(Number(input.value));
  });
  root.append(input, text);
  return root;
}

// NOTE: A list of speeds and the sliders of the times under it. The sliders show only for Custom.
function settingsSpeed(title, description, times, option, current, format) {
  const syncs = [];
  const rows = times.map(([name, label, about, , limit, step]) => {
    const control = settingsSlider(speedTime(times, option, name), 0, limit, step, format,
      (value) => setChartOption(name, value));
    const input = control.querySelector("input");
    const text = control.querySelector(".slider-value");
    syncs.push(() => {
      input.value = speedTime(times, option, name);
      text.textContent = format(Number(input.value));
    });
    return settingsRow(label, about, control);
  });
  const show = () => rows.forEach((row) => {
    row.style.display = current() === "custom" ? "" : "none";
  });
  const select = settingsSelect(ANIMATION_SPEEDS.map(([value, label]) => [value, label]), current(), (value) => {
    chooseSpeed(times, option, value);
    syncs.forEach((sync) => sync());
    show();
  });
  show();
  return [settingsRow(title, description, select), ...rows];
}

function settingsNumber(value, min, max, step) {
  const input = element("input", "settings-number");
  input.type = "number";
  Object.assign(input, { min, max, step: step || 1 });
  input.value = value;
  return input;
}

function databaseForm(record, value, onChange) {
  const root = element("div", "database-form");
  const options = record.options;
  const changed = () => {
    update();
    if (onChange) {
      onChange();
    }
  };
  const pageSize = settingsSelect(sizeOptions(DATABASE_PAGE_SIZES, value.pageSize), String(value.pageSize), changed);
  const cache = settingsNumber(value.cachePages, 1, 4096);
  const prefetch = settingsSelect(prefetchOptions(record.cores, value.prefetch), String(value.prefetch), changed);
  const compression = settingsSelect(options.compressions.map((key) => [key, COMPRESSION_LABELS[key] || key]),
    value.compression, changed);
  // NOTE: Every codec keeps the level picked for it; no compression keeps the last level.
  let levels = { [value.compression]: value.compressionLevel };
  let lastLevel = value.compressionLevel;
  const level = settingsSelect([], "", (key) => {
    levels[compression.value] = lastLevel = key;
    changed();
  });
  const levelAbout = element("div", "settings-description");
  const levelRow = settingsRow("Compression Level", "", level);
  levelRow.classList.add("compression-level");
  levelRow.querySelector(".settings-text").append(levelAbout);
  const delay = settingsNumber(value.compressionDelayMs / 1000, 0, 3600, 0.5);
  const journal = settingsSelect(options.journals.map((key) => [key, key === "sync" ? "Sync (safe)" : "None (fast)"]),
    value.journal, changed);
  const journalSize = settingsSelect(sizeOptions(DATABASE_JOURNAL_SIZES, value.journalSize), String(value.journalSize),
    changed);
  const memory = element("div", "settings-description");
  const filters = databaseFilters(options, value.filters, changed);
  cache.addEventListener("input", update);
  cache.addEventListener("change", changed);
  delay.addEventListener("change", changed);
  root.append(
    settingsRow("Page Size", "Size of one database file. Bigger pages mean fewer files and longer reads.", pageSize),
    settingsRow("Cache", "How many pages stay open in memory for reading.", cache),
    memory,
    settingsRow("Prefetch", `Pages read ahead in the background. Auto picks it from the CPU (${record.cores} cores).`,
      prefetch),
    settingsRow("Compression", "Pages are compressed after they are filled.", compression),
    levelRow,
    settingsRow("Compression Delay, s", "Wait before a full page is compressed.", delay),
    settingsRow("Journal", "Sync journal survives a power loss but writes slower.", journal),
    settingsRow("Journal Size", "Space reserved for the journal.", journalSize));
  function updateLevels() {
    const codec = compression.value;
    const keys = (options.levels || {})[codec] || [];
    const labels = COMPRESSION_LEVELS[codec] || {};
    levelRow.hidden = keys.length === 0;
    if (keys.length === 0) {
      return;
    }
    if (level.dataset.codec !== codec) {
      level.replaceChildren(...keys.map((key) => new Option((labels[key] || [key])[0], key)));
      level.dataset.codec = codec;
    }
    // NOTE: The default level of every codec comes from the server (pkg/defaults/defaults.json).
    const defaults = record.defaultLevels || {};
    level.value = keys.includes(levels[codec]) ? levels[codec] : keys.includes(defaults[codec]) ? defaults[codec] : keys[0];
    levels[codec] = lastLevel = level.value;
    const about = (labels[level.value] || [])[1] || "";
    const mark = level.value === defaults[codec] ? " The default." : "";
    const reading = codec.startsWith("misa77") ? "" : " Reading is about as fast at every level.";
    levelAbout.textContent = `${about}${mark}${reading}`.trim();
  }
  function update() {
    updateLevels();
    delay.disabled = compression.value === "none";
    journalSize.disabled = journal.value === "none";
    const pages = Math.max(1, Number(cache.value) || 1);
    memory.textContent = `Cache needs up to ${formatBytes(pages * Number(pageSize.value))} of memory per open symbol.`;
    filters.update(compression.value);
  }
  update();
  return {
    element: root,
    filters: filters.element,
    read() {
      return {
        pageSize: Number(pageSize.value),
        cachePages: Math.min(4096, Math.max(1, Math.round(Number(cache.value) || 1))),
        prefetch: Number(prefetch.value),
        compression: compression.value,
        compressionLevel: lastLevel,
        compressionDelayMs: Math.max(0, Math.round((Number(delay.value) || 0) * 1000)),
        journal: journal.value,
        journalSize: Number(journalSize.value),
        filters: filters.read(),
      };
    },
    set(next) {
      pageSize.replaceChildren(...sizeOptions(DATABASE_PAGE_SIZES, next.pageSize).map(([key, label]) =>
        new Option(label, key)));
      pageSize.value = String(next.pageSize);
      cache.value = next.cachePages;
      prefetch.replaceChildren(...prefetchOptions(record.cores, next.prefetch).map(([key, label]) =>
        new Option(label, key)));
      prefetch.value = String(next.prefetch);
      compression.value = next.compression;
      levels = { [next.compression]: next.compressionLevel };
      lastLevel = next.compressionLevel;
      level.dataset.codec = "";
      delay.value = next.compressionDelayMs / 1000;
      journal.value = next.journal;
      journalSize.replaceChildren(...sizeOptions(DATABASE_JOURNAL_SIZES, next.journalSize).map(([key, label]) =>
        new Option(label, key)));
      journalSize.value = String(next.journalSize);
      filters.set(next.filters);
      update();
    },
  };
}

function filterLabel(filter) {
  return FILTER_LABELS[filter] || `Filter ${filter}`;
}

// NOTE: A list of filters for every data type and a card under it that draws a page before and after the filter.
function databaseFilters(options, value, onChange) {
  const root = element("div", "database-filters");
  let compression = "";
  const entries = (options.types || []).map((type) => {
    const shape = FILTER_FIELDS[type] || { title: type[0].toUpperCase() + type.slice(1), noun: type, records: 4,
      fields: [["K", "key", "--csv-0"], ["F", "field", "--csv-1"]] };
    const card = element("div", "filter-card");
    const render = () => card.replaceChildren(...filterCard(shape, Number(select.value), compression));
    const select = settingsSelect((options.filters || []).map((filter) => [String(filter), filterLabel(filter)]),
      String((value || {})[type] || 0), () => {
        render();
        onChange();
      });
    root.append(settingsRow(shape.title, `The filter of new ${shape.noun} databases.`, select), card);
    return { type, select, render };
  });
  return {
    element: root,
    read() {
      return Object.fromEntries(entries.map((entry) => [entry.type, Number(entry.select.value)]));
    },
    set(next) {
      for (const entry of entries) {
        entry.select.value = String((next || {})[entry.type] || 0);
      }
    },
    update(next) {
      compression = next;
      for (const entry of entries) {
        entry.select.disabled = compression === "none";
        entry.render();
      }
    },
  };
}

function filterCard(shape, filter, compression) {
  const packed = compression !== "none";
  const head = element("div", "filter-card-head");
  head.append(icon(FILTER_ICONS[filter] || "filter"), element("span", "filter-card-title", filterLabel(filter)),
    element("span", "pill", `Filter ${filter}`));
  const records = Array.from({ length: shape.records }, (_, index) => index);
  const fields = shape.fields.map((_, index) => index);
  const step = element("div", "filter-step");
  step.append(icon("arrow-down"), element("span", "", !packed ? "compression is off: pages are stored as they are" :
    filter === 0 ? "straight to the compressor" : "the filter, then the compressor"));
  const lanes = element("div", "filter-lanes");
  lanes.append(...filterLane(shape, "Page", filterGroups(0, fields, records)), step,
    ...filterLane(shape, packed ? `Into ${(COMPRESSION_LABELS[compression] || compression).replace(/ \(.*\)$/, "")}` :
      "Stored", filterGroups(packed ? filter : 0, fields, records)));
  const legend = element("div", "filter-legend");
  for (const [name, title, color] of shape.fields) {
    legend.append(filterLegend(name, title, color));
  }
  const result = [head, element("p", "settings-description", FILTER_ABOUT[filter] ||
    "A filter this version does not describe."), lanes, legend];
  if (packed && filter !== 0) {
    legend.append(filterLegend("Δ", "difference from the value before", "--muted"));
    result.push(element("p", "settings-description", "Nothing is lost: reading adds the differences back and " +
      "restores every value exactly. Floating point values are subtracted as whole 64-bit numbers."));
  }
  return result;
}

function filterGroups(filter, fields, records) {
  if (filter === 1) {
    return fields.map((field) => records.map((record) => [field, record > 0]));
  } else if (filter === 2) {
    return [records.map((record) => [0, record > 0]), ...records.map((record) => fields.slice(1).map((field) =>
      [field, record > 0]))];
  }
  return records.map((record) => fields.map((field) => [field, false]));
}

function filterLane(shape, label, groups) {
  const cells = element("div", "filter-cells");
  for (const group of groups) {
    const box = element("span", "filter-group");
    for (const [field, delta] of group) {
      const [name, , color] = shape.fields[field];
      box.append(filterCell(delta ? `Δ${name}` : name, color, delta));
    }
    cells.append(box);
  }
  return [element("span", "filter-lane-label", label), cells];
}

function filterCell(text, color, delta) {
  const cell = element("span", `filter-cell${delta ? " delta" : ""}`, text);
  cell.style.setProperty("--field-color", `var(${color})`);
  return cell;
}

function filterLegend(name, title, color) {
  const item = element("span", "filter-legend-item");
  item.append(filterCell(name, color, false), element("span", "", title));
  return item;
}

function buildDatabaseSettings(page) {
  const body = element("div", "database-settings");
  body.append(element("p", "settings-description", "Loading…"));
  page.append(body);
  loadDatabaseSettings().then((record) => {
    if (body.isConnected) {
      renderDatabaseSettings(body, record);
    }
  }).catch((error) => {
    body.replaceChildren(alertBox("error", error.message));
  });
}

function renderDatabaseSettings(body, record) {
  const folder = element("input", "settings-path");
  folder.type = "text";
  folder.spellcheck = false;
  folder.value = record.dataPath;
  const status = element("p", "error settings-status");
  let queue = Promise.resolve();
  const save = () => {
    queue = queue.then(async () => {
      const saved = databaseSettings.record;
      const dataPath = folder.value.trim();
      try {
        const result = await api("PUT", "/api/settings/database", JSON.stringify({ dataPath,
          database: form.read() }));
        databaseSettings.record = result;
        status.textContent = "";
        if (result.dataPath !== saved.dataPath) {
          folder.value = result.dataPath;
          if (typeof loadProviders === "function") {
            loadProviders().catch(() => {});
          }
        }
      } catch (error) {
        folder.value = saved.dataPath;
        status.textContent = error.message;
      }
    });
    return queue;
  };
  const gui = window.metaboxGui;
  const system = !!(gui && gui.chooseFolder);
  const browse = settingsButton("Browse…", async () => {
    const path = await gui.chooseFolder(folder.value);
    if (path && path !== folder.value) {
      folder.value = path;
      save();
    }
  });
  browse.hidden = !system;
  folder.addEventListener("change", save);
  const folderControl = element("div", "settings-inline settings-wide");
  folderControl.append(folder, browse);
  const folderRow = settingsRow("Database Folder", "Where all databases are stored. The benchmark runs there too. " +
    (system ? "Browse opens the system folder dialog." : "Type the full path and press Enter. The system folder " +
      "dialog is available in the desktop window."), folderControl);
  folderRow.classList.add("settings-row-stacked");
  const form = databaseForm(record, record.database, save);
  const reset = element("button", "settings-button", "Reset");
  reset.type = "button";
  reset.addEventListener("click", () => {
    form.set(databaseSettings.record.defaults);
    save();
  });
  const resetRow = settingsRow("Restore Defaults", "Puts page size, cache, prefetch, compression, journal and " +
    "filters for new databases back to the built-in values. The database folder and existing databases stay as " +
    "they are.", reset);
  const folderSection = element("section", "settings-section");
  folderSection.append(settingsCaption("folder", "Storage"), folderRow);
  const databaseSection = element("section", "settings-section");
  databaseSection.append(settingsCaption("database", "New Databases"),
    element("p", "settings-description", "Every new database takes these settings. The import dialog can change them " +
      "for one import. Existing databases keep the page size they were created with."),
    form.element, resetRow, status);
  const filterSection = element("section", "settings-section");
  filterSection.append(settingsCaption("filter", "Filters"), element("p", "settings-description", "A filter lays " +
    "out a page just before it is compressed, so that the compressor finds more repeats. New databases of every " +
    "data type take the filter chosen here. A database keeps the filter it was created with: it is written in its " +
    "series.toml and in the header of every packed page."), form.filters);
  body.replaceChildren(folderSection, databaseSection, filterSection, buildBenchmarkPanel(record, form, save));
}

function buildBenchmarkPanel(record, form, save) {
  const panel = element("section", "settings-section benchmark-panel");
  const stored = storageGet(BENCHMARK_SIZE_KEY);
  const sizes = [...new Set([...BENCHMARK_DATA_SIZES, record.benchmarkSize])].filter(Boolean).sort((a, b) => a - b);
  const size = settingsSelect(sizes.map((value) => [String(value), `${formatMegabytes(value)} test data`]),
    sizes.includes(Number(stored)) ? stored : String(record.benchmarkSize || sizes[sizes.length - 1]),
    (value) => storageSet(BENCHMARK_SIZE_KEY, value));
  const run = element("button", "settings-button", "Run Benchmark");
  run.type = "button";
  const cancel = element("button", "settings-button", "Cancel");
  cancel.type = "button";
  cancel.hidden = true;
  const apply = element("button", "settings-button", "Apply Result");
  apply.type = "button";
  apply.hidden = true;
  const controls = element("div", "benchmark-actions");
  controls.append(run, cancel, apply);
  const description = element("p", "settings-description", "Writes realistic synthetic EURUSD ticks (the same ones every run) into the database folder with " +
    "pages of 128 KB, 256 KB, 512 KB, 1, 2, 4 and 8 MB, then reads every page size back with prefetch from 0 to " +
    `the number of CPU cores (${record.cores}). The best page size ` +
    "and prefetch win, the cache becomes twice the prefetch. Compression settings and the filter of ticks above are " +
    "used.");
  const progress = element("progress", "benchmark-progress");
  progress.max = 1;
  progress.value = 0;
  const live = element("div", "benchmark-live");
  const host = element("div", "benchmark-chart");
  const result = element("div", "benchmark-result");
  result.append(progress, live, host);
  panel.append(settingsCaption("dashboard", "Benchmark"), description, result,
    settingsRow("Test Data", "How much data the benchmark writes for every page size.", size), controls);
  const bench = { host, chart: null, timer: 0, status: null, cores: record.cores,
    observer: new ResizeObserver(() => bench.chart ? bench.chart.resize() : drawBenchmarkChart(bench, bench.status)) };
  bench.observer.observe(host);
  databaseSettings.benchmark = bench;
  const render = (status) => {
    bench.status = status;
    const running = status && status.state === "running";
    run.disabled = running;
    size.disabled = running;
    cancel.hidden = !running;
    apply.hidden = !(status && status.result);
    renderBenchmark(bench, status, progress, live);
  };
  const poll = async () => {
    bench.timer = 0;
    try {
      const status = await api("GET", "/api/database/benchmark");
      if (databaseSettings.benchmark !== bench) {
        return;
      } else if (status.state !== "running" && !bench.status &&
        Date.parse(status.finished) < databaseSettings.opened) {
        return;
      }
      render(status);
      if (status.state === "running") {
        bench.timer = setTimeout(poll, BENCHMARK_POLL);
      }
    } catch (error) {
      if (!/not exist/.test(error.message)) {
        live.textContent = error.message;
      }
    }
  };
  run.addEventListener("click", async () => {
    run.disabled = true;
    live.textContent = "Starting…";
    try {
      render(await api("POST", "/api/database/benchmark", JSON.stringify({ database: form.read(),
        dataSize: Number(size.value) })));
      clearTimeout(bench.timer);
      bench.timer = setTimeout(poll, BENCHMARK_POLL);
    } catch (error) {
      run.disabled = false;
      live.textContent = error.message;
    }
  });
  cancel.addEventListener("click", async () => {
    try {
      render(await api("POST", "/api/database/benchmark/cancel"));
    } catch (error) {
      live.textContent = error.message;
    }
  });
  apply.addEventListener("click", () => {
    if (bench.status && bench.status.result) {
      form.set(bench.status.result);
      save();
    }
  });
  render(null);
  poll();
  return panel;
}

function benchmarkSeries(status) {
  return status.pageSizes.map((pageSize, index) => ({
    pageSize,
    color: BENCHMARK_COLORS[index % BENCHMARK_COLORS.length],
    points: (status.steps || []).filter((step) => step.phase === "measure" && step.fileSize === pageSize),
    fill: status.steps.find((step) => step.phase === "fill" && step.fileSize === pageSize),
  }));
}

function renderBenchmark(bench, status, progress, live) {
  if (!status) {
    progress.value = 0;
    live.replaceChildren(element("span", "settings-description", "Not started yet."));
    drawBenchmarkChart(bench, null);
    return;
  }
  const series = benchmarkSeries(status);
  const fills = status.steps.filter((step) => step.phase === "fill").length;
  const active = series[Math.max(0, fills - 1)];
  const last = status.steps[status.steps.length - 1];
  const best = status.steps.filter((step) => step.best).pop();
  const lines = [];
  if (status.state === "running") {
    const partial = fills ? Math.min(1, active.points.length / (status.maxPrefetch + 1)) : 0;
    progress.value = (Math.max(0, fills - 1) + partial) / status.pageSizes.length;
    if (!last) {
      lines.push(`Writing ${formatMegabytes(status.dataSize)} of test ticks with ` +
        `${formatMegabytes(status.pageSizes[0])} pages…`);
    } else if (last.phase === "fill") {
      lines.push(`Written with ${formatMegabytes(last.fileSize)} pages, compression ×${last.ratio.toFixed(2)}. ` +
        "Reading with prefetch 0…");
    } else {
      const previous = active.points[active.points.length - 2];
      const change = previous && previous.throughput > 0 ? (last.throughput / previous.throughput - 1) * 100 : 0;
      const arrow = !previous ? "" : change > 1 ? " ▲" : change < -1 ? " ▼" : " ≈";
      lines.push(`Page ${formatMegabytes(last.fileSize)}, prefetch ${last.prefetch}: ` +
        `${last.throughput.toFixed(0)} MB/s${arrow}${previous ? ` (${change >= 0 ? "+" : ""}${change.toFixed(1)}%)` : ""}` +
        `${benchmarkPasses(last)}.`);
    }
  } else {
    progress.value = status.state === "done" ? 1 : progress.value;
    if (status.state === "done" && status.result) {
      const result = status.result;
      lines.push(`Done in ${benchmarkSeconds(status)} s. Best: page ${formatMegabytes(result.pageSize)}, ` +
        `prefetch ${result.prefetch}, cache ${result.cachePages} pages` +
        (best ? `, ${best.throughput.toFixed(0)} MB/s (${Math.round(best.records).toLocaleString()} ticks/s).` : "."));
    } else if (status.state === "cancelled") {
      lines.push("Benchmark cancelled.");
    } else if (status.state === "failed") {
      lines.push(`Benchmark failed: ${status.error}`);
    }
  }
  if (best && status.state === "running") {
    lines.push(`Best so far: page ${formatMegabytes(best.fileSize)}, prefetch ${best.prefetch}, ` +
      `${best.throughput.toFixed(0)} MB/s.`);
  }
  live.replaceChildren(...lines.map((line, index) => element("div", index ? "settings-description" : "", line)));
  drawBenchmarkChart(bench, status);
}

function benchmarkPasses(step) {
  const passes = (step.passes || []).map((value) => value.toFixed(0)).join(" / ");
  const parts = [passes && `passes ${passes} MB/s`, step.elapsed && `step ${step.elapsed.toFixed(1)} s`]
    .filter(Boolean);
  return parts.length ? `, ${parts.join(", ")}` : "";
}

function benchmarkSeconds(status) {
  return Math.max(0, (Date.parse(status.finished) - Date.parse(status.started)) / 1000).toFixed(1);
}

function drawBenchmarkChart(bench, status) {
  if (!bench.host.isConnected || typeof echarts === "undefined") {
    return;
  }
  if (!bench.chart) {
    bench.chart = echarts.init(bench.host, null, { renderer: "canvas", devicePixelRatio: window.devicePixelRatio || 1 });
  }
  const colors = SymbolView.prototype.palette.call({ element: bench.host });
  const series = status && status.pageSizes ? benchmarkSeries(status) : [];
  const maxPrefetch = status && status.maxPrefetch ? status.maxPrefetch :
    Math.max(1, Math.min(bench.cores || 8, 256));
  const empty = !series.some((item) => item.points.length);
  bench.chart.setOption({
    backgroundColor: "transparent",
    animation: false,
    textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
    grid: { left: 52, right: 16, top: 60, bottom: 34 },
    legend: { type: "scroll", top: 2, textStyle: { color: colors.text } },
    tooltip: { show: !empty, trigger: "axis", backgroundColor: colors.background, borderColor: colors.border,
      textStyle: { color: colors.text, fontFamily: colors.mono, fontSize: 12 },
      confine: true,
      formatter: (items) => items.length ? [`Prefetch ${items[0].value[0]}`, ...items.map((item) =>
        `${item.marker}${item.seriesName}: ${Number(item.value[1]).toFixed(0)} MB/s` +
        benchmarkPasses(item.data.step))].join("<br>") : "" },
    xAxis: { type: "value", name: "Prefetch", nameLocation: "middle", nameGap: 22, min: 0,
      max: maxPrefetch, minInterval: 1, axisLine: { lineStyle: { color: colors.grid } },
      axisLabel: { color: colors.text }, splitLine: { show: false } },
    yAxis: { type: "value", name: "MB/s", min: 0, max: empty ? 1000 : null, axisLabel: { color: colors.text },
      splitLine: { lineStyle: { color: colors.grid } } },
    series: series.map((item) => ({
      name: `Page ${formatMegabytes(item.pageSize)}`,
      type: "line",
      color: item.color,
      showSymbol: true,
      data: item.points.map((step) => ({ value: [step.prefetch, step.throughput], step,
        symbolSize: step.best ? 11 : 6 })),
    })).concat(empty ? [{ type: "line", silent: true, showSymbol: false, lineStyle: { opacity: 0 },
      data: [[0, 0]] }] : []),
  }, { notMerge: true });
}

function disposeBenchmark() {
  const bench = databaseSettings.benchmark;
  if (!bench) {
    return;
  }
  clearTimeout(bench.timer);
  bench.observer.disconnect();
  if (bench.chart) {
    bench.chart.dispose();
  }
  databaseSettings.benchmark = null;
}

const importDatabase = {};

// NOTE: The dialog gets two tabs under its title bar: its own body and the settings of the
// databases that the import creates.
function installDatabaseTab(dialogId) {
  const dialog = byId(dialogId);
  const main = dialog.querySelector(":scope > form > .dialog-body");
  const tabs = element("div", "dialog-tabs database-tabs");
  tabs.setAttribute("role", "tablist");
  main.classList.add("database-pane");
  const pane = element("div", "dialog-body database-pane database-options");
  pane.hidden = true;
  dialog.querySelector(":scope > form > h2").after(tabs);
  main.after(pane);
  const buttons = [["Import", "cloud-download", main], ["New Database", "database", pane]].map(([label, glyph,
    target]) => {
    const button = element("button", "dialog-tab");
    button.type = "button";
    button.setAttribute("role", "tab");
    button.append(icon(glyph), element("span", "", label));
    button.addEventListener("click", () => showTab(target));
    tabs.append(button);
    return [button, target];
  });
  const entry = { tabs, main, pane, form: null, visible: true };
  function showTab(target) {
    for (const [button, item] of buttons) {
      button.classList.toggle("active", item === target);
      button.setAttribute("aria-selected", String(item === target));
      item.hidden = item !== target;
    }
  }
  entry.showTab = showTab;
  showTab(main);
  importDatabase[dialogId] = entry;
}

async function resetImportDatabase(dialogId) {
  const entry = importDatabase[dialogId];
  if (!entry) {
    return;
  }
  entry.showTab(entry.main);
  entry.form = null;
  entry.pane.replaceChildren(element("p", "settings-description", "Loading…"));
  try {
    const record = await loadDatabaseSettings();
    entry.form = databaseForm(record, record.database);
    const reset = element("button", "settings-button", "Use Saved Settings");
    reset.type = "button";
    reset.addEventListener("click", () => entry.form.set(record.database));
    entry.pane.replaceChildren(element("p", "settings-description", "These settings apply only to databases this " +
      "import creates. Existing databases keep their own. Saved defaults are in Settings → Database."),
    entry.form.element, entry.form.filters, reset);
  } catch (error) {
    entry.pane.replaceChildren(alertBox("error", error.message));
  }
}

function showImportDatabase(dialogId, visible) {
  const entry = importDatabase[dialogId];
  if (!entry) {
    return;
  }
  entry.visible = visible;
  entry.tabs.hidden = !visible;
  if (!visible) {
    entry.showTab(entry.main);
  }
}

function importDatabaseSettings(dialogId) {
  const entry = importDatabase[dialogId];
  return entry && entry.visible && entry.form ? entry.form.read() : undefined;
}

function updateDiskDatabaseTab() {
  if (!byId("disk-plan").hidden) {
    const created = (disk.rows || []).some((row) => row.check.checked &&
      diskTarget(row.symbol.value, row.group).className === "disk-new");
    showImportDatabase("disk-dialog", created);
  } else {
    showImportDatabase("disk-dialog", !byId("disk-browse").hidden);
  }
}

installDatabaseTab("import-dialog");
installDatabaseTab("disk-dialog");
byId("disk-groups").addEventListener("input", updateDiskDatabaseTab);
byId("disk-groups").addEventListener("change", updateDiskDatabaseTab);

async function loadSettingsFormats() {
  if (!settings.formats) {
    try {
      settings.formats = await api("GET", "/api/import/formats");
    } catch (error) {
      settings.formats = [];
    }
  }
  return settings.formats;
}

function providerKey(name) {
  return String(name || "").toLowerCase().replace(/[^a-z0-9]/g, "");
}

function providerData(item) {
  return state.providers.find((provider) => providerKey(provider.name) === providerKey(item.id));
}

function providerFormats(item) {
  const key = providerKey(item.id);
  return (settings.formats || []).filter((info) => providerKey(info.provider) === key ||
    providerKey(info.provider) === providerKey(item.name));
}

function providerTerminals(item) {
  return desk.model.terminals.filter((terminal) => terminal.provider === item.id);
}

function providerMatches(item) {
  const query = settings.providerQuery.trim().toLowerCase();
  const text = [item.id, item.name, item.website, item.description, desk.PROVIDER_KINDS[item.kind], ...item.markets]
    .join(" ").toLowerCase();
  if (query && !text.includes(query)) {
    return false;
  } else if (settings.providerFilter === "data") {
    return !!providerData(item);
  } else if (settings.providerFilter === "live") {
    return item.live !== "" || providerTerminals(item).length > 0;
  } else if (settings.providerFilter === "user") {
    return item.origin === "user";
  }
  return true;
}

function providerFact(list, label, ...content) {
  const value = element("dd");
  value.append(...content);
  list.append(element("dt", "", label), value);
}

function providerCard(item) {
  const card = element("article", "provider-card");
  card.dataset.provider = item.id;
  const head = element("div", "provider-head");
  const site = document.createElement("a");
  site.className = "link";
  site.href = item.website;
  site.target = "_blank";
  site.rel = "noopener";
  site.textContent = item.website.replace(/^https?:\/\//, "");
  head.append(icon(PROVIDER_ICONS[item.kind] || "organization", "provider-glyph"),
    element("span", "provider-name", item.name), pill(desk.PROVIDER_KINDS[item.kind] || item.kind),
    ...item.markets.map((market) => pill(market, "accent")));
  if (item.origin === "user") {
    head.append(pill("added by you", "warn"));
  }
  head.append(site);
  const facts = element("dl", "provider-facts");
  const data = providerData(item);
  const symbols = data ? (data.symbols || []) : [];
  providerFact(facts, "Test data", data ? `${symbols.length} ${symbols.length === 1 ? "symbol" : "symbols"} on disk` +
    (symbols.length ? `: ${symbols.slice(0, 6).map((symbol) => symbol.name || symbol).join(", ")}` +
      `${symbols.length > 6 ? "…" : ""}` : "") : "nothing imported yet");
  const formats = providerFormats(item);
  providerFact(facts, "File formats", formats.length ? formats.map((info) => info.title).join(" · ") :
    "no decoder yet, files are recognised by content");
  const terminals = providerTerminals(item);
  providerFact(facts, "Live trading", item.live === "bridge" ? `through the ${APP_NAME} bridge (DLL in the terminal or UDP)` :
    "connector is planned", terminals.length ? ` · ${terminals.map((terminal) => terminal.name).join(", ")}` : "");
  providerFact(facts, "Identifier", element("code", "mono", item.id));
  const actions = element("div", "provider-actions");
  actions.append(settingsButton("Import Data…", () => leaveSettings(() => openDiskDialog(item.id))));
  if (item.kind !== "vendor") {
    actions.append(settingsButton("Add Terminal…", () => leaveSettings(() => openTerminalDialog("", { provider: item.id }))));
  }
  actions.append(settingsButton("Duplicate…", () => openProviderEditor("", { copy: item.id })));
  if (item.origin === "user") {
    actions.append(settingsButton("Edit…", () => openProviderEditor(item.id)),
      settingsButton("Remove…", () => confirmDialog({ title: "Remove Provider", icon: "trash", tone: "error",
        danger: true, label: "Remove", labelIcon: "trash", question: `Remove “${item.name}” from the catalog?`,
        text: "Only the card of the catalog is removed. Imported data and terminals stay as they are.",
        action: () => desk.removeProvider(item.id) })));
  }
  card.append(head, element("p", "provider-text", item.description || "No description."), facts, actions);
  return card;
}

function buildProviderSettings(page) {
  const intro = element("p", "settings-description", `Everything ${APP_NAME} knows about the sources of quotes: brokers, ` +
    "exchanges, data vendors and trading platforms. A provider gives test data for the tester, a live connection " +
    "through a terminal, or both.");
  const toolbar = element("div", "provider-toolbar");
  const search = element("input", "input");
  search.type = "search";
  search.placeholder = "Filter by name, market or website";
  search.value = settings.providerQuery;
  search.setAttribute("aria-label", "Filter providers");
  const filters = element("div", "segmented compact");
  for (const [key, label] of PROVIDER_FILTERS) {
    const button = element("button", "segment", label);
    button.type = "button";
    button.dataset.filter = key;
    button.addEventListener("click", () => {
      settings.providerFilter = key;
      paint();
    });
    filters.append(button);
  }
  toolbar.append(search, filters, settingsButton("Add Provider…", () => openProviderEditor(), "primary"));
  const count = element("p", "settings-description");
  const list = element("div", "provider-list");
  const paint = () => {
    for (const button of filters.children) {
      button.classList.toggle("active", button.dataset.filter === settings.providerFilter);
    }
    const items = desk.model.catalog.filter(providerMatches);
    count.textContent = `${items.length} of ${desk.model.catalog.length} providers`;
    list.replaceChildren(...items.map(providerCard));
    if (items.length === 0) {
      list.append(element("p", "hint", "No provider matches the filter."));
    }
  };
  search.addEventListener("input", () => {
    settings.providerQuery = search.value;
    paint();
  });
  page.append(intro, toolbar, count, list);
  paint();
  loadSettingsFormats().then(() => list.isConnected && paint());
  settings.watch.push(desk.on("providers", paint), desk.on("terminals", paint));
}

function terminalCard(item) {
  if (item.kind === desk.MT5_KIND) {
    return metaTraderCard(item);
  }
  const card = element("article", "provider-card");
  card.dataset.terminal = item.id;
  const connected = item.status === "connected";
  const [kind, title] = TERMINAL_STATUS[item.status];
  const provider = desk.provider(item.provider);
  const account = desk.account(item.id);
  const head = element("div", "provider-head");
  head.append(statusDot(kind, title), icon(PROVIDER_ICONS[provider ? provider.kind : "custom"] || "plug",
    "provider-glyph"), element("span", "provider-name", item.name),
    pill(item.mode === "demo" ? "demo" : "real", item.mode === "demo" ? "" : "warn"),
    pill(title, connected ? "ok" : ""));
  const facts = element("dl", "provider-facts");
  providerFact(facts, "Provider", provider ? provider.name : item.provider);
  providerFact(facts, "Connection", `${(TERMINAL_LINKS.find((link) => link.key === item.link) ||
    TERMINAL_LINKS[0]).title} · ${item.address}`);
  providerFact(facts, "Server", `${item.server} · account ${item.account}`);
  providerFact(facts, "Symbols", `${item.symbols.length} in the market watch`);
  providerFact(facts, "State", connected ? `${money(account.equity)} ${item.currency} equity · ping ${item.ping} ms` :
    "offline, robots on this terminal wait");
  const actions = element("div", "provider-actions");
  actions.append(settingsButton(connected ? "Disconnect" : "Connect", () =>
    desk.setTerminalStatus(item.id, connected ? "disconnected" : "connected"), connected ? "" : "primary"),
    settingsButton("Edit…", () => openTerminalDialog(item.id)),
    settingsButton("Remove…", () => confirmRemoveTerminal(item.id)));
  card.append(head, facts, actions);
  return card;
}

// NOTE: processFacts tells the terminal64.exe that metabox sees of a MetaTrader terminal: its PID, whether
// NOTE: metabox started it with the connector (the start config metabox.ini) and its command line.
function processFacts(monitor) {
  if (monitor.process === "unknown") {
    return [`the processes of this system cannot be seen`];
  } else if (monitor.process !== "running") {
    return ["terminal64.exe is not running"];
  }
  const more = monitor.count > 1 ? ` (+${monitor.count - 1} more)` : "";
  const text = `runs · PID ${monitor.pid}${more} · ` + (monitor.ours ? `started by ${APP_NAME} with the connector` :
    `started without the start config of ${APP_NAME}`);
  return monitor.arguments ? [text, element("br"), element("code", "mono", monitor.arguments)] : [text];
}

// NOTE: pingFact tells the ping of the connector: metabox sends it a ping every second and waits for its pong,
// NOTE: which also tells how long the connector was in its current event.
function pingFact(monitor) {
  if (!monitor.pings) {
    return "not measured yet: the connector has not been seen";
  } else if (!monitor.answered) {
    return "no answer yet";
  }
  const lost = monitor.lost ? `${monitor.lost} lost` : "none lost";
  const silent = monitor.answer > desk.PING_TIMEOUT ? ` · no answer for ${Math.round(monitor.answer)} s` : "";
  const busy = monitor.busy > 0 ? ` · in an event for ${desk.busyLabel(monitor.busy)}` : "";
  return `${desk.pingLabel(monitor.ping)} · ${lost}${silent}${busy}`;
}

// NOTE: A MetaTrader terminal of this computer is started with the connector expert on its own UDP port. A
// terminal added by hand waits for the connector that the user starts in a terminal elsewhere.
function metaTraderCard(item) {
  const card = element("article", "provider-card");
  card.dataset.terminal = item.id;
  const active = item.status !== "disconnected";
  const [kind, title] = item.state === "error" ? ["error", "Error"] : TERMINAL_STATUS[item.status];
  const head = element("div", "provider-head");
  head.append(statusDot(kind, title), icon("vm-connect", "provider-glyph"), element("span", "provider-name", item.name),
    pill("MetaTrader 5", "accent"), pill(item.mode, item.mode === "real" ? "warn" : ""),
    pill(title, item.status === "connected" ? "ok" : item.state === "error" ? "error" : ""));
  const facts = element("dl", "provider-facts");
  const options = item.settings;
  providerFact(facts, "Connection", item.address);
  providerFact(facts, "Terminal", options.path ? element("code", "mono", options.path) :
    "added by hand: start the connector expert in the terminal yourself");
  providerFact(facts, "Account", item.funds.login ? `${item.account} · ${item.server}` +
    (item.funds.company ? ` · ${item.funds.company}` : "") : "not connected yet");
  providerFact(facts, "Symbols", item.symbols.length ? `${item.symbols.length} in the market watch, ` +
    `${item.ticks} ticks read` : "none yet");
  const monitor = item.monitor;
  if (options.path && monitor && monitor.process) {
    providerFact(facts, "Process", ...processFacts(monitor));
  }
  if (monitor && item.status !== "disconnected") {
    providerFact(facts, "Ping", pingFact(monitor));
  }
  providerFact(facts, "State", item.note);
  const actions = element("div", "provider-actions");
  actions.append(settingsButton(active ? "Disconnect" : "Connect", () =>
    desk.setTerminalStatus(item.id, active ? "disconnected" : "connected"), active ? "" : "primary"),
    settingsButton("Restart", () => desk.restartTerminal(item.id)),
    settingsButton("Edit…", () => openTerminalDialog(item.id)),
    settingsButton("Remove…", () => confirmRemoveTerminal(item.id)));
  card.append(head, facts, actions);
  return card;
}

function importSettingsTerminals(button, result) {
  button.disabled = true;
  result.classList.remove("error");
  result.textContent = "Looking for MetaTrader terminals…";
  return desk.importTerminals().then((data) => {
    result.textContent = importSummary(data);
  }).catch((error) => {
    result.classList.add("error");
    result.textContent = error.message;
  }).finally(() => {
    button.disabled = false;
  });
}

function buildTerminalSettings(page) {
  const intro = element("p", "settings-description", "A terminal is one live connection to a provider: a MetaTrader 5 " +
    "instance, an exchange account or a broker gateway. Robots and manual orders trade through terminals.");
  const toolbar = element("div", "provider-toolbar");
  const count = element("span", "settings-description");
  const spacer = element("span", "toolbar-spacer");
  const result = element("p", "settings-description settings-status");
  const scan = settingsButton("Import from System", () => importSettingsTerminals(scan, result));
  scan.title = "Find MetaTrader 5 terminals in the search paths of Settings → MetaTrader";
  toolbar.append(count, spacer, settingsButton("Connect All", () => setAllTerminals("connected")), scan,
    settingsButton("Add Terminal…", () => openTerminalDialog(), "primary"));
  const list = element("div", "provider-list");
  const paint = () => {
    const terminals = desk.model.terminals;
    const online = terminals.filter((item) => item.status === "connected").length;
    count.textContent = `${online} of ${terminals.length} connected`;
    list.replaceChildren(...sortByName(terminals).map(terminalCard));
    if (terminals.length === 0) {
      list.append(element("p", "hint", "No terminals yet. Add the first one to see live quotes and to trade."));
    }
  };
  page.append(intro, toolbar, result, list);
  paint();
  settings.watch.push(desk.on("terminals", paint));
}

function buildMetaTraderSettings(page) {
  const body = element("div", "database-settings");
  body.append(element("p", "settings-description", "Loading…"));
  page.append(body);
  api("GET", "/api/settings/metatrader").then((record) => {
    if (body.isConnected) {
      renderMetaTraderSettings(body, record);
    }
  }).catch((error) => {
    body.replaceChildren(alertBox("error", error.message));
  });
}

const METATRADER_SCREENS = [["auto", "Auto"], ["real", "This screen"], ["virtual", "Virtual (Xvfb)"]];

function metaTraderForm(value, onChange) {
  const first = settingsNumber(value.firstPort, 1024, 65535);
  const last = settingsNumber(value.lastPort, 1024, 65535);
  const paths = element("textarea", "settings-paths");
  paths.spellcheck = false;
  paths.setAttribute("aria-label", "Search paths");
  const fit = () => {
    paths.rows = Math.max(4, paths.value.split("\n").length + 1);
  };
  paths.addEventListener("input", fit);
  const symbol = element("input", "settings-path");
  symbol.type = "text";
  symbol.spellcheck = false;
  symbol.placeholder = "EURUSD";
  const timer = settingsNumber(value.timerMs, 0, 60000, 10);
  const wine = element("input", "settings-path");
  wine.type = "text";
  wine.spellcheck = false;
  wine.placeholder = "wine";
  const screen = settingsSelect(METATRADER_SCREENS, value.screen || "auto", () => onChange());
  for (const control of [first, last, paths, symbol, timer, wine]) {
    control.addEventListener("change", onChange);
  }
  const set = (next) => {
    first.value = next.firstPort;
    last.value = next.lastPort;
    paths.value = (next.paths || []).join("\n");
    fit();
    symbol.value = next.symbol;
    timer.value = next.timerMs;
    wine.value = next.wine;
    screen.value = next.screen || "auto";
  };
  set(value);
  const pathsRow = settingsRow("Search Paths", "Folders where Import from System looks for terminal64.exe, one per " +
    "line. ~ is the home folder, * matches any name, $WINEPREFIX and other variables are expanded. A Wine prefix " +
    "is searched in its drive_c.", paths);
  pathsRow.classList.add("settings-row-stacked");
  return {
    ports: [settingsRow("First Port", `The first UDP port given to a new terminal. The web server of ${APP_NAME} ` +
      "uses 8800.", first), settingsRow("Last Port", "The last UDP port of the range. Every terminal takes its own " +
      "port and keeps it.", last)],
    paths: pathsRow,
    connector: [settingsRow("Start Symbol", "The chart the connector expert is started on.", symbol),
      settingsRow("Timer, ms", "How often the connector reads quotes when no tick comes. 0 means on ticks only.",
        timer),
      settingsRow("Wine Program", "Starts terminals of Wine prefixes on Linux. Not used on Windows.", wine),
      settingsRow("MetaEditor Screen", "Where MetaEditor compiles the connector. Auto takes a virtual screen " +
        "(Xvfb) only on a computer without a desktop, such as a server. The terminal always runs on this screen.",
        screen)],
    read() {
      return {
        firstPort: Math.round(Number(first.value) || 0),
        lastPort: Math.round(Number(last.value) || 0),
        paths: paths.value.split("\n").map((line) => line.trim()).filter((line) => line),
        symbol: symbol.value.trim(),
        timerMs: Math.round(Number(timer.value) || 0),
        wine: wine.value.trim(),
        screen: screen.value,
      };
    },
    set,
  };
}

function renderMetaTraderSettings(body, record) {
  const status = element("p", "error settings-status");
  let saved = record.metatrader;
  let queue = Promise.resolve();
  const save = () => {
    queue = queue.then(async () => {
      try {
        const result = await api("PUT", "/api/settings/metatrader", JSON.stringify(form.read()));
        saved = result.metatrader;
        form.set(saved);
        status.textContent = "";
      } catch (error) {
        status.textContent = error.message;
      }
    });
    return queue;
  };
  const form = metaTraderForm(saved, save);
  const result = element("p", "settings-description settings-status");
  const scan = settingsButton("Import from System", () => queue.then(() => importSettingsTerminals(scan, result)));
  const reset = settingsButton("Reset", () => {
    form.set(record.defaults);
    save();
  });
  const intro = element("p", "settings-description", `${APP_NAME} finds MetaTrader 5 terminals of this computer, ` +
    "starts them with its connector expert (metabox\\connector) and reads the quotes of all symbols of the market " +
    "watch over UDP. The connector of a terminal started by hand needs InpServer and InpServerPort of its terminal.");
  const ports = element("section", "settings-section");
  ports.append(settingsCaption("plug", "Ports"), ...form.ports);
  const search = element("section", "settings-section");
  search.append(settingsCaption("search", "Search"), form.paths, settingsRow("Import from System", "Adds the " +
    "terminals found in the search paths to Terminals, stopped. Terminals that are gone are marked.", scan), result);
  const connector = element("section", "settings-section");
  connector.append(settingsCaption("server-process", "Connector"), ...form.connector, settingsRow("Restore Defaults",
    "Puts the ports, the search paths and the connector settings back to the built-in values. Terminals keep the " +
    "ports they have.", reset), status);
  body.replaceChildren(intro, ports, search, connector);
}
