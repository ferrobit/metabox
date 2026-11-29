'use strict';

// NOTE: Check stand of the trading robots on the real server. It starts the built metabox with its own
// config folder and port, imports test ticks, makes a terminal emulator of one symbol, attaches the robots,
// plays the data at full speed and checks what came out: states, deals, journal errors and the lines the
// robots draw. Then it opens the chart of the symbol in headless Chromium, checks that the lines are on it
// and that the switch "Lines of Robots" takes them away, and shoots it. Nothing is written into the
// source tree and the config of the user is not touched.
//
//   node scripts/deskcheck.js                          every robot of the catalog on synthetic EURUSD ticks
//   node scripts/deskcheck.js --robots minimax         only the named robots (a name twice: two instances)
//   node scripts/deskcheck.js --input minimax.lots=0.01 --input ma-cross.fast=5
//   node scripts/deskcheck.js --file ticks.csv --symbol GBPUSD     a tick file of MetaTrader 5 instead
//   node scripts/deskcheck.js --keep                   leave the server running to look at it by hand
//
// The exit code is 0 when every check passed, 1 when one failed, 2 when the stand could not run.

const fs = require('fs');
const os = require('os');
const path = require('path');
const { spawn, execSync } = require('child_process');

const DEFAULT_PORT = 8820;
const DEFAULT_TICKS = 60000;
const PROVIDER = 'deskcheck';
const BINARIES = [path.join('..', 'metabox-build', 'metabox'), 'metabox'];
const START_MS = Date.UTC(2024, 0, 2, 0, 0, 0);
const SERVER_TIMEOUT = 15000;
const REPLAY_TIMEOUT = 180000;
const PAGE_TIMEOUT = 20000;
const POLL = 250;
const PRICE_MARGIN = 0.01;
const STEP_SHARE = 0.05;
const ZOOM_NOTCHES = 14;
const USAGE = `usage: node scripts/deskcheck.js [options]
  --binary PATH     the built server (default: ../metabox-build/metabox, then ./metabox)
  --work DIR        scratch folder: config, data, log, screenshots (default: ${path.join(os.tmpdir(), 'metabox-deskcheck')})
  --port N          port of the server of the stand (default: ${DEFAULT_PORT})
  --symbol NAME     symbol of the test data (default: EURUSD)
  --ticks N         number of synthetic ticks (default: ${DEFAULT_TICKS})
  --file PATH       a tick file exported from MetaTrader 5 instead of the synthetic ticks
  --robots LIST     robot programs, comma separated (default: every robot of the catalog)
  --input R.K=V     an input of a robot, may be repeated (default: lots=0.01 for every robot)
  --timeframe NAME  timeframe of the robots (default: M1)
  --balance N       balance of the emulator (default: 10000)
  --leverage N      leverage of the emulator (default: 500)
  --no-shots        skip the browser part
  --keep            leave the server running and print its address`;

function parseArguments(list) {
  const options = { binary: '', work: path.join(os.tmpdir(), 'metabox-deskcheck'), port: DEFAULT_PORT,
    symbol: 'EURUSD', ticks: DEFAULT_TICKS, file: '', robots: [], inputs: [], timeframe: 'M1', balance: 10000,
    leverage: 500, shots: true, keep: false };
  for (let index = 0; index < list.length; index++) {
    const name = list[index];
    const value = () => {
      if (++index >= list.length) {
        throw new Error(`${name} needs a value`);
      }
      return list[index];
    };
    if (name === '--binary' || name === '--work' || name === '--symbol' || name === '--file' ||
      name === '--timeframe') {
      options[name.slice(2)] = value();
    } else if (name === '--port' || name === '--ticks' || name === '--balance' || name === '--leverage') {
      options[name.slice(2)] = Number(value());
    } else if (name === '--robots') {
      options.robots = value().split(',').map((item) => item.trim()).filter(Boolean);
    } else if (name === '--input') {
      const match = /^([^.=]+)\.([^.=]+)=(.+)$/.exec(value());
      if (!match || !Number.isFinite(Number(match[3]))) {
        throw new Error('--input wants robot.key=number');
      }
      options.inputs.push([match[1], match[2], Number(match[3])]);
    } else if (name === '--no-shots') {
      options.shots = false;
    } else if (name === '--keep') {
      options.keep = true;
    } else {
      throw new Error(`unknown option ${name}`);
    }
  }
  return options;
}

