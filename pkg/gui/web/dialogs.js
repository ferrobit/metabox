"use strict";

// NOTE: Dialog kit. A dialog is a small window: `dialog > form > h2 … menu`. This file turns the
// h2 into a title bar (icon, title, close button), lets the user move the dialog by the title bar
// and resize it by the corner, and gives the builders of the dialog content: lead, group, option
// cards, steps, split pane, form dialog, confirmation. Styles live in dialogs.css.

const DIALOG_SIZE_KEY = "metabox.dialog.size.";
const DIALOG_SPLIT_KEY = "metabox.dialog.split.";
const DIALOG_DEFAULT_ICON = "window";
const DIALOG_KEEP_VISIBLE = 96;
const DIALOG_MIN_WIDTH = 360;
const DIALOG_MIN_HEIGHT = 220;
const DIALOG_MARGIN = 8;
const SPLIT_MIN = 140;
const SPLIT_MAX = 420;
const SPLIT_STEP = 16;
const TONE_ICONS = { info: "info", warning: "warning", error: "error", success: "pass", question: "question" };

const dialogs = (() => {
  function clamp(value, low, high) {
    return Math.max(low, Math.min(high, value));
  }

  function titleHeight(dialog) {
    const title = dialog.querySelector(":scope > form > h2");
    return title ? title.offsetHeight : 0;
  }

  // NOTE: A moved dialog keeps its title bar inside the window, so it can always be taken back.
  function place(dialog, left, top) {
    const rect = dialog.getBoundingClientRect();
    dialog.classList.add("moved");
    dialog.style.left = `${Math.round(clamp(left, DIALOG_KEEP_VISIBLE - rect.width,
      window.innerWidth - DIALOG_KEEP_VISIBLE))}px`;
    dialog.style.top = `${Math.round(clamp(top, 0, window.innerHeight - titleHeight(dialog)))}px`;
  }

  function center(dialog) {
    dialog.classList.remove("moved");
    dialog.style.left = "";
    dialog.style.top = "";
  }

  function track(event, move, stop) {
    const target = event.currentTarget;
    target.setPointerCapture(event.pointerId);
    const finish = () => {
      target.removeEventListener("pointermove", move);
      target.removeEventListener("pointerup", finish);
      target.removeEventListener("pointercancel", finish);
      if (stop) {
        stop();
      }
    };
    target.addEventListener("pointermove", move);
    target.addEventListener("pointerup", finish);
    target.addEventListener("pointercancel", finish);
  }

  function startMove(dialog, event) {
    if (event.button !== 0 || event.target.closest("button, a, input, select")) {
      return;
    }
    const rect = dialog.getBoundingClientRect();
    const shiftX = event.clientX - rect.left;
    const shiftY = event.clientY - rect.top;
    track(event, (moved) => place(dialog, moved.clientX - shiftX, moved.clientY - shiftY));
  }

  function storedSize(dialog) {
    try {
      const size = JSON.parse(storageGet(DIALOG_SIZE_KEY + dialog.id) || "null");
      return size && size.width >= DIALOG_MIN_WIDTH && size.height >= DIALOG_MIN_HEIGHT ? size : null;
    } catch (error) {
      return null;
    }
  }

  function applySize(dialog, width, height) {
    dialog.style.width = `${Math.round(clamp(width, DIALOG_MIN_WIDTH, window.innerWidth - 2 * DIALOG_MARGIN))}px`;
    dialog.style.height = `${Math.round(clamp(height, DIALOG_MIN_HEIGHT,
      window.innerHeight - 2 * DIALOG_MARGIN))}px`;
  }

  function startResize(dialog, event) {
    if (event.button !== 0) {
      return;
    }
    event.preventDefault();
    const rect = dialog.getBoundingClientRect();
    place(dialog, rect.left, rect.top);
    track(event, (moved) => applySize(dialog, moved.clientX - rect.left + (rect.right - event.clientX),
      moved.clientY - rect.top + (rect.bottom - event.clientY)), () => {
      const size = dialog.getBoundingClientRect();
      if (dialog.id) {
        storageSet(DIALOG_SIZE_KEY + dialog.id, JSON.stringify({ width: Math.round(size.width),
          height: Math.round(size.height) }));
      }
    });
  }

  function resetSize(dialog) {
    dialog.style.width = "";
    dialog.style.height = "";
    if (dialog.id) {
      storageSet(DIALOG_SIZE_KEY + dialog.id, null);
    }
  }

  function close(dialog) {
    const buttons = [...dialog.querySelectorAll("form menu button")].filter((button) =>
      !button.hidden && !button.disabled);
    const cancel = buttons.find((button) => button.value === "cancel" || button.value === "close") ||
      (buttons.length === 1 ? buttons[0] : null);
    if (cancel) {
      cancel.click();
    } else if (dialog.dispatchEvent(new Event("cancel", { cancelable: true }))) {
      dialog.close("cancel");
    }
  }

  function setTitle(dialog, text, note) {
    decorate(dialog);
    const title = dialog.querySelector(":scope > form > h2");
    title.querySelector(".dialog-title-text").textContent = text;
    if (dialog.ownerDocument !== document) {
      dialog.ownerDocument.title = text;
    }
    let extra = title.querySelector(".dialog-title-note");
    if (note && !extra) {
      extra = element("span", "dialog-title-note");
      title.append(extra);
    }
    if (extra) {
      extra.textContent = note || "";
    }
  }

  function setIcon(dialog, name) {
    const glyph = dialog.querySelector(":scope > form > h2 > .dialog-title-icon");
    if (glyph) {
      glyph.className = `codicon codicon-${name} dialog-title-icon`;
    }
  }

  function decorate(dialog) {
    const title = dialog.querySelector(":scope > form > h2");
    if (!title || dialog.dataset.window) {
      return;
    }
    dialog.dataset.window = "true";
    const text = element("span", "dialog-title-text");
    text.append(...title.childNodes);
    title.append(icon(dialog.dataset.icon || DIALOG_DEFAULT_ICON, "dialog-title-icon"), text);
    title.title = "Drag to move, double click to put back";
    title.addEventListener("pointerdown", (event) => startMove(dialog, event));
    title.addEventListener("dblclick", (event) => {
      if (!event.target.closest("button")) {
        center(dialog);
      }
    });
    const button = element("button", "dialog-close");
    button.type = "button";
    button.title = "Close (Escape)";
    button.setAttribute("aria-label", "Close");
    button.append(icon("chrome-close"));
    button.addEventListener("click", () => close(dialog));
    dialog.append(button);
    if (dialog.classList.contains("resizable")) {
      const grip = element("div", "dialog-grip");
      grip.title = "Drag to resize, double click for the default size";
      grip.addEventListener("pointerdown", (event) => startResize(dialog, event));
      grip.addEventListener("dblclick", () => resetSize(dialog));
      dialog.append(grip);
    }
    dialog.addEventListener("close", () => center(dialog));
  }

  // NOTE: A modal dialog starts in its first field, or on its main button when it has no fields:
  // the browser default (first focusable element) lands on tabs, links and the close button. A field
  // that got its last value back (fields.js) has it selected: typing replaces it.
  function focus(dialog) {
    const scope = dialog.querySelector(".database-pane:not([hidden])") || dialog;
    const target = dialog.querySelector("[autofocus]") ||
      [...scope.querySelectorAll("input:not([type=hidden], [type=file], [type=checkbox], [type=radio]), textarea")]
        .find((control) => !control.disabled && control.offsetParent !== null) ||
      dialog.querySelector("form > menu button.primary:not([hidden], :disabled)") ||
      dialog.querySelector("form > menu button:not([hidden], :disabled)");
    if (target) {
      target.focus({ preventScroll: true });
      if (target.select && fields.restored(dialog, target)) {
        target.select();
      }
    }
  }

  const showModal = HTMLDialogElement.prototype.showModal;
  HTMLDialogElement.prototype.showModal = function showModalWindow() {
    decorate(this);
    fields.restore(this);
    if (separateWindows()) {
      openWindow(this);
      return;
    }
    const size = this.classList.contains("resizable") && this.id ? storedSize(this) : null;
    if (size) {
      applySize(this, size.width, size.height);
    }
    showModal.call(this);
    focus(this);
  };

  // NOTE: In the desktop window (Electron, WebView2 of Windows) a modal dialog gets a window of
  // its own. dialog.html asks its opener for the dialog, the element moves into that window and
  // comes back when it closes, so its listeners keep working. Lookups by id and selector of the
  // main document also search these windows.
  const portals = new Map();
  let portalCount = 0;
  let observer = null;

  function separateWindows() {
    const gui = window.metaboxGui;
    return gui ? gui.engine === "electron" : Boolean(window.chrome && window.chrome.webview);
  }

  // NOTE: The windows of dock groups (popouts.js) are searched too: their views live in this page.
  function portalDocuments() {
    return [...portals.values()].filter((portal) => portal.attached && !portal.child.closed)
      .map((portal) => portal.child.document).concat(popouts.documents());
  }

  function patchLookups() {
    const getById = Document.prototype.getElementById;
    const query = Document.prototype.querySelector;
    const queryAll = Document.prototype.querySelectorAll;
    document.getElementById = (id) => getById.call(document, id) ||
      portalDocuments().map((target) => target.getElementById(id)).find(Boolean) || null;
    document.querySelector = (selector) => query.call(document, selector) ||
      portalDocuments().map((target) => target.querySelector(selector)).find(Boolean) || null;
    document.querySelectorAll = (selector) => {
      const own = queryAll.call(document, selector);
      const others = portalDocuments();
      return others.length ? [...own, ...others.flatMap((target) => [...target.querySelectorAll(selector)])] :
        own;
    };
  }

  function windowSize(dialog) {
    const stored = dialog.classList.contains("resizable") && dialog.id ? storedSize(dialog) : null;
    if (stored) {
      return stored;
    }
    dialog.classList.add("dialog-measure");
    dialog.setAttribute("open", "");
    const rect = dialog.getBoundingClientRect();
    const title = titleHeight(dialog);
    dialog.removeAttribute("open");
    dialog.classList.remove("dialog-measure");
    return { width: Math.max(DIALOG_MIN_WIDTH, Math.round(rect.width)),
      height: Math.max(DIALOG_MIN_HEIGHT / 2, Math.round(rect.height - title)) };
  }

  function titleText(dialog) {
    const text = dialog.querySelector(":scope > form > h2 .dialog-title-text");
    return (text ? text.textContent : "") || (typeof APP_NAME === "string" ? APP_NAME : "");
  }

  // NOTE: The window under a dialog window stays visible but takes no input: a shade covers it and
  // brings the dialog window forward, keys are swallowed. The system alone does not block the owner
  // everywhere (Electron on Wayland).
  function topPortal() {
    const list = [...portals.values()];
    return list.length ? list[list.length - 1] : null;
  }

  function raise() {
    const portal = topPortal();
    if (portal && portal.child && !portal.child.closed) {
      portal.child.focus();
    }
  }

  function swallowKey(event) {
    event.preventDefault();
    event.stopImmediatePropagation();
    raise();
  }

  function shade(target, on) {
    const current = Document.prototype.querySelector.call(target, ":scope > body > .dialog-shade");
    if (on && !current) {
      const node = target.createElement("div");
      node.className = "dialog-shade";
      node.addEventListener("pointerdown", (event) => {
        event.preventDefault();
        raise();
      });
      target.body.append(node);
      target.documentElement.classList.add("dialog-blocked");
      target.addEventListener("keydown", swallowKey, true);
    } else if (!on && current) {
      current.remove();
      target.documentElement.classList.remove("dialog-blocked");
      target.removeEventListener("keydown", swallowKey, true);
    }
  }

  function updateShades() {
    const list = [...portals.values()];
    shade(document, list.length > 0);
    popouts.documents().forEach((target) => shade(target, list.length > 0));
    list.forEach((portal, index) => {
      if (portal.attached && !portal.child.closed) {
        shade(portal.child.document, index < list.length - 1);
      }
    });
  }

  function openWindow(dialog) {
    const previous = portals.get(dialog);
    if (previous) {
      finish(previous);
    }
    if (!dialog.isConnected) {
      document.body.append(dialog);
    }
    portalCount++;
    const size = windowSize(dialog);
    const portal = { dialog, name: `metabox-dialog-${portalCount}`, anchor: document.createComment("dialog"),
      child: null, attached: false, timer: 0 };
    portal.onClose = () => finish(portal);
    dialog.before(portal.anchor);
    dialog.classList.add("dialog-pending");
    dialog.setAttribute("open", "");
    dialog.addEventListener("close", portal.onClose);
    portals.set(dialog, portal);
    updateShades();
    const left = Math.round(window.screenX + (window.outerWidth - size.width) / 2);
    const top = Math.round(window.screenY + (window.outerHeight - size.height) / 2);
    const features = `popup,width=${size.width},height=${size.height},left=${left},top=${top}` +
      (dialog.classList.contains("resizable") ? "" : ",resizable=no");
    portal.child = window.open(`dialog.html?${portalCount}`, portal.name, features);
    if (!portal.child) {
      // NOTE: The window was refused: the dialog stays inside the page.
      dialog.removeEventListener("close", portal.onClose);
      portals.delete(dialog);
      updateShades();
      portal.anchor.remove();
      dialog.classList.remove("dialog-pending");
      dialog.removeAttribute("open");
      showModal.call(dialog);
      focus(dialog);
      return;
    }
    portal.timer = setInterval(() => {
      if (portal.child.closed) {
        lost(portal);
      }
    }, 500);
  }

  function copyStyles(target) {
    const head = target.head;
    for (const node of [...head.querySelectorAll("style")]) {
      node.remove();
    }
    for (const node of document.head.querySelectorAll("style")) {
      head.append(target.importNode(node, true));
    }
    const blocked = target.documentElement.classList.contains("dialog-blocked");
    const classes = [...document.documentElement.classList].filter((name) => name !== "gui" &&
      name !== "maximized" && name !== "system-titlebar" && name !== "dialog-blocked");
    target.documentElement.className = [...classes, "dialog-window"].join(" ");
    target.documentElement.classList.toggle("dialog-blocked", blocked);
    target.documentElement.setAttribute("style", document.documentElement.getAttribute("style") || "");
    target.body.className = document.body.className;
  }

  function watchStyles() {
    if (observer) {
      return;
    }
    observer = new MutationObserver(() => portalDocuments().forEach(copyStyles));
    observer.observe(document.head, { childList: true, subtree: true, characterData: true });
    observer.observe(document.body, { attributes: true, attributeFilter: ["class"] });
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style"] });
  }

  function attach(child) {
    const portal = [...portals.values()].find((item) => item.name === child.name);
    if (!portal || portal.attached) {
      return false;
    }
    const target = child.document;
    const links = [...document.head.querySelectorAll("link[rel=stylesheet], link[rel=icon]")].map((node) => {
      const link = target.createElement("link");
      link.rel = node.rel;
      link.href = node.href;
      target.head.append(link);
      return link;
    });
    copyStyles(target);
    target.title = titleText(portal.dialog);
    target.body.style.visibility = "hidden";
    target.addEventListener("contextmenu", (event) => {
      if (!event.target.closest("input, textarea")) {
        event.preventDefault();
      }
    });
    menus.watch(child);
    fields.watch(child);
    const dialog = portal.dialog;
    dialog.classList.remove("dialog-pending");
    dialog.removeAttribute("open");
    target.body.append(dialog);
    portal.attached = true;
    updateShades();
    watchStyles();
    showModal.call(dialog);
    focus(dialog);
    child.addEventListener("pagehide", () => lost(portal));
    const sheets = links.filter((link) => link.rel === "stylesheet").map((link) => new Promise((resolve) => {
      link.addEventListener("load", resolve, { once: true });
      link.addEventListener("error", resolve, { once: true });
    }));
    Promise.race([Promise.all(sheets), new Promise((resolve) => setTimeout(resolve, 1500))]).then(() => {
      target.body.style.visibility = "";
      focus(dialog);
    });
    return true;
  }

  function restore(portal) {
    const dialog = portal.dialog;
    if (dialog.isConnected && dialog.ownerDocument !== document) {
      portal.anchor.replaceWith(dialog);
    } else {
      portal.anchor.remove();
    }
    dialog.classList.remove("dialog-pending");
  }

  function finish(portal) {
    const dialog = portal.dialog;
    dialog.removeEventListener("close", portal.onClose);
    clearInterval(portal.timer);
    if (portals.get(dialog) !== portal) {
      return;
    }
    portals.delete(dialog);
    updateShades();
    if (portal.attached && !portal.child.closed && dialog.classList.contains("resizable") && dialog.id) {
      storageSet(DIALOG_SIZE_KEY + dialog.id, JSON.stringify({ width: portal.child.innerWidth,
        height: portal.child.innerHeight }));
    }
    restore(portal);
    if (!portal.child.closed) {
      portal.child.close();
    }
  }

  // NOTE: The user closed the window of the dialog: the dialog comes back and is cancelled like
  // with its close button; a dialog that refuses to close gets a new window.
  function lost(portal) {
    const dialog = portal.dialog;
    clearInterval(portal.timer);
    if (portals.get(dialog) !== portal) {
      return;
    }
    portals.delete(dialog);
    updateShades();
    dialog.removeEventListener("close", portal.onClose);
    restore(portal);
    if (!dialog.open) {
      return;
    }
    dialog.classList.add("dialog-pending");
    close(dialog);
    if (dialog.open) {
      dialog.removeAttribute("open");
      dialog.classList.remove("dialog-pending");
      dialog.showModal();
    }
  }

  if (separateWindows() || popouts.supported()) {
    patchLookups();
  }
  window.dialogWindows = { attach };

  function watch() {
    document.querySelectorAll("dialog").forEach(decorate);
    document.querySelectorAll("dialog .settings-page").forEach(workbench.watchEdges);
    new MutationObserver((records) => {
      for (const record of records) {
        for (const node of record.addedNodes) {
          if (node instanceof HTMLDialogElement) {
            decorate(node);
            node.querySelectorAll(".settings-page").forEach(workbench.watchEdges);
          }
        }
      }
    }).observe(document.body, { childList: true });
    window.addEventListener("resize", () => {
      for (const dialog of document.querySelectorAll("dialog[open].moved")) {
        const rect = dialog.getBoundingClientRect();
        place(dialog, rect.left, rect.top);
      }
    });
  }

  document.addEventListener("DOMContentLoaded", watch);
  return { decorate, close, center, place, setTitle, setIcon };
})();

