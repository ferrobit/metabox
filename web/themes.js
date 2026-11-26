"use strict";

// Color themes: the stock list, VS Code color themes shipped in web/themes and themes added by the user.
// A VS Code theme is a JSON file with "name", "type" and "colors"; its colors are mapped to the tokens of
// workbench.css. Syntax colors ("tokenColors") are not used: there is no code editor here.

const themes = (() => {
  const USER_KEY = "metabox.themes.user";
  const BUNDLED_KEY = "metabox.themes.bundled";
  const PREFIX = "vscode:";
  const BUNDLED_FILES = ["arc-plus.json", "arc-plus-light.json"];
  const MAX_FILE_SIZE = 2 * 1024 * 1024;
  const STOCK = [
    ["Dark Modern", "themeModernDark"],
    ["Light Modern", "themeModernLight"],
    ["Abyss", "themeAbyss"],
    ["Dracula", "themeDracula"],
    ["Nord", "themeNord"],
    ["Monokai", "themeMonokai"],
    ["Catppuccin Mocha", "themeCatppuccinMocha"],
    ["GitHub Dark", "themeGithubDark"],
    ["GitHub Light", "themeGithubLight"],
    ["Solarized Light", "themeSolarizedLight"],
  ].filter(([, key]) => dockview[key]);
  const BASE = {
    dark: { content: [31, 31, 31, 1], bar: [24, 24, 24, 1], text: [204, 204, 204, 1], accent: [0, 120, 212, 1],
      extreme: [255, 255, 255, 1], className: "dockview-theme-mb-dark" },
    light: { content: [255, 255, 255, 1], bar: [248, 248, 248, 1], text: [59, 59, 59, 1], accent: [0, 95, 184, 1],
      extreme: [0, 0, 0, 1], className: "dockview-theme-mb-light" },
  };
  const BLACK = [0, 0, 0, 1];
  const WHITE = [255, 255, 255, 1];
  const listeners = new Set();
  const compiled = new WeakMap();
  const records = { bundled: [], user: [] };
  let style = null;

  function parseColor(value) {
    const match = typeof value === "string" && /^#([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$/i.exec(value.trim());
    if (!match) {
      return null;
    }
    const digits = match[1].length <= 4 ? match[1].replace(/./g, "$&$&") : match[1];
    const channel = (index) => parseInt(digits.slice(index * 2, index * 2 + 2), 16);
    return [channel(0), channel(1), channel(2), digits.length === 8 ? channel(3) / 255 : 1];
  }

  function cssColor(color) {
    const [red, green, blue] = color.slice(0, 3).map((value) => Math.round(value));
    return color[3] >= 1 ? `#${[red, green, blue].map((value) => value.toString(16).padStart(2, "0")).join("")}` :
      `rgba(${red}, ${green}, ${blue}, ${Math.round(color[3] * 100) / 100})`;
  }

  // NOTE: weight is the share of the first color; the result is opaque.
  function mix(first, second, weight) {
    return [0, 1, 2].map((index) => first[index] * weight + second[index] * (1 - weight)).concat(1);
  }

  function over(top, bottom) {
    return top[3] >= 1 ? top : mix(top, bottom, top[3]);
  }

  function fade(color, alpha) {
    return [color[0], color[1], color[2], alpha];
  }

  function luminance(color) {
    const [red, green, blue] = color.slice(0, 3).map((value) => {
      const part = value / 255;
      return part <= 0.03928 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  }

  function contrast(first, second) {
    const [low, high] = [luminance(first), luminance(second)].sort((left, right) => left - right);
    return (high + 0.05) / (low + 0.05);
  }

  function saturation(color) {
    const high = Math.max(color[0], color[1], color[2]);
    return high === 0 ? 0 : (high - Math.min(color[0], color[1], color[2])) / high;
  }

  function distance(first, second) {
    return Math.max(...[0, 1, 2].map((index) => Math.abs(first[index] - second[index])));
  }

  function readable(color) {
    return luminance(color) > 0.4 ? [24, 24, 24, 1] : WHITE;
  }

  // NOTE: VS Code reads theme files as JSON with comments and trailing commas.
  function stripJson(text) {
    let result = "";
    let index = 0;
    while (index < text.length) {
      const char = text[index];
      const next = text[index + 1];
      if (char === "\"") {
        const start = index;
        for (index++; index < text.length && text[index] !== "\""; index++) {
          index += text[index] === "\\" ? 1 : 0;
        }
        index++;
        result += text.slice(start, index);
      } else if (char === "/" && next === "/") {
        index = text.indexOf("\n", index) < 0 ? text.length : text.indexOf("\n", index);
      } else if (char === "/" && next === "*") {
        index = text.indexOf("*/", index + 2) < 0 ? text.length : text.indexOf("*/", index + 2) + 2;
      } else {
        result += char;
        index++;
      }
    }
    return result.replace(/,(\s*[}\]])/g, "$1");
  }

  function parse(text, file) {
    let source;
    try {
      source = JSON.parse(text);
    } catch (error) {
      try {
        source = JSON.parse(stripJson(text));
      } catch (inner) {
        throw new Error(`${file}: this is not a JSON file (${inner.message}).`);
      }
    }
    if (!source || typeof source !== "object" || !source.colors || typeof source.colors !== "object") {
      throw new Error(`${file}: there is no "colors" section, so this is not a VS Code color theme.`);
    }
    const colors = {};
    for (const [name, value] of Object.entries(source.colors)) {
      if (parseColor(value)) {
        colors[name] = value.trim();
      }
    }
    if (Object.keys(colors).length === 0) {
      throw new Error(`${file}: the "colors" section has no colors.`);
    }
    const title = typeof source.name === "string" && source.name.trim() ? source.name.trim() :
      file.replace(/\.[a-z]+$/i, "").replace(/[-_]+/g, " ");
    const background = parseColor(colors["editor.background"]);
    const type = /light/i.test(String(source.type || "")) ? "light" : source.type ? "dark" :
      background && luminance(background) > 0.4 ? "light" : "dark";
    return { id: title.toLowerCase().replace(/\+/g, "plus").replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "") ||
      "theme",
      name: title.slice(0, 60), type, file, colors };
  }

  function compile(record) {
    const dark = record.type !== "light";
    const base = BASE[dark ? "dark" : "light"];
    const get = (...names) => {
      for (const name of names) {
        const color = parseColor(record.colors[name]);
        if (color) {
          return color;
        }
      }
      return null;
    };
    const editor = get("editor.background");
    const content = editor ? over(editor, base.content) : base.content;
    const solid = (color) => color && over(color, content);
    const bar = solid(get("editorGroupHeader.tabsBackground", "tab.inactiveBackground", "sideBar.background",
      "titleBar.activeBackground")) || (editor ? mix(BLACK, content, dark ? 0.2 : 0.03) : base.bar);
    const side = solid(get("sideBar.background")) || bar;
    const chrome = solid(get("titleBar.activeBackground", "activityBar.background")) || bar;
    const panel = solid(get("panel.background")) || bar;
    const plain = get("foreground", "sideBar.foreground");
    const editorText = get("editor.foreground");
    const text = solid(plain) || (editorText ? mix(over(editorText, content), content, 0.86) : base.text);
    const strong = !plain && editorText ? over(editorText, content) : mix(base.extreme, text, 0.5);
    const seen = (color, gap) => color && distance(color, side) >= gap && distance(color, content) >= gap;
    const border = solid(get("editorGroup.border", "panel.border", "sideBar.border", "tab.border",
      "contrastBorder")) || mix(text, side, 0.14);
    const strongBorder = ["input.border", "dropdown.border", "widget.border", "contrastBorder"]
      .map((name) => solid(get(name))).find((color) => seen(color, 14)) || mix(text, side, 0.24);
    const accent = [get("focusBorder"), get("textLink.foreground"), get("button.background"),
      get("activityBar.activeBorder"), get("tab.activeBorderTop"), get("tab.activeBorder"),
      get("progressBar.background"), get("statusBar.background"), get("activityBarBadge.background")]
      .find((color) => color && color[3] > 0.6 && saturation(color) >= 0.3) || base.accent;
    const widget = solid(get("editorWidget.background"));
    const dialog = solid(get("quickInput.background")) || widget || solid(get("menu.background")) ||
      (dark ? content : mix(WHITE, content, 0.6));
    const input = solid(get("input.background", "dropdown.background", "settings.textInputBackground")) ||
      (dark ? mix(WHITE, content, 0.06) : mix(WHITE, content, 0.7));
    const card = widget || side;
    const button = [get("button.secondaryBackground"), get("button.background")].map(solid).find((color) =>
      color && saturation(color) < 0.3 && seen(color, 14) && distance(color, dialog) >= 14) ||
      mix(text, dialog, 0.14);
    const selected = [get("list.activeSelectionBackground"), get("list.focusBackground"),
      get("editor.selectionBackground"), get("list.inactiveSelectionBackground")].map(solid)
      .find((color) => seen(color, 8)) || fade(accent, 0.3);
    const hover = get("list.hoverBackground", "toolbar.hoverBackground");
    const link = get("textLink.foreground") || (contrast(accent, side) >= 4.5 ? accent :
      mix(base.extreme, accent, 0.35));
    const muted = solid(get("descriptionForeground")) || mix(text, side, 0.58);
    const menu = solid(get("menu.background", "dropdown.background")) || widget || dialog;
    const menuSelected = solid(get("menu.selectionBackground")) || accent;
    const popupBorder = solid(get("menu.border", "widget.border", "editorHoverWidget.border",
      "editorWidget.border")) || strongBorder;
    const status = solid(get("statusBar.background")) || chrome;
    const statusText = solid(get("statusBar.foreground")) || text;
    const colored = saturation(status) >= 0.3;
    const tabText = solid(get("tab.inactiveForeground")) || muted;
    const sash = [get("sash.hoverBorder"), get("focusBorder")].find((color) => color && saturation(color) >= 0.3) ||
      accent;
    const tones = { up: get("charts.green", "terminal.ansiGreen"), down: get("charts.red", "terminal.ansiRed"),
      bid: get("charts.blue", "terminal.ansiBlue"), ask: get("charts.orange", "terminal.ansiYellow") };
    const vars = {
      "--dv-group-view-background-color": content,
      "--dv-tabs-and-actions-container-background-color": bar,
      "--dv-activegroup-visiblepanel-tab-background-color": solid(get("tab.activeBackground")) || content,
      "--dv-inactivegroup-visiblepanel-tab-background-color": solid(get("tab.activeBackground")) || content,
      "--dv-activegroup-hiddenpanel-tab-background-color": solid(get("tab.inactiveBackground")) || bar,
      "--dv-inactivegroup-hiddenpanel-tab-background-color": solid(get("tab.inactiveBackground")) || bar,
      "--dv-tab-divider-color": solid(get("tab.border")) || border,
      "--dv-activegroup-visiblepanel-tab-color": solid(get("tab.activeForeground")) || strong,
      "--dv-inactivegroup-visiblepanel-tab-color": text,
      "--dv-activegroup-hiddenpanel-tab-color": tabText,
      "--dv-inactivegroup-hiddenpanel-tab-color": tabText,
      "--dv-separator-border": border,
      "--dv-paneview-header-border-color": border,
      "--dv-active-sash-color": sash,
      "--dv-paneview-active-outline-color": accent,
      "--dv-drag-over-background-color": fade(accent, 0.18),
      "--dv-drag-over-border-color": accent,
      "--dv-edge-dock-indicator-color": fade(accent, 0.9),
      "--dv-floating-titlebar-background-color": bar,
      "--text": text,
      "--text-strong": strong,
      "--text-secondary": mix(text, side, 0.78),
      "--muted": muted,
      "--border": border,
      "--border-strong": strongBorder,
      "--hover": hover || fade(text, 0.06),
      "--selected": selected,
      "--link": link,
      "--mb-accent": accent,
      "--mb-accent-text": readable(accent),
      "--mb-chrome": chrome,
      "--mb-sidebar": side,
      "--mb-panel": panel,
      "--mb-input": input,
      "--mb-card": card,
      "--mb-icon": solid(get("icon.foreground", "activityBar.inactiveForeground")) || mix(text, side, 0.62),
      "--dialog-background": dialog,
      "--dialog-border": popupBorder,
      "--dialog-footer": mix(BLACK, dialog, dark ? 0.16 : 0.04),
      "--button-background": button,
      "--button-hover": solid(get("button.secondaryHoverBackground")) || mix(text, button, 0.1),
      "--mb-popup-border": popupBorder,
      "--mb-menu": menu,
      "--mb-menu-selected": menuSelected,
      "--mb-menu-selected-text": solid(get("menu.selectionForeground")) || readable(menuSelected),
      "--mb-menu-separator": solid(get("menu.separatorBackground")) || strongBorder,
      "--status-background": status,
      "--status-text": statusText,
      "--tab-active-border": solid(get("tab.activeBorderTop", "tab.activeBorder")) || accent,
      "--grid": fade(text, dark ? 0.07 : 0.08),
    };
    if (colored) {
      Object.assign(vars, { "--status-muted": mix(statusText, status, 0.82), "--status-up": statusText,
        "--status-down": statusText, "--status-hover": fade(statusText, 0.14),
        "--status-remote-background": distance(status, accent) < 40 ? fade(statusText, 0.16) : accent,
        "--status-remote-text": distance(status, accent) < 40 ? statusText : readable(accent) });
    }
    const thumb = get("scrollbarSlider.background");
    if (thumb) {
      vars["--scrollbar-thumb"] = thumb;
      vars["--scrollbar-thumb-hover"] = get("scrollbarSlider.hoverBackground") ||
        fade(thumb, Math.min(1, thumb[3] + 0.3));
      vars["--dv-scrollbar-background-color"] = thumb;
    }
    const error = get("errorForeground", "editorError.foreground");
    if (error && contrast(over(error, side), side) >= 3) {
      vars["--error-color"] = error;
    }
    const warning = get("editorWarning.foreground", "list.warningForeground");
    if (warning && contrast(over(warning, side), side) >= 3) {
      vars["--warning-color"] = warning;
    }
    for (const [name, color] of Object.entries(tones)) {
      if (color && contrast(over(color, content), content) >= 2.5) {
        vars[`--${name}`] = color;
        if (name === "up" || name === "down") {
          vars[`--${name}-soft`] = fade(color, 0.16);
        }
      }
    }
    const css = {};
    for (const [name, color] of Object.entries(vars)) {
      css[name] = cssColor(color);
    }
    return { vars: css, preview: { content: cssColor(content), bar: cssColor(bar), side: cssColor(side),
      chrome: cssColor(chrome), accent: cssColor(accent), text: cssColor(text), status: cssColor(status),
      border: cssColor(border) } };
  }

  function entryOf(record, origin) {
    if (compiled.has(record)) {
      return compiled.get(record);
    }
    const entry = makeEntry(record, origin);
    compiled.set(record, entry);
    return entry;
  }

  function makeEntry(record, origin) {
    const compiled = compile(record);
    const scheme = record.type === "light" ? "light" : "dark";
    return { key: `${PREFIX}${origin}/${record.id}`, label: record.name, origin, scheme, file: record.file,
      colors: Object.keys(record.colors).length, vars: compiled.vars, preview: compiled.preview,
      dock: { name: `${origin}-${record.id}`, className: BASE[scheme].className, colorScheme: scheme,
        ...MODERN_THEME } };
  }

  function list() {
    return STOCK.map(([label, key]) => ({ key, label, origin: "builtin", scheme: dockview[key].colorScheme || "dark",
      dock: dockview[key] })).concat(records.bundled.map((record) => entryOf(record, "bundled")),
    records.user.map((record) => entryOf(record, "user")));
  }

  function find(key) {
    return list().find((entry) => entry.key === key) || null;
  }

  // NOTE: Stock themes keep their colors in CSS classes: the preview reads them from a probe element.
  function preview(entry) {
    if (entry.preview) {
      return entry.preview;
    }
    const probe = document.createElement("div");
    probe.className = entry.dock.className;
    probe.hidden = true;
    document.body.append(probe);
    if (style) {
      style.disabled = true;
    }
    const computed = getComputedStyle(probe);
    const read = (name, fallback) => computed.getPropertyValue(name).trim() || fallback;
    const dark = entry.scheme !== "light";
    const content = read("--dv-group-view-background-color", dark ? "#1f1f1f" : "#ffffff");
    const bar = read("--dv-tabs-and-actions-container-background-color", content);
    const accent = read("--dv-active-sash-color", "");
    const result = { content, bar, side: bar, chrome: bar, status: bar,
      accent: accent && accent !== "transparent" ? accent : read("--dv-paneview-active-outline-color",
        dark ? "#4daafc" : "#005fb8"),
      text: read("--dv-activegroup-visiblepanel-tab-color", dark ? "#cccccc" : "#3b3b3b"),
      border: read("--dv-separator-border", "transparent") };
    probe.remove();
    if (style) {
      style.disabled = false;
    }
    return result;
  }

  function paint(entry) {
    if (!style) {
      style = document.createElement("style");
      style.id = "theme-custom";
      document.head.append(style);
    }
    const body = entry && entry.vars ? Object.entries(entry.vars).map(([name, value]) => `${name}:${value}`).join(";") :
      "";
    style.textContent = body ? "body.theme-custom,body.theme-custom .dockview-theme-mb-dark," +
      `body.theme-custom .dockview-theme-mb-light{${body}}` : "";
  }

  function bodyClass(entry) {
    return `${entry.dock.className} scheme-${entry.scheme}${entry.vars ? " theme-custom" : ""}`;
  }

  function load(key) {
    try {
      const stored = JSON.parse(storageGet(key) || "[]");
      return Array.isArray(stored) ? stored.filter((record) => record && record.id && record.name &&
        record.colors && typeof record.colors === "object") : [];
    } catch (error) {
      return [];
    }
  }

  function emit() {
    listeners.forEach((listener) => listener());
  }

  function on(listener) {
    listeners.add(listener);
    return () => listeners.delete(listener);
  }

  function add(text, file) {
    const record = parse(text, file || "theme.json");
    const existing = records.user.findIndex((item) => item.id === record.id);
    if (existing >= 0) {
      records.user[existing] = record;
    } else {
      records.user.push(record);
    }
    storageSet(USER_KEY, JSON.stringify(records.user));
    emit();
    return { key: `${PREFIX}user/${record.id}`, label: record.name, replaced: existing >= 0 };
  }

  async function addFile(file) {
    if (file.size > MAX_FILE_SIZE) {
      throw new Error(`${file.name}: the file is too large for a color theme (more than 2 MB).`);
    }
    return add(await file.text(), file.name);
  }

  function remove(key) {
    const index = records.user.findIndex((record) => `${PREFIX}user/${record.id}` === key);
    if (index < 0) {
      return null;
    }
    const [record] = records.user.splice(index, 1);
    storageSet(USER_KEY, JSON.stringify(records.user));
    emit();
    return { label: record.name, restore: () => {
      records.user.splice(Math.min(index, records.user.length), 0, record);
      storageSet(USER_KEY, JSON.stringify(records.user));
      emit();
      return `${PREFIX}user/${record.id}`;
    } };
  }

  // NOTE: The themes of the last start are used at once; the files are read again in the background.
  function start() {
    records.user = load(USER_KEY);
    records.bundled = load(BUNDLED_KEY);
    Promise.all(BUNDLED_FILES.map((file) => fetch(`themes/${file}`).then((response) => {
      if (!response.ok) {
        throw new Error(`${file}: ${response.statusText}`);
      }
      return response.text();
    }).then((text) => parse(text, file)))).then((loaded) => {
      const text = JSON.stringify(loaded);
      if (text !== JSON.stringify(records.bundled)) {
        records.bundled = loaded;
        storageSet(BUNDLED_KEY, text);
        emit();
      }
    }, (error) => log(`Color themes: ${error.message}`, "error"));
  }

  return { start, list, find, preview, paint, bodyClass, add, addFile, remove, on, parse, compile };
})();
