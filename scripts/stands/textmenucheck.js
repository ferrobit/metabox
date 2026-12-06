"use strict";

// Stand: the menu of text in the Electron window (pkg/gui/web/menu.js), with the real clipboard.
// Run under X11 (Xvfb + a window manager is enough):
//   Xvfb :99 -screen 0 1600x1000x24 & DISPLAY=:99 openbox & DISPLAY=:99 node scripts/stands/textmenucheck.js
// Electron: METABOX_ELECTRON or `electron` on PATH; --shots DIR writes a picture of every window with its
// menu. The web UI is served from pkg/gui/web with the mocked API of the screenshot stand
// (scripts/stands/uishots/mock.js), the Go server is not needed.
// Checks: a text field of the main window gets the menu of the page and the menu cuts, copies, pastes,
// undoes and selects through the clipboard of the system; the same in the window of a dialog, where the
// menu is a child of the dialog, fits its window and Escape closes only the menu, and in the window of a
// dock group; the selected text of a dialog gets Copy; text that is only read gets Copy and Select All.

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
const shots = process.argv.includes("--shots") ? process.argv[process.argv.indexOf("--shots") + 1] : "";
const FIELD = "dialog[open] input[required]";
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

function check(name, ok, detail) {
  console.log(`${ok ? "ok  " : "FAIL"} ${name}${detail ? `: ${detail}` : ""}`);
  if (!ok) {
    failed++;
  }
}

async function picture(page, name) {
  if (shots) {
    fs.mkdirSync(shots, { recursive: true });
    shot++;
    await page.screenshot({ path: path.join(shots, `${String(shot).padStart(2, "0")}-${name}.png`) });
  }
}

async function launch(url, profile) {
  const app = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "textmenucheck-")), "app");
  fs.cpSync(shell, app, { recursive: true });
  const args = [app, `--metabox-url=${url}`, "--metabox-geometry=100,60,1200,760,0", `--metabox-profile=${profile}`];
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

// NOTE: The rows of the open menu of a window: "+" a row that works, "-" a disabled one.
function rows(page) {
  return page.evaluate(() => [...document.querySelectorAll(".menu .menu-item")].map((row) =>
    `${row.classList.contains("disabled") ? "-" : "+"}${row.querySelector(".menu-label").textContent}`).join(" "));
}

async function menu(page, selector, x, y) {
  await page.locator(selector).first().click({ button: "right", position: { x, y } });
  await sleep(150);
  return rows(page);
}

async function pick(page, label) {
  await page.locator(".menu-item", { hasText: label }).click();
  await sleep(250);
}

function value(page, selector) {
  return page.locator(selector).first().inputValue();
}

// NOTE: The same walk through the menu of one field, in the main window and in the window of a dialog.
async function field(electron, page, selector, where) {
  const clipboard = () => electron.evaluate(({ clipboard }) => clipboard.readText());
  await page.locator(selector).first().click();
  await page.keyboard.type("Alpha Beta");
  await page.locator(selector).first().evaluate((input) => input.setSelectionRange(0, 6));
  const first = await menu(page, selector, 12, 12);
  check(`${where}: a text field gets the menu of the page`,
    first === "+Undo -Redo +Cut +Copy +Paste +Delete +Select All", first);
  await picture(page, `${where.replace(/ /g, "-")}-menu`);
  await pick(page, "Cut");
  check(`${where}: Cut takes the selected text to the clipboard`, await value(page, selector) === "Beta" &&
    await clipboard() === "Alpha ", `field "${await value(page, selector)}", clipboard "${await clipboard()}"`);
  await electron.evaluate(({ clipboard }) => clipboard.writeText("one\r\ntwo\n"));
  await page.keyboard.press("End");
  await menu(page, selector, 150, 12);
  await pick(page, "Paste");
  await sleep(300);
  check(`${where}: Paste types the clipboard in, its lines in one line`,
    await value(page, selector) === "Betaone two", await value(page, selector));
  await menu(page, selector, 150, 12);
  await pick(page, "Undo");
  check(`${where}: Undo takes the paste back`, await value(page, selector) === "Beta", await value(page, selector));
  await menu(page, selector, 150, 12);
  await pick(page, "Redo");
  check(`${where}: Redo brings it again`, await value(page, selector) === "Betaone two",
    await value(page, selector));
  await menu(page, selector, 150, 12);
  await pick(page, "Select All");
  const all = await menu(page, selector, 12, 12);
  await pick(page, "Copy");
  check(`${where}: Select All and Copy take the whole field`, all.includes("+Copy") &&
    await clipboard() === "Betaone two", `${all}, clipboard "${await clipboard()}"`);
  await menu(page, selector, 12, 12);
  await pick(page, "Delete");
  check(`${where}: Delete removes the selected text`, await value(page, selector) === "",
    await value(page, selector));
}

