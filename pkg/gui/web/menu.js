"use strict";

const menus = (() => {
  const TEXT_TYPES = /^(text|search|number|password|email|url|tel)$/;
  const TEXT_BLOCKS = "pre, .text-block";
  const open = [];
  let onCloseAll = null;
  let ownFields = null;

  function resolve(items) {
    return (typeof items === "function" ? items() : items).filter((item) => item && !item.hidden);
  }

  function closeFrom(level) {
    while (open.length > level) {
      open.pop().element.remove();
    }
  }

  function closeAll() {
    closeFrom(0);
    if (onCloseAll) {
      const callback = onCloseAll;
      onCloseAll = null;
      callback();
    }
  }

  function place(element, x, y, anchor) {
    const width = element.offsetWidth;
    const height = element.offsetHeight;
    const view = element.ownerDocument.defaultView || window;
    let left = x;
    let top = y;
    if (left + width > view.innerWidth - 4) {
      left = anchor ? anchor.left - width : view.innerWidth - width - 4;
    }
    if (top + height > view.innerHeight - 4) {
      top = Math.max(4, view.innerHeight - height - 4);
    }
    element.style.left = `${Math.max(4, left)}px`;
    element.style.top = `${Math.max(4, top)}px`;
  }

  function activate(level, index) {
    const entry = open[level];
    if (!entry) {
      return;
    }
    entry.active = index;
    entry.rows.forEach((row, rowIndex) => row.classList.toggle("active", rowIndex === index));
  }

  function run(item) {
    if (item.disabled || item.submenu) {
      return;
    }
    closeAll();
    if (item.action) {
      item.action();
    }
  }

  function openSubmenu(level, row, item) {
    closeFrom(level + 1);
    if (!item.submenu || item.disabled) {
      return;
    }
    const rect = row.getBoundingClientRect();
    show(item.submenu, rect.right - 2, rect.top - 4, level + 1, rect, row);
  }

  // NOTE: A modal dialog makes the rest of its page dead and covers it, so a menu opened from inside one
  // becomes a child of that dialog.
  function modalOf(origin) {
    const box = origin.closest("dialog[open]");
    try {
      return box && box.matches(":modal") ? box : null;
    } catch (error) {
      return box;
    }
  }

  // NOTE: A menu opens in the document of what opened it (`host`: an element or a document): the main
  // window, a window of a dock group or a window of a dialog. `quiet` keeps the focus and the selected
  // text where they are while the menu is clicked.
  function show(items, x, y, level, anchor, host, quiet) {
    closeFrom(level);
    const list = resolve(items);
    const origin = host && host.nodeType === 1 ? host : null;
    const target = host && (host.nodeType === 9 ? host : host.ownerDocument) || document;
    const element = target.createElement("div");
    element.className = "menu";
    element.setAttribute("role", "menu");
    const entry = { element, rows: [], items: [], active: -1 };
    for (const item of list) {
      if (item === "-") {
        const line = target.createElement("div");
        line.className = "menu-separator";
        element.append(line);
        continue;
      }
      const row = target.createElement("div");
      row.className = "menu-item";
      row.setAttribute("role", "menuitem");
      if (item.disabled) {
        row.classList.add("disabled");
      }
      const check = target.createElement("span");
      check.className = "menu-check";
      check.textContent = item.checked ? "✓" : "";
      const label = target.createElement("span");
      label.className = "menu-label";
      label.textContent = item.label;
      const hint = target.createElement("span");
      hint.className = "menu-hint";
      hint.textContent = item.submenu ? "›" : item.shortcut || "";
      if (item.swatch) {
        check.style.color = item.swatch;
        check.textContent = item.checked ? "●" : "○";
      }
      row.append(check, label, hint);
      const index = entry.rows.length;
      row.addEventListener("pointerenter", () => {
        activate(level, index);
        openSubmenu(level, row, item);
      });
      row.addEventListener("click", (event) => {
        event.stopPropagation();
        if (item.submenu) {
          openSubmenu(level, row, item);
        } else {
          run(item);
        }
      });
      entry.rows.push(row);
      entry.items.push(item);
      element.append(row);
    }
    element.addEventListener("contextmenu", (event) => {
      event.preventDefault();
      event.stopPropagation();
    }, true);
    element.addEventListener("pointerdown", (event) => event.stopPropagation());
    if (quiet) {
      element.addEventListener("mousedown", (event) => event.preventDefault());
    }
    (origin && modalOf(origin) || target.body).append(element);
    open.push(entry);
    place(element, x, y, anchor);
    return element;
  }

  function step(entry, delta) {
    const count = entry.rows.length;
    let index = entry.active;
    for (let attempt = 0; attempt < count; attempt++) {
      index = (index + delta + count) % count;
      if (!entry.items[index].disabled) {
        return index;
      }
    }
    return entry.active;
  }

  function watch(view) {
    view.document.addEventListener("pointerdown", () => {
      if (open.length !== 0) {
        closeAll();
      }
    });
    view.addEventListener("blur", () => closeAll());
    view.addEventListener("resize", () => closeAll());
    view.document.addEventListener("keydown", navigate, true);
    view.document.addEventListener("contextmenu", fieldMenu, true);
    view.document.addEventListener("contextmenu", textMenu);
  }

  function navigate(event) {
    if (open.length === 0) {
      return;
    }
    const level = open.length - 1;
    const entry = open[level];
    if (event.key === "Escape") {
      if (level === 0) {
        closeAll();
      } else {
        closeFrom(level);
      }
    } else if (event.key === "ArrowDown") {
      activate(level, step(entry, 1));
    } else if (event.key === "ArrowUp") {
      activate(level, step(entry, -1));
    } else if (event.key === "ArrowRight" && entry.active >= 0 && entry.items[entry.active].submenu) {
      openSubmenu(level, entry.rows[entry.active], entry.items[entry.active]);
      activate(level + 1, step(open[level + 1], 1));
    } else if (event.key === "ArrowLeft" && level > 0) {
      closeFrom(level);
    } else if (event.key === "Enter" && entry.active >= 0) {
      const item = entry.items[entry.active];
      if (item.submenu) {
        openSubmenu(level, entry.rows[entry.active], item);
        activate(level + 1, step(open[level + 1], 1));
      } else {
        run(item);
      }
    } else {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
  }

  // NOTE: Selected text under the pointer is copied from the menu of any view: Copy goes first there,
  // unless the view has a Copy of its own.
  function context(event, items) {
    event.preventDefault();
    event.stopPropagation();
    closeAll();
    const copy = textItems(event, true);
    show(copy.length === 0 ? items : () => {
      const list = resolve(items);
      return list.some((item) => item.label === "Copy") ? list : list.length === 0 ? copy : [...copy, "-", ...list];
    }, event.clientX, event.clientY, 0, undefined, event.target && event.target.nodeType ? event.target : undefined,
    copy.length !== 0);
  }

  function dropdown(button, items, onClose) {
    closeAll();
    const rect = button.getBoundingClientRect();
    show(items, rect.left, rect.bottom, 0, undefined, button);
    onCloseAll = onClose;
  }

  function isOpen() {
    return open.length !== 0;
  }

  // NOTE: The menu of text, as every program has it. A text field gets Undo, Redo, Cut, Copy, Paste, Delete
  // and Select All; a field that cannot be changed and text that is only read get Copy and Select All.
  // The window of Electron gives a page no menu at all, so there the page draws the menu of a field.
  // WebKitGTK, WebView2 and a browser have a menu of their own in a field, which pastes without asking the
  // user for the clipboard, and keep it; `fields(true)` draws ours there too (the screenshot stand).
  // Text that is only read has no menu in any of them. It is a `pre` or an element of the class
  // `text-block` (the outermost one counts), where no view shows a menu of its own, or the selected text
  // under the pointer.
  function fields(value) {
    ownFields = value;
  }

  function ownFieldMenu() {
    const gui = window.metaboxGui;
    return ownFields === null ? !!gui && gui.engine === "electron" : !!ownFields;
  }

  function keys(letter, shift) {
    const meta = /mac/i.test(navigator.platform || "");
    return keybindings.format([meta ? "" : "Ctrl", shift ? "Shift" : "", meta ? "Meta" : "", letter]
      .filter(Boolean).join("+"));
  }

  function fieldOf(target) {
    if (!target || target.nodeType !== 1) {
      return null;
    } else if (target.isContentEditable) {
      let host = target;
      while (host.parentElement && host.parentElement.isContentEditable) {
        host = host.parentElement;
      }
      return host;
    }
    const field = target.closest("input, textarea");
    return field && (field.tagName === "TEXTAREA" || TEXT_TYPES.test(field.type || "text")) ? field : null;
  }

  function usable(field, name) {
    try {
      return field.ownerDocument.queryCommandEnabled(name);
    } catch (error) {
      return true;
    }
  }

  function edit(field, name, value) {
    const view = field.ownerDocument;
    if (view.activeElement !== field) {
      field.focus();
    }
    try {
      return view.execCommand(name, false, value);
    } catch (error) {
      return false;
    }
  }

  function fieldState(field) {
    const rich = field.isContentEditable;
    const state = { locked: !rich && (field.readOnly || field.disabled), secret: !rich && field.type === "password",
      filled: rich ? field.textContent !== "" : field.value !== "", picked: false };
    if (rich) {
      const selection = field.ownerDocument.getSelection();
      state.picked = !!selection && !selection.isCollapsed && field.contains(selection.anchorNode);
    } else if (typeof field.selectionStart === "number") {
      state.picked = field.selectionStart !== field.selectionEnd;
    } else {
      state.picked = usable(field, "copy");
    }
    return state;
  }

  function selectField(field) {
    field.focus();
    if (field.isContentEditable) {
      field.ownerDocument.getSelection().selectAllChildren(field);
    } else {
      field.select();
    }
  }

  // NOTE: A page may not paste by itself everywhere. The command of the editor works where the window
  // allows it; else the text of the clipboard is read (a browser asks the user once) and typed in as one
  // step of Undo. A field of one line takes the lines of the text in one line, as a paste by the keys does.
  async function paste(field) {
    if (edit(field, "paste")) {
      return;
    }
    let text = null;
    try {
      text = await field.ownerDocument.defaultView.navigator.clipboard.readText();
    } catch (error) {
      text = null;
    }
    if (text === null) {
      if (typeof log === "function") {
        log(`The window may not read the clipboard: paste with the keys (${keys("V")}).`, "error");
      }
      return;
    } else if (text === "" || !field.isConnected) {
      return;
    }
    if (field.tagName === "INPUT") {
      text = text.replace(/[\r\n]+$/, "").replace(/\s*[\r\n]+\s*/g, " ");
    }
    if (!edit(field, "insertText", text) && !field.isContentEditable) {
      try {
        field.setRangeText(text, field.selectionStart, field.selectionEnd, "end");
        field.dispatchEvent(new Event("input", { bubbles: true }));
      } catch (error) {
        return;
      }
    }
  }

  function fieldItems(field) {
    const state = fieldState(field);
    const copy = { label: "Copy", shortcut: keys("C"), disabled: !state.picked || state.secret,
      action: () => edit(field, "copy") };
    const all = { label: "Select All", shortcut: keys("A"), disabled: !state.filled,
      action: () => selectField(field) };
    if (state.locked) {
      return [copy, "-", all];
    }
    return [
      { label: "Undo", shortcut: keys("Z"), disabled: !usable(field, "undo"), action: () => edit(field, "undo") },
      { label: "Redo", shortcut: keys("Z", true), disabled: !usable(field, "redo"),
        action: () => edit(field, "redo") },
      "-",
      { label: "Cut", shortcut: keys("X"), disabled: !state.picked || state.secret,
        action: () => edit(field, "cut") },
      copy,
      { label: "Paste", shortcut: keys("V"), action: () => paste(field) },
      { label: "Delete", shortcut: keybindings.format("Delete"), disabled: !state.picked,
        action: () => edit(field, "delete") },
      "-",
      all,
    ];
  }

  function blockOf(target) {
    let block = null;
    for (let node = target.closest(TEXT_BLOCKS); node; node = node.parentElement &&
      node.parentElement.closest(TEXT_BLOCKS)) {
      block = node;
    }
    return block;
  }

  function pointed(range, x, y) {
    return [...range.getClientRects()].some((rect) => x >= rect.left && x <= rect.right && y >= rect.top &&
      y <= rect.bottom);
  }

  // NOTE: `picked` asks only for the selected text under the pointer (the menu of a view).
  function textItems(event, picked) {
    const target = event.target;
    if (!target || target.nodeType !== 1 || target.closest("input, textarea, select") || target.isContentEditable) {
      return [];
    }
    const view = target.ownerDocument;
    const selection = view.getSelection();
    const range = selection && !selection.isCollapsed && selection.rangeCount !== 0 ? selection.getRangeAt(0) : null;
    const block = picked ? null : blockOf(target);
    const hit = !!range && pointed(range, event.clientX, event.clientY);
    if (!block && !hit) {
      return [];
    }
    const items = [{ label: "Copy", shortcut: keys("C"), disabled: !hit && !(range && range.intersectsNode(block)),
      action: () => view.execCommand("copy") }];
    if (block) {
      items.push("-", { label: "Select All", action: () => selection.selectAllChildren(block) });
    }
    return items;
  }

  function pointOf(event, anchor) {
    if (event.clientX || event.clientY) {
      return [event.clientX, event.clientY];
    }
    const rect = anchor.getBoundingClientRect();
    return [rect.left, rect.bottom];
  }

  function fieldMenu(event) {
    const field = ownFieldMenu() ? fieldOf(event.target) : null;
    if (!field) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    closeAll();
    if (field.ownerDocument.activeElement !== field) {
      field.focus();
    }
    const [x, y] = pointOf(event, field);
    show(fieldItems(field), x, y, 0, undefined, field, true);
  }

  function textMenu(event) {
    const items = textItems(event);
    if (items.length === 0) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    closeAll();
    const [x, y] = pointOf(event, event.target);
    show(items, x, y, 0, undefined, event.target, true);
  }

  watch(window);
  return { context, dropdown, closeAll, isOpen, watch, fields };
})();

function createMenubar(element, entries) {
  let current = null;
  const buttons = [];
  function openEntry(button, entry) {
    menus.dropdown(button, entry.items, () => {
      current = null;
      for (const other of buttons) {
        other.classList.remove("open");
      }
    });
    current = button;
    for (const other of buttons) {
      other.classList.toggle("open", other === button);
    }
  }
  for (const entry of entries) {
    const button = document.createElement("button");
    button.className = "menubar-item";
    button.textContent = entry.label;
    button.setAttribute("role", "menuitem");
    button.addEventListener("pointerdown", (event) => {
      event.stopPropagation();
      if (current === button) {
        menus.closeAll();
      } else {
        openEntry(button, entry);
      }
    });
    button.addEventListener("pointerenter", () => {
      if (current && current !== button) {
        openEntry(button, entry);
      }
    });
    buttons.push(button);
    element.append(button);
  }
}
