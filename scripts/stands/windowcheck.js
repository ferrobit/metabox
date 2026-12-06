"use strict";

// Stand: windows of dock groups in the Electron window (pkg/gui/web/popouts.js, pkg/gui/electron/main.js).
// Run under X11 (Xvfb + a window manager is enough) with xdotool installed:
//   Xvfb :99 -screen 0 2560x1600x24 & DISPLAY=:99 openbox & DISPLAY=:99 node scripts/stands/windowcheck.js
// Electron: METABOX_ELECTRON or `electron` on PATH; METABOX_SCALE=1.25 runs with that scale factor;
// --shots DIR writes a screenshot of the screen after every stage. The web UI is served from pkg/gui/web
// with the mocked API of the screenshot stand (scripts/stands/uishots/mock.js), the Go server is not needed.
// Checks: a tab dropped outside of the window gets a window of its own there; the window dragged by its
// tab strip over the main window docks its tab into the group under the cursor (middle: among the tabs,
// edge: next to the group); Ctrl held keeps it floating; a window dropped on another window joins it;
// a tab dragged from a window back into the main window docks there and the empty window closes; the
// theme follows the main window; the windows and their tabs come back after a restart.

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const http = require("node:http");
const os = require("node:os");
const path = require("node:path");
const { _electron } = require("playwright");
const mock = require("./uishots/mock");

const root = path.join(__dirname, "..", "..");
const web = path.join(root, "pkg/gui/web");
const shell = path.join(root, "pkg/gui/electron");
const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml",
  ".json": "application/json", ".ttf": "font/ttf", ".woff2": "font/woff2" };
const scale = Number(process.env.METABOX_SCALE) || 1;
const shots = process.argv.includes("--shots") ? process.argv[process.argv.indexOf("--shots") + 1] : "";
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
let failed = 0;
let shot = 0;

function serve() {
  const server = http.createServer((request, response) => {
    const url = new URL(request.url, "http://x");
    if (url.pathname.startsWith("/api/")) {
      const chunks = [];
      request.on("data", (chunk) => chunks.push(chunk));
      request.on("end", () => {
        const result = mock.respond(request.method, url, undefined, [], Buffer.concat(chunks).toString("utf8"));
        if (result === null) {
          return;
        } else if (result.body) {
          response.writeHead(result.status, { "Content-Type": "application/octet-stream",
            "X-Record-Fields": result.fields || "", "X-Source-Records": String(result.records || 0) });
          response.end(result.body);
        } else {
          response.writeHead(result.status, { "Content-Type": "application/json" });
          response.end(JSON.stringify(result.json === undefined ? {} : result.json));
        }
      });
      return;
    }
    const name = decodeURIComponent(url.pathname);
    const file = path.join(web, name === "/" ? "index.html" : name);
    if (!file.startsWith(web) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      response.writeHead(404);
      response.end("{}");
      return;
    }
    response.writeHead(200, { "Content-Type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(response);
  });
  return new Promise((resolve) => server.listen(0, "127.0.0.1", () => resolve(server)));
}

function electronPath() {
  if (process.env.METABOX_ELECTRON) {
    return process.env.METABOX_ELECTRON;
  }
  return execFileSync("sh", ["-c", "command -v electron"]).toString().trim();
}

function xdo(...args) {
  execFileSync("xdotool", args.map(String));
}

function check(name, ok, detail) {
  console.log(`${ok ? "ok  " : "FAIL"} ${name}${detail ? `: ${detail}` : ""}`);
  if (!ok) {
    failed++;
  }
}

function screenshot(name) {
  if (shots) {
    fs.mkdirSync(shots, { recursive: true });
    shot++;
    execFileSync("import", ["-window", "root", path.join(shots, `${String(shot).padStart(2, "0")}-${name}.png`)]);
  }
}

async function launch(url, profile) {
  const app = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "windowcheck-")), "app");
  fs.cpSync(shell, app, { recursive: true });
  const args = [app, `--metabox-url=${url}`, "--metabox-geometry=100,100,1100,700,0", `--metabox-profile=${profile}`];
  if (process.env.METABOX_SCALE) {
    args.unshift(`--force-device-scale-factor=${process.env.METABOX_SCALE}`);
  }
  if (process.getuid && process.getuid() === 0) {
    args.unshift("--no-sandbox");
  }
  const electron = await _electron.launch({ executablePath: electronPath(), args });
  const page = await electron.firstWindow();
  page.on("pageerror", (error) => console.log(`page error: ${error.message}`));
  await page.waitForSelector(".dv-tab");
  await sleep(1200);
  return { electron, page };
}

// NOTE: Points of the screen stay within 2048x1280, the screen of Xvfb 2560x1600 at the scale 1.25: a window
// placed past the edge of the screen is moved back by Chromium.

