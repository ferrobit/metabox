"use strict";

const { ipcRenderer } = require("electron");

// NOTE: The same bridge as the WebKitGTK window. Resize edges and dragging of the empty title bar
// are handled by Chromium itself, so "region:" messages are dropped and the title bar gets
// -webkit-app-region instead. Buttons of the title bar stay clickable (no-drag); a press that moves
// on them sends "drag:start:<dx>,<dy>" and "drag:end" (workbench.js), and main.js moves the window.
const DRAG_STYLE = ".titlebar[data-window-drag] { -webkit-app-region: drag; }" +
  ".titlebar button, .titlebar input, .titlebar select, .titlebar textarea, .titlebar a," +
  ".titlebar [data-window-nodrag], dialog, .menu, [class*=\"popover\"] { -webkit-app-region: no-drag; }";

window.metaboxGui = {
  engine: "electron",
  versions: { electron: process.versions.electron, chrome: process.versions.chrome,
    node: process.versions.node, v8: process.versions.v8 },
  maximized: false,
  listeners: [],
  dockListeners: [],
  post(message) {
    const text = String(message);
    if (text.startsWith("region:")) {
      return;
    }
    ipcRenderer.send("metabox:command", text);
  },
  onState(maximized) {
    this.maximized = !!maximized;
    for (const listener of this.listeners) {
      listener(this.maximized);
    }
  },
  // NOTE: Only the main window gets these: where a dragged window of a dock group is (main.js).
  onDock(info) {
    for (const listener of this.dockListeners) {
      listener(info);
    }
  },
  cursor() {
    return ipcRenderer.invoke("metabox:cursor");
  },
  chooseFolder(start) {
    return ipcRenderer.invoke("metabox:choose", "folder", start || "");
  },
  chooseFile(start) {
    return ipcRenderer.invoke("metabox:choose", "file", start || "");
  },
  saveFile(name, text, folder, kind) {
    return ipcRenderer.invoke("metabox:save", String(name), String(text), folder || "", kind || "");
  },
};

ipcRenderer.on("metabox:state", (event, maximized) => window.metaboxGui.onState(maximized));
ipcRenderer.on("metabox:dock", (event, info) => window.metaboxGui.onDock(info));

window.addEventListener("DOMContentLoaded", () => {
  const style = document.createElement("style");
  style.textContent = DRAG_STYLE;
  document.head.append(style);
});
