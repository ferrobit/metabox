"use strict";

const MODERN_THEME = { gap: 0, dndOverlayMounting: "absolute", dndPanelOverlay: "group", dndTabIndicator: "line",
  dndOverlayBorder: "2px solid var(--dv-active-sash-color)" };

dockview.themeModernDark = { name: "modernDark", className: "dockview-theme-mb-dark", colorScheme: "dark",
  ...MODERN_THEME };
dockview.themeModernLight = { name: "modernLight", className: "dockview-theme-mb-light", colorScheme: "light",
  ...MODERN_THEME };

const INTERFACE_OPTIONS_KEY = "metabox.interface.options";
const INTERFACE_OPTION_DEFAULTS = { waveActivation: true, waveNavigation: true, waveStill: true };
// NOTE: The switches of the page Interface of Settings: [option, label, description, the part of the small
// window of that page its wave runs over, the side it starts at]. A switch without a part plays nothing: it
// only tells when a wave runs. A new switch is one line here.
const INTERFACE_SWITCHES = [
  ["waveActivation", "Animate on Panel Activation", "A wave runs over a panel that a command brings to the front: " +
    "an item of a menu, a key, a button of the activity bar. Also when the panel is in front already.",
  ".theme-window-panel", "top"],
  ["waveNavigation", "Animate on Navigation to a Panel", "A wave runs over the panel a link leads to: Manage and " +
    "Show all on Home, an item of the status bar, a button of a mark on a chart. It starts at the side of the link.",
  ".theme-window-side", "right"],
  ["waveStill", "Animate Only When Nothing Switches", "A wave runs only over a panel that was in front already: " +
    "nothing else tells where it is. A panel that comes to the front shows itself and gets none."],
];

const interfaceOptions = (() => {
  const values = { ...INTERFACE_OPTION_DEFAULTS };
  try {
    const stored = JSON.parse(localStorage.getItem(INTERFACE_OPTIONS_KEY) || "{}");
    for (const name of Object.keys(values)) {
      values[name] = typeof stored[name] === "boolean" ? stored[name] : values[name];
    }
  } catch (error) {
    console.warn("metabox: interface options ignored", error);
  }
  return values;
})();

function setInterfaceOption(name, value) {
  interfaceOptions[name] = value;
  storageSet(INTERFACE_OPTIONS_KEY, JSON.stringify(interfaceOptions));
}

// NOTE: A wave runs once over a panel that a command or a link has brought up, so that the eye finds it: a panel
// that was in front already shows no other change. The last press tells which of the two it was. A press inside
// a group of the dock or in the status bar is a link (navigation); the title bar, the activity bar, a key and
// everything else is a command (activation). Enter and Space press what has the focus, any other key is a key
// of a command. A click in a menu or in a popover leaves the press with what opened it. A panel in the group of
// the press gets no wave: the eye is there already. The wave starts at the side of the panel that faces the
// press, at the left one after a key. With the option waveStill only a panel that was in front already gets a
// wave, one that comes to the front shows itself: `before` is front() taken before the call. The layer lies over the group of
// the panel and is removed when it has run (workbench.css).
const panelWave = (() => {
  const LIMIT = 3000;
  const FRAME = "panel-wave-frame";
  const PRESS_KEYS = ["Enter", " "];
  let origin = null;

  function note(event) {
    const node = event.target;
    if ((event.type === "keydown" && !PRESS_KEYS.includes(event.key)) || !node || !node.closest) {
      origin = null;
      return;
    }
    if (node.closest(".menu, .popover")) {
      return;
    }
    const rect = node.getBoundingClientRect();
    const pointed = event.clientX > 0 || event.clientY > 0;
    origin = { view: node.ownerDocument.defaultView, bar: !!node.closest(".statusbar"),
      x: pointed ? event.clientX : rect.left + rect.width / 2, y: pointed ? event.clientY : rect.top + rect.height / 2,
      group: typeof dock !== "undefined" && dock && dock.groups.find((item) => item.element.contains(node)) || null };
  }

  function watch(view) {
    for (const type of ["click", "contextmenu", "keydown"]) {
      view.document.addEventListener(type, note, true);
    }
  }

  function face(rect, point) {
    const across = point.x < rect.left ? point.x - rect.left : point.x > rect.right ? point.x - rect.right : 0;
    const along = point.y < rect.top ? point.y - rect.top : point.y > rect.bottom ? point.y - rect.bottom : 0;
    if (across === 0 && along === 0) {
      return "left";
    }
    return Math.abs(across) >= Math.abs(along) ? across < 0 ? "left" : "right" : along < 0 ? "top" : "bottom";
  }

  function run(host, from) {
    for (const old of host.querySelectorAll(":scope > .panel-wave")) {
      old.remove();
    }
    const layer = host.ownerDocument.createElement("div");
    layer.className = `panel-wave from-${from}`;
    layer.setAttribute("aria-hidden", "true");
    layer.addEventListener("animationend", (event) => {
      if (event.animationName === FRAME) {
        layer.remove();
      }
    });
    host.append(layer);
    setTimeout(() => layer.remove(), LIMIT);
    return layer;
  }

  function front() {
    return dock.groups.filter((group) => group.api.isVisible).map((group) => group.activePanel);
  }

  // NOTE: The wave is drawn with the next frame: the dock has put the panel in its place by then.
  function play(panel, before) {
    const press = origin;
    const view = panel ? panel.group.element.ownerDocument.defaultView : null;
    if (!view || !interfaceOptions[press && (press.group || press.bar) ? "waveNavigation" : "waveActivation"] ||
      (interfaceOptions.waveStill && before && !before.includes(panel))) {
      return panel;
    }
    view.requestAnimationFrame(() => {
      const shown = dock.getPanel(panel.id);
      const group = shown ? shown.group : null;
      if (group && group.api.isVisible && !(press && press.group === group)) {
        run(group.element, press && press.view === view ? face(group.element.getBoundingClientRect(), press) : "left");
      }
    });
    return panel;
  }

  watch(window);
  return { front, play, run, watch };
})();

