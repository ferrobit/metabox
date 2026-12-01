"use strict";

const { app, BrowserWindow, dialog, ipcMain, nativeTheme, screen, shell } = require("electron");
const fs = require("node:fs");
const path = require("node:path");

const GEOMETRY_MARKER = "metabox-geometry";
const MINIMUM_SIZE = 320;
const POPOUT_MINIMUM_WIDTH = 240;
const POPOUT_MINIMUM_HEIGHT = 120;
const DRAG_PERIOD = 8;
const MAIN_NAME = "main";

function option(name, fallback) {
  const prefix = `--metabox-${name}=`;
  const found = process.argv.find((item) => item.startsWith(prefix));
  return found === undefined ? fallback : found.slice(prefix.length);
}

function parseGeometry(text) {
  const [x, y, width, height, maximized] = text.split(",").map((item) => Number.parseInt(item, 10));
  const result = { x: -1, y: -1, width: 1280, height: 800, maximized: maximized === 1 };
  if (Number.isFinite(width) && Number.isFinite(height) && width >= MINIMUM_SIZE && height >= MINIMUM_SIZE) {
    result.width = width;
    result.height = height;
  }
  if (Number.isFinite(x) && Number.isFinite(y)) {
    result.x = x;
    result.y = y;
  }
  return result;
}

const url = option("url", "http://127.0.0.1:8800/");
const origin = new URL(url).origin;
const title = option("title", "MetaBox");
const icon = option("icon", "");
const profile = option("profile", "");
const geometry = parseGeometry(option("geometry", ""));
let window = null;
let closed = null;
let drag = null;
const dragSizes = new WeakMap();
// NOTE: The windows of the program that take part in docking: the main window and the windows of
// dock groups (pkg/gui/web/popout.html), by name: "main" or the frame name the page opened it with.
// Dialog windows are not among them. The order of focus stands for the order on the screen.
const named = new Map();
const focusOrder = [];

if (profile) {
  app.setPath("userData", profile);
}
app.setName("metabox");
// NOTE: The page follows prefers-color-scheme until the user picks a theme; then it sends
// "theme:dark" or "theme:light" so the window border on Windows matches the picked theme.
nativeTheme.themeSource = "system";

function sameOrigin(target) {
  try {
    return new URL(target).origin === origin;
  } catch {
    return false;
  }
}

function openOutside(target) {
  if (/^https?:/.test(target)) {
    shell.openExternal(target).catch(() => {});
  }
}

function sendState(target) {
  if (target && !target.isDestroyed()) {
    target.webContents.send("metabox:state", target.isMaximized());
  }
}

function toggleMaximize(target) {
  if (target.isMaximized()) {
    target.unmaximize();
  } else {
    target.maximize();
  }
}

function track(target, name) {
  named.set(target, name);
  focusOrder.unshift(target);
  target.on("focus", () => {
    const index = focusOrder.indexOf(target);
    if (index > 0) {
      focusOrder.splice(index, 1);
      focusOrder.unshift(target);
    }
  });
  target.on("blur", () => {
    if (drag && drag.window === target) {
      stopDrag(false);
    }
  });
  for (const event of ["maximize", "unmaximize", "restore", "enter-full-screen", "leave-full-screen"]) {
    target.on(event, () => sendState(target));
  }
  target.on("closed", () => {
    named.delete(target);
    focusOrder.splice(focusOrder.indexOf(target), 1);
  });
}

// NOTE: The window of the program under a point of the screen, the one in front when windows
// overlap, and the point inside it. The dragged window itself is skipped.
function windowAt(point, skip) {
  for (const target of focusOrder) {
    if (target === skip || target.isDestroyed() || !target.isVisible() || target.isMinimized()) {
      continue;
    }
    const bounds = target.getContentBounds();
    if (point.x >= bounds.x && point.x < bounds.x + bounds.width && point.y >= bounds.y &&
      point.y < bounds.y + bounds.height) {
      return { name: named.get(target), x: point.x - bounds.x, y: point.y - bounds.y };
    }
  }
  return { name: "", x: 0, y: 0 };
}