// NOTE: The state of the dock: where every panel is, the windows of dock groups and their screen boxes.
function layout(page) {
  return page.evaluate(() => {
    const groups = dock.groups.map((group) => ({ id: group.id, location: group.api.location.type,
      window: group.api.location.type === "popout" ? group.element.ownerDocument.defaultView.name : "main",
      panels: group.panels.map((panel) => panel.id) }));
    const windows = dock.getPopouts().map((entry) => ({ name: entry.window.name, x: entry.window.screenX,
      y: entry.window.screenY, width: entry.window.innerWidth, height: entry.window.innerHeight,
      panels: dock.groups.filter((group) => group.element.ownerDocument === entry.window.document)
        .flatMap((group) => group.panels.map((panel) => panel.id)),
      body: entry.window.document.body.className, title: entry.window.document.title }));
    const where = (id) => {
      const group = groups.find((item) => item.panels.includes(id));
      return group ? group.window : "";
    };
    return { groups, windows, where: Object.fromEntries(dock.panels.map((panel) => [panel.id, where(panel.id)])) };
  });
}

// NOTE: The screen point of an element (by default its middle) in whatever window it is: "group" is the
// group of the panel `inside`, "tab:<panel>" the tab of a panel.
function point(page, selector, inside, share) {
  return page.evaluate(({ selector, inside, share }) => {
    const node = selector === "group" ? dock.getPanel(inside).group.element :
      selector.startsWith("tab:") ? tabs.get(selector.slice(4)).element : document.querySelector(selector);
    const view = node.ownerDocument.defaultView;
    const rect = node.getBoundingClientRect();
    const [left, top] = share || [0.5, 0.5];
    return { x: view.screenX + rect.left + rect.width * left, y: view.screenY + rect.top + rect.height * top };
  }, { selector, inside, share });
}

function screen(where) {
  return { x: Math.round(where.x * scale), y: Math.round(where.y * scale) };
}

async function drag(from, to, options) {
  const start = screen(from);
  const end = screen(to);
  xdo("mousemove", start.x, start.y);
  await sleep(150);
  if (options && options.ctrl) {
    xdo("keydown", "ctrl");
  }
  xdo("mousedown", 1);
  await sleep(120);
  const steps = 30;
  for (let index = 1; index <= steps; index++) {
    xdo("mousemove", Math.round(start.x + (end.x - start.x) * index / steps),
      Math.round(start.y + (end.y - start.y) * index / steps));
    await sleep(20);
  }
  await sleep(250);
  if (options && options.shot) {
    screenshot(options.shot);
  }
  xdo("mouseup", 1);
  if (options && options.ctrl) {
    xdo("keyup", "ctrl");
  }
  await sleep(900);
}

// NOTE: The empty part of the tab strip of the window that holds the panel: the window is dragged by it.
function grip(page, panel) {
  return page.evaluate((id) => {
    const group = dock.getPanel(id).group;
    const view = group.element.ownerDocument.defaultView;
    const strip = group.element.querySelector(".dv-void-container").getBoundingClientRect();
    return { x: view.screenX + strip.left + Math.min(40, strip.width / 2), y: view.screenY + strip.top + strip.height / 2 };
  }, panel);
}