function random(seed) {
  let value = seed >>> 0;
  return () => {
    value = (value + 0x6d2b79f5) >>> 0;
    let mixed = Math.imul(value ^ (value >>> 15), 1 | value);
    mixed = (mixed + Math.imul(mixed ^ (mixed >>> 7), 61 | mixed)) ^ mixed;
    return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
  };
}

// NOTE: A ranging price: three waves of different length and a little noise. A series with one long
// trend gives a trend robot no trades, a pure noise gives a cycle robot nothing to find.
function syntheticTicks(count) {
  const next = random(20240102);
  const pad = (value, width) => String(value).padStart(width, '0');
  const lines = ['<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>'];
  let time = START_MS;
  let drift = 0;
  for (let index = 0; index < count; index++) {
    time += 200 + Math.floor(next() * 2600);
    drift += (next() - 0.5) * 0.00004;
    const bid = 1.1 + 0.004 * Math.sin(index / 2600) + 0.0015 * Math.sin(index / 410) +
      0.0004 * Math.sin(index / 57) + drift;
    const moment = new Date(time);
    lines.push(`${moment.getUTCFullYear()}.${pad(moment.getUTCMonth() + 1, 2)}.${pad(moment.getUTCDate(), 2)}\t` +
      `${pad(moment.getUTCHours(), 2)}:${pad(moment.getUTCMinutes(), 2)}:${pad(moment.getUTCSeconds(), 2)}.` +
      `${pad(moment.getUTCMilliseconds(), 3)}\t${bid.toFixed(5)}\t${(bid + 0.00008).toFixed(5)}\t\t\t6`);
  }
  return lines.join('\n') + '\n';
}

function makeClient(origin) {
  return async (method, route, body, raw) => {
    const options = { method, headers: {} };
    if (raw !== undefined) {
      options.body = raw;
    } else if (body !== undefined) {
      options.body = JSON.stringify(body);
      options.headers['Content-Type'] = 'application/json';
    }
    const response = await fetch(origin + route, options);
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(`${method} ${route}: ${data.error || response.status}`);
    }
    return data;
  };
}

