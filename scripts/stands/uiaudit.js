const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');
const root = process.env.ROOT || path.join(__dirname, '..', '..', 'pkg', 'gui', 'web');
const tag = process.argv[2] || 'before';
const out = path.join(process.env.OUT || '/tmp/metabox-ui', tag);
fs.mkdirSync(out, { recursive: true });
const settingsRecord = {
  dataPath: '/home/user/metabox/data', cores: 8,
  options: { compressions: ['none', 's2', 'zstd'], levels: ['fastest', 'default', 'better', 'best'],
    journals: ['none', 'sync'] },
  database: { pageSize: 16777216, cachePages: 16, prefetch: -1, compression: 'zstd', compressionLevel: 'default',
    compressionDelayMs: 5000, journal: 'sync', journalSize: 4194304 },
};
settingsRecord.defaults = settingsRecord.database;
const mocks = [
  [/\/providers$/, [{ name: 'dukascopy', symbols: ['eurusd', 'gbpusd', 'usdjpy'] }, { name: 'histdata', symbols: ['audjpy'] }]],
  [/\/providers\/[^/]+\/symbols\/[^/]+$/, { count: 125000, data: 'ticks' }],
  [/\/api\/files/, { path: '/home/user/quotes', entries: [
    { name: 'dukascopy', kind: 'directory', size: 0, modified: '2026-10-01T10:00:00Z' },
    { name: 'histdata.zip', kind: 'archive', size: 123456789, modified: '2026-10-02T10:00:00Z' },
    { name: 'EURUSD_ticks.csv', kind: 'file', size: 4567890, modified: '2026-10-03T10:00:00Z' }] }],
  [/\/api\/dictionary\/symbols\//, [{ symbol: 'EURUSD', aliases: ['eur/usd'], origin: 'builtin' },
    { symbol: 'GBPUSD', aliases: [], origin: 'user' }]],
  [/\/api\/dictionary\/classify/, []],
  [/\/api\/dictionary$/, { path: '/home/user/.config/metabox/symbols.toml', categories: [
    { category: 'currency', count: 42, updated: '2026-10-01T10:00:00Z', source: 'https://example.com' },
    { category: 'metal', count: 4 }, { category: 'crypto', count: 12 }] }],
  [/\/api\/import\/formats/, [{ provider: 'dukascopy', kind: 'ticks', title: 'Dukascopy CSV ticks',
    description: 'Comma separated ticks with bid and ask.', example: 'x', links: [] }]],
  [/\/api\/settings\/database/, settingsRecord],
  [/\/api\/database\/benchmark/, { running: false }],
];
const scenarios = [
  ['main', async (page) => { await page.dblclick('.quote-row:not(.quote-head) >> nth=0'); }],
  ['provider', async (page) => page.evaluate(() => runCommand('file.newProvider'))],
  ['import', async (page) => page.evaluate(() => runCommand('file.importSymbol'))],
  ['formats', async (page) => page.evaluate(() => runCommand('help.formats'))],
  ['disk', async (page) => page.evaluate(() => runCommand('file.importDisk'))],
  ['dictionary', async (page) => page.evaluate(() => runCommand('tools.dictionary'))],
  ['settings-appearance', async (page) => page.evaluate(() => openSettings('appearance'))],
  ['settings-charts', async (page) => page.evaluate(() => openSettings('charts'))],
  ['settings-providers', async (page) => page.evaluate(() => openSettings('providers'))],
  ['settings-terminals', async (page) => page.evaluate(() => openSettings('terminals'))],
  ['settings-database', async (page) => page.evaluate(() => openSettings('database'))],
  ['settings-keyboard', async (page) => page.evaluate(() => openSettings('keyboard'))],
];
function measure() {
  const scope = document.querySelector('dialog[open]') || document.body;
  const result = [];
  const items = scope.querySelectorAll('button, input:not([type=radio]):not([type=checkbox]), select, .segment');
  for (const item of items) {
    const box = item.getBoundingClientRect();
    if (box.width === 0 || box.height === 0) continue;
    const style = getComputedStyle(item);
    const kind = item.tagName.toLowerCase() + (item.className && typeof item.className === 'string' ?
      '.' + item.className.trim().split(/\s+/).join('.') : '') + (item.type && item.tagName === 'INPUT' ? `[${item.type}]` : '');
    result.push({ kind, text: (item.textContent || item.placeholder || '').trim().slice(0, 18),
      height: Math.round(box.height * 10) / 10, padding: style.padding, radius: style.borderRadius,
      font: style.fontSize });
  }
  const dialog = document.querySelector('dialog[open]');
  return { dialog: dialog ? { padding: getComputedStyle(dialog).padding, radius: getComputedStyle(dialog).borderRadius,
    width: Math.round(dialog.getBoundingClientRect().width) } : null, result };
}
(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1400, height: 860 } });
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  await page.route('**/*', route => {
    const url = new URL(route.request().url());
    if (url.pathname.startsWith('/api/')) {
      for (const [pattern, body] of mocks) {
        if (pattern.test(url.pathname)) return route.fulfill({ json: body });
      }
      return route.fulfill({ json: [] });
    }
    const file = path.join(root, url.pathname === '/' ? 'index.html' : url.pathname);
    if (fs.existsSync(file)) return route.fulfill({ path: file });
    return route.fulfill({ status: 404, body: '' });
  });
  await page.goto('http://metabox.test/');
  await page.waitForTimeout(800);
  const report = {};
  for (const [name, open] of scenarios) {
    await open(page);
    await page.waitForTimeout(600);
    report[name] = await page.evaluate(measure);
    await page.screenshot({ path: path.join(out, name + '.png') });
    await page.evaluate(() => document.querySelectorAll('dialog[open]').forEach((dialog) => dialog.close()));
    await page.waitForTimeout(100);
  }
  fs.writeFileSync(path.join(out, 'report.json'), JSON.stringify(report, null, 1));
  for (const [name, data] of Object.entries(report)) {
    const groups = {};
    for (const item of data.result) {
      const key = `${item.height}px r${item.radius} f${item.font} p(${item.padding})`;
      (groups[key] = groups[key] || []).push(item.kind.slice(0, 40) + (item.text ? `"${item.text}"` : ''));
    }
    console.log(`== ${name}` + (data.dialog ? ` dialog pad ${data.dialog.padding} r ${data.dialog.radius} w ${data.dialog.width}` : ''));
    for (const [key, list] of Object.entries(groups)) {
      const unique = [...new Set(list)];
      console.log(`  ${key}: ${unique.slice(0, 6).join(', ')}${unique.length > 6 ? ` +${unique.length - 6}` : ''}`);
    }
  }
  console.log('errors:', JSON.stringify(errors));
  await browser.close();
})();
