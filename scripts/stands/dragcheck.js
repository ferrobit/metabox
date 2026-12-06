"use strict";

// Stand: dragging the Electron window by the buttons of the title bar.
// Run under X11 (Xvfb + a window manager is enough) with xdotool installed:
//   Xvfb :99 -screen 0 2560x1600x24 & DISPLAY=:99 openbox & DISPLAY=:99 node scripts/stands/dragcheck.js
// Electron: METABOX_ELECTRON or `electron` on PATH; METABOX_SCALE=1.25 runs with that scale factor
// (fractional scales made the window grow on every step of a drag). The web UI is served from pkg/gui/web without
// the Go server, so API calls fail; only the title bar is checked.
// Checks: a click on a menu button still opens the menu; press + move on a menu button, on the
// palette button and on a window control moves the window, closes the menu and runs no click;
// dragging a maximized window restores it.

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const http = require("node:http");
const os = require("node:os");
const path = require("node:path");
const { _electron } = require("playwright");

const root = path.join(__dirname, "..", "..");
const web = path.join(root, "pkg/gui/web");
const shell = path.join(root, "pkg/gui/electron");
const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml",
  ".json": "application/json", ".ttf": "font/ttf", ".woff2": "font/woff2" };

function serve() {
  const server = http.createServer((request, response) => {
    const name = decodeURIComponent(new URL(request.url, "http://x").pathname);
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

const scale = Number(process.env.METABOX_SCALE) || 1;
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
let failed = 0;

function check(name, ok, detail) {
  console.log(`${ok ? "ok  " : "FAIL"} ${name}${detail ? `: ${detail}` : ""}`);
  if (!ok) {
    failed++;
  }
}

async function main() {
  const server = await serve();
  const url = `http://127.0.0.1:${server.address().port}/`;
  const app = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "dragcheck-")), "app");
  fs.cpSync(shell, app, { recursive: true });
  const args = [app, `--metabox-url=${url}`, "--metabox-geometry=100,100,1100,700,0"];
  if (process.env.METABOX_SCALE) {
    args.unshift(`--force-device-scale-factor=${process.env.METABOX_SCALE}`);
  }
  if (process.getuid && process.getuid() === 0) {
    args.unshift("--no-sandbox");
  }
  const electron = await _electron.launch({ executablePath: electronPath(), args });
  const page = await electron.firstWindow();
  await page.waitForSelector(".menubar-item");
  await sleep(1000);
  const bounds = () => electron.evaluate(({ BrowserWindow }) => {
    const window = BrowserWindow.getAllWindows()[0];
    return { ...window.getBounds(), maximized: window.isMaximized() };
  });
  await page.evaluate(() => {
    window.dragClicks = 0;
    document.addEventListener("click", () => window.dragClicks++);
  });
  const center = async (selector) => {
    const box = await page.locator(selector).first().boundingBox();
    const where = await bounds();
    return { x: Math.round((where.x + box.x + box.width / 2) * scale),
      y: Math.round((where.y + box.y + box.height / 2) * scale) };
  };
  const menuOpen = () => page.evaluate(() => menus.isOpen());
  {
    const point = await center(".menubar-item");
    xdo("mousemove", point.x, point.y);
    await sleep(200);
    xdo("click", 1);
    await sleep(300);
    check("click on a menu button opens the menu", await menuOpen());
    xdo("key", "Escape");
    await sleep(200);
  }
  const first = await bounds();
  for (const selector of [".menubar-item", "#palette-button", ".window-minimize", "#toggle-panel",
    ".menubar-item", "#palette-button", ".window-minimize", "#toggle-panel"]) {
    // NOTE: The window manager moves the window back: setBounds of Electron itself would change
    // the size under a fractional scale and spoil the size check.
    xdo("getactivewindow", "windowmove", 40, 40);
    await sleep(300);
    const before = await bounds();
    const clicks = await page.evaluate(() => window.dragClicks);
    const point = await center(selector);
    xdo("mousemove", point.x, point.y);
    await sleep(150);
    xdo("mousedown", 1);
    await sleep(100);
    for (let index = 1; index <= 40; index++) {
      xdo("mousemove", point.x + index * 3 + (index % 2), point.y + index * 1.5 + (index % 3));
      await sleep(15);
    }
    xdo("mousemove", point.x + 120, point.y + 60);
    await sleep(200);
    xdo("mouseup", 1);
    await sleep(400);
    const after = await bounds();
    const dx = after.x - before.x;
    const dy = after.y - before.y;
    check(`drag on ${selector} moves the window`, Math.abs(dx - 120 / scale) <= 8 && Math.abs(dy - 60 / scale) <= 8,
      `moved by ${dx},${dy}`);
    // NOTE: Under a fractional scale Electron reads the size back a few pixels off; it must not add up.
    check(`drag on ${selector} keeps the size`, Math.abs(after.width - first.width) <= 3 &&
      Math.abs(after.height - first.height) <= 3, `${first.width}x${first.height} -> ${after.width}x${after.height}`);
    check(`drag on ${selector} runs no click`, await page.evaluate(() => window.dragClicks) === clicks);
    check(`drag on ${selector} leaves no menu open`, !(await menuOpen()));
    check(`drag on ${selector} keeps the window shown`, !(await electron.evaluate(({ BrowserWindow }) =>
      BrowserWindow.getAllWindows()[0].isMinimized())));
  }
  {
    await electron.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].maximize());
    await sleep(800);
    const point = await center(".menubar-item");
    xdo("mousemove", point.x, point.y);
    await sleep(150);
    xdo("mousedown", 1);
    for (let index = 1; index <= 10; index++) {
      xdo("mousemove", point.x + index * 20, point.y + index * 15);
      await sleep(30);
    }
    await sleep(400);
    xdo("mouseup", 1);
    await sleep(400);
    const after = await bounds();
    check("drag restores a maximized window", !after.maximized && after.width < 1200, JSON.stringify(after));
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
