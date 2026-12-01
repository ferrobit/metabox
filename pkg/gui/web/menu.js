"use strict";

const menus = (() => {
  const open = [];
  let onCloseAll = null;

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
    show(item.submenu, rect.right - 2, rect.top - 4, level + 1, rect, row.ownerDocument);
  }

  // NOTE: A menu opens in the document of what opened it: the main window or a window of a dock group.
  function show(items, x, y, level, anchor, host) {
    closeFrom(level);
    const list = resolve(items);
    const target = host || document;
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
    element.addEventListener("contextmenu", (event) => event.preventDefault());
    element.addEventListener("pointerdown", (event) => event.stopPropagation());
    target.body.append(element);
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

  function context(event, items) {
    event.preventDefault();
    event.stopPropagation();
    closeAll();
    show(items, event.clientX, event.clientY, 0, undefined, event.target && event.target.ownerDocument);
  }

  function dropdown(button, items, onClose) {
    closeAll();
    const rect = button.getBoundingClientRect();
    show(items, rect.left, rect.bottom, 0, undefined, button.ownerDocument);
    onCloseAll = onClose;
  }

  function isOpen() {
    return open.length !== 0;
  }

  watch(window);
  return { context, dropdown, closeAll, isOpen, watch };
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