function iconTile(name, tone) {
  const tile = element("span", tone ? `icon-tile tone-${tone}` : "icon-tile");
  tile.append(icon(name));
  return tile;
}

// NOTE: The lead is the band under the title bar: a picture, a headline and one or two sentences
// about what the dialog does. `aside` is put on the right (steps, a pill, a value).
function dialogLead(options) {
  const lead = element("div", "dialog-lead");
  const tile = iconTile(options.icon, options.tone);
  const title = element("div", "dialog-lead-title");
  const about = element("div", "dialog-lead-about");
  const text = element("div", "dialog-lead-text");
  text.append(title, about);
  lead.append(tile, text);
  if (options.aside) {
    const aside = element("div", "dialog-lead-aside");
    aside.append(options.aside);
    lead.append(aside);
  }
  lead.set = (values) => {
    if (values.icon) {
      tile.replaceChildren(icon(values.icon));
    }
    if (values.tone !== undefined) {
      tile.className = values.tone ? `icon-tile tone-${values.tone}` : "icon-tile";
      lead.className = values.tone ? `dialog-lead tone-${values.tone}` : "dialog-lead";
    }
    if (values.title !== undefined) {
      title.textContent = values.title;
    }
    if (values.text !== undefined) {
      about.replaceChildren(...(Array.isArray(values.text) ? values.text : [values.text]));
      about.hidden = values.text === "";
    }
  };
  lead.set({ tone: options.tone || "", title: options.title || "", text: options.text || "" });
  return lead;
}

