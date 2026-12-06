'use strict';

// NOTE: Screenshot stand of the web UI. It loads pkg/gui/web/ in headless Chromium with a mocked API
// (scripts/stands/uishots/mock.js), shoots every scene of scripts/stands/uishots/scenes.js in parallel and
// writes PNG files, report.json and a gallery (index.html) outside of the source tree.
//
//   node scripts/stands/uishots.js                     all scenes into /tmp/metabox-ui/shots/current
//   node scripts/stands/uishots.js settings dialog-    only scenes whose name contains a filter
//   node scripts/stands/uishots.js --tag before        another set, the gallery compares sets (keys 1-9)
//   node scripts/stands/uishots.js --watch main-       shoot again after every change in pkg/gui/web/
//   node scripts/stands/uishots.js --serve             the UI with mocked data at http://127.0.0.1:8810/
//   node scripts/stands/uishots.js --list              print scene names

const fs = require('fs');
const os = require('os');
const path = require('path');
const http = require('http');
const { spawn, execSync } = require('child_process');
const mock = require('./uishots/mock');
const { scenes } = require('./uishots/scenes');

const SCENE_HEADER = 'x-uishots-scene';
const BLANK_PAGE = '/uishots-blank';
const CONTENT_TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8', '.svg': 'image/svg+xml', '.png': 'image/png', '.json': 'application/json' };
const THEME_KEY = 'metabox.theme.choice';
// NOTE: The demo desk stops ticking and uses a fixed clock, so that screenshots are repeatable.
const DEMO_TICKING_KEY = 'metabox.demo.ticking';
const SCENE_TIMEOUT = 8000;
const SETTLE_TIMEOUT = 4000;
const WATCH_DELAY = 200;
const OVERFLOW_LIMIT = 6;
const BAR_LIMIT = 0.5;
const SERVE_PORT = 8810;
const USAGE = `usage: node scripts/stands/uishots.js [options] [filter ...]
  --list          print scene names and exit
  --tag NAME      name of the screenshot set (default: current)
  --out DIR       output folder (default: $OUT or ${path.join(os.tmpdir(), 'metabox-ui', 'shots')})
  --root DIR      folder with the web UI (default: pkg/gui/web)
  --size WxH      window size (default: 1400x860)
  --scale N       device pixel ratio (default: 1)
  --theme KEY     theme for scenes without their own, e.g. themeModernLight
  --jobs N        parallel pages (default: number of CPU cores, at most 8)
  --watch         shoot again after every change in the web folder
  --serve         only serve the UI with the mocked API, to open it in a browser
  --port N        port of the mock server (default: any free port, 8810 with --serve)
  --open          open the gallery in the browser when done`;

function parseArguments(list) {
  const options = { tag: 'current', out: process.env.OUT || path.join(os.tmpdir(), 'metabox-ui', 'shots'),
    root: path.join(__dirname, '..', '..', 'pkg', 'gui', 'web'), size: [1400, 860], scale: 1, theme: '',
    jobs: Math.max(1, Math.min(os.cpus().length, 8)), port: 0, watch: false, open: false, list: false, serve: false,
    filters: [] };
  for (let index = 0; index < list.length; index++) {
    const name = list[index];
    const value = () => {
      if (index + 1 >= list.length) {
        throw new Error(`option ${name} needs a value`);
      }
      return list[++index];
    };
    if (name === '--help' || name === '-h') {
      console.log(USAGE);
      process.exit(0);
    } else if (name === '--list' || name === '--watch' || name === '--open' || name === '--serve') {
      options[name.slice(2)] = true;
    } else if (name === '--tag' || name === '--out' || name === '--root' || name === '--theme') {
      options[name.slice(2)] = value();
    } else if (name === '--scale' || name === '--jobs' || name === '--port') {
      options[name.slice(2)] = Number(value());
    } else if (name === '--size') {
      options.size = value().split('x').map(Number);
    } else if (name.startsWith('--')) {
      throw new Error(`unknown option ${name}\n${USAGE}`);
    } else {
      options.filters.push(name);
    }
  }
  if (options.size.length !== 2 || options.size.some((item) => !(item > 0)) || !(options.scale > 0) ||
    !(options.jobs > 0) || !(options.port >= 0) || !/^[a-z0-9][a-z0-9._-]*$/.test(options.tag)) {
    throw new Error(`invalid option value\n${USAGE}`);
  }
  return options;
}

function selectScenes(filters) {
  return filters.length === 0 ? scenes : scenes.filter((scene) => filters.some((filter) =>
    scene.name.includes(filter) || scene.group.toLowerCase() === filter.toLowerCase()));
}

