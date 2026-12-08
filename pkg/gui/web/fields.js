"use strict";

// NOTE: Fields remember what is typed in them. A text field of any window (a dialog, Settings, a view, a scheme,
// a popover) keeps its last values, as many as Settings → Interface → Field History says: a click in the field
// lists them, typing narrows the list to the values that hold the typed text, arrows pick one, Enter, Tab or a
// click takes it, Alt+Down opens the list from the keys, Escape closes it, Shift+Delete or the cross of a row
// forgets a value. A field with a list of its own (`datalist`) shows that list under its history. A value is kept
// when it is committed: the field fires `change`, Enter or Tab is pressed, the focus leaves a changed field.
// A dialog also opens with the values its controls had when it was closed: dialogs.js calls `restore` when it
// opens and the dialog calls `keep` when it closes. A control whose value the dialog sets from what it is opened
// for (a terminal, a symbol, a name that must be new) keeps that value: a value is put back only when the dialog
// built the same value as the last time. The dialog or the control marked `data-remember="off"` is left as built
// (Settings, a dialog that edits a terminal, a provider, a robot or a block). `data-history` names the history of
// a field, `data-history-scope` the history of the fields inside an element; `data-history="off"` has none.
const FIELD_HISTORY_KEY = "metabox.field.history";
const DIALOG_MEMORY_KEY = "metabox.dialog.memory";
const FIELD_HISTORY_MOST = 20;
const FIELD_VALUE_MOST = 500;
const DIALOG_VALUE_MOST = 4000;
const DIALOG_CONTROLS_MOST = 500;
const SUGGEST_GAP = 2;
const SUGGEST_MARGIN = 4;
const SUGGEST_WIDTH = 480;
const HISTORY_TYPES = /^(text|search|number|url|email|tel)$/;
const MEMORY_TYPES = /^(text|number|url|email|tel|date|time|datetime-local|month|week|range|color|checkbox|radio)$/;
const FIELD_SKIP = ".palette, .picker-popover, .theme-window, .suggest, [data-history=off]";