const workbench = (() => {
  const items = [
    { id: "market", icon: "graph-line", title: "Market Watch (Ctrl+Alt+1)", side: "market" },
    { id: "robots", icon: "robot", title: "Robots (Ctrl+Alt+2)", side: "robots" },
    { id: "tester", icon: "beaker", title: "Tester (Ctrl+Alt+3)", side: "tester" },
    { id: "data", icon: "database", title: "Test Data (Ctrl+Alt+4)", side: "data" },
    { id: "terminals", icon: "plug", title: "Terminals (Ctrl+Alt+5)", side: "terminals" },
    { id: "schemes", icon: "type-hierarchy-sub", title: "Schemes (Ctrl+Alt+7)", side: "schemes" },
    { id: "blocks", icon: "circuit-board", title: "Blocks (Ctrl+Alt+6)", side: "blocks" },
    { id: "inspector", icon: "list-tree", title: "Inspector (Ctrl+Alt+8)", side: "inspector" },
    { id: "spacer" },
    { id: "theme", icon: "color-mode", title: "Color Theme", menu: true },
    { id: "settings", icon: "settings-gear", title: "Settings (Ctrl+,)", command: "file.settings" },
  ];
  const ORDER_KEY = "metabox.activity.order";
  const buttons = new Map();
  const badges = new Map();
  const DOCK_EDGE = 14;
  const DOCK_SHARE = 0.2;
  const GROUP_EDGE = 0.25;
  let dragged = null;

  function openThemeMenu(button) {
    const rect = button.getBoundingClientRect();
    menus.context({ preventDefault() {}, stopPropagation() {}, clientX: rect.right + 4, clientY: rect.top },
      themeItems);
  }

  function refresh() {
    if (typeof dock === "undefined" || !dock || typeof sideView !== "function") {
      return;
    }
    for (const item of items) {
      if (item.side && buttons.has(item.id)) {
        buttons.get(item.id).classList.toggle("active", sideShown(item.side));
      }
    }
    const side = document.getElementById("toggle-sidebar");
    const panel = document.getElementById("toggle-panel");
    if (side && panel) {
      side.classList.toggle("active", sideOpen());
      panel.classList.toggle("active", !!bottomGroup());
    }
    if (badges.has("robots")) {
      const running = desk.model.instances.filter((worker) => worker.status === "running").length;
      badges.get("robots").textContent = running ? String(running) : "";
    }
  }

  // NOTE: The saved order names every item of the bar, the spacer too: a button dragged under the
  // spacer stays at the bottom. An item the saved order does not know keeps its usual neighbour.
  function ordered() {
    let saved = [];
    try {
      saved = JSON.parse(storageGet(ORDER_KEY) || "[]");
    } catch (error) {
      saved = [];
    }
    const result = (Array.isArray(saved) ? saved : []).map((id) => items.find((item) => item.id === id))
      .filter((item, index, list) => item && list.indexOf(item) === index);
    items.forEach((item, index) => {
      if (!result.includes(item)) {
        result.splice(index === 0 ? 0 : result.indexOf(items[index - 1]) + 1, 0, item);
      }
    });
    return result;
  }

  // NOTE: The item of the bar a dragged button would be put in front of, null for the end of the bar.
  function dropBefore(bar, event) {
    return [...bar.children].find((child) => {
      const rect = child.getBoundingClientRect();
      const middle = child.classList.contains("activity-spacer") ? rect.bottom : rect.top + rect.height / 2;
      return child !== dragged && event.clientY < middle;
    }) || null;
  }

  function markDrop(bar, target) {
    for (const child of bar.children) {
      child.classList.toggle("drop-before", child === target);
    }
    bar.classList.toggle("drop-end", !!dragged && target === null);
  }

  // NOTE: Where a dragged button of a side view would land in the dock: the group under the pointer and
  // the part of it (an edge puts the view next to the group, the middle and the tab strip put it among
  // the tabs), or with edges an edge of the whole dock. Returns null outside of the dock. The frame may
  // lie in a window of a dock group (popouts.js), which drops the tabs of a dragged window this way.
  function dropPlace(frame, x, y, edges) {
    const outer = frame.getBoundingClientRect();
    if (x < outer.left || x > outer.right || y < outer.top || y > outer.bottom) {
      return null;
    }
    const part = (rect, zone) => ({ zone,
      left: zone === "right" ? rect.left + rect.width / 2 : rect.left,
      top: zone === "bottom" ? rect.top + rect.height / 2 : rect.top,
      width: zone === "left" || zone === "right" ? rect.width / 2 : rect.width,
      height: zone === "top" || zone === "bottom" ? rect.height / 2 : rect.height });
    const edge = !edges ? "" : x - outer.left < DOCK_EDGE ? "left" : outer.right - x < DOCK_EDGE ? "right" :
      y - outer.top < DOCK_EDGE ? "top" : outer.bottom - y < DOCK_EDGE ? "bottom" : "";
    if (edge) {
      const strip = part(outer, edge);
      return { ...strip, group: null, width: edge === "left" || edge === "right" ? outer.width * DOCK_SHARE :
        strip.width, height: edge === "top" || edge === "bottom" ? outer.height * DOCK_SHARE : strip.height,
      left: edge === "right" ? outer.right - outer.width * DOCK_SHARE : strip.left,
      top: edge === "bottom" ? outer.bottom - outer.height * DOCK_SHARE : strip.top };
    }
    const node = frame.ownerDocument.elementFromPoint(x, y);
    const group = node ? dock.groups.find((item) => item.element.contains(node)) : null;
    if (!group) {
      return null;
    }
    const rect = group.element.getBoundingClientRect();
    const header = group.element.querySelector(".dv-tabs-and-actions-container");
    const across = (x - rect.left) / rect.width;
    const along = (y - rect.top) / rect.height;
    const zone = header && y <= header.getBoundingClientRect().bottom ? "center" : across < GROUP_EDGE ? "left" :
      across > 1 - GROUP_EDGE ? "right" : along < GROUP_EDGE ? "top" : along > 1 - GROUP_EDGE ? "bottom" : "center";
    return { ...part(rect, zone), group };
  }

  // NOTE: A button of a side view may be dropped on the dock: its view goes to that place (placeSide).
  // The dock library knows only its own tabs, so the drop and its mark are made here.
  function watchDock(frame) {
    const mark = element("div", "dock-drop");
    mark.hidden = true;
    document.body.append(mark);
    let place = null;
    const side = () => {
      const item = dragged ? items.find((entry) => entry.id === dragged.dataset.view) : null;
      return item && item.side ? item.side : "";
    };
    const show = (next) => {
      place = next;
      mark.hidden = !next;
      if (next) {
        Object.assign(mark.style, { left: `${next.left}px`, top: `${next.top}px`, width: `${next.width}px`,
          height: `${next.height}px` });
      }
    };
    frame.addEventListener("dragover", (event) => {
      if (!side()) {
        return;
      }
      show(dropPlace(frame, event.clientX, event.clientY, true));
      if (place) {
        event.preventDefault();
        event.stopPropagation();
        event.dataTransfer.dropEffect = "move";
      }
    }, true);
    frame.addEventListener("dragleave", (event) => {
      if (place && !dropPlace(frame, event.clientX, event.clientY, true)) {
        show(null);
      }
    }, true);
    frame.addEventListener("drop", (event) => {
      const view = side();
      const target = place;
      if (!view || !target) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      show(null);
      placeSide(view, target.group, target.zone);
      refresh();
    }, true);
    document.addEventListener("dragend", () => show(null));
  }

  function watchDrag(bar) {
    bar.addEventListener("dragstart", (event) => {
      const button = event.target.closest && event.target.closest(".activity-button");
      if (!button) {
        return;
      }
      dragged = button;
      button.classList.add("dragging");
      event.dataTransfer.effectAllowed = "move";
      event.dataTransfer.setData("text/plain", button.title);
    });
    bar.addEventListener("dragover", (event) => {
      if (dragged) {
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        markDrop(bar, dropBefore(bar, event));
      }
    });
    bar.addEventListener("dragleave", (event) => {
      if (!bar.contains(event.relatedTarget)) {
        markDrop(bar, undefined);
      }
    });
    bar.addEventListener("drop", (event) => {
      if (!dragged) {
        return;
      }
      event.preventDefault();
      bar.insertBefore(dragged, dropBefore(bar, event));
      storageSet(ORDER_KEY, JSON.stringify([...bar.children].map((child) => child.dataset.view)));
    });
    bar.addEventListener("dragend", () => {
      if (dragged) {
        dragged.classList.remove("dragging");
      }
      dragged = null;
      markDrop(bar, undefined);
    });
  }

  function create() {
    const bar = document.getElementById("activitybar");
    if (!bar || typeof dock === "undefined" || !dock) {
      return;
    }
    watchDrag(bar);
    watchDock(document.getElementById("dock"));
    for (const item of ordered()) {
      if (item.id === "spacer") {
        const spacer = element("div", "activity-spacer");
        spacer.dataset.view = item.id;
        bar.append(spacer);
        continue;
      }
      const button = element("button", "activity-button");
      button.type = "button";
      button.title = item.title;
      button.draggable = true;
      button.dataset.view = item.id;
      button.setAttribute("aria-label", item.title);
      button.append(element("span", `codicon codicon-${item.icon}`));
      if (item.id === "robots") {
        const badge = element("span", "activity-badge");
        badges.set(item.id, badge);
        button.append(badge);
      }
      button.addEventListener("click", () => {
        if (item.side) {
          toggleSide(item.side);
        } else if (item.menu) {
          openThemeMenu(button);
        } else {
          runCommand(item.command);
        }
        refresh();
      });
      buttons.set(item.id, button);
      bar.append(button);
    }
    dock.onDidAddPanel(refresh);
    dock.onDidRemovePanel(refresh);
    desk.on("robots", refresh);
    refresh();
  }

  const windowIcons = { minimize: "chrome-minimize", maximize: "chrome-maximize", restore: "chrome-restore",
    close: "chrome-close" };
  const edgeSize = 5;
  const noDrag = "button, input, select, textarea, a, [data-window-nodrag]";
  const noHold = "input, select, textarea, [contenteditable], [data-window-nodrag]";
  const holdDistance = 4;
  const hold = { pointer: -1, x: 0, y: 0, moving: false, swallow: false };
  let region = "none";

  function windowIcon(button, name) {
    button.replaceChildren(element("span", `codicon codicon-${windowIcons[name]}`));
  }

  function edgeAt(event, gui) {
    if (gui.maximized) {
      return "";
    }
    const vertical = event.clientY < edgeSize ? "n" : event.clientY >= window.innerHeight - edgeSize ? "s" : "";
    const horizontal = event.clientX < edgeSize ? "w" : event.clientX >= window.innerWidth - edgeSize ? "e" : "";
    return vertical + horizontal;
  }

  function setRegion(gui, name) {
    if (name === region) {
      return;
    }
    region = name;
    document.documentElement.dataset.windowEdge = name.length <= 2 && name !== "none" ? name : "";
    gui.post(`region:${name}`);
  }

  function trackRegion(gui, event) {
    const edge = edgeAt(event, gui);
    if (edge) {
      setRegion(gui, edge);
    } else if (event.target.closest && event.target.closest("[data-window-drag]") &&
      !event.target.closest(noDrag)) {
      setRegion(gui, "drag");
    } else if (holdTarget(event)) {
      setRegion(gui, "hold");
    } else {
      setRegion(gui, "none");
    }
  }

  function holdTarget(event) {
    const target = event.target;
    return !!(target.closest && target.closest("[data-window-drag]") && target.closest(noDrag) &&
      !target.closest(noHold));
  }

  // NOTE: A button of the title bar ("hold" region) stays a button for a click, but a press that
  // moves farther than holdDistance drags the window: the menu it opened is closed, the click that
  // follows is swallowed and the shell moves the window. Electron gets "drag:start:<dx>,<dy>" (the
  // way from the press) and "drag:end"; gui.c starts the move by itself on the same motion.
  function watchHold(gui) {
    const finish = () => {
      hold.pointer = -1;
      if (hold.moving) {
        hold.moving = false;
        gui.post("drag:end");
      }
    };
    document.addEventListener("pointerdown", (event) => {
      finish();
      hold.swallow = false;
      if (event.button === 0 && event.pointerType === "mouse" && holdTarget(event)) {
        hold.pointer = event.pointerId;
        hold.x = event.screenX;
        hold.y = event.screenY;
      }
    }, true);
    document.addEventListener("pointermove", (event) => {
      if (event.pointerId !== hold.pointer || hold.moving ||
        Math.hypot(event.screenX - hold.x, event.screenY - hold.y) < holdDistance) {
        return;
      }
      hold.moving = true;
      hold.swallow = true;
      try {
        event.target.setPointerCapture(event.pointerId);
      } catch {
        // NOTE: The element is gone; the shell still ends the move on pointerup or blur.
      }
      menus.closeAll();
      gui.post(`drag:start:${Math.round(event.screenX - hold.x)},${Math.round(event.screenY - hold.y)}`);
    }, true);
    document.addEventListener("pointerup", (event) => event.pointerId === hold.pointer && finish(), true);
    document.addEventListener("pointercancel", (event) => event.pointerId === hold.pointer && finish(), true);
    window.addEventListener("blur", finish);
    document.addEventListener("click", (event) => {
      if (hold.swallow) {
        hold.swallow = false;
        event.preventDefault();
        event.stopPropagation();
      }
    }, true);
  }

  function createWindowControls() {
    const gui = window.metaboxGui;
    const titlebar = document.querySelector(".titlebar");
    // NOTE: The WebView2 window on Windows keeps the system title bar with its own icon and name.
    if (!gui && window.chrome && window.chrome.webview) {
      document.documentElement.classList.add("system-titlebar");
    }
    if (!gui || !titlebar) {
      return;
    }
    document.documentElement.classList.add("gui");
    titlebar.dataset.windowDrag = "";
    const controls = element("div", "window-controls");
    const actions = [["minimize", "Minimize"], ["maximize", "Maximize"], ["close", "Close"]];
    const controlButtons = {};
    for (const [name, title] of actions) {
      const button = element("button", `window-control window-${name}`);
      button.type = "button";
      button.title = title;
      button.setAttribute("aria-label", title);
      windowIcon(button, name);
      button.addEventListener("click", () => gui.post(name));
      controlButtons[name] = button;
      controls.append(button);
    }
    titlebar.querySelector(".titlebar-right").append(controls);
    gui.listeners.push((maximized) => {
      document.documentElement.classList.toggle("maximized", maximized);
      windowIcon(controlButtons.maximize, maximized ? "restore" : "maximize");
      controlButtons.maximize.title = maximized ? "Restore" : "Maximize";
    });
    document.addEventListener("mousemove", (event) => trackRegion(gui, event), { passive: true });
    document.addEventListener("mouseover", (event) => trackRegion(gui, event), { passive: true });
    document.documentElement.addEventListener("mouseleave", () => setRegion(gui, "none"));
    watchHold(gui);
    gui.post("state");
  }

  function updateEdges(area) {
    area.classList.toggle("scrolled", area.scrollTop > 0);
    area.classList.toggle("more", area.scrollTop + area.clientHeight < area.scrollHeight - 1);
  }

  function watchEdges(area) {
    if (area.dataset.edges) {
      return;
    }
    area.dataset.edges = "true";
    const update = () => updateEdges(area);
    const resize = new ResizeObserver(update);
    const observe = () => {
      resize.disconnect();
      resize.observe(area);
      for (const child of area.children) {
        resize.observe(child);
      }
      update();
    };
    new MutationObserver(observe).observe(area, { childList: true, subtree: true, characterData: true });
    area.addEventListener("scroll", update, { passive: true });
    observe();
  }

  document.addEventListener("DOMContentLoaded", create);
  document.addEventListener("DOMContentLoaded", createWindowControls);
  return { refresh, watchEdges, dropPlace };
})();