async function main() {
  const server = await serve();
  const url = `http://127.0.0.1:${server.address().port}/`;
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), "textmenucheck-profile-"));
  const { electron, page } = await launch(url, profile);
  const windowCount = () => electron.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows().length);
  {
    await page.evaluate(() => runCommand("view.palette"));
    await field(electron, page, "#palette-input", "main window");
    check("main window: the palette stays open under the menu", await page.evaluate(() => !byId("palette").hidden));
    await page.keyboard.press("Escape");
  }
  {
    const opened = electron.waitForEvent("window");
    await page.evaluate(() => runCommand("file.newProvider"));
    const box = await opened;
    await box.waitForSelector(FIELD);
    await sleep(600);
    check("a dialog opens in a window of its own", await windowCount() === 2);
    await field(electron, box, FIELD, "dialog window");
    await box.locator(FIELD).first().click();
    await box.keyboard.type("Dukascopy");
    await menu(box, FIELD, 12, 12);
    const place = await box.evaluate(() => {
      const menu = document.querySelector(".menu");
      const rect = menu.getBoundingClientRect();
      const top = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2);
      return { inside: menu.parentElement.tagName === "DIALOG", shown: menu.contains(top),
        fits: rect.left >= 0 && rect.top >= 0 && rect.right <= innerWidth && rect.bottom <= innerHeight,
        box: `${Math.round(rect.width)}x${Math.round(rect.height)} in ${innerWidth}x${innerHeight}` };
    });
    check("dialog window: the menu is a child of the dialog, on top and inside the window",
      place.inside && place.shown && place.fits, JSON.stringify(place));
    await box.keyboard.press("Escape");
    await sleep(300);
    check("dialog window: Escape closes the menu, not the dialog", await box.locator(".menu").count() === 0 &&
      await windowCount() === 2 && await box.locator("dialog[open]").count() === 1);
    const lead = box.locator("dialog[open] .dialog-lead").first();
    await lead.evaluate((node) => getSelection().selectAllChildren(node));
    await lead.click({ button: "right", position: { x: 100, y: 24 } });
    await sleep(150);
    const selected = await rows(box);
    await pick(box, "Copy");
    const copied = await electron.evaluate(({ clipboard }) => clipboard.readText());
    check("dialog window: the selected text of a dialog gets Copy", selected === "+Copy" &&
      copied.trim() === (await lead.innerText()).trim(), `${selected}, clipboard "${copied.trim().slice(0, 40)}"`);
    const closed = box.waitForEvent("close");
    await box.keyboard.press("Escape");
    await closed;
    await sleep(300);
  }
  {
    const opened = electron.waitForEvent("window");
    await page.evaluate(() => runCommand("help.formats"));
    const box = await opened;
    await box.waitForSelector("dialog[open] .sample-code");
    await sleep(600);
    const before = await menu(box, "dialog[open] .sample-code", 60, 30);
    await pick(box, "Select All");
    const after = await menu(box, "dialog[open] .sample-code", 60, 30);
    await picture(box, "text-block-menu");
    await pick(box, "Copy");
    const copied = await electron.evaluate(({ clipboard }) => clipboard.readText());
    const lines = await box.locator("dialog[open] .sample-code .sample-line").count();
    check("text that is only read gets Copy and Select All of that text", before === "-Copy +Select All" &&
      after === "+Copy +Select All" && lines > 1 && copied.trim().split("\n").length === lines,
    `${before} / ${after}, ${copied.trim().split("\n").length} lines copied of ${lines}`);
    const closed = box.waitForEvent("close");
    await box.keyboard.press("Escape");
    await closed;
  }
  {
    const opened = electron.waitForEvent("window");
    await page.evaluate(() => popouts.detach(dock.getPanel("side:market")));
    const box = await opened;
    await box.waitForSelector("input[placeholder='Filter symbols']");
    await sleep(1200);
    check("a dock group opens in a window of its own", await windowCount() === 2);
    await field(electron, box, "input[placeholder='Filter symbols']", "dock window");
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
