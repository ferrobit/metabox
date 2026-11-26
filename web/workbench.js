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

  document.addEventListener("DOMContentLoaded", create);
  return { refresh };
})();