async function waitFor(what, limit, probe) {
  const end = Date.now() + limit;
  for (;;) {
    const result = await probe().catch(() => null);
    if (result) {
      return result;
    } else if (Date.now() > end) {
      throw new Error(`timeout: ${what}`);
    }
    await new Promise((resolve) => setTimeout(resolve, POLL));
  }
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

function makeReport() {
  const failures = [];
  return { failures,
    check(passed, text) {
      console.log(`  ${passed ? 'ok  ' : 'FAIL'} ${text}`);
      if (!passed) {
        failures.push(text);
      }
    } };
}

// NOTE: A spectrum of a robot must have levels and a picked period that lies inside it. A line over the
// prices must not jump: a step of more than STEP_SHARE of the range of the prices is a jump.
// NOTE: The lines of a robot must have points in the order of time. A line of the price format lies near
// the prices of the data. A null is a break of the line (the robot was stopped) and is not a failure.
function checkPlots(report, plots, robots, range) {
  for (const robot of robots) {
    const record = plots.robots.find((item) => item.robot === robot.id);
    if (!record) {
      console.log(`  note ${robot.program} (${robot.id}) draws no lines`);
      continue;
    }
    for (const plot of record.plots) {
      const values = plot.value.filter((value) => value !== null);
      const sorted = plot.time.every((time, index) => index === 0 || time >= plot.time[index - 1]);
      const low = values.reduce((result, value) => Math.min(result, value), Infinity);
      const high = values.reduce((result, value) => Math.max(result, value), -Infinity);
      const place = plot.pane ? `pane "${plot.pane}"` : 'over the prices';
      report.check(plot.time.length > 0 && plot.time.length === plot.value.length && sorted,
        `${record.name} (${robot.id}) line "${plot.title}" ${place}: ${plot.time.length} points, ` +
        `values ${low} .. ${high}`);
      if (plot.format === 'price' && values.length !== 0) {
        report.check(low >= range.low * (1 - PRICE_MARGIN) && high <= range.high * (1 + PRICE_MARGIN),
          `${record.name} line "${plot.title}" stays near the prices ${range.low} .. ${range.high}`);
        let step = 0;
        for (let index = 1; index < plot.value.length; index++) {
          if (plot.value[index] !== null && plot.value[index - 1] !== null) {
            step = Math.max(step, Math.abs(plot.value[index] - plot.value[index - 1]));
          }
        }
        report.check(step <= (range.high - range.low) * STEP_SHARE, `${record.name} line "${plot.title}" has no ` +
          `jumps: its largest step is ${step.toPrecision(3)}, ${(100 * step / (range.high - range.low)).toFixed(2)} % ` +
          'of the range of the prices');
      }
      report.check(plot.time.length === 0 || (plot.time[0] >= range.from && plot.time[plot.time.length - 1] <=
        plots.time), `${record.name} line "${plot.title}" lies inside the time of the replay`);
    }
    for (const shown of (record.spectra || []).filter((item) => item.kind === 'curve')) {
      const values = shown.levels.filter((level) => level !== null).map((level) => shown.base + level);
      const low = values.reduce((result, value) => Math.min(result, value), Infinity);
      const high = values.reduce((result, value) => Math.max(result, value), -Infinity);
      let step = 0;
      for (let index = 1; index < values.length; index++) {
        step = Math.max(step, Math.abs(values[index] - values[index - 1]));
      }
      report.check(values.length >= 2 && values.length === shown.levels.length && shown.span > 0,
        `${record.name} (${robot.id}) curve "${shown.title}": ${values.length} points over ${shown.span / 1000} s`);
      report.check(low >= range.low * (1 - PRICE_MARGIN) && high <= range.high * (1 + PRICE_MARGIN) &&
        step <= (range.high - range.low) * STEP_SHARE, `${record.name} curve "${shown.title}" stays near the ` +
        `prices and has no jumps: ${low} .. ${high}, largest step ${step.toPrecision(3)}`);
      report.check(shown.time >= range.from && shown.time <= plots.time,
        `${record.name} curve "${shown.title}" is of a moment inside the replay`);
    }
    for (const shown of (record.spectra || []).filter((item) => item.kind !== 'curve')) {
      const levels = shown.levels.filter((level) => level !== null && level >= 0);
      report.check(levels.length >= 2 && levels.length === shown.levels.length && shown.top > 1 && shown.window > 0,
        `${record.name} (${robot.id}) spectrum "${shown.pane}": ${levels.length} levels up to ${shown.top} waves ` +
        `per window of ${shown.window} ${shown.unit}`);
      report.check(shown.picked >= shown.window / shown.top && shown.picked <= shown.window,
        `${record.name} picked the period of ${shown.picked} ${shown.unit} inside the spectrum`);
      report.check(shown.time >= range.from && shown.time <= plots.time && shown.span > 0,
        `${record.name} spectrum is of a moment inside the replay, its window covers ${shown.span / 1000} s`);
    }
  }
}

// NOTE: A chart scrolled back asks for the spectra of that moment: the emulator keeps the earlier ones.
// The spectrum of a moment is the last one not later than it; a moment after the replay gives the last.
async function checkSpectra(report, call, terminal, plots) {
  const last = plots.robots.flatMap((record) => (record.spectra || []).map((shown) => ({ record, shown })));
  if (last.length === 0) {
    return;
  }
  const address = `/api/desk/terminals/${terminal.id}/spectra?at=`;
  const end = await call('GET', `${address}${plots.time + 1}`);
  const first = await call('GET', `${address}0`);
  for (const { record, shown } of last) {
    const find = (answer) => ((answer.robots.find((item) => item.robot === record.robot) || {}).spectra || [])
      .find((item) => item.key === shown.key);
    const [latest, earliest] = [find(end), find(first)];
    const name = `${record.name} ${shown.kind === 'curve' ? 'curve' : 'spectrum'}`;
    report.check(!!latest && latest.time === shown.time && latest.picked === shown.picked,
      `${name} of a moment after the replay is the last one`);
    if (!earliest) {
      report.check(false, `${name} of the start of the replay is kept`);
      continue;
    }
    const moment = Math.floor((earliest.time + shown.time) / 2);
    const middle = find(await call('GET', `${address}${moment}`));
    report.check(!!middle && middle.time <= moment && middle.time > earliest.time && middle.time < shown.time &&
      middle.levels.length === shown.levels.length && middle.span > 0,
    `${name} of the middle of the replay is of that moment: ${earliest.time} < ` +
      `${middle ? middle.time : 'none'} <= ${moment}${shown.kind === 'curve' ? '' :
        `, period ${middle ? middle.picked : 0} ${shown.unit}`}`);
  }
}

// NOTE: The inputs of a robot that works are changed in place: the robot starts again with them, keeps
// its place and its id, and the journal tells it. A wrong value is refused and the robot goes on as it was.
async function checkInputs(report, call, terminal) {
  const robot = terminal.instances[0];
  if (!robot) {
    return;
  }
  const address = `/api/desk/terminals/${terminal.id}/robots/${robot.id}`;
  const changed = await call('PUT', address, { inputs: { ...robot.inputs, lots: 0.02 } });
  const after = changed.instances.find((item) => item.id === robot.id);
  report.check(!!after && after.inputs.lots === 0.02 && changed.instances.length === terminal.instances.length &&
    changed.instances[0].id === robot.id, `${robot.name} (${robot.id}) took other inputs in place: lots ` +
    `${robot.inputs.lots} became ${after ? after.inputs.lots : 'none'}`);
  report.check(changed.journal.some((line) => line.text.includes('other inputs')),
    'the journal tells that the robot started again with other inputs');
  let refused = '';
  try {
    await call('PUT', address, { inputs: { ...robot.inputs, lots: -1 } });
  } catch (error) {
    refused = error.message;
  }
  const kept = (await call('GET', `/api/desk/terminals/${terminal.id}`)).instances.find((item) => item.id === robot.id);
  report.check(refused !== '' && !!kept && kept.inputs.lots === 0.02 && kept.state === after.state,
    `wrong inputs are refused and the robot goes on: ${refused.slice(0, 80)}`);
}

// NOTE: A robot attached in the middle of the data asks the terminal for the ticks before its start (CopyTicks):
// Minimax has its whole window at once, so its filtered line is there after the first tick of the replay.
async function checkHistory(report, call, terminal) {
  const first = terminal.history.length ? terminal.history[0].time : 0;
  const start = Math.floor((first + terminal.time) / 2);
  let late = await call('POST', '/api/desk/terminals', { kind: 'emulator', name: 'Check · history', balance: 10000,
    currency: 'USD', leverage: 100, hedging: false, speed: -1, paused: true, start, sources: terminal.sources });
  const address = `/api/desk/terminals/${late.id}`;
  late = await call('POST', `${address}/robots`, { program: 'minimax', symbol: late.symbols[0].name, timeframe: 'M1',
    inputs: { lots: 0.01 } });
  const taken = late.journal.find((line) => line.text.includes('ticks of the history taken'));
  report.check(!!taken && taken.text.includes('512 of 512 samples'), 'Minimax attached in the middle of the data ' +
    `takes its window from the history: ${taken ? taken.text : 'no such line in the journal'}`);
  const one = await call('POST', `${address}/step`);
  const plots = await call('GET', `${address}/plots`);
  const line = plots.robots.length ? plots.robots[0].plots[0] : { time: [] };
  report.check(one.ticks === 1 && line.time.length === 2 && line.time[0] < start && line.time[1] >= start,
    `its filtered line is there after the first tick: ${line.time.length} points, ${one.ticks} tick played`);
  await call('DELETE', address);
}

// NOTE: A breakpoint stops the replay before the first tick at or after its moment; a step plays one tick
// from there, Start plays on to the end of the data.
async function checkBreaks(report, call, terminal) {
  const address = `/api/desk/terminals/${terminal.id}`;
  const first = terminal.history.length ? terminal.history[0].time : 0;
  const moment = Math.floor((first + terminal.time) / 2);
  const marked = await call('PUT', `${address}/breaks`, { breaks: [moment] });
  report.check((marked.breaks || []).length === 1 && marked.breaks[0] === moment, `a breakpoint is set at ${moment}`);
  await call('POST', `${address}/restart`);
  const stopped = await waitFor('the replay did not stop at the breakpoint', REPLAY_TIMEOUT, async () => {
    const snapshot = await call('GET', address);
    return snapshot.state === 'running' || snapshot.state === 'restoring' ? null : snapshot;
  });
  report.check(stopped.state === 'paused' && stopped.break === moment && stopped.time < moment && stopped.ticks > 0 &&
    stopped.ticks < terminal.ticks, `the replay stopped at the breakpoint: ${stopped.state}, clock ${stopped.time} < ` +
    `${moment}, ${stopped.ticks} of ${terminal.ticks} ticks`);
  const one = await call('POST', `${address}/step`);
  const ten = await call('POST', `${address}/step?ticks=10`);
  report.check(one.ticks === stopped.ticks + 1 && one.time >= moment && one.break === 0 && ten.ticks === one.ticks + 10 &&
    ten.state === 'paused', `a step plays one tick over the breakpoint, ten more with ticks=10: ${stopped.ticks}, ` +
    `${one.ticks}, ${ten.ticks}`);
  const cleared = await call('PUT', `${address}/breaks`, { breaks: [] });
  await call('POST', `${address}/start`);
  const ended = await waitFor('the replay did not end after the breakpoint', REPLAY_TIMEOUT, async () => {
    const snapshot = await call('GET', address);
    return snapshot.state === 'running' || snapshot.state === 'restoring' ? null : snapshot;
  });
  report.check((cleared.breaks || []).length === 0 && ended.state === 'finished' && ended.ticks === terminal.ticks,
    `without breakpoints the replay plays on to the end: ${ended.state}, ${ended.ticks} ticks`);
}

async function shoot(report, options, origin, plots, folder) {
  const chromium = loadChromium();
  if (!chromium) {
    console.log('  note Playwright is not installed, the browser part is skipped ' +
      '(npm install -g playwright && npx playwright install chromium)');
    return;
  }
  const groups = new Set();
  for (const robot of plots.robots) {
    for (const plot of [...robot.plots, ...(robot.spectra || [])]) {
      groups.add(`${robot.robot}/${plot.pane}`);
    }
  }
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1500, height: 900 }, deviceScaleFactor: 1 });
    const errors = [];
    page.on('pageerror', (error) => errors.push(String(error)));
    page.on('console', (message) => {
      if (message.type() === 'error') {
        errors.push(message.text());
      }
    });
    await page.goto(`${origin}/`);
    await page.waitForFunction(() => typeof desk !== 'undefined' && desk.model.terminals.some((item) => item.remote),
      null, { timeout: PAGE_TIMEOUT });
    await page.evaluate(([provider, symbol]) => {
      setChartOption('robotLines', true);
      openSymbol('chart', { kind: 'test', provider, symbol });
    }, [PROVIDER, options.symbol]);
    const chips = () => page.locator('.chart-chip[data-id^="robot-"]').count();
    const notes = () => page.evaluate(() => [...document.querySelectorAll('.muted')].map((item) => item.textContent)
      .filter((text) => text.includes(' · window ')).map((text) => text.split(' · window ')[1]).join(' | '));
    const shown = await page.waitForFunction((count) =>
      document.querySelectorAll('.chart-chip[data-id^="robot-"]').length >= count, groups.size,
    { timeout: PAGE_TIMEOUT }).then(() => true, () => false);
    report.check(shown && await chips() === groups.size,
      `the chart shows ${await chips()} of ${groups.size} groups of lines of the robots`);
    await page.waitForTimeout(1500);
    await page.screenshot({ path: path.join(folder, 'chart.png') });
    const spectra = plots.robots.reduce((count, robot) => count + (robot.spectra || []).length, 0);
    const before = await notes();
    const box = await page.locator('.chart-plot').first().boundingBox();
    await page.mouse.move(box.x + box.width * 0.6, box.y + box.height * 0.3);
    for (let index = 0; index < ZOOM_NOTCHES; index++) {
      await page.mouse.wheel(0, -120);
      await page.waitForTimeout(60);
    }
    await page.waitForTimeout(1500);
    await page.screenshot({ path: path.join(folder, 'chart-zoom.png') });
    if (spectra > 0) {
      const after = await notes();
      report.check(before !== '' && after !== '' && after !== before, 'a chart moved back shows the spectrum the ' +
        `robot had at that moment: window ${before} became ${after}`);
    }
    await page.evaluate(() => setChartOption('robotLines', false));
    await page.waitForTimeout(800);
    report.check(await chips() === 0, 'the switch "Lines of Robots" takes the lines away');
    await page.screenshot({ path: path.join(folder, 'chart-lines-off.png') });
    await page.evaluate(() => setChartOption('robotLines', true));
    await page.waitForTimeout(800);
    report.check(await chips() === groups.size, 'the switch brings the lines back');
    report.check(errors.length === 0, `no errors in the page${errors.length ? `: ${errors.slice(0, 3).join(' | ')}` : ''}`);
    console.log(`  screenshots: ${folder}`);
  } finally {
    await browser.close();
  }
}