// NOTE: All the logic of the dock lives in the page of the main window: it gets where a dragged
// window of a dock group is and decides where its tabs go when it is dropped.
function sendDock(phase, point) {
  if (!window || window.isDestroyed() || !drag || drag.window === window) {
    return;
  }
  const place = windowAt(point, drag.window);
  window.webContents.send("metabox:dock", { phase, source: named.get(drag.window) || "", target: place.name,
    x: place.x, y: place.y });
}

// NOTE: A press on a button of the title bar that starts to move drags the window by hand: the
// button keeps its click, which -webkit-app-region: drag would swallow. The window follows the
// cursor until the page sends "drag:end" or loses the focus; "drag:start:<dx>,<dy>" tells how far
// the cursor went from the press before the move started, so the window catches up with it.
// A maximized window is restored first and keeps the cursor at the same share of its width.
// NOTE: setPosition grows the window by a few pixels on every call under a fractional scale
// factor (Chromium converts the size to pixels and back), so every step sets the size it had.
// The size read back may still differ by a pixel, so a size that close to the last drag is
// taken as that size: many drags do not add up.
// NOTE: A window of a dock group is dragged the same way; on every step the page of the main window
// learns which window of the program is under the cursor ("metabox:dock" move), and on "drag:end"
// where the window was dropped (drop). A drag that ends without the page (blur) is cancelled.
function startDrag(target, moved) {
  stopDrag(false);
  const [movedX, movedY] = moved.split(",").map((item) => Number.parseInt(item, 10) || 0);
  const now = screen.getCursorScreenPoint();
  const cursor = { x: now.x - movedX, y: now.y - movedY };
  let [x, y] = target.getPosition();
  const maximized = target.isMaximized();
  const size = maximized ? target.getNormalBounds() : target.getBounds();
  let dragSize = dragSizes.get(target);
  if (!dragSize || Math.abs(size.width - dragSize.width) > 2 || Math.abs(size.height - dragSize.height) > 2) {
    dragSize = { width: size.width, height: size.height };
    dragSizes.set(target, dragSize);
  }
  if (maximized) {
    const bounds = target.getBounds();
    const normal = target.getNormalBounds();
    const share = bounds.width > 0 ? (cursor.x - bounds.x) / bounds.width : 0.5;
    x = Math.round(cursor.x - share * normal.width);
    y = cursor.y - Math.min(cursor.y - bounds.y, normal.height - 1);
    target.unmaximize();
  }
  const offset = { x: cursor.x - x, y: cursor.y - y };
  let last = null;
  drag = { window: target, timer: null };
  drag.timer = setInterval(() => {
    if (target.isDestroyed()) {
      stopDrag(false);
      return;
    }
    const point = screen.getCursorScreenPoint();
    if (last && last.x === point.x && last.y === point.y) {
      return;
    }
    last = point;
    target.setBounds({ x: point.x - offset.x, y: point.y - offset.y, ...dragSize });
    sendDock("move", point);
  }, DRAG_PERIOD);
}

function stopDrag(drop) {
  if (!drag) {
    return;
  }
  clearInterval(drag.timer);
  if (!drag.window.isDestroyed()) {
    sendDock(drop ? "drop" : "cancel", screen.getCursorScreenPoint());
  }
  drag = null;
}

// NOTE: A dialog of the page gets a window of its own (pkg/gui/web/dialog.html): a modal child of
// the window it was opened from, with the system title bar. The page gives its size and place.
function dialogWindow(target) {
  try {
    return sameOrigin(target) && new URL(target).pathname === "/dialog.html";
  } catch {
    return false;
  }
}

function popoutWindow(target) {
  try {
    return sameOrigin(target) && new URL(target).pathname === "/popout.html";
  } catch {
    return false;
  }
}