// NOTE: A group is a caption with an icon and the fields that belong to it. `options` may be a
// string (the note at the right end of the caption) or { note, collapsed, tone, box }.
function group(name, title, options, ...children) {
  const settings = typeof options === "string" ? { note: options } : options instanceof Node || !options ?
    {} : options;
  const nodes = options instanceof Node ? [options, ...children] : children;
  const fold = settings.collapsed !== undefined;
  const box = element(fold ? "details" : "section", settings.tone ? `group tone-${settings.tone}` : "group");
  const head = element(fold ? "summary" : "header", "group-head");
  if (fold) {
    box.open = !settings.collapsed;
    head.append(icon("chevron-right", "group-chevron"));
  }
  head.append(icon(name), element("span", "group-title", title), element("span", "group-line"));
  const note = element("span", "group-note", settings.note || "");
  note.hidden = !settings.note;
  head.append(note);
  box.append(head, ...nodes.filter(Boolean));
  box.setNote = (text) => {
    note.textContent = text || "";
    note.hidden = !text;
  };
  return box;
}

// NOTE: Option cards replace a select when there are two to four options and each needs an icon
// and a sentence. `options` is a list of { key, icon, title, text, tone, disabled }.
function optionCards(options, value, onChange) {
  const box = element("div", "option-cards");
  box.setAttribute("role", "radiogroup");
  const state = { value };
  const paint = () => {
    for (const card of box.children) {
      const active = card.dataset.key === state.value;
      card.classList.toggle("active", active);
      card.setAttribute("aria-checked", String(active));
      card.tabIndex = active || !state.value ? 0 : -1;
    }
  };
  for (const option of options) {
    const card = element("button", `option-card${option.text ? "" : " plain"}${option.tone ?
      ` tone-${option.tone}` : ""}`);
    card.type = "button";
    card.dataset.key = option.key;
    card.setAttribute("role", "radio");
    card.disabled = !!option.disabled;
    card.append(icon(option.icon), element("span", "option-title", option.title));
    if (option.text) {
      card.append(element("span", "option-text", option.text));
    }
    card.addEventListener("click", () => box.select(option.key, true));
    box.append(card);
  }
  box.addEventListener("keydown", (event) => {
    const step = event.key === "ArrowRight" || event.key === "ArrowDown" ? 1 :
      event.key === "ArrowLeft" || event.key === "ArrowUp" ? -1 : 0;
    const cards = [...box.children].filter((card) => !card.disabled);
    const index = cards.findIndex((card) => card.dataset.key === state.value);
    if (step && cards.length !== 0) {
      event.preventDefault();
      const next = cards[(index + step + cards.length) % cards.length];
      box.select(next.dataset.key, true);
      next.focus();
    }
  });
  box.select = (key, notify) => {
    const changed = key !== state.value;
    state.value = key;
    paint();
    if (notify && changed && onChange) {
      onChange(key);
    }
  };
  box.enable = (key, enabled) => {
    const card = [...box.children].find((item) => item.dataset.key === key);
    if (card) {
      card.disabled = !enabled;
    }
  };
  Object.defineProperty(box, "value", { get: () => state.value });
  paint();
  return box;
}