async function run(options, call, report) {
  const text = options.file ? fs.readFileSync(options.file, 'utf8') : syntheticTicks(options.ticks);
  await call('POST', '/api/test/providers', { name: PROVIDER });
  const imported = await call('POST', `/api/test/providers/${PROVIDER}/symbols?name=${options.symbol}` +
    `&file=${encodeURIComponent(options.file ? path.basename(options.file) : `${options.symbol}.csv`)}`, undefined,
  text);
  console.log(`test data: ${imported.count} ticks of ${imported.name} (${imported.format})`);
  const catalog = await call('GET', '/api/desk/robots');
  const programs = options.robots.length ? options.robots : catalog.map((program) => program.id);
  for (const name of programs) {
    if (!catalog.some((program) => program.id === name)) {
      throw new Error(`unknown robot ${name}, the catalog has: ${catalog.map((program) => program.id).join(', ')}`);
    }
  }
  let terminal = await call('POST', '/api/desk/terminals', { kind: 'emulator', name: `Check · ${options.symbol}`,
    balance: options.balance, currency: 'USD', leverage: options.leverage, hedging: false, speed: -1, paused: true,
    sources: [{ provider: PROVIDER, symbols: [imported.name] }] });
  const symbol = terminal.symbols[0].name;
  for (const name of programs) {
    const inputs = { lots: 0.01 };
    for (const [robot, key, value] of options.inputs) {
      if (robot === name) {
        inputs[key] = value;
      }
    }
    terminal = await call('POST', `/api/desk/terminals/${terminal.id}/robots`, { program: name, symbol,
      timeframe: options.timeframe, inputs });
  }
  const started = Date.now();
  await call('POST', `/api/desk/terminals/${terminal.id}/start`);
  terminal = await waitFor('the replay did not end', REPLAY_TIMEOUT, async () => {
    const snapshot = await call('GET', `/api/desk/terminals/${terminal.id}`);
    return snapshot.state === 'running' || snapshot.state === 'restoring' ? null : snapshot;
  });
  const plots = await call('GET', `/api/desk/terminals/${terminal.id}/plots`);
  const bid = terminal.symbols[0];
  console.log(`replay: ${terminal.ticks} ticks in ${((Date.now() - started) / 1000).toFixed(1)} s, state ` +
    `${terminal.state}${terminal.halt ? ` (${terminal.halt})` : ''}, balance ${terminal.account.balance}`);
  report.check(terminal.state === 'finished' || !!terminal.halt, `the replay ended: ${terminal.state} ` +
    `${terminal.error || terminal.halt || ''}`);
  report.check(terminal.ticks === imported.count || !!terminal.halt, `every tick was played (${terminal.ticks} of ` +
    `${imported.count})`);
  for (const robot of terminal.instances) {
    report.check(robot.state === 'running', `${robot.name} (${robot.id}): ${robot.state} ${robot.error || ''}, ` +
      `${robot.trades} trades, ${robot.wins} wins, profit ${robot.profit.toFixed(2)}, lines: ` +
      `${(robot.plots || []).map((plot) => plot.title).join(', ') || 'none'}`);
  }
  const errors = terminal.journal.filter((line) => line.level === 'error');
  report.check(errors.length === 0 || !!terminal.halt, `journal: ${errors.length} errors of the last ` +
    `${terminal.journal.length} lines${errors.length ? `, first: ${errors[0].source}: ${errors[0].text}` : ''}`);
  const range = { from: options.file ? 0 : START_MS, low: Infinity, high: -Infinity };
  for (const line of text.split('\n').slice(1)) {
    const price = Number(line.split('\t')[2]);
    if (price > 0) {
      range.low = Math.min(range.low, price);
      range.high = Math.max(range.high, price);
    }
  }
  checkPlots(report, plots, terminal.instances, range);
  await checkSpectra(report, call, terminal, plots);
  console.log(`last bid ${bid.bid}, lines of ${plots.robots.length} robots, epoch ${plots.epoch}`);
  return { plots, terminal };
}