// NOTE: Runs in the page. Some frames later it tells whether fonts or chart animations are busy.
function pageBusy(frames) {
  return new Promise((resolve) => {
    const step = () => {
      if (--frames > 0) {
        requestAnimationFrame(step);
        return;
      }
      let busy = document.fonts.status !== 'loaded';
      if (typeof echarts !== 'undefined') {
        for (const host of document.querySelectorAll('[_echarts_instance_]')) {
          const chart = echarts.getInstanceByDom(host);
          const animation = chart && !chart.isDisposed() && chart.getZr().animation;
          busy = busy || !!(animation && typeof animation.isFinished === 'function' && !animation.isFinished());
        }
      }
      resolve(busy);
    };
    requestAnimationFrame(step);
  });
}

// NOTE: Runs in the page. A scroll container whose content is only a few pixels larger than its
// box shows scroll bars for nothing: the content must either fit or really need scrolling.
function pageOverflow(limit) {
  const result = [];
  const label = (element) => element.tagName.toLowerCase() + (element.id ? `#${element.id}` : '') +
    [...element.classList].slice(0, 3).map((name) => `.${name}`).join('');
  for (const element of document.querySelectorAll('*')) {
    const style = getComputedStyle(element);
    const root = element === document.documentElement;
    const scrolls = (value) => value === 'auto' || value === 'scroll' || (root && value === 'visible');
    const width = scrolls(style.overflowX) ? element.scrollWidth - element.clientWidth : 0;
    const height = scrolls(style.overflowY) ? element.scrollHeight - element.clientHeight : 0;
    if (element.clientWidth === 0 || element.clientHeight === 0) {
      continue;
    } else if ((width > 0 && width <= limit) || (height > 0 && height <= limit)) {
      result.push(`${label(element)} scrolls by ${Math.max(width, 0)} x ${Math.max(height, 0)} px`);
    }
  }
  return result;
}

// NOTE: Runs in the page. The text of an item of the title bar or of the status bar must stay inside
// its bar: a margin that a shared class brings along pushes it out, and the bar cuts it off.
function pageBars(limit) {
  const result = [];
  for (const bar of document.querySelectorAll('.titlebar, .statusbar')) {
    const frame = bar.getBoundingClientRect();
    for (const item of bar.children) {
      const range = document.createRange();
      range.selectNodeContents(item);
      const box = range.getBoundingClientRect();
      const above = frame.top - box.top;
      const below = box.bottom - frame.bottom;
      if (box.width !== 0 && box.height !== 0 && Math.max(above, below) > limit) {
        result.push(`${item.tagName.toLowerCase()}${item.id ? `#${item.id}` : ''} sticks out of ` +
          `.${bar.classList[0]} by ${Math.max(above, below).toFixed(1)} px`);
      }
    }
  }
  return result;
}

// NOTE: The page is idle when two checks in a row see no requests in flight, no new requests
// and no running animations.
async function settle(page, tracker, frames) {
  const deadline = Date.now() + SETTLE_TIMEOUT;
  let calm = 0;
  while (calm < 2 && Date.now() < deadline) {
    const started = tracker.started;
    const busy = await page.evaluate(pageBusy, frames);
    calm = !busy && tracker.active === 0 && tracker.started === started ? calm + 1 : 0;
  }
  return calm >= 2;
}

function serve(options) {
  const byName = new Map(scenes.map((scene) => [scene.name, scene]));
  const server = http.createServer((request, response) => {
    const url = new URL(request.url, 'http://localhost');
    const scene = byName.get(request.headers[SCENE_HEADER]) || {};
    if (!url.pathname.startsWith('/api/')) {
      const file = path.join(options.root, url.pathname === '/' ? 'index.html' : decodeURIComponent(url.pathname));
      const stat = url.pathname !== BLANK_PAGE && fs.existsSync(file) && fs.statSync(file);
      const tag = stat && `"${stat.size}-${stat.mtimeMs}"`;
      if (!stat || !stat.isFile()) {
        response.writeHead(url.pathname === BLANK_PAGE ? 200 : 404, { 'Content-Type': 'text/html' });
        response.end('<!doctype html><title>blank</title>');
      } else if (request.headers['if-none-match'] === tag) {
        response.writeHead(304, { ETag: tag, 'Cache-Control': 'no-cache' });
        response.end();
      } else {
        response.writeHead(200, { 'Content-Type': CONTENT_TYPES[path.extname(file)] || 'application/octet-stream',
          ETag: tag, 'Cache-Control': 'no-cache' });
        fs.createReadStream(file).pipe(response);
      }
      return;
    }
    const chunks = [];
    request.on('data', (chunk) => chunks.push(chunk));
    request.on('end', () => {
      const body = Buffer.concat(chunks).toString('utf8');
      const result = mock.respond(request.method, url, scene.mock, scene.messages || [], body);
      if (result === null) {
        return;
      } else if (result.body) {
        response.writeHead(result.status, { 'Content-Type': 'application/octet-stream',
          'X-Record-Fields': result.fields || '', 'X-Source-Records': String(result.records || 0) });
        response.end(result.body);
      } else {
        response.writeHead(result.status, { 'Content-Type': 'application/json' });
        response.end(JSON.stringify(result.json === undefined ? {} : result.json));
      }
    });
  });
  return new Promise((resolve, reject) => {
    server.on('error', reject);
    server.listen(options.port, '127.0.0.1', () => resolve(server));
  });
}