// NOTE: A dock group dragged out of the window gets a window of its own (pkg/gui/web/popout.html):
// frameless like the main window, its tab strip is the title bar. It belongs to the main window, so
// it stays above it like a tool window of an IDE and goes away with it. The page gives its place.
function popoutOptions() {
  const options = { parent: window, frame: false, show: true, minWidth: POPOUT_MINIMUM_WIDTH,
    minHeight: POPOUT_MINIMUM_HEIGHT, fullscreenable: false, autoHideMenuBar: true,
    backgroundColor: nativeTheme.shouldUseDarkColors ? "#181818" : "#f8f8f8",
    webPreferences: { preload: path.join(__dirname, "preload.js"), contextIsolation: false, nodeIntegration: false,
      sandbox: false, spellcheck: false } };
  if (icon) {
    options.icon = icon;
  }
  return options;
}

function watchPopout(child, name) {
  track(child, name);
  child.webContents.setWindowOpenHandler(({ url: target }) => {
    openOutside(target);
    return { action: "deny" };
  });
  child.webContents.on("will-navigate", (event, target) => {
    if (!popoutWindow(target)) {
      event.preventDefault();
      openOutside(target);
    }
  });
}

function dialogOptions() {
  const focused = BrowserWindow.getFocusedWindow();
  const options = { parent: focused && !focused.isDestroyed() ? focused : window, modal: true, show: true,
    useContentSize: true, minimizable: false, maximizable: false, fullscreenable: false, autoHideMenuBar: true,
    backgroundColor: nativeTheme.shouldUseDarkColors ? "#181818" : "#f8f8f8",
    webPreferences: { contextIsolation: false, nodeIntegration: false, sandbox: false, spellcheck: false } };
  if (icon) {
    options.icon = icon;
  }
  return options;
}

function createWindow() {
  const options = { title, width: geometry.width, height: geometry.height, minWidth: MINIMUM_SIZE,
    minHeight: MINIMUM_SIZE, frame: false, show: false,
    backgroundColor: nativeTheme.shouldUseDarkColors ? "#181818" : "#f8f8f8",
    webPreferences: { preload: path.join(__dirname, "preload.js"), contextIsolation: false, nodeIntegration: false,
      sandbox: false, spellcheck: false } };
  if (icon) {
    options.icon = icon;
  }
  if (geometry.x !== -1 || geometry.y !== -1) {
    options.x = geometry.x;
    options.y = geometry.y;
  }
  window = new BrowserWindow(options);
  window.removeMenu();
  if (geometry.maximized) {
    window.maximize();
  }
  window.once("ready-to-show", () => window.show());
  track(window, MAIN_NAME);
  window.on("close", () => {
    stopDrag(false);
    const bounds = window.getNormalBounds();
    closed = { ...bounds, maximized: window.isMaximized() };
  });
  window.webContents.setWindowOpenHandler(({ url: target }) => {
    if (dialogWindow(target)) {
      return { action: "allow", overrideBrowserWindowOptions: dialogOptions() };
    }
    if (popoutWindow(target)) {
      return { action: "allow", overrideBrowserWindowOptions: popoutOptions() };
    }
    openOutside(target);
    return { action: "deny" };
  });
  window.webContents.on("did-create-window", (child, details) => {
    child.removeMenu();
    if (popoutWindow(details.url)) {
      watchPopout(child, details.frameName);
      return;
    }
    // NOTE: modal alone does not block the parent under every window manager (Wayland).
    // NOTE: KWin may still raise the parent above the dialog when it is clicked, so a parent that
    // gets the focus hands it to its dialog at once.
    const parent = child.getParentWindow();
    if (parent && !parent.isDestroyed()) {
      const raise = () => {
        if (!child.isDestroyed()) {
          child.moveTop();
          child.focus();
        }
      };
      parent.setEnabled(false);
      parent.on("focus", raise);
      child.once("closed", () => {
        if (!parent.isDestroyed()) {
          parent.removeListener("focus", raise);
          parent.setEnabled(true);
          parent.focus();
        }
      });
    }
    child.webContents.setWindowOpenHandler(({ url: target }) => {
      openOutside(target);
      return { action: "deny" };
    });
    child.webContents.on("will-navigate", (event, target) => {
      if (!dialogWindow(target)) {
        event.preventDefault();
        openOutside(target);
      }
    });
  });
  window.webContents.on("will-navigate", (event, target) => {
    if (!sameOrigin(target)) {
      event.preventDefault();
      openOutside(target);
    }
  });
  window.loadURL(url);
}