async function main() {
  let options;
  try {
    options = parseArguments(process.argv.slice(2));
  } catch (error) {
    console.error(`${error.message}\n${USAGE}`);
    return 2;
  }
  const binary = path.resolve(options.binary || BINARIES.find((place) => fs.existsSync(place)) || BINARIES[0]);
  if (!fs.existsSync(binary)) {
    console.error(`no server binary at ${binary}: build it (make metabox) or pass --binary`);
    return 2;
  }
  const config = path.join(options.work, 'config');
  const shots = path.join(options.work, 'shots');
  fs.rmSync(config, { recursive: true, force: true });
  fs.mkdirSync(config, { recursive: true });
  fs.mkdirSync(shots, { recursive: true });
  const origin = `http://127.0.0.1:${options.port}`;
  const log = fs.openSync(path.join(options.work, 'server.log'), 'w');
  const server = spawn(binary, ['--serve', '--address', `127.0.0.1:${options.port}`], { cwd: options.work,
    env: Object.assign({}, process.env, { XDG_CONFIG_HOME: config }), stdio: ['ignore', log, log],
    detached: options.keep });
  let stopped = false;
  server.on('exit', () => {
    stopped = true;
  });
  const call = makeClient(origin);
  const report = makeReport();
  let code = 0;
  try {
    await waitFor('the server did not start, see server.log', SERVER_TIMEOUT, () => {
      if (stopped) {
        throw new Error('server exited');
      }
      return call('GET', '/api/about');
    });
    console.log(`server: ${binary} at ${origin}, scratch ${options.work}`);
    const { plots, terminal } = await run(options, call, report);
    if (options.shots) {
      await shoot(report, options, origin, plots, shots);
    }
    await checkInputs(report, call, terminal);
    if (!terminal.halt) {
      await checkBreaks(report, call, terminal);
    }
    await checkHistory(report, call, terminal);
    code = report.failures.length === 0 ? 0 : 1;
    console.log(code === 0 ? 'deskcheck: all checks passed' : `deskcheck: ${report.failures.length} checks FAILED`);
  } catch (error) {
    console.error(`deskcheck could not run: ${error.message} (log: ${path.join(options.work, 'server.log')})`);
    code = 2;
  }
  if (options.keep && !stopped) {
    server.unref();
    console.log(`the server stays at ${origin}/ (pid ${server.pid}), stop it with: kill ${server.pid}`);
  } else if (!stopped) {
    server.kill('SIGTERM');
  }
  return code;
}

main().then((code) => process.exit(code), (error) => {
  console.error(error);
  process.exit(2);
});