const fields = (() => {
  const sessions = new WeakMap();
  const opened = new Set();
  const hooked = new WeakSet();
  const watched = new WeakSet();
  const started = new WeakMap();
  const suggest = { input: null, box: null, items: [], active: -1, filtered: false, list: null };
  const lists = { input: null, observer: null, typed: false };
  let quiet = false;

  function limit() {
    const value = Math.round(Number(interfaceOptions.fieldHistory));
    return Number.isFinite(value) ? Math.max(0, Math.min(FIELD_HISTORY_MOST, value)) : 0;
  }

  function load(key) {
    try {
      const value = JSON.parse(storageGet(key) || "{}");
      return value && typeof value === "object" && !Array.isArray(value) ? value : {};
    } catch (error) {
      return {};
    }
  }

  function save(key, value) {
    storageSet(key, Object.keys(value).length !== 0 ? JSON.stringify(value) : null);
  }

  function text(node) {
    return node ? node.textContent.replace(/\s+/g, " ").trim() : "";
  }

  function fire(node, ...types) {
    quiet = true;
    try {
      for (const type of types) {
        node.dispatchEvent(new Event(type, { bubbles: true }));
      }
    } finally {
      quiet = false;
    }
  }

  function dialogKey(dialog) {
    const title = dialog.querySelector(":scope > form > h2 .dialog-title-text") ||
      dialog.querySelector(":scope > form > h2");
    return dialog.id || dialog.dataset.memory || text(title);
  }

  // NOTE: The name of a control is what the user reads at it: its label, the label of its row of Settings, its
  // placeholder. A control of a static dialog is known by its id.
  function label(control) {
    if (control.id) {
      return control.id;
    }
    const own = control.getAttribute("aria-label");
    if (own) {
      return own;
    }
    const box = control.closest("label");
    const caption = box ? text(box.querySelector(".field-label")) || text(box) : "";
    if (caption) {
      return caption;
    }
    const row = control.closest(".settings-row");
    return text(row && row.querySelector(".settings-label")) || control.placeholder || control.title ||
      control.name || "";
  }

  // NOTE: Where a control stands: its dialog, the page of Settings, its group or popover. An element with
  // `data-history-scope` replaces all of them: the fields of the inputs of a robot share one history in every
  // dialog that shows them.
  function scope(control, dialog) {
    const owner = control.closest("[data-history-scope]");
    if (owner) {
      return [owner.dataset.historyScope];
    }
    const box = control.closest("dialog");
    const page = control.closest(".settings-page");
    const part = control.closest(".group");
    const pop = control.closest(".popover");
    return [dialog && box ? dialogKey(box) : "", text(page && page.querySelector(".settings-title")),
      text(part && part.querySelector(".group-title")), pop ? pop.getAttribute("aria-label") : ""].filter(Boolean);
  }

  function historyKey(control) {
    if (control.dataset.history) {
      return control.dataset.history;
    }
    const name = label(control);
    return name ? [...scope(control, true), name].join(" / ") : "";
  }

  function historyField(node) {
    return !!node && node.tagName === "INPUT" && HISTORY_TYPES.test(node.type) && !node.readOnly &&
      !node.disabled && !node.closest(FIELD_SKIP);
  }

  function history(key) {
    const list = key ? load(FIELD_HISTORY_KEY)[key] : null;
    return Array.isArray(list) ? list.filter((item) => typeof item === "string").slice(0, limit()) : [];
  }

  function note(control) {
    const value = String(control.value).trim();
    const key = historyKey(control);
    started.set(control, control.value);
    if (!value || value.length > FIELD_VALUE_MOST || !key || limit() === 0 ||
      (control.validity && !control.validity.valid)) {
      return;
    }
    const store = load(FIELD_HISTORY_KEY);
    store[key] = [value, ...history(key).filter((item) => item !== value)].slice(0, limit());
    save(FIELD_HISTORY_KEY, store);
  }

  function noteChanged(control) {
    if (started.has(control) && started.get(control) !== control.value) {
      note(control);
    }
  }

  function forget(value) {
    const control = suggest.input;
    const key = historyKey(control);
    const store = load(FIELD_HISTORY_KEY);
    store[key] = history(key).filter((item) => item !== value);
    if (store[key].length === 0) {
      delete store[key];
    }
    save(FIELD_HISTORY_KEY, store);
    show(control, suggest.filtered);
  }

  function datalistOf(control) {
    const id = control.dataset.suggestList || control.getAttribute("list");
    return id ? control.ownerDocument.getElementById(id) : null;
  }

  // NOTE: The rows of the list: the history of the field, then the values of its datalist. Typed text keeps the
  // values that hold it, those that start with it first; a list that would show only the typed value is none.
  function entries(control, filtered) {
    const own = history(historyKey(control)).map((value) => ({ value, kept: true, hint: "" }));
    const list = datalistOf(control);
    const offered = list ? [...list.querySelectorAll("option")].filter((option) => option.value &&
      !own.some((item) => item.value === option.value)).map((option) => ({ value: option.value, kept: false,
      hint: option.label !== option.value ? option.label : "" })) : [];
    const all = [...own, ...offered];
    const typed = filtered ? control.value.trim().toLowerCase() : "";
    if (!typed) {
      return all;
    }
    const found = all.filter((item) => item.value.toLowerCase().includes(typed));
    const result = [...found.filter((item) => item.value.toLowerCase().startsWith(typed)),
      ...found.filter((item) => !item.value.toLowerCase().startsWith(typed))];
    return result.length === 1 && result[0].value === control.value.trim() ? [] : result;
  }

  // NOTE: A modal dialog makes the rest of its page dead, so the list of a field in it is a child of the dialog.
  function hostOf(control) {
    const box = control.closest("dialog[open]");
    try {
      return box && box.matches(":modal") ? box : control.ownerDocument.body;
    } catch (error) {
      return box || control.ownerDocument.body;
    }
  }

  function marked(value, typed) {
    const result = element("span", "suggest-text");
    const at = typed ? value.toLowerCase().indexOf(typed) : -1;
    if (at < 0) {
      result.textContent = value;
    } else {
      result.append(value.slice(0, at), element("span", "suggest-match", value.slice(at, at + typed.length)),
        value.slice(at + typed.length));
    }
    result.title = value;
    return result;
  }

  function row(item, index, typed) {
    const result = element("div", "suggest-item");
    result.id = `suggest-item-${index}`;
    result.setAttribute("role", "option");
    result.classList.toggle("active", index === suggest.active);
    result.classList.toggle("current", item.value === suggest.input.value.trim());
    result.append(icon(item.kept ? "history" : item.hint === "folder" ? "folder" : "lightbulb"),
      marked(item.value, typed));
    if (item.kept) {
      const remove = element("button", "suggest-remove");
      remove.type = "button";
      remove.tabIndex = -1;
      remove.title = "Remove from the history (Shift+Delete)";
      remove.setAttribute("aria-label", "Remove from the history");
      remove.append(icon("close"));
      remove.addEventListener("click", (event) => {
        event.stopPropagation();
        forget(item.value);
      });
      result.append(remove);
    } else {
      result.append(element("span", "suggest-hint", item.hint));
    }
    result.addEventListener("click", () => take(item));
    return result;
  }

  function render() {
    const control = suggest.input;
    if (!suggest.box) {
      const box = control.ownerDocument.createElement("div");
      box.className = "suggest";
      box.id = "field-suggest";
      box.setAttribute("role", "listbox");
      box.addEventListener("mousedown", (event) => event.preventDefault());
      box.addEventListener("pointerdown", (event) => event.stopPropagation());
      box.addEventListener("contextmenu", (event) => {
        event.preventDefault();
        event.stopPropagation();
      });
      hostOf(control).append(box);
      suggest.box = box;
      control.setAttribute("aria-controls", box.id);
      control.setAttribute("aria-autocomplete", "list");
    }
    const typed = suggest.filtered ? control.value.trim().toLowerCase() : "";
    suggest.box.replaceChildren(...suggest.items.map((item, index) => row(item, index, typed)));
    control.setAttribute("aria-expanded", "true");
    place();
    if (suggest.active >= 0) {
      const active = suggest.box.children[suggest.active];
      control.setAttribute("aria-activedescendant", active.id);
      suggest.box.scrollTop = Math.min(Math.max(suggest.box.scrollTop, active.offsetTop + active.offsetHeight -
        suggest.box.clientHeight), active.offsetTop);
    } else {
      control.removeAttribute("aria-activedescendant");
    }
  }

  // NOTE: The list stands under its field, above it when there is more room there, and is cut to the room.
  function place() {
    const control = suggest.input;
    const box = suggest.box;
    if (!box) {
      return;
    }
    if (!control.isConnected || control.getClientRects().length === 0) {
      close();
      return;
    }
    const view = control.ownerDocument.defaultView;
    const rect = control.getBoundingClientRect();
    box.style.minWidth = `${Math.round(rect.width)}px`;
    box.style.maxWidth = `${Math.round(Math.max(rect.width, Math.min(SUGGEST_WIDTH,
      view.innerWidth - 2 * SUGGEST_MARGIN)))}px`;
    box.style.maxHeight = "";
    const height = box.offsetHeight;
    const below = view.innerHeight - rect.bottom - SUGGEST_GAP - SUGGEST_MARGIN;
    const above = rect.top - SUGGEST_GAP - SUGGEST_MARGIN;
    const up = height > below && above > below;
    const room = Math.max(0, Math.floor(up ? above : below));
    box.style.maxHeight = `min(var(--suggest-height), ${room}px)`;
    const shown = Math.min(height, room);
    box.style.top = `${Math.round(up ? rect.top - SUGGEST_GAP - shown : rect.bottom + SUGGEST_GAP)}px`;
    box.style.left = `${Math.round(Math.max(SUGGEST_MARGIN, Math.min(rect.left,
      view.innerWidth - box.offsetWidth - SUGGEST_MARGIN)))}px`;
  }

  function close() {
    const control = suggest.input;
    if (suggest.box) {
      suggest.box.remove();
    }
    if (control) {
      for (const name of ["aria-expanded", "aria-controls", "aria-activedescendant", "aria-autocomplete"]) {
        control.removeAttribute(name);
      }
    }
    Object.assign(suggest, { input: null, box: null, items: [], active: -1, filtered: false });
  }

  function show(control, filtered) {
    const items = entries(control, filtered);
    if (suggest.input && suggest.input !== control) {
      close();
    }
    if (items.length === 0) {
      close();
      return false;
    }
    const active = suggest.input === control && suggest.active >= 0 ? suggest.items[suggest.active].value : null;
    Object.assign(suggest, { input: control, items, filtered,
      active: items.findIndex((item) => item.value === active) });
    render();
    return true;
  }

  function move(step) {
    const count = suggest.items.length;
    suggest.active = suggest.active < 0 ? (step > 0 ? 0 : count - 1) : (suggest.active + step + count) % count;
    render();
  }

  function take(item) {
    const control = suggest.input;
    close();
    control.value = item.value;
    fire(control, "input", "change");
    if (control.ownerDocument.activeElement !== control) {
      control.focus({ preventScroll: true });
    }
    if (control.type !== "number" && control.setSelectionRange) {
      control.setSelectionRange(item.value.length, item.value.length);
    }
  }

  // NOTE: A field with a datalist (the server completes a path while it is typed) shows the list of the page
  // instead of the one of the browser, and shows it again when the page changes it.
  function watchList(control) {
    if (lists.observer) {
      lists.observer.disconnect();
    }
    Object.assign(lists, { input: null, observer: null, typed: false });
    if (control.getAttribute("list")) {
      control.dataset.suggestList = control.getAttribute("list");
      control.removeAttribute("list");
    }
    const list = datalistOf(control);
    if (!list) {
      return;
    }
    lists.input = control;
    lists.observer = new MutationObserver(() => {
      if (lists.typed && control.ownerDocument.activeElement === control) {
        show(control, true);
      }
    });
    lists.observer.observe(list, { childList: true, subtree: true });
  }

  function focusIn(event) {
    const control = event.target;
    if (suggest.input && suggest.input !== control) {
      close();
    }
    if (historyField(control)) {
      started.set(control, control.value);
      watchList(control);
    }
  }

  function focusOut(event) {
    const control = event.target;
    if (control === suggest.input) {
      close();
    }
    if (control === lists.input) {
      lists.observer.disconnect();
      Object.assign(lists, { input: null, observer: null, typed: false });
    }
    if (historyField(control)) {
      noteChanged(control);
    }
  }

  function pointerDown(event) {
    if (suggest.box && suggest.box.contains(event.target)) {
      return;
    }
    const control = event.target;
    if (event.button === 0 && historyField(control)) {
      if (suggest.input !== control) {
        show(control, false);
      }
    } else {
      close();
    }
  }

  function typed(event) {
    const control = event.target;
    if (quiet || !historyField(control) || control.ownerDocument.activeElement !== control) {
      return;
    }
    if (control === lists.input) {
      lists.typed = true;
    }
    show(control, true);
  }

  function changed(event) {
    if (historyField(event.target)) {
      note(event.target);
    }
  }

  function keyDown(event) {
    const control = event.target;
    if (!historyField(control)) {
      return;
    }
    const open = suggest.input === control && !!suggest.box;
    const stop = () => {
      event.preventDefault();
      event.stopImmediatePropagation();
    };
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      if (open) {
        stop();
        move(event.key === "ArrowDown" ? 1 : -1);
      } else if (event.key === "ArrowDown" && event.altKey && show(control, false)) {
        stop();
      }
    } else if (open && event.key === "Escape") {
      stop();
      close();
    } else if (open && event.key === "Delete" && event.shiftKey && suggest.active >= 0 &&
      suggest.items[suggest.active].kept) {
      stop();
      forget(suggest.items[suggest.active].value);
    } else if (open && (event.key === "Enter" || event.key === "Tab") && suggest.active >= 0) {
      if (event.key === "Enter") {
        stop();
      }
      take(suggest.items[suggest.active]);
    } else if (event.key === "Enter" || event.key === "Tab") {
      close();
      noteChanged(control);
    }
  }

  // NOTE: A list that would stand away from its field after a scroll is closed.
  function scrolled(event) {
    const target = event.target;
    if (suggest.box && target !== suggest.box && target.contains && target.contains(suggest.input)) {
      close();
    }
  }

  function watch(view) {
    const target = view.document;
    if (watched.has(target)) {
      return;
    }
    watched.add(target);
    target.addEventListener("focusin", focusIn, true);
    target.addEventListener("focusout", focusOut, true);
    target.addEventListener("pointerdown", pointerDown, true);
    target.addEventListener("input", typed, true);
    target.addEventListener("change", changed, true);
    target.addEventListener("keydown", keyDown, true);
    target.addEventListener("scroll", scrolled, true);
    view.addEventListener("resize", close);
    view.addEventListener("blur", close);
  }

  function memoryKey(control) {
    if (control.dataset.history) {
      return control.dataset.history;
    }
    const name = control.classList.contains("option-cards") ? control.id || "choice" : label(control);
    return name ? [...scope(control, false), name].join(" / ") : "";
  }

  function valueEntry(node) {
    return { node, read: () => node.value, write: (value) => {
      if (node.tagName === "SELECT" && ![...node.options].some((option) => option.value === value)) {
        return false;
      }
      node.value = value;
      fire(node, "input", "change");
      return node.value === value;
    } };
  }

  function checkEntry(node) {
    return { node, read: () => String(node.checked), write: (value) => {
      node.checked = value === "true";
      fire(node, "input", "change");
      return true;
    } };
  }

  function radioEntry(dialog, node) {
    const group = () => [...dialog.querySelectorAll("input[type=radio]")].filter((item) => item.name === node.name);
    return { node, read: () => {
      const checked = group().find((item) => item.checked);
      return checked ? checked.value : "";
    }, write: (value) => {
      const radio = group().find((item) => item.value === value && !item.disabled);
      if (!radio) {
        return false;
      }
      radio.checked = true;
      fire(radio, "input", "change");
      return true;
    } };
  }

  function cardsEntry(node) {
    return { node, read: () => node.value || "", write: (value) => {
      if (![...node.children].some((card) => card.dataset.key === value && !card.disabled)) {
        return false;
      }
      node.select(value, true);
      return node.value === value;
    } };
  }

  // NOTE: The controls of a dialog that keep their values: a field, a list, a check box, a group of radio buttons,
  // option cards. A control in a table (a row of a list), a password, a file, a search, a disabled control and
  // what is marked `data-remember="off"` are left alone. Two controls of one name get "#2", "#3".
  function controls(dialog) {
    const result = [];
    const counts = new Map();
    const radios = new Set();
    const add = (key, entry) => {
      if (key) {
        const count = (counts.get(key) || 0) + 1;
        counts.set(key, count);
        result.push(Object.assign(entry, { key: count === 1 ? key : `${key} #${count}` }));
      }
    };
    for (const node of dialog.querySelectorAll("input, select, textarea, .option-cards")) {
      if (node.closest("table, [data-remember=off]") || node.closest(FIELD_SKIP)) {
        continue;
      } else if (node.classList.contains("option-cards")) {
        if (typeof node.select === "function") {
          add(memoryKey(node), cardsEntry(node));
        }
      } else if (node.disabled || node.readOnly) {
        continue;
      } else if (node.tagName === "SELECT") {
        if (!node.multiple) {
          add(memoryKey(node), valueEntry(node));
        }
      } else if (node.tagName === "TEXTAREA") {
        add(memoryKey(node), valueEntry(node));
      } else if (!MEMORY_TYPES.test(node.type)) {
        continue;
      } else if (node.type === "radio") {
        if (node.name && !radios.has(node.name)) {
          radios.add(node.name);
          add(node.name, radioEntry(dialog, node));
        }
      } else {
        add(memoryKey(node), node.type === "checkbox" ? checkEntry(node) : valueEntry(node));
      }
    }
    return result;
  }

  function remembers(dialog) {
    return dialog.dataset.remember !== "off" && interfaceOptions.dialogMemory !== false;
  }

  // NOTE: Called when a dialog opens, after it is built. A control gets its last value back when the dialog built
  // the value it built the last time: a value the dialog takes from what it is opened for stays. A value put back
  // fires `input` and `change`, so a control that changes others (a robot changes the inputs) changes them; the
  // controls are listed again after every one. The browser fires `close` a task after the dialog closed: a dialog
  // closed but not yet kept is kept first, so a dialog opened again at once gets the values it was closed with, and
  // the late `close` of a dialog that is open again is left alone.
  function restore(dialog) {
    if (!hooked.has(dialog)) {
      hooked.add(dialog);
      dialog.addEventListener("close", () => {
        if (!dialog.open) {
          keep(dialog);
        }
      });
    }
    for (const other of opened) {
      if (!other.open) {
        keep(other);
      }
    }
    if (sessions.has(dialog)) {
      return;
    }
    const session = { key: dialogKey(dialog), entries: new Map(), initial: new Map(), restored: new WeakSet() };
    sessions.set(dialog, session);
    opened.add(dialog);
    if (!remembers(dialog)) {
      return;
    }
    const memory = load(DIALOG_MEMORY_KEY)[session.key] || {};
    for (let index = 0; index < DIALOG_CONTROLS_MOST; index++) {
      const entry = controls(dialog).find((item) => !session.initial.has(item.key));
      if (!entry) {
        break;
      }
      const built = entry.read();
      const record = memory[entry.key];
      session.entries.set(entry.key, entry);
      session.initial.set(entry.key, built);
      if (record && record.initial === built && typeof record.value === "string" && record.value !== built &&
        entry.write(record.value)) {
        session.restored.add(entry.node);
      }
    }
  }

  function keep(dialog) {
    const session = sessions.get(dialog);
    sessions.delete(dialog);
    opened.delete(dialog);
    if (!session || !remembers(dialog)) {
      return;
    }
    const store = load(DIALOG_MEMORY_KEY);
    const memory = store[session.key] || {};
    for (const [key, entry] of session.entries) {
      const value = entry.read();
      if (!dialog.contains(entry.node)) {
        continue;
      } else if (value.length > DIALOG_VALUE_MOST) {
        delete memory[key];
      } else {
        memory[key] = { initial: session.initial.get(key), value };
      }
    }
    if (Object.keys(memory).length !== 0) {
      store[session.key] = memory;
    }
    save(DIALOG_MEMORY_KEY, store);
  }

  function restored(dialog, node) {
    const session = sessions.get(dialog);
    return !!session && session.restored.has(node);
  }

  function count() {
    return { fields: Object.keys(load(FIELD_HISTORY_KEY)).length,
      dialogs: Object.keys(load(DIALOG_MEMORY_KEY)).length };
  }

  function clear() {
    close();
    storageSet(FIELD_HISTORY_KEY, null);
    storageSet(DIALOG_MEMORY_KEY, null);
  }

  watch(window);
  return { watch, restore, keep, restored, history, limit, count, clear, close };
})();
