"use strict";

// NOTE: The one place where keys meet commands, as the keybindings of VS Code. A default key (one
// key or a list) comes from `keys` of pkg/defaults/defaults.json (DEFAULTS.keys by the id of the
// command), its `when` from the command in `commands` (pkg/gui/web/app.js). The rules of the user
// are kept in the storage of the browser in the form of keybindings.json: a list of
// { key, command, when }, where the command "-<id>" takes a key away from that command. The rules
// are read from the first to the last and the last one that fits the key and the context wins.
const keybindings = (() => {
  const STORAGE_KEY = "metabox.keybindings";
  const MODIFIERS = ["Ctrl", "Shift", "Alt", "Meta"];
  const CHORD_WAIT = 5000;
  const NOTE_TIME = 3000;
  const CODES = { Backquote: "`", Minus: "-", Equal: "=", BracketLeft: "[", BracketRight: "]", Backslash: "\\",
    Semicolon: ";", Quote: "'", Comma: ",", Period: ".", Slash: "/", Space: "Space", Enter: "Enter",
    NumpadEnter: "NumEnter", Escape: "Escape", Tab: "Tab", Backspace: "Backspace", Delete: "Delete",
    Insert: "Insert", Home: "Home", End: "End", PageUp: "PageUp", PageDown: "PageDown", ArrowUp: "Up",
    ArrowDown: "Down", ArrowLeft: "Left", ArrowRight: "Right", NumpadAdd: "NumAdd", NumpadSubtract: "NumSub",
    NumpadMultiply: "NumMul", NumpadDivide: "NumDiv", NumpadDecimal: "NumDot", Pause: "Pause",
    ContextMenu: "ContextMenu", IntlBackslash: "IntlBackslash" };
  const ALIASES = { control: "Ctrl", ctrl: "Ctrl", shift: "Shift", alt: "Alt", option: "Alt", meta: "Meta",
    cmd: "Meta", command: "Meta", win: "Meta", super: "Meta", esc: "Escape", return: "Enter", del: "Delete",
    ins: "Insert", pgup: "PageUp", pgdn: "PageDown", arrowup: "Up", arrowdown: "Down", arrowleft: "Left",
    arrowright: "Right", spacebar: "Space", backslash: "\\", menu: "ContextMenu" };
  const PUNCTUATION = new Set(["`", "-", "=", "[", "]", "\\", ";", "'", ",", ".", "/"]);
  const NAMES = new Map();
  for (const name of [...Object.values(CODES), ...Array.from({ length: 24 }, (_, index) => `F${index + 1}`),
    ...Array.from({ length: 10 }, (_, index) => `Num${index}`)]) {
    NAMES.set(name.toLowerCase(), name);
  }
  for (const [alias, name] of Object.entries(ALIASES)) {
    NAMES.set(alias, name);
  }
  // NOTE: A browser keeps these keys for itself and never gives them to a page; the window of the
  // program gives them.
  const RESERVED = new Set(["Ctrl+W", "Ctrl+N", "Ctrl+T", "Ctrl+Shift+N", "Ctrl+Shift+T", "Ctrl+Shift+W",
    "Ctrl+Tab", "Ctrl+Shift+Tab", "Ctrl+Shift+Q", "Alt+F4", "F11"]);
  const TEXT_INPUTS = /^(text|search|number|password|email|url|tel|date|time|datetime-local|month|week)$/;
  const contexts = new Map();
  const listeners = new Set();
  let user = null;
  let table = null;
  let pending = "";
  let pendingTimer = 0;
  let note = null;

  function modifier(name) {
    return ALIASES[name.toLowerCase()] || MODIFIERS.find((item) => item.toLowerCase() === name.toLowerCase()) || "";
  }

  function keyName(text) {
    if (text.length === 1) {
      return /[a-z0-9]/i.test(text) ? text.toUpperCase() : PUNCTUATION.has(text) ? text : "";
    }
    const name = NAMES.get(text.toLowerCase()) || "";
    return MODIFIERS.includes(name) ? "" : name;
  }

  function normalizeStroke(text) {
    const parts = text.trim().split("+");
    const key = keyName(parts.pop().trim());
    const used = new Set();
    for (const part of parts) {
      const name = modifier(part.trim());
      if (!MODIFIERS.includes(name)) {
        return "";
      }
      used.add(name);
    }
    return key ? [...MODIFIERS.filter((name) => used.has(name)), key].join("+") : "";
  }

  function normalize(text) {
    const strokes = String(text || "").trim().split(/\s+/).filter(Boolean).map(normalizeStroke);
    return strokes.length === 0 || strokes.length > 2 || strokes.includes("") ? "" : strokes.join(" ");
  }

  function token(text) {
    const lower = text.toLowerCase();
    const name = ALIASES[lower] || NAMES.get(lower) || MODIFIERS.find((item) => item.toLowerCase() === lower);
    return (name || text).toLowerCase();
  }

  function keyOf(event) {
    const code = event.code || "";
    if (/^Key[A-Z]$/.test(code)) {
      return code.slice(3);
    } else if (/^Digit[0-9]$/.test(code)) {
      return code.slice(5);
    } else if (/^Numpad[0-9]$/.test(code)) {
      return `Num${code.slice(6)}`;
    } else if (/^F([1-9]|1[0-9]|2[0-4])$/.test(code)) {
      return code;
    } else if (CODES[code]) {
      return CODES[code];
    }
    return keyName(event.key || "");
  }

  function modifiersOf(event) {
    return MODIFIERS.filter((name, index) => [event.ctrlKey, event.shiftKey, event.altKey, event.metaKey][index]);
  }

  function strokeOf(event) {
    const key = keyOf(event);
    return key ? [...modifiersOf(event), key].join("+") : "";
  }

  function platformName(name) {
    if (name !== "Meta") {
      return name;
    }
    return /win/i.test(navigator.platform || "") ? "Win" : /mac/i.test(navigator.platform || "") ? "Cmd" : "Super";
  }

  function format(key) {
    return key ? key.split(" ").map((stroke) => stroke.split("+").map(platformName).join("+")).join(" ") : "";
  }

  function caps(key, className) {
    const box = element("span", `keycaps${className ? ` ${className}` : ""}`);
    key.split(" ").forEach((stroke, index) => {
      if (index > 0) {
        box.append(element("span", "keycaps-gap"));
      }
      stroke.split("+").forEach((part, at) => {
        if (at > 0) {
          box.append(element("span", "keycaps-plus", "+"));
        }
        box.append(element("kbd", "", platformName(part)));
      });
    });
    return box;
  }

  function editable(target) {
    if (!target || target.nodeType !== 1) {
      return false;
    } else if (target.isContentEditable || target.tagName === "TEXTAREA" || target.tagName === "SELECT") {
      return true;
    }
    return target.tagName === "INPUT" && TEXT_INPUTS.test(target.type || "text");
  }

  function context(name, test) {
    contexts.set(name, test);
  }

  function matches(when, event) {
    if (!when) {
      return true;
    }
    return when.split("||").some((part) => part.split("&&").every((term) => {
      const text = term.trim();
      const negate = text.startsWith("!");
      const test = contexts.get(negate ? text.slice(1).trim() : text);
      const value = !!(test && event && test(event));
      return negate ? !value : value;
    }));
  }

  function load() {
    let list = [];
    try {
      list = JSON.parse(localStorage.getItem(STORAGE_KEY) || "[]");
    } catch (error) {
      list = [];
    }
    if (!Array.isArray(list)) {
      return [];
    }
    const result = [];
    for (const item of list) {
      if (!item || typeof item.command !== "string" || item.command === "" || item.command === "-") {
        continue;
      }
      const key = normalize(item.key);
      if (key || item.command.startsWith("-") && !item.key) {
        result.push(rule(key, item.command, item.when));
      }
    }
    return result;
  }

  function save() {
    try {
      if (user.length === 0) {
        localStorage.removeItem(STORAGE_KEY);
      } else {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(user, null, 1));
      }
    } catch (error) {
      return;
    }
  }

  function rule(key, id, when) {
    const result = { key, command: id };
    if (when) {
      result.when = String(when);
    }
    return result;
  }

  function userRules() {
    if (!user) {
      user = load();
    }
    return user;
  }

  function defaults() {
    const result = [];
    for (const item of commands) {
      for (const text of [].concat(DEFAULTS.keys[item.id] || [])) {
        const key = normalize(text);
        if (key) {
          result.push({ key, command: item.id, when: item.when || "", source: "default" });
        }
      }
    }
    return result;
  }

  function build() {
    const result = defaults();
    for (const item of userRules()) {
      if (item.command.startsWith("-")) {
        const id = item.command.slice(1);
        for (let index = result.length - 1; index >= 0; index--) {
          const entry = result[index];
          if (entry.command === id && (!item.key || entry.key === item.key) &&
            (item.when === undefined || entry.when === item.when)) {
            result.splice(index, 1);
          }
        }
      } else {
        result.push({ key: item.key, command: item.command, when: item.when || "", source: "user" });
      }
    }
    return result;
  }

  function rules() {
    if (!table) {
      table = build();
    }
    return table;
  }

  function known(id) {
    return !!command(id);
  }

  function keysOf(id) {
    return rules().filter((entry) => entry.command === id).map((entry) => entry.key);
  }

  function primary(id) {
    const list = rules().filter((entry) => entry.command === id);
    return [...list].reverse().find((entry) => entry.source === "user") || list[0] || null;
  }

  function label(id) {
    const entry = primary(id);
    return entry ? format(entry.key) : "";
  }

  function title(text, id) {
    const keys = label(id);
    return keys ? `${text} (${keys})` : text;
  }

  function changed(id) {
    return userRules().some((item) => item.command === id || item.command === `-${id}`);
  }

  function removed(id) {
    return userRules().some((item) => item.command === `-${id}`);
  }

  function overlaps(left, right) {
    return left === right || left.startsWith(`${right} `) || right.startsWith(`${left} `);
  }

  function conflicts(entry, skip) {
    if (!entry.key) {
      return [];
    }
    return rules().filter((other) => other !== entry && other !== skip && other.command !== entry.command &&
      known(other.command) && overlaps(other.key, entry.key) &&
      (!other.when || !entry.when || other.when === entry.when));
  }

  function reserved(key) {
    return key.split(" ").some((stroke) => RESERVED.has(stroke));
  }

  function same(item, entry) {
    return item.command === entry.command && item.key === entry.key && (item.when || "") === (entry.when || "");
  }

  function lastIndex(list, test) {
    for (let index = list.length - 1; index >= 0; index--) {
      if (test(list[index])) {
        return index;
      }
    }
    return -1;
  }

  // NOTE: A key taken away from a command and given back to it again is no change: both rules go.
  function tidy() {
    for (let found = true; found;) {
      found = false;
      for (let index = user.length - 1; index >= 0 && !found; index--) {
        const item = user[index];
        const removal = item.command.startsWith("-") ? -1 : user.findIndex((other, at) => at < index &&
          other.command === `-${item.command}` && other.key === item.key && (other.when || "") === (item.when || ""));
        const twin = item.command.startsWith("-") ? -1 : user.findIndex((other, at) => at < index && same(other, item));
        if (removal >= 0) {
          user.splice(index, 1);
          user.splice(removal, 1);
          found = true;
        } else if (twin >= 0) {
          user.splice(index, 1);
          found = true;
        }
      }
    }
  }

  function commit() {
    tidy();
    table = null;
    save();
    refreshLabels();
    for (const listener of [...listeners]) {
      listener();
    }
  }

  function defaultWhen(id) {
    const item = command(id);
    return item && item.when || "";
  }

  function change(entry, key) {
    userRules();
    if (!key || entry.key === key) {
      return;
    } else if (!entry.key) {
      add(entry.command, key);
      return;
    }
    if (entry.source === "user") {
      const index = lastIndex(user, (item) => same(item, entry));
      if (index >= 0) {
        user[index] = rule(key, entry.command, entry.when);
      }
    } else {
      if (entry.key) {
        user.push(rule(entry.key, `-${entry.command}`, entry.when));
      }
      user.push(rule(key, entry.command, entry.when || defaultWhen(entry.command)));
    }
    commit();
  }

  function add(id, key) {
    userRules();
    if (key && !keysOf(id).includes(key)) {
      user.push(rule(key, id, defaultWhen(id)));
      commit();
    }
  }

  function remove(entry) {
    userRules();
    if (!entry.key) {
      return;
    }
    if (entry.source === "user") {
      const index = lastIndex(user, (item) => same(item, entry));
      if (index >= 0) {
        user.splice(index, 1);
      }
    } else {
      user.push(rule(entry.key, `-${entry.command}`, entry.when));
    }
    commit();
  }

  function reset(id) {
    user = userRules().filter((item) => item.command !== id && item.command !== `-${id}`);
    commit();
  }

  function resetAll() {
    const old = userRules();
    user = [];
    commit();
    return old;
  }

  function restore(list) {
    user = list.map((item) => Object.assign({}, item));
    commit();
  }

  function refresh() {
    table = null;
    refreshLabels();
  }

  function on(listener) {
    listeners.add(listener);
    return () => listeners.delete(listener);
  }

  function keyLabel(id, className, tag) {
    const result = element(tag || "span", className || "", label(id));
    result.dataset.keys = id;
    return result;
  }

  function tipText(text, id, more) {
    return more ? `${title(text, id)}. ${more}` : title(text, id);
  }

  function tip(target, text, id, more) {
    target.dataset.keysTip = text;
    target.dataset.keysFor = id;
    if (more) {
      target.dataset.keysMore = more;
    }
    target.title = tipText(text, id, more);
    target.setAttribute("aria-label", target.title);
    return target;
  }

  function refreshLabels() {
    for (const item of document.querySelectorAll("[data-keys]")) {
      item.textContent = label(item.dataset.keys);
    }
    for (const item of document.querySelectorAll("[data-keys-tip]")) {
      item.title = tipText(item.dataset.keysTip, item.dataset.keysFor, item.dataset.keysMore);
      item.setAttribute("aria-label", item.title);
    }
  }

  function status(text) {
    const box = document.getElementById("status");
    if (!box) {
      return;
    }
    if (!note || box.textContent !== note.text) {
      note = { previous: box.textContent, title: box.title, error: box.classList.contains("error"), text };
    }
    note.text = text;
    box.textContent = text;
    box.title = text;
    box.classList.remove("error");
  }

  function clearStatus(later) {
    const current = note;
    const finish = () => {
      const box = document.getElementById("status");
      if (box && current && note === current && box.textContent === current.text) {
        box.textContent = current.previous;
        box.title = current.title;
        box.classList.toggle("error", current.error);
        note = null;
      }
    };
    if (later) {
      setTimeout(finish, NOTE_TIME);
    } else {
      finish();
    }
  }

  function stopChord() {
    clearTimeout(pendingTimer);
    pending = "";
  }

  function find(key, event) {
    const list = rules();
    for (let index = list.length - 1; index >= 0; index--) {
      const entry = list[index];
      if (entry.key === key && known(entry.command) && matches(entry.when, event)) {
        return entry;
      }
    }
    return null;
  }

  function typing(event, stroke) {
    return editable(event.target) && !event.ctrlKey && !event.altKey && !event.metaKey &&
      !/^F\d+$/.test(stroke.split("+").pop());
  }

  function dispatch(event) {
    const stroke = strokeOf(event);
    if (!stroke) {
      return false;
    }
    if (pending) {
      const first = pending;
      const entry = find(`${first} ${stroke}`, event);
      stopChord();
      event.preventDefault();
      if (entry) {
        clearStatus(false);
        runCommand(entry.command);
      } else {
        status(`The key combination (${format(first)}, ${format(stroke)}) is not a command.`);
        clearStatus(true);
      }
      return true;
    }
    if (typing(event, stroke)) {
      return false;
    }
    if (rules().some((entry) => entry.key.startsWith(`${stroke} `) && known(entry.command) &&
      matches(entry.when, event))) {
      event.preventDefault();
      pending = stroke;
      status(`(${format(stroke)}) was pressed. Waiting for the second key of the chord…`);
      pendingTimer = setTimeout(() => {
        stopChord();
        clearStatus(false);
      }, CHORD_WAIT);
      return true;
    }
    const entry = find(stroke, event);
    if (!entry) {
      return false;
    }
    event.preventDefault();
    runCommand(entry.command);
    return true;
  }

  context("inputFocus", (event) => editable(event.target));
  window.addEventListener("storage", (event) => {
    if (event.key === STORAGE_KEY) {
      user = null;
      table = null;
      refreshLabels();
      for (const listener of [...listeners]) {
        listener();
      }
    }
  });

  return { strokeOf, modifiersOf, normalize, format, caps, token, editable, context, matches, rules, keysOf,
    primary, label, title, changed, removed, conflicts, reserved, change, add, remove, reset, resetAll, restore,
    refresh, on, keyLabel, tip, dispatch, user: () => userRules().map((item) => Object.assign({}, item)) };
})();