async function main() {
  const server = await serve();
  const url = `http://127.0.0.1:${server.address().port}/`;
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), "windowcheck-profile-"));
  let { electron, page } = await launch(url, profile);
  const windowCount = () => electron.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows().length);
  screenshot("start");
  {
    const from = await point(page, "tab:orders");
    await drag(from, { x: 1300, y: 300 });
    const state = await layout(page);
    const box = state.windows[0];
    check("a tab dropped outside gets a window", state.windows.length === 1 && state.where.orders !== "main" &&
      await windowCount() === 2, JSON.stringify(state.windows));
    check("the window opens under the cursor", !!box && Math.abs(box.x - 1240) <= 24 && Math.abs(box.y - 284) <= 24,
      box ? `${box.x},${box.y}` : "no window");
    check("the window follows the theme", !!box && box.body.includes("dockview-theme-"), box ? box.body : "");
    check("the window has the title of its tab", !!box && box.title.startsWith("Orders"), box ? box.title : "");
    screenshot("tab-out");
  }
  {
    const before = (await layout(page)).windows[0];
    const from = await grip(page, "orders");
    const to = { x: 600, y: 400 };
    await drag(from, to, { ctrl: true });
    const state = await layout(page);
    const box = state.windows[0];
    check("Ctrl keeps a window dragged over the main window floating", state.windows.length === 1 &&
      state.where.orders !== "main");
    check("the dragged window moves with the cursor", !!box && Math.abs(box.x - before.x - (to.x - from.x)) <= 8 &&
      Math.abs(box.y - before.y - (to.y - from.y)) <= 8, box ? `${before.x},${before.y} -> ${box.x},${box.y}` : "no window");
    screenshot("ctrl-floating");
  }
  {
    const target = await point(page, "group", "home");
    const homeGroup = (await layout(page)).groups.find((group) => group.panels.includes("home")).id;
    await drag(await grip(page, "orders"), target, { shot: "dragging-center" });
    const state = await layout(page);
    const group = state.groups.find((item) => item.panels.includes("orders"));
    check("a window dropped on the middle of a group joins its tabs", state.windows.length === 0 &&
      !!group && group.id === homeGroup && await windowCount() === 1, JSON.stringify(state.groups));
    screenshot("docked-center");
  }
  {
    await drag(await point(page, "tab:orders"), { x: 1300, y: 900 });
    const target = await point(page, "group", "home", [0.92, 0.5]);
    await drag(await grip(page, "orders"), target, { shot: "dragging-edge" });
    const state = await layout(page);
    const group = state.groups.find((item) => item.panels.includes("orders"));
    const home = state.groups.find((item) => item.panels.includes("home"));
    const sides = await page.evaluate(() => {
      const left = dock.getPanel("home").group.element.getBoundingClientRect();
      const right = dock.getPanel("orders").group.element.getBoundingClientRect();
      return { home: left.left, orders: right.left };
    });
    check("a window dropped on the right edge of a group splits it", state.windows.length === 0 && !!group &&
      group.location === "grid" && group.id !== home.id && sides.orders > sides.home, JSON.stringify(sides));
    screenshot("docked-edge");
  }
  {
    await drag(await point(page, "tab:history"), { x: 1250, y: 250 });
    await drag(await point(page, "tab:journal"), { x: 1300, y: 900 });
    let state = await layout(page);
    check("two tabs dropped apart get two windows", state.windows.length === 2 && state.where.history !==
      state.where.journal, JSON.stringify(state.windows));
    await drag(await grip(page, "journal"), await point(page, "group", "history"));
    state = await layout(page);
    check("a window dropped on another window joins it", state.windows.length === 1 &&
      state.where.history === state.where.journal && state.where.history !== "main", JSON.stringify(state.windows));
    screenshot("joined");
  }
  {
    await page.evaluate(() => applyTheme("themeModernLight"));
    await sleep(400);
    let state = await layout(page);
    check("the window follows a change of the theme", state.windows.length === 1 &&
      state.windows[0].body.includes("mb-light"), state.windows[0] && state.windows[0].body);
    await page.evaluate(() => applyTheme("themeModernDark"));
    await sleep(400);
    state = await layout(page);
    check("the window follows the theme back", state.windows[0].body.includes("mb-dark"), state.windows[0].body);
  }
  {
    await page.evaluate(() => {
      const panel = dock.getPanel("side:market");
      return popouts.detach(panel);
    });
    await sleep(1200);
    const state = await layout(page);
    check("Move to New Window opens a window", state.windows.length === 2 && state.where["side:market"] !== "main",
      JSON.stringify(state.windows));
    screenshot("two-windows");
  }
  const saved = await layout(page);
  await electron.close();
  await sleep(800);
  ({ electron, page } = await launch(url, profile));
  await sleep(1500);
  {
    const state = await layout(page);
    const same = saved.windows.every((before) => state.windows.some((after) =>
      after.panels.join() === before.panels.join() && Math.abs(after.x - before.x) <= 24 &&
      Math.abs(after.y - before.y) <= 24 && Math.abs(after.width - before.width) <= 8 &&
      Math.abs(after.height - before.height) <= 8));
    check("the windows come back after a restart", state.windows.length === saved.windows.length && same,
      `${JSON.stringify(saved.windows.map((item) => [item.panels, item.x, item.y, item.width, item.height]))} -> ` +
      JSON.stringify(state.windows.map((item) => [item.panels, item.x, item.y, item.width, item.height])));
    const rows = await page.evaluate(() => {
      const panel = dock.getPanel("side:market");
      return panel ? panel.group.element.querySelectorAll(".quote-row").length : -1;
    });
    check("a window shows its content after a restart", rows > 0, `${rows} quote rows`);
    check("the windows open as separate windows", await windowCount() === 1 + state.windows.length);
    screenshot("restored");
  }
  {
    // NOTE: The window of Market Watch lies over the left part of the main window.
    const target = await point(page, "group", "home", [0.85, 0.5]);
    await drag(await point(page, "tab:side:market"), target);
    const state = await layout(page);
    check("a tab dragged from a window into the main window docks there", state.where["side:market"] === "main" &&
      state.windows.length === 1, JSON.stringify(state.where));
    check("the emptied window closes", await windowCount() === 2);
    screenshot("tab-back");
  }
  {
    await page.evaluate(() => popouts.dockBack(dock.getPanel("history")));
    await sleep(600);
    await page.evaluate(() => popouts.dockBack(dock.getPanel("journal")));
    await sleep(900);
    const state = await layout(page);
    check("Move to Main Window brings tabs back", state.windows.length === 0 && state.where.history === "main" &&
      state.where.journal === "main" && await windowCount() === 1, JSON.stringify(state.where));
  }
  await electron.close();
  server.close();
  console.log(failed ? `${failed} check(s) failed` : "all checks passed");
  process.exit(failed ? 1 : 0);
}

main().catch((error) => {
  console.error(error);
  process.exit(2);
});