ipcMain.on("metabox:command", (event, name) => {
  const target = BrowserWindow.fromWebContents(event.sender);
  if (!target || !named.has(target)) {
    return;
  }
  if (name.startsWith("drag:start:")) {
    startDrag(target, name.slice(11));
    return;
  }
  switch (name) {
    case "minimize":
      target.minimize();
      break;
    case "maximize":
      toggleMaximize(target);
      break;
    case "close":
      target.close();
      break;
    case "state":
      sendState(target);
      break;
    case "drag:end":
      stopDrag(true);
      break;
    case "theme:system":
    case "theme:dark":
    case "theme:light":
      nativeTheme.themeSource = name.slice(6);
      break;
  }
});

// NOTE: Where a tab dragged out of the dock was dropped: the point of the screen, the window of the
// program there ("" outside of them all: the page gives the tab a window of its own) and the point
// inside that window.
ipcMain.handle("metabox:cursor", () => {
  const point = screen.getCursorScreenPoint();
  const place = windowAt(point, null);
  return { x: point.x, y: point.y, window: place.name, clientX: place.x, clientY: place.y };
});

ipcMain.handle("metabox:choose", async (event, kind, start) => {
  const folder = kind === "folder";
  const result = await dialog.showOpenDialog(window, { title: folder ? "Choose Folder" : "Choose File",
    defaultPath: start || undefined, properties: folder ? ["openDirectory", "createDirectory"] : ["openFile"] });
  return result.canceled || result.filePaths.length === 0 ? null : result.filePaths[0];
});

// NOTE: The page cannot write a file where the user wants it: the save dialog of the system asks,
// this process writes the text there and answers with the path, or null when the user cancels.
// A name typed without an extension gets the one of the proposed name.
ipcMain.handle("metabox:save", async (event, name, text, folder, kind) => {
  const owner = BrowserWindow.fromWebContents(event.sender) || window;
  const extension = path.extname(name);
  const filters = extension ? [{ name: kind || `${extension.slice(1).toUpperCase()} Files`,
    extensions: [extension.slice(1)] }, { name: "All Files", extensions: ["*"] }] : [];
  const result = await dialog.showSaveDialog(owner, { title: "Save File", filters,
    defaultPath: path.join(folder || app.getPath("documents"), name),
    properties: ["createDirectory", "showOverwriteConfirmation"] });
  if (result.canceled || !result.filePath) {
    return null;
  }
  const target = path.extname(result.filePath) ? result.filePath : result.filePath + extension;
  await fs.promises.writeFile(target, text);
  return target;
});

function report(text) {
  try {
    fs.writeSync(1, text);
  } catch {
    // NOTE: metabox is gone (killed or restarted), nobody reads the geometry any more.
  }
}

function quit(reason) {
  process.stderr.write(`metabox: ${reason}, quitting\n`);
  app.quit();
}

function alive(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch (error) {
    return error.code === "EPERM";
  }
}

function watchParent(watch) {
  if (watch === "stdin") {
    process.stdin.on("end", () => quit("stdin closed"));
    process.stdin.on("error", (error) => quit(`stdin failed: ${error.message}`));
    process.stdin.resume();
  } else if (watch.startsWith("pid:")) {
    // NOTE: Windows gives Electron no usable stdin pipe, so the parent process is polled.
    const pid = Number.parseInt(watch.slice(4), 10);
    if (Number.isInteger(pid) && pid > 0) {
      setInterval(() => {
        if (!alive(pid)) {
          quit(`process ${pid} exited`);
        }
      }, 1000);
    }
  }
}

app.on("window-all-closed", () => {
  if (closed) {
    report(`${GEOMETRY_MARKER} ${closed.x} ${closed.y} ${closed.width} ${closed.height} ` +
      `${closed.maximized ? 1 : 0}\n`);
  }
  app.quit();
});

process.stdout.on("error", () => {});
process.stderr.on("error", () => {});
watchParent(option("watch", ""));

app.whenReady().then(createWindow);