async function makeWorker(browser, options) {
  const context = await browser.newContext({ deviceScaleFactor: options.scale, locale: 'en-US', timezoneId: 'UTC' });
  const page = await context.newPage();
  const worker = { context, page, tracker: { active: 0, started: 0 }, record: null };
  const quiet = (request) => /\/api\/(ping|messages)/.test(request.url());
  const finish = (request) => {
    worker.tracker.active -= quiet(request) ? 0 : 1;
  };
  page.setDefaultTimeout(SCENE_TIMEOUT);
  page.on('request', (request) => {
    worker.tracker.active += quiet(request) ? 0 : 1;
    worker.tracker.started += quiet(request) ? 0 : 1;
  });
  page.on('requestfinished', finish);
  page.on('requestfailed', finish);
  page.on('response', (response) => {
    if (worker.record && response.status() === mock.UNKNOWN_STATUS) {
      worker.record.unmocked.push(`${response.request().method()} ${new URL(response.url()).pathname}`);
    }
  });
  page.on('pageerror', (error) => worker.record && worker.record.errors.push(`page error: ${error.message}`));
  page.on('console', (message) => {
    if (worker.record && message.type() === 'error' && !/Failed to load resource/.test(message.text())) {
      worker.record.errors.push(`console: ${message.text()}`);
    }
  });
  return worker;
}

async function shoot(worker, scene, options) {
  const started = Date.now();
  const { page, tracker } = worker;
  const [width, height] = scene.size || options.size;
  const theme = scene.theme || options.theme;
  const record = { name: scene.name, group: scene.group, title: scene.title, file: `${scene.name}.png`, width, height,
    theme, errors: [], unmocked: [], milliseconds: 0 };
  worker.record = null;
  try {
    // NOTE: The blank page stops timers of the previous scene before its storage is cleared.
    await page.goto(`${options.origin}${BLANK_PAGE}`);
    await page.evaluate((entries) => {
      localStorage.clear();
      for (const [key, value] of entries) {
        if (value) {
          localStorage.setItem(key, value);
        }
      }
    }, [[THEME_KEY, theme], [DEMO_TICKING_KEY, 'off'], ...Object.entries(scene.storage || {})]);
    await page.setViewportSize({ width, height });
    await page.emulateMedia({ colorScheme: scene.scheme || 'dark' });
    await page.setExtraHTTPHeaders({ [SCENE_HEADER]: scene.name });
    tracker.active = 0;
    worker.record = record;
    await page.goto(`${options.origin}/`);
    await page.waitForFunction(() => typeof dock !== 'undefined' && dock && dock.panels.length !== 0);
    await settle(page, tracker, 1);
    if (scene.run) {
      await scene.run(page);
    }
    if (!await settle(page, tracker, 2)) {
      record.errors.push('stand: the page did not become idle');
    }
    (await page.evaluate(pageOverflow, OVERFLOW_LIMIT)).forEach((line) => record.errors.push(`overflow: ${line}`));
    (await page.evaluate(pageBars, BAR_LIMIT)).forEach((line) => record.errors.push(`bar: ${line}`));
  } catch (error) {
    record.errors.push(`scene failed: ${error.message.split('\n')[0]}`);
  }
  try {
    await page.screenshot({ path: path.join(options.out, options.tag, record.file), animations: 'disabled',
      caret: 'hide' });
  } catch (error) {
    record.errors.push(`screenshot failed: ${error.message.split('\n')[0]}`);
  }
  worker.record = null;
  record.milliseconds = Date.now() - started;
  return record;
}

async function shootAll(browser, list, options) {
  const queue = list.slice();
  const records = [];
  const loop = async () => {
    const worker = await makeWorker(browser, options);
    for (let scene = queue.shift(); scene; scene = queue.shift()) {
      const record = await shoot(worker, scene, options);
      records.push(record);
      const mark = record.errors.length || record.unmocked.length ? '!' : ' ';
      console.log(`${mark} ${String(record.milliseconds).padStart(5)} ms  ${record.name}`);
      record.errors.concat(record.unmocked.map((item) => `no mock: ${item}`)).forEach((line) =>
        console.log(`          ${line}`));
    }
    await worker.context.close();
  };
  await Promise.all(Array.from({ length: Math.min(options.jobs, list.length) }, loop));
  return records;
}