function stepList(labels) {
  const list = element("ol", "steps");
  for (const [index, label] of labels.entries()) {
    const item = element("li", "step");
    item.append(element("span", "step-mark", String(index + 1)), element("span", "", label));
    list.append(item);
  }
  list.set = (current) => {
    for (const [index, item] of [...list.children].entries()) {
      item.classList.toggle("done", index < current);
      item.classList.toggle("current", index === current);
      item.firstChild.replaceChildren(index < current ? icon("check") : String(index + 1));
    }
  };
  list.set(0);
  return list;
}

// NOTE: Two panes with a line between them that the user drags; the width of the first pane is
// kept under `key`. Arrow keys move the line when it has the focus.
function splitPane(first, second, key) {
  const box = element("div", "split");
  const handle = element("div", "split-handle");
  handle.tabIndex = 0;
  handle.setAttribute("role", "separator");
  handle.setAttribute("aria-orientation", "vertical");
  handle.title = "Drag to resize, double click for the default width";
  const panes = [first, second].map((content) => {
    const pane = element("div", "split-pane");
    pane.append(content);
    return pane;
  });
  const apply = (width, store) => {
    if (width) {
      const limit = Math.max(SPLIT_MIN, Math.min(SPLIT_MAX, box.clientWidth ? box.clientWidth - SPLIT_MIN : SPLIT_MAX));
      box.style.setProperty("--split-size", `${Math.round(Math.max(SPLIT_MIN, Math.min(limit, width)))}px`);
    } else {
      box.style.removeProperty("--split-size");
    }
    if (store) {
      storageSet(DIALOG_SPLIT_KEY + key, width ? String(Math.round(width)) : null);
    }
  };
  handle.addEventListener("pointerdown", (event) => {
    if (event.button !== 0) {
      return;
    }
    event.preventDefault();
    handle.setPointerCapture(event.pointerId);
    handle.classList.add("active");
    const left = box.getBoundingClientRect().left;
    const move = (moved) => apply(moved.clientX - left, false);
    const stop = () => {
      handle.classList.remove("active");
      handle.removeEventListener("pointermove", move);
      handle.removeEventListener("pointerup", stop);
      handle.removeEventListener("pointercancel", stop);
      apply(panes[0].getBoundingClientRect().width, true);
    };
    handle.addEventListener("pointermove", move);
    handle.addEventListener("pointerup", stop);
    handle.addEventListener("pointercancel", stop);
  });
  handle.addEventListener("dblclick", () => apply(0, true));
  handle.addEventListener("keydown", (event) => {
    const step = event.key === "ArrowRight" ? SPLIT_STEP : event.key === "ArrowLeft" ? -SPLIT_STEP : 0;
    if (step) {
      event.preventDefault();
      apply(panes[0].getBoundingClientRect().width + step, true);
    }
  });
  box.append(panes[0], handle, panes[1]);
  apply(Number(storageGet(DIALOG_SPLIT_KEY + key)) || 0, false);
  return box;
}

