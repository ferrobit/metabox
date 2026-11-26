"use strict";

dockview.themeArcPlus = {
  name: "arcPlus",
  className: "dockview-theme-arc-plus",
  colorScheme: "dark",
  gap: 4,
  dndOverlayMounting: "absolute",
  dndPanelOverlay: "group",
  dndTabIndicator: "line",
  dndOverlayBorder: "2px solid var(--dv-active-sash-color)",
};

const workbench = (() => {
  const icons = {
    navigator: '<path d="M3 5.5h6l2 2h10v12H3z"/><path d="M3 9.5h18"/>',
    search: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l6 6"/>',
    importDisk: '<path d="M12 3v11M7.5 9.5L12 14l4.5-4.5"/><path d="M4 15v5h16v-5"/>',
    importSymbol: '<path d="M14 3H6v18h12V7z"/><path d="M14 3v4h4"/><path d="M12 10v7M9 14l3 3 3-3"/>',
    dictionary: '<path d="M5 4h11a3 3 0 0 1 3 3v13H8a3 3 0 0 1-3-3z"/><path d="M5 17a3 3 0 0 1 3-3h11"/>' +
      '<path d="M9 8h6"/>',
    output: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M12 15h5"/>',
    theme: '<circle cx="12" cy="12" r="8.5"/><path d="M12 3.5v17A8.5 8.5 0 0 0 12 3.5z" fill="currentColor"/>',
    welcome: '<circle cx="12" cy="12" r="8.5"/><path d="M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.6.3-1 .8-1 1.5v.7"/>' +
      '<path d="M12 17v.5"/>',
  };
  const items = [
    { id: "navigator", icon: "navigator", title: "Navigator (Ctrl+B)", panel: "navigator" },
    { id: "search", icon: "search", title: "Command Palette (F1)", command: "view.palette" },
    { id: "importDisk", icon: "importDisk", title: "Import from Disk (Ctrl+Alt+F)", command: "file.importDisk" },
    { id: "importSymbol", icon: "importSymbol", title: "Import Symbol (Ctrl+Alt+I)", command: "file.importSymbol" },
    { id: "dictionary", icon: "dictionary", title: "Symbol Dictionary (Ctrl+Alt+D)", command: "tools.dictionary" },
    { id: "output", icon: "output", title: "Output (Ctrl+Alt+O)", panel: "output" },
    { id: "spacer" },
    { id: "welcome", icon: "welcome", title: "Welcome and Shortcuts", command: "view.welcome" },
    { id: "theme", icon: "theme", title: "Color Theme", menu: true },
  ];
  const buttons = new Map();

  function svg(name) {
    return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" ` +
      `stroke-linecap="round" stroke-linejoin="round">${icons[name]}</svg>`;
  }

  function togglePanel(id) {
    const panel = dock.getPanel(id);
    if (panel) {
      panel.api.close();
    } else {
      showUnique(id);
    }
  }

  function openThemeMenu(button) {
    const rect = button.getBoundingClientRect();
    menus.context({ preventDefault() {}, stopPropagation() {}, clientX: rect.right + 4, clientY: rect.top },
      themeItems);
  }

  function refresh() {
    for (const item of items) {
      if (item.panel && buttons.has(item.id)) {
        buttons.get(item.id).classList.toggle("active", !!dock.getPanel(item.panel));
      }
    }
  }

  function create() {
    const bar = document.getElementById("activitybar");
    if (!bar || typeof dock === "undefined" || !dock) {
      return;
    }
    for (const item of items) {
      if (item.id === "spacer") {
        bar.append(element("div", "activity-spacer"));
        continue;
      }
      const button = element("button", "activity-button");
      button.type = "button";
      button.title = item.title;
      button.setAttribute("aria-label", item.title);
      button.innerHTML = svg(item.icon);
      button.addEventListener("click", () => {
        if (item.panel) {
          togglePanel(item.panel);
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
    dock.onDidLayoutChange(refresh);
    dock.onDidAddPanel(refresh);
    dock.onDidRemovePanel(refresh);
    refresh();
  }

  const windowIcons = {
    minimize: '<path d="M3 8.5h10"/>',
    maximize: '<rect x="3.5" y="3.5" width="9" height="9"/>',
    restore: '<rect x="3.5" y="5.5" width="7" height="7"/><path d="M5.5 5.5v-2h7v7h-2"/>',
    close: '<path d="M3.5 3.5l9 9M12.5 3.5l-9 9"/>',
  };
  const edgeSize = 5;
  const noDrag = "button, input, select, textarea, a, [data-window-nodrag]";
  let region = "none";

  function windowSvg(name) {
    return `<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1">${windowIcons[name]}</svg>`;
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
      button.innerHTML = windowSvg(name);
      button.addEventListener("click", () => gui.post(name));
      controlButtons[name] = button;
      controls.append(button);
    }
    titlebar.append(controls);
    gui.listeners.push((maximized) => {
      document.documentElement.classList.toggle("maximized", maximized);
      controlButtons.maximize.innerHTML = windowSvg(maximized ? "restore" : "maximize");
      controlButtons.maximize.title = maximized ? "Restore" : "Maximize";
    });
    document.addEventListener("mousemove", (event) => trackRegion(gui, event), { passive: true });
    document.addEventListener("mouseover", (event) => trackRegion(gui, event), { passive: true });
    document.documentElement.addEventListener("mouseleave", () => setRegion(gui, "none"));
    gui.post("state");
  }

  function closeDialog(dialog) {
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

  function addDialogClose(dialog) {
    let button = dialog.querySelector(":scope > .dialog-close");
    if (!button) {
      button = element("button", "icon-button dialog-close");
      button.type = "button";
      button.title = "Close (Escape)";
      button.setAttribute("aria-label", "Close");
      button.innerHTML = windowSvg("close");
      button.addEventListener("click", () => closeDialog(dialog));
    }
    if (dialog.lastElementChild !== button) {
      dialog.append(button);
    }
  }

  function watchDialogs() {
    document.querySelectorAll("dialog").forEach(addDialogClose);
    document.querySelectorAll("dialog .settings-page").forEach(watchEdges);
    new MutationObserver((records) => {
      for (const record of records) {
        for (const node of record.addedNodes) {
          if (node instanceof HTMLDialogElement) {
            addDialogClose(node);
            node.querySelectorAll(".settings-page").forEach(watchEdges);
          }
        }
      }
    }).observe(document.body, { childList: true });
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
  document.addEventListener("DOMContentLoaded", watchDialogs);
  return { refresh };
})();