function readReport(folder) {
  try {
    return JSON.parse(fs.readFileSync(path.join(folder, 'report.json'), 'utf8'));
  } catch (error) {
    return null;
  }
}

function writeReport(records, options, elapsed) {
  const folder = path.join(options.out, options.tag);
  const previous = readReport(folder);
  const merged = new Map((previous ? previous.scenes : []).map((record) => [record.name, record]));
  records.forEach((record) => merged.set(record.name, record));
  const order = new Map(scenes.map((scene, index) => [scene.name, index]));
  const report = { tag: options.tag, created: new Date().toISOString(), scale: options.scale, elapsed,
    scenes: [...merged.values()].filter((record) => order.has(record.name))
      .sort((left, right) => order.get(left.name) - order.get(right.name)) };
  fs.writeFileSync(path.join(folder, 'report.json'), JSON.stringify(report, null, 1));
  return report;
}

function writeGallery(options) {
  const sets = fs.readdirSync(options.out, { withFileTypes: true }).filter((entry) => entry.isDirectory())
    .map((entry) => readReport(path.join(options.out, entry.name))).filter(Boolean)
    .sort((left, right) => left.created.localeCompare(right.created));
  const template = fs.readFileSync(path.join(__dirname, 'uishots', 'gallery.html'), 'utf8');
  const target = path.join(options.out, 'index.html');
  fs.writeFileSync(target, template.replace('/*DATA*/null', () => JSON.stringify(sets).replace(/</g, '\\u003c')));
  return target;
}

async function run(browser, list, options) {
  const started = Date.now();
  fs.mkdirSync(path.join(options.out, options.tag), { recursive: true });
  const records = await shootAll(browser, list, options);
  const elapsed = Date.now() - started;
  writeReport(records, options, elapsed);
  const gallery = writeGallery(options);
  const failed = records.filter((record) => record.errors.length || record.unmocked.length).length;
  console.log(`${records.length} screenshots in ${(elapsed / 1000).toFixed(1)} s, ${failed} with problems. ` +
    `Gallery: ${gallery}`);
  return { failed, gallery };
}

function watch(browser, list, options) {
  let timer = 0;
  let busy = false;
  let again = false;
  const fire = async () => {
    if (busy) {
      again = true;
      return;
    }
    busy = true;
    await run(browser, list, options).catch((error) => console.error(error.message));
    busy = false;
    if (again) {
      again = false;
      fire();
    }
  };
  fs.watch(options.root, { recursive: true }, () => {
    clearTimeout(timer);
    timer = setTimeout(fire, WATCH_DELAY);
  });
  console.log(`Watching ${options.root}. Press Ctrl+C to stop.`);
}

// NOTE: Playwright may be installed next to the project or globally (npm install -g).
function loadChromium() {
  const places = ['playwright'];
  try {
    places.push(path.join(execSync('npm root -g', { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim(),
      'playwright'));
  } catch (error) {
    places.length = 1;
  }
  for (const place of places) {
    try {
      return require(place).chromium;
    } catch (error) {
      continue;
    }
  }
  return null;
}

async function main() {
  const options = parseArguments(process.argv.slice(2));
  const list = selectScenes(options.filters);
  if (options.list) {
    scenes.forEach((scene) => console.log(`${scene.name.padEnd(34)} ${scene.group.padEnd(10)} ${scene.title}`));
    return 0;
  } else if (list.length === 0) {
    console.error(`no scene matches: ${options.filters.join(', ')}`);
    return 2;
  }
  const server = await serve(Object.assign(options, { port: options.port || (options.serve ? SERVE_PORT : 0) }));
  options.origin = `http://127.0.0.1:${server.address().port}`;
  if (options.serve) {
    console.log(`metabox UI with mocked data: ${options.origin}/ (Ctrl+C to stop)`);
    return -1;
  }
  const chromium = loadChromium();
  if (!chromium) {
    console.error('Playwright is not installed. Run once: npm install -g playwright && npx playwright install chromium');
    return 2;
  }
  const browser = await chromium.launch();
  const result = await run(browser, list, options);
  if (options.open) {
    spawn(process.platform === 'darwin' ? 'open' : 'xdg-open', [result.gallery],
      { detached: true, stdio: 'ignore' }).unref();
  }
  if (options.watch) {
    watch(browser, list, options);
    return -1;
  }
  await browser.close();
  server.close();
  return result.failed ? 1 : 0;
}

main().then((code) => {
  if (code >= 0) {
    process.exit(code);
  }
}, (error) => {
  console.error(error.message);
  process.exit(2);
});