function sideNavItem(name, label, count) {
  const button = element("button", "side-nav-item");
  button.type = "button";
  button.setAttribute("role", "tab");
  button.append(icon(name), element("span", "side-nav-label", label));
  if (count !== undefined && count !== null) {
    button.append(element("span", "side-count", String(count)));
  }
  return button;
}

function buttonIcon(button, name) {
  const old = button.querySelector(":scope > .codicon");
  if (old) {
    old.remove();
  }
  button.prepend(icon(name));
  return button;
}

function menuNote(name, text) {
  const note = element("span", "menu-note");
  note.append(icon(name), element("span", "", text));
  return note;
}

function alertBox(tone, text, ...extra) {
  const box = element("div", tone === "error" ? "alert bad" : tone === "info" ? "alert" : `alert tone-${tone}`);
  box.append(icon(TONE_ICONS[tone] || "info"), element("span", "", text), ...extra);
  return box;
}

function field(label, control, hint) {
  const box = element("label", "field");
  box.append(element("span", "field-label", label), control);
  if (hint) {
    box.append(element("span", "hint", hint));
  }
  return box;
}

function fieldRow(...fields) {
  const row = element("div", fields.length === 3 ? "form-grid three" : "form-grid");
  row.append(...fields);
  return row;
}

function selectOf(options, value) {
  const select = element("select", "select");
  for (const option of options) {
    const [key, label] = Array.isArray(option) ? option : [option, option];
    select.append(new Option(label, key));
  }
  if (value !== undefined && [...select.options].some((option) => option.value === String(value))) {
    select.value = value;
  }
  return select;
}

