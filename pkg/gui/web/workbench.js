"use strict";

const MODERN_THEME = { gap: 0, dndOverlayMounting: "absolute", dndPanelOverlay: "group", dndTabIndicator: "line",
  dndOverlayBorder: "2px solid var(--dv-active-sash-color)" };

dockview.themeModernDark = { name: "modernDark", className: "dockview-theme-mb-dark", colorScheme: "dark",
  ...MODERN_THEME };
dockview.themeModernLight = { name: "modernLight", className: "dockview-theme-mb-light", colorScheme: "light",
  ...MODERN_THEME };

const workbench = (() => {
  const items = [
    { id: "market", icon: "graph-line", title: "Market Watch (Ctrl+Alt+1)", side: "market" },
    { id: "robots", icon: "robot", title: "Robots (Ctrl+Alt+2)", side: "robots" },
    { id: "tester", icon: "beaker", title: "Tester (Ctrl+Alt+3)", side: "tester" },
    { id: "data", icon: "database", title: "Test Data (Ctrl+Alt+4)", side: "data" },
    { id: "terminals", icon: "plug", title: "Terminals (Ctrl+Alt+5)", side: "terminals" },
    { id: "spacer" },
    { id: "theme", icon: "color-mode", title: "Color Theme", menu: true },
    { id: "settings", icon: "settings-gear", title: "Settings (Ctrl+,)", command: "file.settings" },
  ];
  const ORDER_KEY = "metabox.activity.order";
  const buttons = new Map();
  const badges = new Map();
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
    } else {
      setRegion(gui, "none");
    }
  }

  function createWindowControls() {
    const gui = window.metaboxGui;
    const titlebar = document.querySelector(".titlebar");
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
  return { refresh, watchEdges };
})();