function inputOf(type, value, attributes) {
  const input = element("input", "input");
  input.type = type;
  input.value = value === undefined ? "" : value;
  input.spellcheck = false;
  input.autocomplete = "off";
  Object.assign(input, attributes || {});
  return input;
}

// NOTE: The field of a period, a span of time: a text field that takes "30s", "1h30m", "2d", "1w 3d" (checkPeriod of
// app.js with `options`: auto, min, max). A text that is not a period turns the field red with the reason in its
// title when the field is left; a good one is written back the way the server keeps it ("90m" becomes "1h30m").
// The value stays text: read it with checkPeriod. Every field where the user types a period is one of these.
function periodInput(value, options) {
  const auto = options && options.auto;
  const input = inputOf("text", value, { placeholder: auto ? "auto, 10m, 2d, 1w" : "10m, 2d, 1w" });
  const mark = (result) => {
    input.setAttribute("aria-invalid", String(result.problem !== ""));
    input.title = result.problem ? `Wanted ${result.problem}.` :
      `A period: s, m, h, d (24 hours), w (7 days), as 1h30m or 1w 2d${auto ? "; auto takes it from the input" : ""}.`;
  };
  input.addEventListener("input", () => {
    if (input.getAttribute("aria-invalid") === "true") {
      mark(checkPeriod(input.value, options));
    }
  });
  input.addEventListener("change", () => {
    const result = checkPeriod(input.value, options);
    if (result.problem === "") {
      input.value = result.text;
    }
    mark(result);
  });
  mark(checkPeriod(input.value, options));
  return input;
}

function inputWithIcon(name, input) {
  const box = element("span", "input-icon");
  box.append(icon(name), input);
  return box;
}

// NOTE: The one way to build a dialog in code. Options: title, icon, className, lead { icon, title,
// text, tone, aside }, submit, submitIcon, danger, cancel, build(context), onSubmit(context),
// remember (false: the dialog edits something and opens with its values, not with the last ones;
// fields.js), memory (the name its values are kept under, the title by default).
// The context gives: dialog, form, lead, body, error, menu, side (left part of the footer),
// submit, cancel, onClose(callback), close(), fail(reason).
function formDialog(options) {
  const dialog = element("dialog", options.className || "");
  dialog.dataset.icon = options.icon || DIALOG_DEFAULT_ICON;
  dialog.dataset.memory = options.memory || options.title;
  if (options.remember === false) {
    dialog.dataset.remember = "off";
  }
  const form = element("form");
  form.method = "dialog";
  const body = element("div", "dialog-body");
  const error = element("p", "error");
  const menu = element("menu");
  const side = element("div", "menu-side");
  const cancel = element("button", "", options.cancel || "Cancel");
  cancel.value = "cancel";
  cancel.formNoValidate = true;
  menu.append(side, cancel);
  let submit = null;
  if (options.submit) {
    submit = element("button", options.danger ? "button danger" : "primary", options.submit);
    submit.value = "ok";
    if (options.submitIcon) {
      buttonIcon(submit, options.submitIcon);
    }
    menu.append(submit);
  }
  const lead = options.lead ? dialogLead(options.lead) : null;
  form.append(...[element("h2", "", options.title), lead, body, error, menu].filter(Boolean));
  dialog.append(form);
  const closing = [];
  dialog.addEventListener("close", () => {
    closing.forEach((callback) => callback());
    dialog.remove();
  });
  const context = { dialog, form, lead, body, error, menu, side, submit, cancel,
    onClose: (callback) => closing.push(callback),
    close: () => dialog.close("ok"),
    fail: (reason) => {
      error.textContent = reason instanceof Error ? reason.message : String(reason);
    } };
  // NOTE: onSubmit may return a promise (a request to the server): the dialog stays open and busy
  // until it settles, and shows the reason when it fails.
  const wait = (pending) => {
    form.classList.add("busy");
    if (submit) {
      submit.disabled = true;
    }
    pending.then(() => dialog.close("ok"), (reason) => {
      form.classList.remove("busy");
      if (submit) {
        submit.disabled = false;
      }
      context.fail(reason);
    });
  };
  context.wait = wait;
  form.addEventListener("submit", (event) => {
    if (event.submitter && event.submitter.value === "cancel") {
      return;
    }
    event.preventDefault();
    if (!options.onSubmit) {
      return;
    }
    try {
      const pending = options.onSubmit(context);
      if (pending && typeof pending.then === "function") {
        wait(pending);
      } else {
        dialog.close("ok");
      }
    } catch (reason) {
      context.fail(reason);
    }
  });
  form.addEventListener("input", () => {
    error.textContent = "";
  });
  document.body.append(dialog);
  options.build(context);
  dialog.showModal();
  return context;
}

function messageBody(tone, title, ...content) {
  const box = element("div", "dialog-message");
  const text = element("div", "dialog-message-text");
  if (title) {
    text.append(element("div", "dialog-message-title", title));
  }
  text.append(...content);
  box.append(iconTile(TONE_ICONS[tone] || tone, TONE_ICONS[tone] && tone !== "info" && tone !== "question" ?
    tone : ""), text);
  return box;
}

// NOTE: A confirmation asks one question. Options: title, icon, tone, question, text, label,
// labelIcon, danger, action.
function confirmDialog(options) {
  formDialog({ title: options.title, icon: options.icon || "question", submit: options.label,
    submitIcon: options.labelIcon, danger: options.danger, build: (context) => {
      context.dialog.classList.add(`tone-${options.tone || "warning"}`);
      context.body.append(messageBody(options.tone || "warning", options.question,
        element("p", "dialog-text", options.text)));
    }, onSubmit: options.action });
}
