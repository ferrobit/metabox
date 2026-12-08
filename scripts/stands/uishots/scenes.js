'use strict';

// NOTE: One scene = one screenshot. Every scene starts from a freshly loaded page, so scenes do
// not depend on each other and can run in parallel. Add a scene here to cover a new screen.
// The trading desk (terminals, robots, runs, live quotes) is the in-browser demo model of
// pkg/gui/web/desk.js with a frozen clock; test data providers and import come from the mock server.

const fs = require('fs');
const mock = require('./mock');
const LEVELS = mock.DEFAULTS.compressionLevels;

const EURUSD = { kind: 'test', provider: 'dukascopy', symbol: 'EURUSD' };
const GBPUSD = { kind: 'test', provider: 'dukascopy', symbol: 'GBPUSD' };
const NATIVE = { kind: 'test', provider: 'histdata', symbol: 'EURUSD.m1' };
const PAUSED = { kind: 'test', provider: 'histdata', symbol: 'EURCHF' };
const HOURLY = { kind: 'test', provider: 'finam', symbol: 'SBER.h1' };
const LIVE = { kind: 'live', provider: 'mt5-main', symbol: 'EURUSD' };
const GOLD = { kind: 'live', provider: 'mt5-main', symbol: 'XAUUSD' };
const THEMES = ['themeModernDark', 'themeModernLight', 'themeAbyss', 'themeDracula', 'themeNord', 'themeMonokai',
  'themeCatppuccinMocha', 'themeGithubDark', 'themeGithubLight', 'themeSolarizedLight'];
const EMULATED = { kind: 'live', provider: 'emu-1', symbol: 'EURUSD' };
const TALL = [1400, 1000];
// NOTE: A chart is laid out again one frame after its panel changes size: marks are asked after that.
const LAYOUT_PAUSE = 300;
const DETAIL_PAUSE = 1200;

const call = (name, ...values) => (page) => page.evaluate(([name, values]) => {
  window[name](...values);
}, [name, values]);
const command = (id) => call('runCommand', id);
const settings = (section) => call('openSettings', section);
const side = (view) => call('showSide', view);
const bottom = (id) => call('showBottom', id);
const place = (view, position) => call('addSidePanel', view, position);
// NOTE: Drags a button of the activity bar to a point of the window with the mouse, waits for the mark of
// the place its view would take in the dock and drops it there.
const dropButton = (view, x, y) => async (page) => {
  const box = await page.locator(`.activity-button[data-view="${view}"]`).boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + 40, box.y + 10, { steps: 4 });
  await page.mouse.move(x, y, { steps: 8 });
  await page.mouse.move(x + 1, y + 1);
  await page.waitForFunction(() => !document.querySelector('.dock-drop').hidden);
  await page.mouse.up();
  await page.waitForFunction(() => document.querySelector('.dock-drop').hidden);
};
const menu = (label) => (page) => page.locator('.menubar-item', { hasText: label }).click();
const item = (page, label) => page.locator('.menu-item', { hasText: label }).last().hover();
const steps = (...list) => async (page) => {
  let result;
  for (const step of list) {
    const value = await step(page, result);
    result = value === undefined ? result : value;
  }
  return result;
};
const wait = (time) => (page) => page.waitForTimeout(time);
// NOTE: The level row of the database form: hidden without compression, else the levels of the codec.
const checkLevels = (codec, wanted, labels, scope = '') => async (page) => {
  const found = await page.evaluate((scope) => {
    const row = document.querySelector(`${scope} .database-form .compression-level`);
    const select = row.querySelector('select');
    return { hidden: row.hidden, value: select.value, labels: [...select.options].map((option) => option.text) };
  }, scope);
  if (codec === 'none' ? !found.hidden : found.hidden || found.value !== wanted) {
    throw new Error(`the level of ${codec} must be "${wanted}": ${JSON.stringify(found)}`);
  } else if (labels && JSON.stringify(labels) !== JSON.stringify(found.labels)) {
    throw new Error(`the levels of ${codec} must be ${JSON.stringify(labels)}: ${JSON.stringify(found.labels)}`);
  }
};
const tabBox = (page, id, part) => page.evaluate(([id, part]) => {
  const rect = tabs.get(id)[part].getBoundingClientRect();
  return { x: rect.x + rect.width / 2, y: rect.y + rect.height / 2 };
}, [id, part]);
// NOTE: Closes a tab with the mouse: the pointer rests on the tab, then its close button is clicked.
const closeTab = (id) => async (page) => {
  const tab = await tabBox(page, id, 'element');
  await page.mouse.move(tab.x, tab.y);
  const close = await tabBox(page, id, 'close');
  await page.mouse.click(close.x, close.y);
};
// NOTE: Drags a tab of the dock with the mouse to a point of the window and drops it there.
const dragTab = (id, x, y) => async (page) => {
  const tab = await tabBox(page, id, 'element');
  await page.mouse.move(tab.x, tab.y);
  await page.mouse.down();
  await page.mouse.move(tab.x + 12, tab.y + 6, { steps: 2 });
  await page.mouse.move(x, y, { steps: 8 });
  await page.mouse.move(x + 1, y + 1);
  await page.mouse.up();
};
const centerBox = (page) => page.evaluate(() => {
  const group = dock.groups.find((item) => item.api.location.type === 'grid' && isEditorGroup(item));
  if (!group) {
    return 'no group of editors';
  }
  const rect = group.element.getBoundingClientRect();
  return [rect.left, rect.top, rect.width, rect.height].map(Math.round).join(' ');
});
// NOTE: The editor area keeps its place and its size when its last tab is closed or taken away, and a page
// opened later fills the same place. The scene fails when the group of editors moved or changed its size,
// when the empty area shows no watermark or when an empty group is left after a page was opened.
const checkCenter = (empty, list) => async (page) => {
  const before = await centerBox(page);
  await steps(...list)(page);
  await page.waitForTimeout(LAYOUT_PAUSE);
  const after = await centerBox(page);
  const marked = await page.evaluate(() => dock.groups.some((group) => group.panels.length === 0 &&
    !!group.element.querySelector('.watermark')));
  if (after !== before || marked !== empty) {
    throw new Error(`the editor area changed: ${before} -> ${after}, watermark ${marked}`);
  }
};
const keepsCenter = (...list) => checkCenter(true, list);
const fillsCenter = (...list) => checkCenter(false, list);
const watermarkRow = (label) => (page) => page.locator('.watermark-row', { hasText: label }).first();
// NOTE: The wave over a panel (panelWave) runs for a second: a screenshot would catch it anywhere or not at all.
// `waveHold` stops every wave as it starts (the screenshot leaves an animation that stands alone), so a wave
// that was drawn stays. `waveOver` fails unless one wave lies over the group of that panel (its id or the start
// of it) and starts at that side, then puts the wave at WAVE_TIME of its run: Chromium draws a time that is set
// in the frame of the start only after the next change. `parts` is 1 with reduced motion: the frame without the
// crest. `waveNone` fails when a wave was drawn. `raise` and `front` put a panel in front as the dock does,
// without a wave.
const WAVE_TIME = 260;
const waveHold = (page) => page.evaluate(() => {
  const hold = () => {
    for (const animation of document.getAnimations()) {
      if (String(animation.animationName).startsWith('panel-wave')) {
        animation.playbackRate = 0;
      }
    }
  };
  document.addEventListener('animationstart', hold, true);
  hold();
});
const waveList = (page) => page.evaluate(() => [...document.querySelectorAll('.panel-wave')].map((layer) => {
  const group = dock.groups.find((item) => item.element === layer.parentElement);
  return `${group && group.activePanel ? group.activePanel.id : layer.parentElement.className} ` +
    `${layer.className.replace('panel-wave ', '')}`;
}));
const waveOver = (id, from, parts = 2) => async (page) => {
  await page.waitForFunction((parts) => document.querySelector('.panel-wave') &&
    document.querySelector('.panel-wave').getAnimations({ subtree: true }).length === parts &&
    document.querySelector('.panel-wave').getAnimations({ subtree: true }).every((animation) =>
      animation.playbackRate === 0), parts);
  const found = await waveList(page);
  if (found.length !== 1 || !found[0].startsWith(id) || !found[0].endsWith(` from-${from}`)) {
    throw new Error(`one wave must run over ${id} from the ${from}: ${JSON.stringify(found)}`);
  }
  await page.evaluate((time) => new Promise((resolve) => {
    for (const animation of document.querySelector('.panel-wave').getAnimations({ subtree: true })) {
      animation.currentTime = time;
    }
    requestAnimationFrame(() => requestAnimationFrame(resolve));
  }), WAVE_TIME);
};
const waveNone = (text) => async (page) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const found = await waveList(page);
  if (found.length !== 0) {
    throw new Error(`${text}: no wave must run, found ${JSON.stringify(found)}`);
  }
};
const waveClear = (page) => page.evaluate(() => document.querySelectorAll('.panel-wave').forEach((layer) =>
  layer.remove()));
const raise = (view) => call('raiseSide', view);
const front = (id) => (page) => page.evaluate((id) => dock.getPanel(id).api.setActive(), id);
const click = (selector, text) => (page) => (text ? page.locator(selector, { hasText: text }) :
  page.locator(selector)).first().click();

// NOTE: A scene with a terminal emulator answers GET /api/desk/terminals with one emulator and
// waits until the desk has mirrored it into its model.
const EMULATOR = { 'GET /api/desk/terminals$': [mock.emulator()] };
const BENCH = { 'GET /api/desk/terminals$': [mock.bench()] };
const BROKE = { 'GET /api/desk/terminals$': [mock.broke()] };
const STOPPED = { 'GET /api/desk/terminals$': [mock.stopped()] };
const SCHEME_ROBOT = { 'GET /api/desk/terminals$': [mock.schemeRobot()] };
const PAIR = { 'GET /api/desk/terminals$': [mock.pair()],
  'GET /api/desk/terminals/[^/]+/plots$': (query) => mock.plots(query, ['ma-cross', 'minimax']),
  'GET /api/desk/terminals/[^/]+/spectra$': (query) => mock.spectra(query) };
const WAITING = Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.waiting()] });
const BAND_WAIT = Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.waiting('the price to leave the ' +
  'noise band')] });
// NOTE: Minimax and a robot of the scheme spectra-apart: five panes under the prices (RSI of the chart, the
// spectrum of Minimax, the two spectra and the restored price of the scheme).
const PANES = Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.schemePanes()],
  'GET /api/desk/terminals/[^/]+/plots$': (query) => mock.plots(query, ['ma-cross', 'minimax', 'spectra-apart']) });
const PANE_NAMES = ['RSI 14', 'Minimax · Fourier spectrum', 'spectra-apart · Wavelet spectrum',
  'spectra-apart · Filtered spectrum', 'spectra-apart · Restored price'];
// NOTE: Minimax and a robot of the scheme waves-pane (mock.SYNAPSE_WAVES_PANE): its two spectra, its price and
// the restored price in one pane Waves. The mock answers with what the chart wrote last (puts) or with the given
// scheme.
const waves = (scheme) => {
  const puts = [];
  return { puts, mock: Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.schemePanes('waves-pane')],
    'GET /api/desk/terminals/[^/]+/plots$': (query) => mock.plots(query, ['ma-cross', 'minimax', 'waves-pane']),
    'GET /api/synapse/schemes/waves-pane$': () => puts.length ? puts[puts.length - 1] :
      scheme || mock.SYNAPSE_WAVES_PANE,
    'PUT /api/synapse/schemes/waves-pane$': (query, body) => {
      puts.push(JSON.parse(body));
      return { blocks: [], links: [] };
    } }) };
};
const WAVES = waves();
const WAVES_OFF = waves();
const WAVES_PAGE = waves();
const wavesOff = (...ids) => waves(Object.assign({}, mock.SYNAPSE_WAVES_PANE, {
  blocks: mock.SYNAPSE_WAVES_PANE.blocks.map((block) => ids.includes(block.id) ?
    Object.assign({}, block, { conf: Object.assign({}, block.conf, { Shown: false }) }) : block) }));
const WAVES_PRICES = wavesOff('spectrum', 'filtered');
const WAVES_NONE = wavesOff('spectrum', 'filtered', 'price', 'restored');
const WAVE_PANES = ['RSI 14', 'Minimax · Fourier spectrum', 'waves-pane · Waves'];
// NOTE: A robot of the scheme of docs/scheme_samples/fourier-filter.msh: its filtered price over the prices at its
// own times, the mark of its History where the window begins and both spectra in its pane Spectrum.
const OVERLAY = Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.schemePanes('fourier-filter')],
  'GET /api/desk/terminals/[^/]+/plots$': (query) => mock.plots(query, ['ma-cross', 'fourier-filter']) });
// NOTE: The robot of the sample wavelet-filter: its restored price over the prices covers the 10 min of its pane
// Waves, though its History keeps 1 min.
const WAVELET = Object.assign({}, PAIR, { 'GET /api/desk/terminals$': [mock.schemePanes('wavelet-filter')],
  'GET /api/desk/terminals/[^/]+/plots$': (query) => mock.plots(query, ['ma-cross', 'wavelet-filter']) });
const WIDE_TALL = [1720, 1000];
// NOTE: The tooltip near the cursor is off: a scene with the pointer on the chart shows what is under it.
const QUIET = { 'metabox.chart.options': JSON.stringify({ tooltip: false }) };
// NOTE: The same robot of fourier-filter tells the state of its scheme: the inspector shows its blocks.
const INSPECTED = Object.assign({}, OVERLAY, {
  'GET /api/desk/terminals/[^/]+/robots/[^/]+/state$': mock.stateOf(mock.SYNAPSE_FOURIER_FILTER) });
// NOTE: Minimax that trades the turns of its line has no band: its window is a shaded stretch.
const TURNS = Object.assign({}, PAIR, { 'GET /api/desk/terminals/[^/]+/plots$': (query) =>
  mock.plots(query, ['ma-cross', 'minimax-turns']) });
// NOTE: A scene without the demo starts like a window whose user has switched the demo off.
const NO_DEMO = { 'metabox.demo': 'off' };
// NOTE: A scene with the demo terminals of the server: the MetaTrader terminals of the demo come from it
// and the generated ones give way to them.
const DEMO_SERVER = { 'POST /api/desk/demo$': mock.demoTerminals(), 'GET /api/desk/terminals$': mock.demoTerminals() };
// NOTE: A scene with the MetaTrader 5 terminals of the server: imported, added by hand and gone.
const METATRADER = { 'GET /api/desk/terminals$': mock.metatraderTerminals() };
// NOTE: A scene with the states of the monitor of real terminals: not running, started by hand, refused, silent.
const METATRADER_MONITOR = { 'GET /api/desk/terminals$': mock.metatraderMonitor() };
const MT5 = { kind: 'live', provider: 'mt5-1', symbol: 'EURUSD' };
// NOTE: A scene whose MetaTrader 5 terminal changes its connection while the scene runs: `stage` picks what
// GET /api/desk/terminals answers from then on (mock.metatraderLink) and the desk asks at once. The history of
// a symbol is given only by a connected terminal, as the server does.
const linkStages = () => {
  const stages = mock.metatraderLink();
  const state = { now: 'connected' };
  const stage = (name) => async (page) => {
    state.now = name;
    await page.evaluate(() => desk.refresh());
    await page.waitForFunction((online) => desk.link('mt5-1').online === online &&
      !desk.link('mt5-1').pending, name === 'connected');
  };
  const history = (symbol) => (query) => state.now === 'connected' ? mock.respond('GET',
    new URL(`http://stand/api/desk/terminals/mt5-1/symbols/${symbol}/quotes?${query}`), {}, [], '') :
    { status: 400, json: { error: 'bad request: terminal is not connected' } };
  // NOTE: The window is loaded again with its layout while the terminal is at the given stage: a start of the
  // program with charts that were open, which are made before the desk has heard of any terminal.
  const restart = (name) => async (page) => {
    state.now = name;
    await page.evaluate(() => saveLayout());
    await page.reload();
    await page.waitForFunction(() => typeof views !== 'undefined' && typeof desk !== 'undefined' &&
      [...views.values()].some((view) => view.name === 'chart') && !desk.link('mt5-1').pending);
  };
  const overrides = { 'GET /api/desk/terminals$': () => stages[state.now] };
  for (const symbol of ['EURUSD', 'GBPUSD', 'USDJPY']) {
    overrides[`GET /api/desk/terminals/mt5-1/symbols/${symbol}/quotes$`] = history(symbol);
  }
  return { mock: overrides, stage, restart };
};
const LINK_LOST = linkStages();
const LINK_WAITING = linkStages();
const LINK_BACK = linkStages();
const mt5Chart = (symbol) => Object.assign({}, MT5, { symbol });
// NOTE: A chart that waits for its terminal: opened, not loaded, marked as not connected.
const waitingChart = (symbol) => async (page) => {
  const id = await open('chart', mt5Chart(symbol))(page);
  await page.waitForFunction((id) => views.get(id) && views.get(id).offline && !views.get(id).info &&
    !!views.get(id).chart, id);
  return id;
};
// NOTE: A chart opened while the terminal is silent: its symbol is known, its history was refused.
const emptyChart = (symbol) => async (page) => {
  const id = await open('chart', mt5Chart(symbol))(page);
  await page.waitForFunction((id) => views.get(id) && views.get(id).offline && views.get(id).info &&
    views.get(id).count === 0 && !views.get(id).loading && !!views.get(id).chart, id);
  return id;
};
const markedCharts = (count) => (page) => page.waitForFunction((count) =>
  document.querySelectorAll('.mb-tab.offline').length === count, count);
// NOTE: The charts were opened while the terminal was away and nobody reloads them: each must have read its
// history by itself and must not be marked any more.
const loadedCharts = (count) => (page) => page.waitForFunction((count) => {
  const list = [...views.values()].filter((view) => view.name === 'chart' && view.params.provider === 'mt5-1');
  return list.length === count && list.every((view) => view.info && view.count > 0 && !view.offline && !view.loading) &&
    document.querySelectorAll('.mb-tab.offline, .series-badge.offline, .chart-link').length === 0;
}, count);
const connected = (page) => page.waitForFunction(() => desk.model.terminals.filter((item) => item.kind === 'mt5')
  .length === 3);
const served = (page) => page.waitForFunction(() => desk.model.terminals.some((item) => item.kind === 'demo') &&
  desk.model.instances.some((item) => item.remote));
const emulated = (page) => page.waitForFunction(() => desk.model.terminals.some((item) => item.remote) &&
  desk.model.instances.some((item) => item.remote));
// NOTE: The list of robots of the open dialog must have these groups (none: a plain list), My Schemes aside: the
// stand does not know the schemes of the user. The list is then shown open as a list box, as a picture of a
// native drop-down list cannot be taken.
const robotGroups = (labels) => async (page) => {
  const found = await page.evaluate(() => {
    const select = [...document.querySelectorAll('dialog[open] select')].find((item) =>
      [...item.options].some((option) => option.value.startsWith('standard:')));
    const groups = [...select.querySelectorAll('optgroup')];
    select.size = Math.min(select.options.length + groups.length, 16);
    Object.assign(select.style, { height: 'auto', backgroundImage: 'none', padding: '4px' });
    return { groups: groups.map((group) => ({ label: group.label,
      server: [...group.children].every((option) => desk.robot(option.value).server) })),
    plain: [...select.children].every((item) => item.tagName === 'OPTION') };
  });
  const wanted = labels.map((label) => ({ label, server: !label.startsWith('Demo') }));
  const groups = found.groups.filter((group) => group.label !== 'My Schemes');
  if (labels.length === 0 ? !found.plain : JSON.stringify(groups) !== JSON.stringify(wanted)) {
    throw new Error(`the list of robots must have the groups ${JSON.stringify(wanted)}: ${JSON.stringify(found)}`);
  }
};

// NOTE: Puts the pointer on a handle of a cursor of the chart (a breakpoint, the start of the replay): its
// bar with the time and the button shows up. With a shift the handle is dragged that far and held.
const handle = (index, shift) => async (page) => {
  const grip = page.locator('.chart-handle:not([hidden]) .chart-handle-grip').nth(index);
  await grip.waitFor();
  const box = await grip.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  if (shift) {
    await page.mouse.down();
    await page.mouse.move(box.x + box.width / 2 + shift, box.y + box.height / 2, { steps: 4 });
  }
};

// NOTE: The lines of the robots come with the next poll of the desk: the chart adds them by itself.
const robotLines = (count) => (page) => page.waitForFunction((count) =>
  document.querySelectorAll('.chart-chip[data-id^="robot-"]').length >= count, count);

const open = (name, params, options) => (page) => page.evaluate(([name, params, options]) => {
  const panel = openSymbol(name, params, options);
  return panel && panel.id;
}, [name, params, options || {}]);

const chart = (params, timeframe, options) => async (page) => {
  const id = await open('chart', params, options)(page);
  await page.waitForFunction((id) => views.get(id) && views.get(id).info && views.get(id).count > 0, id);
  if (timeframe) {
    await page.evaluate(([id, timeframe]) => {
      const view = views.get(id);
      view.setMode('candles');
      view.setTimeframe(timeframe);
    }, [id, timeframe]);
    await page.waitForFunction((id) => views.get(id).candles && views.get(id).count > 0 && !views.get(id).loading, id);
  }
  await page.waitForFunction((id) => !!views.get(id).chart, id);
  return id;
};

const indicators = (...keys) => (page, id) => page.evaluate(([id, keys]) => {
  const study = views.get(id).study;
  study.clear();
  for (const key of keys) {
    const [name, placement] = key.split('@');
    const added = study.add(name);
    if (placement) {
      study.change(added.id, { placement });
    }
  }
  return id;
}, [id, keys]);

// NOTE: Changes the inputs of the first indicator with the key, as the settings popover does.
const inputsOf = (key, inputs) => (page, id) => page.evaluate(([id, key, inputs]) => {
  const study = views.get(id).study;
  const item = study.items.find((entry) => entry.key === key);
  study.change(item.id, { inputs: { ...item.inputs, ...inputs } });
  return id;
}, [id, key, inputs]);

// NOTE: Shows the whole history of a tick chart and waits for the reduced ticks of the server.
const wholeHistory = () => async (page, id) => {
  await page.evaluate((id) => views.get(id).chart.dispatchAction({ type: 'dataZoom', start: 0, end: 100 }), id);
  await page.waitForFunction((id) => {
    const view = views.get(id);
    const window = view.study.range();
    return view.detail.step !== 0 && view.detail.level(window.endValue - window.startValue) === view.detail.step &&
      view.badge.textContent.includes(' of ');
  }, id);
  return id;
};

// NOTE: Zooms the chart in to the given share of its window at the right edge, as the wheel does: single
// ticks get wide enough to show how the price line joins them.
const closer = (share) => async (page, id) => {
  await page.evaluate(([id, share]) => {
    const view = views.get(id);
    const window = view.study.range();
    view.chart.dispatchAction({ type: 'dataZoom', endValue: window.endValue,
      startValue: window.endValue - (window.endValue - window.startValue) * share });
  }, [id, share]);
  await page.waitForTimeout(LAYOUT_PAUSE);
  return id;
};

// NOTE: Shows the minutes around the clock of the replay: the restored curve of a robot covers only its
// window, which is a few minutes of a chart of ticks. One jump of the window into the middle of the data
// loads the finer ticks while the lines still move to the new window: no line may stay between the two.
const replayed = (before, after) => async (page, id) => {
  await page.evaluate(([id, before, after]) => {
    const view = views.get(id);
    const clock = desk.bench(view.params).clock;
    view.chart.dispatchAction({ type: 'dataZoom', startValue: view.study.placeOf(clock - before * 60000),
      endValue: view.study.placeOf(clock + after * 60000) });
  }, [id, before, after]);
  await page.waitForTimeout(DETAIL_PAUSE);
  return id;
};

// NOTE: Narrows the window of the chart to its earliest part, as a zoom and a drag back do. The pane of a
// robot is not a picture of the screen: its legend must tell the same window of the robot as before.
const earlier = (share) => async (page, id) => {
  await page.waitForFunction(() => [...document.querySelectorAll('.chart-chip-values')].some((item) =>
    item.title.includes(' · window ')));
  const read = () => page.evaluate(() => ([...document.querySelectorAll('.chart-chip-values')].map((item) =>
    item.title).find((text) => text.includes(' · window ')) || '').split(' · window ')[1] || '');
  const before = await read();
  await page.evaluate(([id, share]) => {
    const view = views.get(id);
    const window = view.study.range();
    view.chart.dispatchAction({ type: 'dataZoom', startValue: window.startValue,
      endValue: window.startValue + (window.endValue - window.startValue) * share });
  }, [id, share]);
  await page.waitForTimeout(DETAIL_PAUSE);
  const after = await read();
  if (before === '' || after !== before) {
    throw new Error(`the pane of the robot changed with the window of the chart: "${before}" became "${after}"`);
  }
  return id;
};

// NOTE: Picks a value of a list of the open dialog by the label of its field.
const choose = (label, value) => (page) => page.locator('dialog[open] .field', { hasText: label }).first()
  .locator('select').selectOption(value);

// NOTE: Puts the pointer on the chip of an indicator or of a robot: its buttons show up.
const chipOf = (text) => async (page) => {
  const chip = page.locator('.chart-chip', { has: page.locator('.chart-chip-name', { hasText: text }) }).last();
  await chip.hover();
};

// NOTE: The inspector must stand at the right edge of the dock with these blocks in its list and these values in
// its rows (a row is named block.Conf|In|Out.name), and tell the tick the values are of.
const inspected = (blocks, rows) => async (page) => {
  await page.waitForFunction((count) => document.querySelectorAll('.inspector-block').length === count &&
    [...document.querySelectorAll('.inspector-cell')].every((cell) => cell.textContent !== ''), blocks.length);
  const found = await page.evaluate(() => {
    const frame = document.getElementById('dock').getBoundingClientRect();
    const rect = dock.getPanel('side:inspector').group.element.getBoundingClientRect();
    const rows = {};
    for (const box of document.querySelectorAll('.inspector-block')) {
      for (const row of box.querySelectorAll('.inspector-row:not(.none)')) {
        const kind = row.classList.contains('conf') ? 'Conf' : row.classList.contains('in') ? 'In' : 'Out';
        rows[`${box.dataset.block}.${kind}.${row.querySelector('.inspector-label').textContent}`] =
          [...row.querySelector('.inspector-value').childNodes].map((node) => node.textContent).join(' ');
      }
    }
    return { right: Math.abs(frame.right - rect.right) < 2 && rect.left > frame.left + frame.width / 2, rows,
      blocks: [...document.querySelectorAll('.inspector-block')].map((box) => box.dataset.block),
      note: document.querySelector('.inspector-note').textContent,
      wide: [...document.querySelectorAll('.inspector-row')].filter((row) => row.scrollWidth > row.clientWidth).length };
  });
  if (!found.right) {
    throw new Error('the inspector must stand at the right edge of the window');
  } else if (JSON.stringify(found.blocks) !== JSON.stringify(blocks)) {
    throw new Error(`the inspector must show the blocks ${JSON.stringify(blocks)}: ${JSON.stringify(found.blocks)}`);
  } else if (!/^After the tick at \d\d:\d\d:\d\d\.\d{3} UTC$/.test(found.note)) {
    throw new Error(`the inspector must tell the tick of its values: '${found.note}'`);
  } else if (found.wide !== 0) {
    throw new Error(`${found.wide} rows of the inspector are wider than the view`);
  }
  for (const [key, text] of Object.entries(rows || {})) {
    if (found.rows[key] !== text) {
      throw new Error(`the row ${key} shows '${found.rows[key]}', not '${text}'`);
    }
  }
  await page.waitForTimeout(LAYOUT_PAUSE);
};

// NOTE: The panes under the prices must stand in this order: the names of their chips from the top down.
const paneOrder = (wanted) => async (page) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const found = await page.evaluate(() => [...document.querySelectorAll('.chart-legend')]
    .filter((legend) => !legend.querySelector('.chart-title') && legend.querySelector('.chart-chip-name'))
    .sort((one, two) => parseFloat(one.style.top) - parseFloat(two.style.top))
    .map((legend) => legend.querySelector('.chart-chip-name').textContent.trim()));
  if (JSON.stringify(found) !== JSON.stringify(wanted)) {
    throw new Error(`the panes must be ${JSON.stringify(wanted)}: ${JSON.stringify(found)}`);
  }
};

// NOTE: A click on the name of a chip opens the card of its indicator or of its robot.
const chipCard = (text) => async (page) => {
  await page.locator('.chart-chip-name', { hasText: text }).last().click();
  await page.locator('.popover.study-popover').waitFor();
  await page.waitForTimeout(LAYOUT_PAUSE);
};

// NOTE: Every indicator and every robot of the chart must compute on a source without records: the card of a chip
// does so to learn whether a line is colored by its direction.
const emptyComputed = async (page) => {
  const failed = await page.evaluate(() => [...INDICATORS, ...ROBOT_INDICATORS.values()].flatMap((indicator) => {
    try {
      indicator.compute(emptySource(), Object.fromEntries(indicator.inputs.map(([name, , value]) => [name, value])));
      return [];
    } catch (error) {
      return [`${indicator.key}: ${error.message}`];
    }
  }));
  if (failed.length > 0) {
    throw new Error(`these must compute on a source without records: ${failed.join('; ')}`);
  }
};

// NOTE: Presses a button of the chip of a pane: its buttons show up under the pointer.
const chipButton = (text, title) => async (page) => {
  const chip = page.locator('.chart-chip', { has: page.locator('.chart-chip-name', { hasText: text }) }).last();
  await chip.hover();
  await chip.locator(`button[title="${title}"]`).click();
  await page.waitForTimeout(LAYOUT_PAUSE);
};

// NOTE: Drags the pane of a chip by its name to the gap under the pane of another chip. Without `release` the
// button stays down: the picture shows the shaded pane and the line of the gap it goes to.
const dragPane = (text, under, release) => async (page) => {
  const box = await page.locator('.chart-chip-name', { hasText: text }).last().boundingBox();
  const y = await page.evaluate((under) => {
    const chip = [...document.querySelectorAll('.chart-chip')].find((entry) =>
      entry.querySelector('.chart-chip-name').textContent.includes(under));
    const study = [...views.values()].find((view) => view.study && view.study.overlay.contains(chip)).study;
    const grid = study.info.grids.find((entry) => entry.item && entry.item.id === chip.dataset.id);
    return study.overlay.getBoundingClientRect().top + grid.top + grid.height + 4;
  }, under);
  const x = box.x + box.width / 2;
  await page.mouse.move(x, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(x, box.y + box.height / 2 + 12, { steps: 3 });
  await page.mouse.move(x, y, { steps: 12 });
  if (release) {
    await page.mouse.up();
    await page.waitForTimeout(LAYOUT_PAUSE);
  } else if (await page.locator('.chart-pane-shade').count() !== 1 ||
    !(await page.locator('.chart-pane-drop').isVisible())) {
    throw new Error('a dragged pane must be shaded and the gap it goes to marked by a line');
  }
};

// NOTE: The study of the chart and the result of the robot pane with the title, in the page.
const PANE_RESULT = `const study = [...views.values()].find((view) => view.study && view.study.items).study;
  const item = study.items.find((entry) => entry.guest && indicatorOf(entry.key).short.endsWith(pane));
  const result = study.results.get(item.id);`;
// NOTE: The curves of a pane must cover its whole width: their first points at its left edge, their last ones at
// the right one.
const acrossPane = (pane, titles) => async (page) => {
  const found = await page.evaluate(new Function('[pane, titles]', `${PANE_RESULT}
    return titles.map((title) => {
      const part = result.parts.find((entry) => entry.name === title);
      return part && part.places ? [part.places[0], part.places[part.places.length - 1]] : null;
    });`), [pane, titles]);
  if (found.some((ends) => !ends || ends[0] > 0.01 || ends[1] < 0.99)) {
    throw new Error(`${titles.join(', ')} must lie across the pane ${pane}: ${JSON.stringify(found)}`);
  }
};
// NOTE: The pane must be drawn in this format (decibel, price) with these parts. The switches of a scheme come
// with its first reading: the pane is asked again for a while.
const paneDrawn = (pane, format, names) => async (page) => {
  let found = null;
  for (let attempt = 0; attempt < 20; attempt++) {
    found = await page.evaluate(new Function('pane', `${PANE_RESULT}
      return { format: indicatorOf(item.key).format, names: result.parts.map((part) => part.name),
        labels: (result.labels || []).map((label) => label[2]) };`), pane);
    if (found.format === format && JSON.stringify(found.names) === JSON.stringify(names)) {
      return;
    }
    await page.waitForTimeout(100);
  }
  throw new Error(`the pane ${pane} must be ${format} with ${JSON.stringify(names)}: ${JSON.stringify(found)}`);
};
// NOTE: The lines over the prices of the robot of a program must have the mark of this title as a lane of the
// stretches at the foot of the prices, inside the chart, and the curve of this title over the prices.
const markDrawn = (program, title, curve) => async (page) => {
  const found = await page.evaluate(([program, title, curve]) => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const item = study.items.find((entry) => entry.guest && (indicatorOf(entry.key).plots || {}).program === program &&
      !indicatorOf(entry.key).plots.pane);
    const result = item && study.results.get(item.id);
    const mark = result && (result.marks || []).find((entry) => entry[1] === title);
    const row = study.stretches.find((entry) => entry.title === title && entry.grid === 0);
    return { mark: mark && mark[0], box: row && row.box, width: study.plot.clientWidth,
      curve: !!result && result.parts.some((part) => part.name === curve) };
  }, [program, title, curve]);
  if (!found.mark || !found.box || !found.box.every(Number.isFinite) || found.box[0] < 0 ||
    found.box[0] + found.box[2] > found.width || !found.curve) {
    throw new Error(`the lane ${title} and the curve ${curve} of ${program} must be drawn: ${JSON.stringify(found)}`);
  }
};
// NOTE: The curve of this title over the prices must lie over the stretch of the lane of this title (from its start
// to its end within a pixel) and be drawn in the look of a restored price (RESTORED_STYLE of chart.js).
const curveOverLane = (curve, lane) => async (page) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const found = await page.evaluate(([curve, lane]) => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const row = study.stretches.find((entry) => entry.title === lane);
    const series = study.chart.getOption().series.find((entry) => entry.id && entry.id.endsWith(`/${curve}`));
    const pixel = (time) => study.chart.convertToPixel({ xAxisIndex: 0 }, study.placeOf(time));
    const drawn = [];
    for (let index = 0; series && index + 1 < series.data.length; index += 2) {
      if (Number.isFinite(series.data[index + 1])) {
        drawn.push(series.data[index]);
      }
    }
    return { row: !!row, series: !!series, style: series && series.lineStyle, wanted: RESTORED_STYLE,
      ends: row ? row.stretch.map(pixel) : [], drawn: drawn.length > 0 ? [drawn[0], drawn[drawn.length - 1]]
        .map((place) => study.chart.convertToPixel({ xAxisIndex: 0 }, place)) : [] };
  }, [curve, lane]);
  const near = (left, right) => Math.abs(left - right) <= 1.5;
  if (!found.row || !found.series || found.drawn.length !== 2 || !near(found.drawn[0], found.ends[0]) ||
    !near(found.drawn[1], found.ends[1]) || !Object.entries(found.wanted).every(([key, value]) =>
      JSON.stringify(found.style[key]) === JSON.stringify(value))) {
    throw new Error(`the curve ${curve} must lie over the lane ${lane} in the look of a restored price: ` +
      JSON.stringify(found));
  }
};
// NOTE: The stretches of the chart must be these, from the lowest lane up: [title, pane] (pane: true for a row of
// a pane, false for a History), each with a lane inside the plot that is as long as its stretch on the time axis.
const stretchesAre = (wanted) => async (page) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const found = await page.evaluate(() => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const series = study.chart.getOption().series.find((entry) => entry.id === 'stretches');
    return { drawn: !!series, left: study.info.left, width: study.plot.clientWidth - study.info.right,
      rows: study.stretches.map((row) => ({ title: row.title,
      pane: row.grid > 0, box: row.box, ends: row.stretch.map((time) =>
        study.chart.convertToPixel({ xAxisIndex: 0 }, study.placeOf(time))) })) };
  });
  const fine = found.rows.length === wanted.length && found.drawn === (wanted.length > 0) &&
    found.rows.every((row, index) => row.title === wanted[index][0] && row.pane === wanted[index][1] && row.box &&
      row.box.every(Number.isFinite) && row.box[0] >= 0 && row.box[0] + row.box[2] <= found.width + 4 &&
      row.box[2] >= Math.min(found.width, row.ends[1]) - Math.max(found.left, row.ends[0]));
  if (!fine) {
    throw new Error(`the stretches must be ${JSON.stringify(wanted)}: ${JSON.stringify(found)}`);
  }
};
// NOTE: Rests the pointer in the pane of the stretch of this title (on its lane at the foot of the prices with
// `lane`, and always for a History, which has no pane): the row must get its frame, and its funnel when it has a
// pane. No title: the pointer leaves for the prices and no row may stay linked.
const restStretch = (title, lane) => async (page) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const point = await page.evaluate(([title, lane]) => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const box = study.chart.getDom().getBoundingClientRect();
    const row = study.stretches.find((entry) => entry.title === title);
    if (!title) {
      return [box.left + study.info.left + 40, box.top + study.info.grids[0].top + 120];
    } else if (!row || !row.box) {
      return null;
    }
    const pane = study.info.grids[row.grid];
    return lane || row.grid === 0 ? [box.left + row.box[0] + row.box[2] - 6, box.top + row.box[1] + row.box[3] / 2] :
      [box.left + study.info.left + 240, box.top + pane.top + pane.height * 0.6];
  }, [title || '', !!lane]);
  if (!point) {
    throw new Error(`no stretch ${title} on the chart`);
  }
  await page.mouse.move(point[0] - 3, point[1] - 3);
  await page.mouse.move(point[0], point[1]);
  await page.waitForFunction((title) => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const row = study.stretches.find((entry) => entry.title === title);
    return title ? !!row && study.linked === row.id : study.linked === null;
  }, title || '');
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  const shapes = await page.evaluate(() => {
    const study = [...views.values()].find((view) => view.study && view.study.items).study;
    const list = study.chart.getZr().storage.getDisplayList(true);
    return { frames: list.filter((shape) => shape.name === 'stretch-frame').length,
      funnels: list.filter((shape) => shape.name === 'stretch-funnel').length,
      pane: study.linked !== null && study.stretches.find((row) => row.id === study.linked).grid > 0 };
  });
  if (shapes.frames !== (title ? 1 : 0) || shapes.funnels !== (shapes.pane ? 1 : 0)) {
    throw new Error(`the stretch ${title || 'of no row'} must have its frame${shapes.pane ? ' and funnel' : ''}: ` +
      JSON.stringify(shapes));
  }
};
// NOTE: Clicks the switch of an element in the open popover of the elements.
const toggleElement = (title) => async (page) => {
  await page.locator('.elements-popover .switch-row', { has: page.locator('.switch-label',
    { hasText: new RegExp(`^${title}$`) }) }).locator('.switch').click();
  await page.waitForTimeout(LAYOUT_PAUSE);
};
// NOTE: The switches of the open popover of the elements must be as given (title: on) and tell where they are kept.
const switchesAre = (wanted, kept) => async (page) => {
  const found = await page.evaluate(() => [...document.querySelectorAll('.elements-popover .switch-row')].map((row) =>
    [row.querySelector('.switch-label').textContent, row.querySelector('.switch').getAttribute('aria-checked') ===
      'true', row.querySelector('.switch-hint').textContent]));
  const states = Object.fromEntries(found.map(([title, on]) => [title, on]));
  if (JSON.stringify(states) !== JSON.stringify(wanted) || found.some((row) => !row[2].includes(kept))) {
    throw new Error(`the switches must be ${JSON.stringify(wanted)} kept ${kept}: ${JSON.stringify(found)}`);
  }
};
// NOTE: The scheme the chart wrote last must have these chart blocks on and off (id: Shown).
const shownWritten = (puts, wanted) => async () => {
  const last = puts[puts.length - 1];
  const found = last ? Object.fromEntries(last.blocks.filter((block) => block.id in wanted)
    .map((block) => [block.id, block.conf.Shown])) : null;
  if (!found || Object.keys(wanted).some((id) => found[id] !== wanted[id])) {
    throw new Error(`the scheme must be written with ${JSON.stringify(wanted)}: ${JSON.stringify(found)}`);
  }
};
// NOTE: What the chart keeps of a robot in the browser must be off for these elements.
const keptOff = (saved, off) => async (page) => {
  const found = await page.evaluate((saved) => (JSON.parse(localStorage.getItem('metabox.chart.robots') ||
    '{}')[saved] || {}).off, saved);
  if (JSON.stringify(found) !== JSON.stringify(off)) {
    throw new Error(`the robot '${saved}' must keep off ${JSON.stringify(off)}: ${JSON.stringify(found)}`);
  }
};

// NOTE: A robot keeps the place of its pane: what the chart saved for it in the browser.
const keptOrder = (saved, order) => async (page) => {
  const found = await page.evaluate((saved) => (JSON.parse(localStorage.getItem('metabox.chart.robots') ||
    '{}')[saved] || {}).order, saved);
  if (found !== order) {
    throw new Error(`the pane '${saved}' must be kept at ${order}: ${found}`);
  }
};

// NOTE: A candle chart opens on its latest candles; this moves the window to a mark of the kind.
const showMark = (type, level) => async (page, id) => {
  await page.evaluate(([id, type, level]) => {
    const view = views.get(id);
    const study = view.study;
    const found = study.markSeries(study.colors).data.filter((entry) => entry.mark.type === type &&
      entry.mark.level === level);
    const place = found[found.length >> 1].value[0];
    const window = study.range();
    const half = (window.endValue - window.startValue) / 2;
    view.chart.dispatchAction({ type: 'dataZoom', startValue: place - half, endValue: place + half });
  }, [id, type, level]);
  return id;
};

// NOTE: Narrows the window of the chart to its latest part, as a wheel zoom does, and waits for the refit.
const narrow = (share) => async (page, id) => {
  await page.evaluate(([id, share]) => {
    const view = views.get(id);
    const window = view.study.range();
    const width = (window.endValue - window.startValue) * share;
    view.chart.dispatchAction({ type: 'dataZoom', startValue: window.endValue - width,
      endValue: window.endValue });
  }, [id, share]);
  await page.waitForTimeout(LAYOUT_PAUSE);
  return id;
};

// NOTE: Drags the prices of the chart (or the preview of Settings) with the mouse by `shift` pixels and checks
// the way of the window: the way of the mouse times the Drag Multiplier of Settings, the width kept.
const dragBy = (shift, preview, multiplier) => async (page, id) => {
  await page.waitForFunction((preview) => !preview || (settings.preview && settings.preview.chart), preview);
  await page.waitForTimeout(LAYOUT_PAUSE);
  const read = (key) => page.evaluate(([key, preview]) => {
    const chart = preview ? settings.preview.chart : views.get(key).chart;
    const rect = chart.getModel().getComponent('grid', 0).coordinateSystem.getRect();
    const box = chart.getDom().getBoundingClientRect();
    const [start, end] = chart.getModel().getComponent('dataZoom', 0).getPercentRange();
    return { x: box.left + rect.x + rect.width / 2, y: box.top + rect.y + rect.height / 2, width: rect.width,
      start, end, multiplier: dragMultiplier() };
  }, [key, !!preview]);
  const before = await read(id);
  if (multiplier && before.multiplier !== multiplier) {
    throw new Error(`the drag multiplier is ${before.multiplier}x, wanted ${multiplier}x`);
  }
  await page.mouse.move(before.x, before.y);
  await page.mouse.down();
  await page.mouse.move(before.x + shift, before.y, { steps: 8 });
  await page.mouse.up();
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  const after = await read(id);
  const span = before.end - before.start;
  const way = (before.start - after.start) / span;
  const wanted = shift / before.width * before.multiplier;
  if (Math.abs(way - wanted) > wanted * 0.01 || Math.abs(after.end - after.start - span) > span * 1e-6) {
    throw new Error(`a drag by ${shift} px at ${before.multiplier}x moved the window by ${way.toFixed(4)} of ` +
      `its width, wanted ${wanted.toFixed(4)}`);
  }
  return id;
};

// NOTE: Clicks a pane of the chart with the mouse, at a share of its width and at its middle.
const clickPane = (pane, share) => async (page, id) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const point = await page.evaluate(([id, pane, share]) => {
    const view = views.get(id);
    const rect = view.chart.getModel().getComponent('grid', pane).coordinateSystem.getRect();
    const box = view.chart.getDom().getBoundingClientRect();
    return [box.left + rect.x + rect.width * share, box.top + rect.y + rect.height / 2];
  }, [id, pane, share]);
  await page.mouse.click(point[0], point[1]);
  await page.waitForTimeout(LAYOUT_PAUSE);
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  return id;
};

// NOTE: Clicks a mark of the chart like a user does: the position of the mark is asked from the chart.
const clickMark = (type, level) => async (page, id) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const point = await page.evaluate(([id, type, level]) => {
    const view = views.get(id);
    const study = view.study;
    const box = view.host.getBoundingClientRect();
    const found = study.markSeries(study.colors).data.map((entry) => {
      const pixel = view.chart.convertToPixel({ xAxisIndex: 0, yAxisIndex: 0 }, entry.value);
      const offset = entry.symbolOffset || [0, 0];
      return { mark: entry.mark, x: pixel[0] + offset[0], y: pixel[1] + offset[1] };
    }).filter((entry) => entry.mark.type === type && (!level || entry.mark.level === level) && entry.x > 120 &&
      entry.x < box.width - study.info.right - 360 && entry.y > 70 && entry.y < study.info.grids[0].height - 10);
    const chosen = found[found.length >> 1];
    return chosen ? { x: box.left + chosen.x, y: box.top + chosen.y } : null;
  }, [id, type, level || '']);
  if (!point) {
    throw new Error(`no ${level || ''} ${type} mark in the visible part of the chart`);
  }
  await page.mouse.click(point.x, point.y);
  await page.locator('.popover').waitFor();
  return id;
};

const clickLine = () => async (page, id) => {
  await page.waitForTimeout(LAYOUT_PAUSE);
  const point = await page.evaluate((id) => {
    const view = views.get(id);
    const box = view.host.getBoundingClientRect();
    const entry = view.study.lines.find((line) => line.kind === 'position');
    return entry ? { x: box.left + 260, y: box.top + view.chart.convertToPixel({ yAxisIndex: 0 }, entry.price) } : null;
  }, id);
  if (!point) {
    throw new Error('no position line on the chart');
  }
  await page.mouse.click(point.x, point.y);
  await page.locator('.popover').waitFor();
  return id;
};

const hover = (x, y) => async (page, id) => {
  const box = await page.locator('.chart-canvas').first().boundingBox();
  await page.mouse.move(box.x + box.width * x, box.y + box.height * y);
  return id;
};

// NOTE: A view reads the records of another timeframe while its chart still shows the old ones: the
// pointer moves over the chart while the request of the new records is held, then after they came.
const hoverWhileLoading = (timeframe) => async (page, id) => {
  let release = null;
  const held = new Promise((resolve) => {
    release = resolve;
  });
  const match = (url) => url.pathname.endsWith('/candles') && url.searchParams.get('timeframe') === timeframe;
  const handler = async (route) => {
    await held;
    await route.continue();
  };
  await page.route(match, handler);
  await page.evaluate(([id, timeframe]) => views.get(id).setTimeframe(timeframe), [id, timeframe]);
  await page.waitForFunction((id) => views.get(id).loading && views.get(id).count === 0, id);
  await page.evaluate((id) => {
    views.get(id).study.resize();
    views.get(id).draw(false);
  }, id);
  const box = await page.locator('.chart-canvas').first().boundingBox();
  for (const share of [0.3, 0.5, 0.7]) {
    await page.mouse.move(box.x + box.width * share, box.y + box.height * 0.4, { steps: 4 });
  }
  const shown = await page.locator('.chart-ohlc').first().textContent();
  if (!/^O \d/.test(shown) || /NaN|undefined/.test(shown)) {
    throw new Error(`the values under the pointer must be those of the drawn candles: "${shown}"`);
  }
  release();
  await page.waitForFunction((id) => views.get(id).count > 0 && !views.get(id).loading, id);
  await page.unroute(match, handler);
  await page.mouse.move(box.x + box.width * 0.55, box.y + box.height * 0.4, { steps: 4 });
  return id;
};

const chooseFile = (name) => async (page) => {
  await command('file.importSymbol')(page);
  await page.setInputFiles('#import-file', { name, mimeType: 'text/csv',
    buffer: Buffer.from('Time,Bid,Ask\n2024.01.02 00:00:00.123,1.08501,1.08507\n') });
};

// NOTE: Without a provider the dialog opens the way the menu opens it: the provider is detected automatically.
const disk = (source, path, provider) => async (page) => {
  await page.evaluate((name) => openDiskDialog(name), provider || '');
  await page.locator('#disk-sources .option-title', { hasText: source }).click();
  if (path) {
    await page.locator('#disk-path').fill(path);
  }
};

const webImport = () => async (page) => {
  await page.evaluate(() => runCommand('file.importWeb'));
  await page.locator('#web-symbols tbody .column-symbol').first().waitFor();
};

const startWeb = (pattern) => async (page) => {
  await webImport()(page);
  await page.locator('#disk-auto').click();
  await page.waitForFunction((source) => new RegExp(source, 'i').test(document.getElementById('disk-state')
    .textContent), pattern.source);
};

const scanDisk = async (page) => {
  await page.locator('#disk-scan').click();
  await page.locator('#disk-groups tbody tr').first().waitFor();
};

// NOTE: Drags an element by its middle like a user does: press, move in steps, release.
const drag = (selector, shiftX, shiftY) => async (page) => {
  const box = await page.locator(selector).first().boundingBox();
  const x = box.x + box.width / 2;
  const y = box.y + box.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + shiftX, y + shiftY, { steps: 6 });
  await page.mouse.up();
};

const firstRobot = (page) => page.evaluate(() => openRobot(desk.model.instances[0].id).id);
const robotWith = (status) => (page) => page.evaluate((status) =>
  openRobot(desk.model.instances.find((item) => item.status === status).id).id, status);
const runWith = (status) => (page) => page.evaluate((status) =>
  openRun(desk.model.runs.find((item) => item.status === status).id).id, status);

const desk = steps(chart(LIVE, 'm5'), indicators('sma', 'macd'));
const workspace = steps(chart(LIVE, 'm15'), indicators('ema', 'bands', 'rsi'),
  open('quotes', EURUSD, { fresh: true, side: 'right' }));

// NOTE: A made-up VS Code color theme with comments left out: the loader must fill what it does not set.
const USER_THEME = { name: 'Night Owl', type: 'dark', colors: { 'editor.background': '#011627',
  'editor.foreground': '#d6deeb', 'sideBar.background': '#01111d', 'activityBar.background': '#011627',
  'titleBar.activeBackground': '#011627', 'editorGroupHeader.tabsBackground': '#01111d',
  'tab.inactiveBackground': '#01111d', 'tab.activeBackground': '#0b2942', 'statusBar.background': '#011627',
  'statusBar.foreground': '#5f7e97', 'focusBorder': '#7e57c2', 'button.background': '#7e57c2',
  'list.activeSelectionBackground': '#234d70', 'list.hoverBackground': '#011d32', 'input.background': '#0b253a',
  'editorWidget.background': '#021320', 'charts.green': '#22da6e', 'charts.red': '#ef5350' } };

// NOTE: Schemes of synapse come from the mock: Minimax has 8 blocks and 5 links, any other name is empty.
// A block is found by its name on the scheme (bid1, history2), a port by its id (out:Bid, in:In).
const scheme = (name) => async (page) => {
  await page.evaluate((name) => openScheme(name), name);
  await page.waitForFunction((name) => {
    const view = views.get(`scheme:${name}`);
    return view && !view.loading;
  }, name);
  await page.waitForTimeout(LAYOUT_PAUSE);
};
// NOTE: A watched robot writes the values of the outputs next to the ports; each must be there as given
// ('block:port': text) and the list of robots must name the robot.
const watchValues = (expected) => async (page) => {
  await page.waitForFunction((count) => document.querySelectorAll('.scheme-view .scheme-port-value')
    .length >= count && [...document.querySelectorAll('.scheme-view .scheme-port-value')]
    .filter((item) => item.textContent).length >= count, Object.keys(expected).length);
  const found = await page.evaluate(() => {
    const view = SchemeView.last;
    const result = {};
    const tips = {};
    for (const node of view.graph.getNodes()) {
      for (const port of node.getPorts().filter((item) => item.group === 'out')) {
        const cache = view.graph.findViewByCell(node).portsCache[port.id];
        const element = cache && cache.portLabelElement && cache.portLabelElement.querySelector('.scheme-port-value');
        result[`${node.getData().id}:${port.id.slice(4)}`] = element ? [...element.childNodes]
          .filter((item) => item.nodeName.toLowerCase() !== 'title').map((item) => item.textContent).join('').replace(/\u00a0/g, ' ') : '';
        const tip = element && element.querySelector('title');
        tips[`${node.getData().id}:${port.id.slice(4)}`] = tip ? tip.textContent : '';
      }
    }
    return { result, tips,
      watch: document.querySelector('.scheme-view .scheme-watch').selectedOptions[0].textContent };
  });
  for (const [key, text] of Object.entries(expected)) {
    if (found.result[key] !== text) {
      throw new Error(`the output ${key} shows '${found.result[key]}', not '${text}'`);
    }
  }
  if (!found.tips['trade:Position'].startsWith('trade.Out.Position: {"Ticket":9,')) {
    throw new Error(`the tooltip of the position is '${found.tips['trade:Position']}'`);
  } else if (!found.watch.includes('MA Cross Scheme')) {
    throw new Error(`the list of robots shows '${found.watch}'`);
  }
};
// NOTE: The standard scheme MA Cross opens read-only from the section Standard of the Schemes view.
const standard = (name) => async (page) => {
  await page.evaluate((name) => openStandardScheme(name), name);
  await page.waitForFunction((name) => {
    const view = views.get(`standard:${name}`);
    return view && !view.loading;
  }, name);
  await page.waitForTimeout(LAYOUT_PAUSE);
};
// NOTE: A scheme restored behind another page has no size while it loads: once shown, it must fit the window,
// not stay drawn in a dot.
const standardBehind = (name) => async (page) => {
  await page.evaluate((name) => dock.addPanel({ id: `standard:${name}`, component: 'scheme', tabComponent: 'tab',
    title: `${name} · Standard`, params: { name, standard: true }, position: editorPosition(), inactive: true }),
  name);
  await page.waitForFunction((name) => {
    const view = views.get(`standard:${name}`);
    return view && !view.loading;
  }, name);
  await page.waitForTimeout(LAYOUT_PAUSE);
  await page.evaluate((name) => dock.getPanel(`standard:${name}`).api.setActive(), name);
  await page.waitForTimeout(LAYOUT_PAUSE);
  const scale = await page.evaluate((name) => views.get(`standard:${name}`).graph.zoom(), name);
  if (scale < 0.5) {
    throw new Error(`the scheme is drawn at ${scale.toFixed(3)} of its size`);
  }
};
const schemePoint = (page, id, port) => page.evaluate(([id, port]) => {
  const view = views.get(dock.activePanel.id) || activeScheme();
  const node = view.graph.getNodes().find((item) => item.getData().id === id);
  const cell = view.graph.findViewByCell(node);
  const box = (port ? cell.findPortElem(port, 'circle') : cell.container).getBoundingClientRect();
  return { x: box.x + box.width / 2, y: port ? box.y + box.height / 2 : box.y + 14 };
}, [id, port]);
const mouseDrag = async (page, from, to) => {
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(from.x + 8, from.y + 4, { steps: 2 });
  await page.mouse.move(to.x, to.y, { steps: 12 });
  await page.mouse.up();
  await page.waitForTimeout(LAYOUT_PAUSE);
};
const schemeLink = (from, output, to, input) => async (page) =>
  mouseDrag(page, await schemePoint(page, from, output), await schemePoint(page, to, input));
const schemeDrop = (block, x, y) => async (page) => {
  await page.locator(`.block-row[data-block="${block}"]`).scrollIntoViewIfNeeded();
  const box = await page.locator(`.block-row[data-block="${block}"]`).boundingBox();
  await mouseDrag(page, { x: box.x + 40, y: box.y + 12 }, { x, y });
};
const schemeBlock = (id, button) => async (page) => {
  const point = await schemePoint(page, id);
  if (button === 'double') {
    await page.mouse.dblclick(point.x, point.y);
  } else {
    await page.mouse.click(point.x, point.y, { button: button || 'left' });
  }
  await page.waitForTimeout(LAYOUT_PAUSE);
};
const minimax = steps(side('blocks'), scheme('Minimax'));
const maCross = steps(side('blocks'), standard('MA Cross'));
const minimaxStandard = steps(side('blocks'), standard('Minimax'));
const wavesLab = steps(side('blocks'), scheme('Waves lab'));
// NOTE: The title of a block of the active scheme and the types of its ports, by the id of the block.
const schemeTyped = (id, title, ports) => async (page) => {
  const found = await page.evaluate((id) => {
    const view = views.get(dock.activePanel.id);
    const node = view.graph.getNodes().find((item) => item.getData().id === id);
    return node ? { title: node.attr('title/text'), ports: Object.fromEntries(node.getPorts().map((port) =>
      [port.id, port.data.type])), links: view.graph.getEdges().length } : null;
  }, id);
  if (!found || found.title !== title || Object.entries(ports).some(([port, type]) => found.ports[port] !== type)) {
    throw new Error(`${id} must be ${title} with ports ${JSON.stringify(ports)}: ${JSON.stringify(found)}`);
  }
};
// NOTE: The list of schemes has the copy once the copy is written.
const copied = { done: false };
const COPIED = {
  'PUT /api/synapse/schemes/My%20Cross$': () => {
    copied.done = true;
    return mock.SYNAPSE_MA_CROSS;
  },
  'GET /api/synapse/schemes$': () => [{ name: 'Minimax', modified: Date.UTC(2026, 10, 30, 21, 40), blocks: 8 },
    ...(copied.done ? [{ name: 'My Cross', modified: Date.UTC(2026, 11, 1, 9, 30), blocks: 10 }] : [])],
  'GET /api/synapse/schemes/My%20Cross$': mock.SYNAPSE_MA_CROSS,
};
// NOTE: Drags a rubberband (Shift and a drag over the blank) from the top left corner of the scheme over
// a block and holds the mouse: the blocks under the band must stay visible.
const schemeBand = (id) => async (page) => {
  const box = await page.locator('.scheme-view .scheme-surface').boundingBox();
  const point = await schemePoint(page, id);
  await page.mouse.move(box.x + 24, box.y + 24);
  await page.keyboard.down('Shift');
  await page.mouse.down();
  await page.mouse.move(point.x + 120, point.y + 40, { steps: 12 });
  await page.keyboard.up('Shift');
};
// NOTE: Where the active scheme is: its scale and the shift of its origin in pixels.
const schemeState = (page) => page.evaluate(() => {
  const view = views.get(dock.activePanel.id);
  const origin = view.graph.translate();
  return { scale: view.graph.zoom(), x: origin.tx, y: origin.ty,
    map: getComputedStyle(view.minimap).visibility === 'visible' };
});
const schemeExpect = (check, text) => async (page) => {
  const state = await schemeState(page);
  if (!check(state)) {
    throw new Error(`${text}: ${JSON.stringify(state)}`);
  }
};
// NOTE: A drag over the blank of the scheme moves it; the scroll bars show while it moves.
const schemePan = (dx, dy) => async (page) => {
  const box = await page.locator('.scheme-view .scheme-surface').boundingBox();
  const before = await schemeState(page);
  await mouseDrag(page, { x: box.x + 40, y: box.y + box.height - 60 },
    { x: box.x + 40 + dx, y: box.y + box.height - 60 + dy });
  const after = await schemeState(page);
  if (Math.abs(after.x - before.x - dx) > 12 || Math.abs(after.y - before.y - dy) > 12) {
    throw new Error(`the scheme did not follow the mouse: ${JSON.stringify([before, after])}`);
  }
};
// NOTE: The wheel zooms as in Blender; Shift+wheel scrolls up and down, Ctrl+wheel left and right.
const schemeWheel = (deltaY, key) => async (page) => {
  const box = await page.locator('.scheme-view .scheme-surface').boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  if (key) {
    await page.keyboard.down(key);
  }
  await page.mouse.wheel(0, deltaY);
  if (key) {
    await page.keyboard.up(key);
  }
  await page.waitForTimeout(LAYOUT_PAUSE);
};
const schemeScrolled = (key, dx, dy) => async (page) => {
  const before = await schemeState(page);
  await schemeWheel(120, key)(page);
  const after = await schemeState(page);
  if (after.scale !== before.scale || after.x - before.x !== dx || after.y - before.y !== dy) {
    throw new Error(`${key}+Wheel must move the scheme by ${dx}, ${dy}: ${JSON.stringify([before, after])}`);
  }
};
// NOTE: Links of different outputs must not lie on each other, a link with one trunk between two columns has
// straight ends of the same length (up to the lanes of its gap), and no link passes a block: a long link
// takes a detour.
const schemeRoutes = (spread) => async (page) => {
  const problems = await page.evaluate((spread) => {
    const view = views.get(dock.activePanel.id);
    const boxes = view.graph.getNodes().map((node) => Object.assign(node.getBBox(), { id: node.id }));
    const links = view.graph.getEdges().map((edge) => {
      const cell = view.graph.findViewByCell(edge);
      const points = [cell.sourceAnchor, ...cell.routePoints, cell.targetAnchor];
      return { name: `${edge.getSourceCell().getData().id}.${edge.getSourcePortId()}->` +
        `${edge.getTargetCell().getData().id}.${edge.getTargetPortId()}`,
      net: `${edge.getSourceCellId()}/${edge.getSourcePortId()}`, points,
      ends: [edge.getSourceCellId(), edge.getTargetCellId()] };
    });
    const result = [];
    for (const link of links) {
      for (let i = 1; i < link.points.length; i++) {
        const [a, b] = [link.points[i - 1], link.points[i]];
        const box = boxes.find((item) => !link.ends.includes(item.id) &&
          Math.max(a.x, b.x) > item.x + 1 && Math.min(a.x, b.x) < item.x + item.width - 1 &&
          Math.max(a.y, b.y) > item.y + 1 && Math.min(a.y, b.y) < item.y + item.height - 1);
        if (box) {
          result.push(`${link.name} passes ${view.graph.getCellById(box.id).getData().id}`);
        }
      }
    }
    const overlap = (a1, a2, b1, b2) => Math.min(Math.max(a1, a2), Math.max(b1, b2)) -
      Math.max(Math.min(a1, a2), Math.min(b1, b2)) > 1;
    links.forEach((first, one) => links.slice(one + 1).forEach((second) => {
      if (first.net === second.net) {
        return;
      }
      for (let i = 1; i < first.points.length; i++) {
        for (let j = 1; j < second.points.length; j++) {
          const [a, b, c, d] = [first.points[i - 1], first.points[i], second.points[j - 1], second.points[j]];
          if ((Math.abs(a.x - b.x) < 1 && Math.abs(c.x - d.x) < 1 && Math.abs(a.x - c.x) < 1 &&
            overlap(a.y, b.y, c.y, d.y)) || (Math.abs(a.y - b.y) < 1 && Math.abs(c.y - d.y) < 1 &&
            Math.abs(a.y - c.y) < 1 && overlap(a.x, b.x, c.x, d.x))) {
            result.push(`${first.name} lies on ${second.name}`);
          }
        }
      }
    }));
    const short = (link) => !boxes.some((box) => box.x < link.points[link.points.length - 1].x - 1 &&
      box.x + box.width > link.points[0].x + 1);
    for (const link of links.filter((item) => item.points.length === 4 && short(item))) {
      const [source, bend, , target] = link.points;
      const ends = [bend.x - source.x, target.x - link.points[2].x];
      if (Math.abs(ends[0] - ends[1]) > spread) {
        result.push(`${link.name} has ends ${ends.map(Math.round).join(' and ')}`);
      }
    }
    return result;
  }, spread);
  if (problems.length) {
    throw new Error(problems.join('; '));
  }
};
// NOTE: The type of a link stands beside the link (SchemeView.relabel): its pill lies on no link, on no block with
// the texts under it and on no other pill, and it touches a link of its own output or has a leader to it.
const schemeLabels = (count) => async (page) => {
  const problems = await page.evaluate((count) => {
    const view = views.get(dock.activePanel.id);
    const graph = view.graph;
    const local = (rect) => {
      const first = graph.clientToLocal(rect.left, rect.top);
      const second = graph.clientToLocal(rect.right, rect.bottom);
      return { left: first.x, top: first.y, right: second.x, bottom: second.y };
    };
    const name = (edge) => `${edge.getSourceCell().getData().id}.${edge.getSourcePortId().slice(4)}->` +
      `${edge.getTargetCell().getData().id}.${edge.getTargetPortId().slice(3)}`;
    const links = graph.getEdges().filter((edge) => edge.getTargetCellId()).map((edge) => {
      const cell = graph.findViewByCell(edge);
      return { name: name(edge), net: `${edge.getSourceCellId()}/${edge.getSourcePortId()}`,
        points: [cell.sourceAnchor, ...cell.routePoints, cell.targetAnchor] };
    });
    const blocks = graph.getNodes().map((node) => ({ name: `block ${node.getData().id}`,
      box: local(graph.findViewByCell(node).container.querySelector('.scheme-block-body').getBoundingClientRect()) }));
    for (const item of view.surface.querySelectorAll('.x6-node text')) {
      if (item.textContent && item.getBoundingClientRect().width > 0) {
        blocks.push({ name: `text ${item.textContent}`, box: local(item.getBoundingClientRect()) });
      }
    }
    const labels = [...view.surface.querySelectorAll('.x6-edge-label')].map((item) => {
      const edge = graph.findViewByElem(item).cell;
      const tail = item.querySelector('.scheme-link-label-tail');
      return { text: item.textContent, link: name(edge), net: `${edge.getSourceCellId()}/${edge.getSourcePortId()}`,
        box: local(item.querySelector('.scheme-link-label-box').getBoundingClientRect()),
        tail: !!tail && tail.getBoundingClientRect().width + tail.getBoundingClientRect().height > 2 };
    });
    const gap = (box, a, b) => Math.hypot(
      Math.max(0, box.left - Math.max(a.x, b.x), Math.min(a.x, b.x) - box.right),
      Math.max(0, box.top - Math.max(a.y, b.y), Math.min(a.y, b.y) - box.bottom));
    const meet = (one, other) => one.left < other.right && other.left < one.right && one.top < other.bottom &&
      other.top < one.bottom;
    const result = [];
    if (count !== undefined && labels.length !== count) {
      result.push(`${labels.length} labels, not ${count}`);
    }
    labels.forEach((label, index) => {
      const what = `the label ${label.text} of ${label.link}`;
      let near = Infinity;
      for (const link of links) {
        for (let i = 1; i < link.points.length; i++) {
          const distance = gap(label.box, link.points[i - 1], link.points[i]);
          if (distance < 2) {
            result.push(`${what} lies on the link ${link.name}`);
          } else if (link.net === label.net) {
            near = Math.min(near, distance);
          }
        }
      }
      if (near > 8 && !label.tail) {
        result.push(`${what} is ${Math.round(near)} px off its link and has no leader`);
      }
      for (const block of blocks.filter((item) => meet(label.box, item.box))) {
        result.push(`${what} lies on the ${block.name}`);
      }
      for (const other of labels.slice(index + 1).filter((item) => meet(label.box, item.box))) {
        result.push(`${what} lies on the label of ${other.link}`);
      }
    });
    return [...new Set(result)];
  }, count);
  if (problems.length) {
    throw new Error(problems.join('; '));
  }
};
const schemeArrange = async (page) => {
  await page.locator('.scheme-view .text-button', { hasText: 'Arrange' }).click();
  await page.waitForTimeout(LAYOUT_PAUSE);
};
const schemeControl = (title) => (page) => page.locator(`.scheme-view .scheme-controls [title^="${title}"]`).click();
// NOTE: Scheme files (.msh): a click opens the file chooser of the page and the scene gives it the file. The lab file
// is the standard MA Cross, the broken one adds a block the program does not know and a link to it, the bad one is
// not JSON. What the page writes to the server (PUT of a scheme) is kept in puts of the mock of the scene: scenes
// run in parallel, each has its own.
const SCHEME_FILE = JSON.stringify(mock.SYNAPSE_MA_CROSS, null, '\t');
const SCHEME_FILE_BROKEN = JSON.stringify({
  blocks: [...mock.SYNAPSE_MA_CROSS.blocks, { id: 'abs1', block: 'math.Abs', type: 'math.Abs', x: 40, y: 420 }],
  links: [...mock.SYNAPSE_MA_CROSS.links, { from: 'abs1.Out.Out', to: 'trade.In.Signal' }] });
const SCHEME_FILE_BAD = '{\n\t"blocks": [\n\t\t{ "id": "bid1", }\n\t]\n}\n';
const schemeFiles = () => {
  const puts = [];
  return { puts, mock: {
    'PUT /api/synapse/schemes/[^/]+$': (query, body) => {
      puts.push(JSON.parse(body));
      return { blocks: [], links: [] };
    },
    'GET /api/synapse/schemes/MA%20Cross%20lab$': mock.SYNAPSE_MA_CROSS,
  } };
};
const FILE_OPEN = schemeFiles();
const FILE_LOAD = schemeFiles();
const SCHEME_FILES = schemeFiles().mock;
const schemeFile = (selector, name, text) => async (page) => {
  const [chooser] = await Promise.all([page.waitForEvent('filechooser'), page.locator(selector).first().click()]);
  await chooser.setFiles({ name, mimeType: 'application/json', buffer: Buffer.from(text) });
};
const openFile = (name, text) => schemeFile('.side-actions button[title^="Open Scheme File"], ' +
  'button[title^="Open Scheme File"]', name, text);
const loadFile = (name, text) => schemeFile('.scheme-view .view-toolbar button[title^="Load a scheme file"]', name,
  text);
const schemeCount = (blocks, text) => async (page) => {
  await page.waitForFunction((blocks) => SchemeView.last && SchemeView.last.graph.getNodes().length === blocks, blocks,
    { timeout: 5000 }).catch(() => null);
  const count = await page.evaluate(() => SchemeView.last.graph.getNodes().length);
  if (count !== blocks) {
    throw new Error(`${text}: ${count} blocks, not ${blocks}`);
  }
};
const problemsDialog = (title, texts) => async (page) => {
  await page.waitForSelector('dialog.scheme-problems-dialog[open]');
  const found = await page.evaluate(() => ({
    title: document.querySelector('dialog.scheme-problems-dialog h2').textContent,
    items: [...document.querySelectorAll('dialog.scheme-problems-dialog .scheme-problem')].map((item) =>
      item.textContent) }));
  if (!found.title.includes(title)) {
    throw new Error(`the dialog is '${found.title}', not '${title}'`);
  }
  for (const text of texts) {
    if (!found.items.some((item) => item.includes(text))) {
      throw new Error(`no problem '${text}' in ${JSON.stringify(found.items)}`);
    }
  }
};
const schemeStatus = (text) => async (page) => {
  const status = await page.locator('.scheme-view .scheme-status').last().textContent();
  if (!status.includes(text)) {
    throw new Error(`the status is '${status}', not '${text}'`);
  }
};

// NOTE: The editor of schemes tells what is under the mouse with one card of hints (.hint-card) and changes the
// values and the names of the blocks in place (.scheme-edit). A part of a block is found by the name of the block
// and a selector inside its drawing: '[data-conf="Span"]' is the value Span, '[data-edit]' is the name.
const schemePart = (page, id, selector) => page.evaluate(([id, selector]) => {
  const view = views.get(dock.activePanel.id);
  const node = view.graph.getNodes().find((item) => item.getData().id === id);
  const box = view.graph.findViewByCell(node).container.querySelector(selector).getBoundingClientRect();
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}, [id, selector]);
const schemeMiddle = (page, from, to) => page.evaluate(([from, to]) => {
  const view = views.get(dock.activePanel.id);
  const edge = view.graph.getEdges().find((item) => item.getSourceCell().getData().id === from &&
    item.getTargetCell().getData().id === to);
  const cell = view.graph.findViewByCell(edge);
  const [first, second] = [cell.sourceAnchor, ...cell.routePoints, cell.targetAnchor].slice(-2);
  const point = view.graph.localToClient((first.x + second.x) / 2, (first.y + second.y) / 2);
  return { x: point.x, y: point.y };
}, [from, to]);
const rest = async (page, point) => {
  await page.mouse.move(point.x - 4, point.y - 2);
  await page.mouse.move(point.x, point.y, { steps: 3 });
};
const restPart = (id, selector) => async (page) => rest(page, await schemePart(page, id, selector));
const restPort = (id, port) => async (page) => rest(page, await schemePoint(page, id, port));
const restLink = (from, to) => async (page) => rest(page, await schemeMiddle(page, from, to));
const restTile = (block) => async (page) => {
  await page.locator(`.block-row[data-block="${block}"]`).scrollIntoViewIfNeeded();
  const box = await page.locator(`.block-row[data-block="${block}"]`).boundingBox();
  await rest(page, { x: box.x + box.width / 2, y: box.y + box.height / 2 });
};
const clickPart = (id, selector, double) => async (page) => {
  const point = await schemePart(page, id, selector);
  await (double ? page.mouse.dblclick(point.x, point.y) : page.mouse.click(point.x, point.y));
  await page.waitForTimeout(LAYOUT_PAUSE);
};
// NOTE: The page draws the menu of a text field only in the Electron window (pkg/gui/web/menu.js); a scene
// of that menu asks for it. `menuRows` tells the open menu: "+" a row that works, "-" a disabled one.
const textMenus = (page) => page.evaluate(() => menus.fields(true));
const menuRows = (expected) => async (page) => {
  const rows = await page.evaluate(() => [...document.querySelectorAll('.menu .menu-item')].map((row) =>
    `${row.classList.contains('disabled') ? '-' : '+'}${row.querySelector('.menu-label').textContent}`).join(' '));
  if (rows !== expected) {
    throw new Error(`the menu is "${rows}", expected "${expected}"`);
  }
};
const menuPick = (label) => (page) => page.locator('.menu-item', { hasText: label }).click();
const rightClick = (selector, x, y) => (page) => page.locator(selector).first().click({ button: 'right',
  position: { x, y } });
const fieldValue = (selector, expected) => async (page) => {
  const value = await page.locator(selector).first().inputValue();
  if (value !== expected) {
    throw new Error(`${selector} holds "${value}", expected "${expected}"`);
  }
};
const clipboardText = (expected) => async (page) => {
  const value = await page.evaluate(() => window.clipboardNote);
  if (value !== expected) {
    throw new Error(`the clipboard holds "${value}", expected "${expected}"`);
  }
};
// NOTE: The scenes run side by side and the clipboard of the system is one for all of them, so a scene keeps
// a clipboard of its own: what the page cuts or copies is noted from the events, a paste reads that note.
// The real clipboard is checked in the Electron window by scripts/stands/textmenucheck.js.
const withClipboard = (...list) => steps((page) => page.evaluate(() => {
  const note = () => {
    const field = document.activeElement;
    window.clipboardNote = field && typeof field.selectionStart === 'number' ?
      field.value.slice(field.selectionStart, field.selectionEnd) : String(getSelection());
  };
  window.clipboardNote = '';
  document.addEventListener('copy', note, true);
  document.addEventListener('cut', note, true);
  navigator.clipboard.readText = () => Promise.resolve(window.clipboardNote);
}), ...list);
const PROVIDER_NAME = 'dialog[open] input[required]';
const typeName = (text) => async (page) => {
  await page.locator(PROVIDER_NAME).first().click();
  await page.keyboard.type(text);
};
const selectChars = (selector, from, to) => (page) => page.locator(selector).first().evaluate((field, [from, to]) =>
  field.setSelectionRange(from, to), [from, to]);
const hintShown = (...texts) => async (page) => {
  await page.waitForSelector('.hint-card:not([hidden])', { timeout: 3000 });
  const text = (await page.locator('.hint-card').innerText()).replace(/\s+/g, ' ');
  for (const part of texts) {
    if (!text.toLowerCase().includes(part.toLowerCase())) {
      throw new Error(`the hint lacks '${part}': ${text}`);
    }
  }
};
const hintHidden = async (page) => {
  await page.waitForTimeout(700);
  if (await page.locator('.hint-card:not([hidden])').count() !== 0) {
    throw new Error(`no hint is expected: ${await page.locator('.hint-card').innerText()}`);
  }
};
// NOTE: The field of an edit in place: what it holds, or '' when it is closed.
const editField = (page) => page.evaluate(() => {
  const field = document.querySelector('.scheme-view .scheme-edit .input, .scheme-view .scheme-edit select');
  return field ? { tag: field.tagName.toLowerCase(), value: field.value,
    error: document.querySelector('.scheme-view .scheme-edit-error').textContent } : null;
});
const editExpect = (check, text) => async (page) => {
  const field = await editField(page);
  if (!check(field)) {
    throw new Error(`${text}: ${JSON.stringify(field)}`);
  }
};
const type = (text) => async (page) => {
  await page.keyboard.press('Control+a');
  await page.keyboard.type(text);
};
// NOTE: The record of a block of the active scheme (its name, its type, its values) and the links that name it.
const blockExpect = (id, check, text) => async (page) => {
  const found = await page.evaluate((id) => {
    const view = views.get(dock.activePanel.id);
    const node = view.graph.getNodes().find((item) => item.getData().id === id);
    const scheme = view.serialize();
    return node ? { record: node.getData(), width: node.getSize().width, links: scheme.links.filter((link) =>
      link.from.startsWith(`${id}.`) || link.to.startsWith(`${id}.`)).length,
    texts: [...view.graph.findViewByCell(node).container.querySelectorAll('text')].filter((item) =>
      getComputedStyle(item).display !== 'none').map((item) => item.textContent.replace(/\u00a0/g, ' '))
        .filter(Boolean) } : null;
  }, id);
  if (!check(found)) {
    throw new Error(`${text}: ${JSON.stringify(found)}`);
  }
};
const SCHEME_LABELS = { 'metabox.scheme.options': JSON.stringify({ labels: true }) };
const SCHEME_PLAIN = { 'metabox.scheme.options': JSON.stringify({ shapes: false, shadows: false, thick: false,
  legend: false }) };
const SCHEME_NO_HINTS = { 'metabox.scheme.options': JSON.stringify({ hints: false }) };
const BLOCKS_LIST = { 'metabox.blocks.view': 'list' };
const schemeSwitch = (label) => async (page) => {
  await page.locator('dialog.settings-dialog[open] .settings-row', { hasText: label }).locator('button.switch').click();
  await page.waitForTimeout(LAYOUT_PAUSE);
};
// NOTE: The schemes of the user after Minimax was renamed to "Minimax 2" in place: the mock keeps the list.
const renamed = () => {
  const list = [{ name: 'Minimax', modified: Date.UTC(2026, 10, 30, 21, 40), blocks: 8 },
    { name: 'Waves lab', modified: Date.UTC(2026, 11, 1, 11, 20), blocks: 12 }];
  const saved = { blocks: [], links: [] };
  return { list, mock: {
    'GET /api/synapse/schemes$': () => list,
    'GET /api/synapse/schemes/Minimax%202$': () => saved,
    'PUT /api/synapse/schemes/Minimax%202$': (query, body) => {
      Object.assign(saved, JSON.parse(body));
      if (!list.some((item) => item.name === 'Minimax 2')) {
        list.push({ name: 'Minimax 2', modified: Date.UTC(2026, 11, 2, 19, 0), blocks: saved.blocks.length });
      }
      return saved;
    },
    'DELETE /api/synapse/schemes/Minimax$': () => {
      list.splice(list.findIndex((item) => item.name === 'Minimax'), 1);
      return {};
    } } };
};
const RENAMED = renamed();
const schemeRow = (name, kind) => (page) => page.locator(`.schemes-side .scheme-row${kind === 'standard' ?
  '.standard' : ':not(.standard)'}[data-scheme="${name}"]`);
// NOTE: The second click on the name of a block that is selected already renames it: the field opens after the
// time of a double click has passed.
const SLOW_CLICK = 600;

// NOTE: The keyboard: the editor of Settings → Keyboard and the keys at work. A scene that presses a key
// throws when the key did not do its job.
const KEYS_CHANGED = { 'metabox.keybindings': JSON.stringify([{ key: 'Ctrl+Alt+P', command: 'view.palette' },
  { key: 'F9', command: '-trade.newOrder' }, { key: 'Ctrl+B', command: 'view.panel' }]) };
const press = (...keys) => async (page) => {
  for (const key of keys) {
    await page.keyboard.press(key);
  }
  await page.waitForTimeout(LAYOUT_PAUSE);
};
const keysEdit = (text) => async (page) => {
  await page.locator('.keys-row', { hasText: text }).first().dblclick();
  await page.locator('.keys-capture').waitFor();
};
const keysExpect = (test, text, value) => async (page) => {
  if (!await page.evaluate(test, value)) {
    throw new Error(text);
  }
};
// NOTE: The calls of the replay that the keys of Debug make, in their order: 'stepTerminal:1' and so on.
const keysSpy = (page) => page.evaluate(() => {
  window.keysCalls = [];
  for (const name of ['setTerminalStatus', 'stepTerminal', 'restartTerminal']) {
    const original = desk[name];
    desk[name] = (...values) => {
      window.keysCalls.push(name === 'stepTerminal' ? `${name}:${values[1]}` : name);
      return original(...values);
    };
  }
});
const keysFilter = (label) => (page) => page.locator('.keys-toolbar .segment', { hasText: label }).click();
const keysSearch = (text) => (page) => page.locator('.keys-toolbar input').fill(text);

// NOTE: The history of fields and the values of dialogs (pkg/gui/web/fields.js). `suggestRows` tells the rows of
// the open list of a field: '|' between them, '*' after the row of the value of the field, '<' after the row the
// arrows picked; '' is no list.
const HISTORY_KEY = 'metabox.field.history';
const VOLUME_HISTORY = 'New Order / Order / Volume, lots';
const orderDialog = call('openOrderDialog', { terminal: 'mt5-main', symbol: 'EURUSD' });
const runDialog = call('openRunDialog', { robot: 'ma-cross', provider: 'dukascopy', symbol: 'EURUSD' });
const dialogField = (page, label) => page.locator('dialog[open] label.field', { hasText: label }).locator('input')
  .first();
const suggestRows = (expected) => async (page) => {
  const rows = await page.evaluate(() => [...document.querySelectorAll('.suggest .suggest-item')].map((row) =>
    `${row.querySelector('.suggest-text').textContent}${row.classList.contains('current') ? '*' : ''}` +
    `${row.classList.contains('active') ? '<' : ''}`).join('|'));
  if (rows !== expected) {
    throw new Error(`the list is "${rows}", expected "${expected}"`);
  }
};
const typeInto = (label, text) => async (page) => {
  await dialogField(page, label).click();
  await type(text)(page);
  await page.keyboard.press('Tab');
};
const closeDialog = (label) => (page) => page.locator('dialog[open] menu button', { hasText: label }).first().click();
// NOTE: The list must stand on top in the element given (a dialog, the page) and the field must keep the focus.
const suggestOn = (host, field) => keysExpect(([host, field]) => {
  const list = document.querySelector('.suggest');
  const rect = list ? list.getBoundingClientRect() : null;
  return !!list && list.parentElement === document.querySelector(host) && list.contains(document.elementFromPoint(
    rect.left + rect.width / 2, rect.top + rect.height / 2)) && document.activeElement.matches(field);
}, 'the list must stand on top in its place and the field must keep the focus', [host, field]);
const historyOf = (key, expected) => keysExpect(([key, expected]) =>
  JSON.stringify(JSON.parse(localStorage.getItem('metabox.field.history') || '{}')[key]) === expected,
'the history is not as expected', [key, JSON.stringify(expected)]);

const scenes = [
  { group: 'Workbench', name: 'main-home', title: 'First start: home page of the trading desk' },
  { group: 'Workbench', name: 'main-home-tall', title: 'Home page, tall window', size: TALL },
  { group: 'Workbench', name: 'main-desk', title: 'Market watch, live chart with indicators, positions', run: desk },
  { group: 'Workbench', name: 'main-market-filter', title: 'Market watch with a filter', run: (page) =>
    page.locator('.market .input').fill('usd') },
  { group: 'Workbench', name: 'main-market-hover', title: 'Market watch: actions of a symbol', run: (page) =>
    page.locator('.quote-row', { hasText: 'XAUUSD' }).first().hover() },
  { group: 'Workbench', name: 'main-robots', title: 'Robots: instances and the library', run: side('robots') },
  { group: 'Workbench', name: 'main-robot-page', title: 'Robot page', run: steps(side('robots'), firstRobot) },
  { group: 'Workbench', name: 'main-robot-page-tall', title: 'Robot page, tall window', size: TALL,
    run: steps(side('robots'), firstRobot) },
  { group: 'Workbench', name: 'main-robot-error', title: 'Robot page: the robot needs attention',
    run: steps(side('robots'), robotWith('error')) },
  { group: 'Workbench', name: 'main-tester', title: 'Tester: test runs', run: side('tester') },
  { group: 'Workbench', name: 'main-run-page', title: 'Test run: results', run: steps(side('tester'), runWith('done')) },
  { group: 'Workbench', name: 'main-run-page-tall', title: 'Test run: results, tall window', size: TALL,
    run: steps(side('tester'), runWith('done')) },
  { group: 'Workbench', name: 'main-run-running', title: 'Test run: in progress',
    run: steps(side('tester'), runWith('running')) },
  { group: 'Workbench', name: 'main-run-failed', title: 'Test run: failed', run: steps(side('tester'), runWith('failed')) },
  { group: 'Workbench', name: 'main-data', title: 'Test data: providers and symbols', run: side('data') },
  { group: 'Workbench', name: 'main-data-empty', title: 'Test data: nothing imported yet',
    mock: { 'GET /api/test/providers$': [] }, run: side('data') },
  { group: 'Workbench', name: 'main-data-symbol', title: 'Test data: a symbol is opened, its row is hovered',
    run: steps(side('data'), async (page) => {
      await page.locator('.tree-row.symbol', { hasText: 'XAUUSD' }).click();
      await page.locator('.tree-row.symbol', { hasText: 'GBPUSD' }).hover();
    }) },
  { group: 'Workbench', name: 'main-data-filter', title: 'Test data: only candle series, filtered by name',
    run: steps(side('data'), async (page) => {
      await page.locator('.data-stat.candles').click();
      await page.locator('.data-filter input').fill('usd');
    }) },
  // NOTE: The provider catalog is not a part of the side view: it opens from Tools → Provider Catalog.
  { group: 'Workbench', name: 'main-terminals', title: 'Terminals: only the connections, no provider catalog',
    run: steps(side('terminals'), async (page) => {
      const sections = await page.locator('.side-section').allInnerTexts();
      if (sections.length !== 1 || !/Connections/i.test(sections[0])) {
        throw new Error(`the terminals must show only the section Connections: ${JSON.stringify(sections)}`);
      }
    }) },
  { group: 'Workbench', name: 'main-terminals-offline', title: 'All terminals disconnected', run: steps(
    side('terminals'), command('terminals.disconnectAll')) },
  { group: 'Workbench', name: 'main-emulator', title: 'Terminal emulator: terminals and positions', mock: EMULATOR,
    run: steps(emulated, side('terminals'), bottom('positions')) },
  { group: 'Workbench', name: 'main-emulator-market', title: 'Terminal emulator: market watch and journal',
    mock: EMULATOR, run: steps(emulated, side('market'), bottom('journal')) },
  { group: 'Workbench', name: 'main-emulator-robot', title: 'Terminal emulator: page of a server robot',
    mock: EMULATOR, size: TALL, run: steps(emulated, side('robots'), call('openRobot', 'bot-5001')) },
  { group: 'Workbench', name: 'main-no-demo', title: 'Demo mode off: the desk without a server terminal',
    storage: NO_DEMO, run: steps(chart(EURUSD), side('terminals')) },
  { group: 'Workbench', name: 'main-no-demo-tester', title: 'Demo mode off: the tester and the test data',
    storage: NO_DEMO, run: steps(side('tester'), call('openPage', 'home', 'home', 'Home')) },
  { group: 'Workbench', name: 'main-no-demo-emulator', title: 'Demo mode off: only the terminal emulator is left',
    storage: NO_DEMO, mock: EMULATOR, size: TALL, run: steps(emulated, side('robots'), bottom('positions')) },
  { group: 'Workbench', name: 'main-demo-terminals', title: 'Demo mode: the MetaTrader terminals are demo terminals ' +
    'of the server', mock: DEMO_SERVER, run: steps(served, side('terminals'), bottom('positions')) },
  { group: 'Workbench', name: 'main-demo-terminals-robots', title: 'Demo mode: robots of the server on the demo ' +
    'terminals', mock: DEMO_SERVER, run: steps(served, side('robots'), bottom('journal')) },
  { group: 'Workbench', name: 'main-no-demo-server', title: 'Demo mode off: the demo terminals of the server are hidden',
    storage: NO_DEMO, mock: DEMO_SERVER, run: steps(side('terminals'), wait(DETAIL_PAUSE), (page) =>
      page.waitForFunction(() => !desk.model.terminals.some((item) => item.kind === 'demo'))) },
  { group: 'Workbench', name: 'main-metatrader', title: 'MetaTrader 5 terminals: connected, waiting and gone',
    storage: NO_DEMO, mock: METATRADER, run: steps(connected, side('terminals'), bottom('journal')) },
  { group: 'Workbench', name: 'main-metatrader-monitor', title: 'MetaTrader 5 terminals: not running, started ' +
    'by hand, refused events, silent and busy', storage: NO_DEMO, mock: METATRADER_MONITOR, run: steps((page) =>
      page.waitForFunction(() => desk.model.terminals.filter((item) => item.kind === 'mt5').length === 4),
    side('terminals'), bottom('journal')) },
  { group: 'Workbench', name: 'main-metatrader-market', title: 'MetaTrader 5 terminal: symbols of its market watch',
    storage: NO_DEMO, mock: METATRADER, run: steps(connected, side('market')) },
  { group: 'Workbench', name: 'main-demo-switched', title: 'Demo mode switched off in a full window', run: steps(desk,
    call('openRobot', 'robot-1001'), (page) => page.evaluate(() => desk.setDemo(false))) },
  { group: 'Workbench', name: 'main-orders', title: 'Panel: pending orders', run: steps(desk, bottom('orders')) },
  { group: 'Workbench', name: 'main-history', title: 'Panel: history of deals', run: steps(desk, bottom('history')) },
  { group: 'Workbench', name: 'main-journal', title: 'Panel: journal', run: steps(desk, bottom('journal')) },
  { group: 'Workbench', name: 'main-journal-filter', title: 'Panel: journal with a filter', run: steps(desk,
    bottom('journal'), (page) => page.locator('.journal-toolbar .segment', { hasText: 'Errors' }).click()) },
  { group: 'Workbench', name: 'main-output', title: 'Panel: output with many lines', run: steps(desk, bottom('output'),
    (page) => page.evaluate(() => {
      for (let index = 0; index < 40; index++) {
        log(`Import line ${index + 1}: histdata/eurusd/DAT_ASCII_EURUSD_T_2024${String(index % 12 + 1)
          .padStart(2, '0')}.csv, 1,234,567 ticks.`, index % 9 === 4 ? 'error' : undefined);
      }
    })) },
  { group: 'Workbench', name: 'main-split', title: 'Chart, quotes table and a second chart', run: steps(workspace,
    chart(GOLD, 'h1', { fresh: true, side: 'down' })) },
  { group: 'Workbench', name: 'main-floating', title: 'Floating window',
    run: steps(desk, open('chart', GBPUSD, { fresh: true, floating: true })) },
  { group: 'Workbench', name: 'main-floating-closed', title: 'Floating window closed with its last tab: no empty ' +
    'window is left', run: fillsCenter(open('chart', GBPUSD, { fresh: true, floating: true }),
    (page, id) => closeTab(id)(page)) },
  { group: 'Workbench', name: 'main-maximized', title: 'Maximized group', run: steps(desk, command('window.maximize')) },
  { group: 'Workbench', name: 'main-no-panels', title: 'All editors closed: the editor area keeps its place and ' +
    'shows the watermark', run: keepsCenter(command('window.closeAll')) },
  { group: 'Workbench', name: 'main-no-panels-tab', title: 'The last tab closed with its close button',
    run: keepsCenter(closeTab('home')) },
  { group: 'Workbench', name: 'main-no-panels-dragged', title: 'The last tab dragged into the bottom panel',
    run: keepsCenter(dragTab('home', 870, 740)) },
  { group: 'Workbench', name: 'main-no-panels-floating', title: 'The last tab moved to a floating window',
    run: keepsCenter(command('window.float')) },
  { group: 'Workbench', name: 'main-no-panels-restored', title: 'All editors closed, the layout saved and read again',
    run: keepsCenter(command('window.closeAll'), wait(LAYOUT_PAUSE * 2), call('restoreLayout')) },
  { group: 'Workbench', name: 'main-no-panels-reopened', title: 'All editors closed, then a chart opens in the ' +
    'editor area', run: fillsCenter(command('window.closeAll'), chart(EURUSD)) },
  { group: 'Workbench', name: 'main-no-panels-home', title: 'All editors closed, then Home is clicked in the watermark',
    run: fillsCenter(command('window.closeAll'), (page) => watermarkRow('Home')(page).click()) },
  { group: 'Workbench', name: 'main-no-panels-bare', title: 'All editors closed, side bar and panel hidden',
    run: steps(command('window.closeAll'), command('view.sidebar'), command('view.panel')) },
  { group: 'Workbench', name: 'main-no-panels-light', title: 'All editors closed, light theme, a command under the pointer',
    theme: 'themeModernLight', run: steps(command('window.closeAll'),
      (page) => watermarkRow('Import Test Data')(page).hover()) },
  { group: 'Workbench', name: 'main-no-panels-small', title: 'All editors closed in a small window: no sign',
    size: [1000, 560], run: command('window.closeAll') },
  { group: 'Workbench', name: 'main-bare', title: 'Side bar and panel hidden', run: steps(desk, command('view.sidebar'),
    command('view.panel')) },
  { group: 'Workbench', name: 'main-side-tabs', title: 'Side bar: three views as tabs, the one in front has a caption',
    run: steps(desk, side('data'), side('robots')) },
  { group: 'Workbench', name: 'main-side-many', title: 'Side bar: five views, every tab is an icon, light theme',
    theme: 'themeModernLight', run: steps(side('robots'), side('tester'), side('terminals'), side('data')) },
  { group: 'Workbench', name: 'main-side-moved',
    title: 'Side bar views dragged apart: one under another, one in the bottom panel, one at the right edge',
    run: steps(desk, place('robots', { referencePanel: 'side:market', direction: 'below' }),
      place('tester', { referencePanel: 'positions' }), place('terminals', { direction: 'right' })) },
  { group: 'Workbench', name: 'main-activity-drop',
    title: 'Buttons of the activity bar dropped on the dock: Robots at the right of the editor, Tester in the ' +
      'bottom panel, Terminals at the right edge of the window',
    run: steps(desk, dropButton('robots', 1250, 300), dropButton('tester', 700, 760),
      dropButton('terminals', 1394, 400)) },
  { group: 'Workbench', name: 'main-side-restored', title: 'Side bar hidden with Ctrl+B and shown again keeps its views',
    run: steps(side('robots'), place('data', { referencePanel: 'side:market', direction: 'below' }),
      command('view.sidebar'), command('view.sidebar')) },
  { group: 'Workbench', name: 'main-activity-order', title: 'Activity bar: the buttons in the order they were dragged to',
    storage: { 'metabox.activity.order': JSON.stringify(['data', 'market', 'tester', 'terminals', 'settings', 'spacer',
      'theme', 'robots']) }, run: side('data') },
  { group: 'Workbench', name: 'main-wave-link', title: 'Wave over a panel: Manage on Home leads to Terminals that ' +
    'are in front already, the wave runs from the side of the link',
  run: steps(raise('terminals'), waveHold, click('.link-button', 'Manage'), waveOver('side:terminals', 'right')) },
  { group: 'Workbench', name: 'main-wave-link-light', title: 'Wave over a panel: the same link, light theme',
    theme: 'themeModernLight', run: steps(raise('terminals'), waveHold, click('.link-button', 'Manage'),
      waveOver('side:terminals', 'right')) },
  { group: 'Workbench', name: 'main-wave-status', title: 'Wave over a panel: the equity of the status bar leads to ' +
    'Positions, the wave runs up from the status bar',
  run: steps(waveHold, click('#status-account'), waveOver('positions', 'bottom')) },
  { group: 'Workbench', name: 'main-wave-activity', title: 'Wave over a panel: a button of the activity bar shows ' +
    'Robots, the wave runs from the bar (Animate Only When Nothing Switches is off)',
  storage: { 'metabox.interface.options': '{"waveStill":false}' }, run: steps(waveHold, click('.activity-button[data-view="robots"]'), waveOver('side:robots', 'left')) },
  { group: 'Workbench', name: 'main-wave-menu', title: 'Wave over a panel: View, Terminals; the wave runs down from ' +
    'the menu bar', run: steps(raise('terminals'), waveHold, menu('View'), click('.menu-item', 'Terminals'),
    waveOver('side:terminals', 'top')) },
  { group: 'Workbench', name: 'main-wave-key', title: 'Wave over a panel: Ctrl+Alt+5 calls Terminals that are in ' +
    'front, the wave of a key starts at the left', run: steps(raise('terminals'), waveHold, press('Control+Alt+5'), waveOver('side:terminals', 'left')) },
  { group: 'Workbench', name: 'main-wave-page', title: 'Wave over a panel: a row of Market Watch leads to its chart ' +
    'that is open already', run: steps(chart(LIVE), waveNone('a chart opened anew'), waveHold,
    click('.quote-row', 'EURUSD'), waveOver('chart:live/mt5-main/EURUSD', 'left')) },
  { group: 'Workbench', name: 'main-wave-none', title: 'No wave: a page opened anew, a view in the group of the ' +
    'link, the side bar and the panel hidden and shown with their keys',
  run: steps(waveHold, click('.cell-link', 'MA Cross'), waveNone('a page opened anew'),
    press('Control+b', 'Control+b'), waveNone('the side bar shown again'),
    press('Control+j', 'Control+j'), waveNone('the panel shown again'),
    place('terminals', { referencePanel: 'home' }), front('home'), click('.link-button', 'Manage'),
    waveNone('a view in the group of the link'),
    keysExpect(() => dock.activePanel.id === 'side:terminals', 'Manage must put Terminals in front')) },
  { group: 'Workbench', name: 'main-wave-off', title: 'Animate on Navigation switched off: Manage shows Terminals ' +
    'without a wave, a key still gives one; Animate on Activation switched off: the key gives none',
  storage: { 'metabox.interface.options': '{"waveNavigation":false}' },
  run: steps(raise('terminals'), waveHold, click('.link-button', 'Manage'), waveNone('navigation is off'),
    keysExpect(() => sideShown('terminals'), 'Manage must show Terminals'),
    press('Control+Alt+5'), waveOver('side:terminals', 'left'), waveClear,
    call('setInterfaceOption', 'waveActivation', false), press('Control+Alt+5'), waveNone('activation is off'),
    keysExpect(() => sideShown('terminals'), 'the key must show Terminals')) },
  { group: 'Workbench', name: 'main-wave-switched', title: 'Animate Only When Nothing Switches: Terminals that come ' +
    'to the front get no wave, called again they get one; switched off, a view that comes to the front gets one',
  run: steps(waveHold, press('Control+Alt+5'), waveNone('a view that comes to the front'),
    keysExpect(() => sideShown('terminals'), 'the key must show Terminals'),
    press('Control+Alt+5'), waveOver('side:terminals', 'left'), waveClear,
    click('.link-button', 'Manage'), waveOver('side:terminals', 'right'), waveClear,
    call('setInterfaceOption', 'waveStill', false), press('Control+Alt+1'), waveOver('side:market', 'left')) },
  { group: 'Workbench', name: 'main-wave-still', title: 'Wave over a panel with reduced motion: only the frame, ' +
    'no crest', run: steps((page) => page.emulateMedia({ reducedMotion: 'reduce' }), waveHold,
    raise('robots'), click('.link-button', 'Show all'), waveOver('side:robots', 'right', 1),
    keysExpect(() => getComputedStyle(document.querySelector('.panel-wave'), '::before').display === 'none',
      'reduced motion must hide the crest'), (page) => page.emulateMedia({ reducedMotion: 'no-preference' })) },
  { group: 'Workbench', name: 'main-error', title: 'Server error while opening a symbol',
    mock: { 'GET /api/test/providers/dukascopy/symbols/EURUSD$':
      { status: 500, json: { error: 'failed to open database: lock is held by another process' } } },
    run: open('chart', EURUSD) },

  { group: 'Chart', name: 'chart-live-ticks', title: 'Live ticks with the trade buttons', run: chart(LIVE) },
  { group: 'Chart', name: 'chart-demo-terminal', title: 'Demo terminal: ticks the server has made up to its clock',
    mock: DEMO_SERVER, run: steps(served, chart(LIVE)) },
  { group: 'Chart', name: 'chart-metatrader', title: 'MetaTrader 5 terminal: the history of EURUSD of the terminal',
    storage: NO_DEMO, mock: METATRADER, run: steps(connected, chart(MT5)) },
  { group: 'Chart', name: 'chart-metatrader-lost', title: 'MetaTrader 5 terminal: the connection is lost, the ' +
    'chart, its tab and its badge say so, the trade buttons are gone', storage: NO_DEMO, mock: LINK_LOST.mock,
  run: steps(LINK_LOST.stage('connected'), connected, chart(MT5), LINK_LOST.stage('lost'), (page) =>
    page.waitForSelector('.chart-link')) },
  { group: 'Chart', name: 'chart-metatrader-waiting', title: 'MetaTrader 5 terminal: a chart opened before the ' +
    'terminal connected waits for it', storage: NO_DEMO, mock: LINK_WAITING.mock,
  run: steps(LINK_WAITING.stage('waiting'), connected, waitingChart('EURUSD')) },
  { group: 'Chart', name: 'chart-metatrader-back', title: 'MetaTrader 5 terminal: check that every chart loads ' +
    'by itself when the terminal connects: opened before its symbols, after a lost connection, without history, ' +
    'after a start of the program',
  storage: NO_DEMO, mock: LINK_BACK.mock,
  run: steps(LINK_BACK.stage('waiting'), connected, waitingChart('GBPUSD'), waitingChart('EURUSD'),
    LINK_BACK.stage('connected'), loadedCharts(2), LINK_BACK.stage('lost'), markedCharts(2), emptyChart('USDJPY'),
    LINK_BACK.stage('connected'), loadedCharts(3), LINK_BACK.restart('waiting'), markedCharts(3),
    LINK_BACK.stage('connected'), loadedCharts(3)) },
  { group: 'Chart', name: 'chart-demo-terminal-candles', title: 'Demo terminal: candles with deals of a robot',
    mock: DEMO_SERVER, run: steps(served, chart(LIVE, 'm5')) },
  { group: 'Chart', name: 'chart-emulator-ticks', title: 'Terminal emulator: ticks of the test data up to its clock',
    mock: EMULATOR, run: steps(emulated, chart(EMULATED)) },
  { group: 'Chart', name: 'chart-emulator-candles', title: 'Terminal emulator: candles with real deals of a robot',
    mock: EMULATOR, run: steps(emulated, chart(EMULATED, 'm5'), command('view.panel')) },
  { group: 'Chart', name: 'chart-test-robot', title: 'Test data: the robot of the chart, start and place of the replay',
    mock: BENCH, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robot-lines-off', title: 'Test data: the lines of the robots are switched off',
    storage: { 'metabox.chart.options': JSON.stringify({ robotLines: false }) },
    mock: BENCH, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robots-two',
    title: 'Test data: two different robots on one chart, each draws its own lines',
    mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robots-two-light', title: 'Test data: lines of two robots, light theme',
    theme: 'themeModernLight', mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(3)) },
  { group: 'Chart', name: 'chart-pane-titles',
    title: 'Panes under the prices: the robot, the title of its pane and the mark of a scheme; the buttons of a ' +
      'chip move its pane up and down',
    mock: PANES, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(6), paneOrder(PANE_NAMES),
      async (page) => {
        if (await page.locator('.chart-chip-scheme').count() !== 3) {
          throw new Error('the three panes of the scheme robot must have the mark of a scheme');
        }
      }, chipOf('Filtered spectrum')) },
  { group: 'Chart', name: 'chart-pane-titles-light', title: 'Panes of robots and of a scheme, light theme',
    theme: 'themeModernLight', mock: PANES, size: TALL,
    run: steps(emulated, chart(EURUSD), robotLines(6), chipOf('Minimax · Fourier')) },
  { group: 'Chart', name: 'chart-pane-move-up',
    title: 'The restored price moved up twice by the button of its chip: it stands under the spectrum of Minimax',
    mock: PANES, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(6),
      chipButton('Restored price', 'Move the pane up'), chipButton('Restored price', 'Move the pane up'),
      paneOrder([PANE_NAMES[0], PANE_NAMES[1], PANE_NAMES[4], PANE_NAMES[2], PANE_NAMES[3]]),
      keptOrder('scheme:spectra-apart/Restored price', 2), chipOf('Restored price')) },
  { group: 'Chart', name: 'chart-pane-drag-line',
    title: 'The spectrum of Minimax dragged by the name of its chip: the pane is shaded, the line is the gap ' +
      'under the restored price it goes to',
    mock: PANES, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(6),
      dragPane('Minimax · Fourier', 'Restored price', false)) },
  { group: 'Chart', name: 'chart-pane-drag',
    title: 'The spectrum of Minimax dropped under the restored price: it is the last pane now',
    mock: PANES, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(6),
      dragPane('Minimax · Fourier', 'Restored price', true),
      paneOrder([PANE_NAMES[0], PANE_NAMES[2], PANE_NAMES[3], PANE_NAMES[4], PANE_NAMES[1]]),
      keptOrder('minimax/Fourier spectrum', 4)) },
  { group: 'Chart', name: 'chart-pane-order-kept',
    title: 'A robot comes back to the place of its pane: the restored price was kept first',
    mock: PANES, size: TALL, storage: { 'metabox.chart.robots': JSON.stringify({
      'scheme:spectra-apart/Restored price': { placement: 'pane', order: 0 } }) },
    run: steps(emulated, chart(EURUSD), robotLines(6),
      paneOrder([PANE_NAMES[4], PANE_NAMES[0], PANE_NAMES[1], PANE_NAMES[2], PANE_NAMES[3]])) },
  { group: 'Chart', name: 'chart-pane-waves',
    title: 'One pane of the scheme waves-pane: both spectra in dB, the price and the restored price across the ' +
      'whole width; the chip has the button of the elements',
    mock: WAVES.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4), paneOrder(WAVE_PANES),
      acrossPane('Waves', ['Price', 'Restored price']), paneDrawn('Waves', 'decibel', ['Wavelet spectrum',
        'Filtered spectrum', 'Price', 'Restored price']), chipOf('Waves')) },
  { group: 'Chart', name: 'chart-pane-waves-light', title: 'One pane of the scheme waves-pane, light theme',
    theme: 'themeModernLight', mock: WAVES.mock, size: TALL,
    run: steps(emulated, chart(EURUSD), robotLines(4), paneOrder(WAVE_PANES)) },
  { group: 'Chart', name: 'chart-pane-elements',
    title: 'The button of the elements opens the switches of the pane: every chart block of the scheme keeps its ' +
      'switch in the scheme',
    mock: WAVES.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4),
      chipButton('Waves', 'Elements of the pane…'), switchesAre({ 'Wavelet spectrum': true,
        'Filtered spectrum': true, Price: true, 'Restored price': true }, 'kept in the scheme')) },
  { group: 'Chart', name: 'chart-pane-elements-off',
    title: 'Both spectra switched off: the scheme is written with Shown false, the pane draws the two prices in ' +
      'prices',
    mock: WAVES_OFF.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4),
      chipButton('Waves', 'Elements of the pane…'), toggleElement('Wavelet spectrum'),
      toggleElement('Filtered spectrum'), shownWritten(WAVES_OFF.puts, { spectrum: false, filtered: false,
        price: true, restored: true }), switchesAre({ 'Wavelet spectrum': false, 'Filtered spectrum': false,
        Price: true, 'Restored price': true }, 'kept in the scheme'),
      paneDrawn('Waves', 'price', ['Price', 'Restored price'])) },
  { group: 'Chart', name: 'chart-pane-waves-prices',
    title: 'A scheme with its spectra off (Shown false): the pane draws the price and the restored price in ' +
      'prices, the times of the window under them',
    mock: WAVES_PRICES.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4),
      paneDrawn('Waves', 'price', ['Price', 'Restored price']), acrossPane('Waves', ['Price', 'Restored price'])) },
  { group: 'Chart', name: 'chart-pane-elements-none',
    title: 'Every element of the pane is off in the scheme: the pane stays and says so',
    mock: WAVES_NONE.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4),
      paneDrawn('Waves', 'price', []), (page) => page.waitForFunction(() => [...document.querySelectorAll(
        '.chart-chip-values')].some((values) => values.textContent.includes('every element is off')))) },
  { group: 'Chart', name: 'chart-pane-elements-browser',
    title: 'Minimax is not a scheme: its restored price over the prices is switched off and kept in this browser',
    mock: WAVES.mock, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(4),
      chipButton(/^\s*Minimax\s*$/, 'Elements of the lines…'), toggleElement('Restored price'),
      switchesAre({ 'Filtered price': true, 'Upper level – Lower level': true, 'Restored price': false },
        'kept in this browser'), keptOff('minimax/', ['restored'])) },
  { group: 'Chart', name: 'chart-pane-elements-page',
    title: 'With the scheme open on its page the switch goes through the page: the block changes there and the ' +
      'page saves the scheme',
    mock: WAVES_PAGE.mock, size: TALL, run: steps(emulated, scheme('waves-pane'), chart(EURUSD), robotLines(4),
      chipButton('Waves', 'Elements of the pane…'), toggleElement('Restored price'),
      (page) => page.waitForFunction(() => views.get('scheme:waves-pane').graph.getNodes()
        .find((node) => node.getData().id === 'restored').getData().conf.Shown === false),
      (page) => page.waitForTimeout(800), shownWritten(WAVES_PAGE.puts, { spectrum: true, filtered: true,
        price: true, restored: false })) },
  { group: 'Chart', name: 'chart-test-scheme-overlay',
    title: 'Test data: the price a scheme filtered over its window lies over the prices at its own times; the ' +
      'lane named after its History at the foot of the prices is the stretch it keeps',
    mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(3),
      markDrawn('scheme:fourier-filter', 'history · 10m', 'Filtered price')) },
  { group: 'Chart', name: 'chart-test-scheme-overlay-light', title: 'Test data: a filtered price over the prices ' +
    'and the lane of the History, light theme', theme: 'themeModernLight', mock: OVERLAY, size: TALL,
    run: steps(emulated, chart(EURUSD), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-scheme-overlay-elements',
    title: 'Test data: the mark of the History is an element of the lines of the scheme with its own switch',
    mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), robotLines(3),
      chipButton(/^\s*fourier-filter\s*$/, 'Elements of the lines…'),
      switchesAre({ 'Filtered price': true, 'history · 10m': true }, 'kept')) },
  { group: 'Chart', name: 'chart-test-wavelet-overlay',
    title: 'Test data: the price restored from the filtered wavelet waves lies over the prices along the whole ' +
      'lane of its pane Waves (10 min), not only over the 1 min of its History; a wide pale stroke under a ' +
      'solid line tells it from the price',
    mock: WAVELET, size: TALL, run: steps(emulated, chart(EURUSD), replayed(16, 4), robotLines(3),
      stretchesAre([['Waves · 10 min', true], ['history · 1m', false]]), curveOverLane('Filtered price',
        'Waves · 10 min')) },
  { group: 'Chart', name: 'chart-test-wavelet-overlay-light', title: 'Test data: the price restored from the ' +
    'wavelet waves over the prices, light theme', theme: 'themeModernLight', mock: WAVELET, size: TALL,
  run: steps(emulated, chart(EURUSD), replayed(16, 4), robotLines(3), curveOverLane('Filtered price',
    'Waves · 10 min')) },
  { group: 'Chart', name: 'chart-test-wavelet-overlay-linked', title: 'Test data: the pointer on the lane of the ' +
    'pane Waves frames the 10 min the restored price lies over', mock: WAVELET, size: TALL, storage: QUIET,
  run: steps(emulated, chart(EURUSD), replayed(16, 4), robotLines(3), restStretch('Waves · 10 min', true)) },
  { group: 'Chart', name: 'chart-test-wavelet-overlay-card', title: 'Test data: a click on the chip of a scheme ' +
    'whose restored price lies over the prices opens its card without a window error', mock: WAVELET, size: TALL,
  run: steps(emulated, chart(EURUSD), replayed(16, 4), robotLines(3), curveOverLane('Filtered price',
    'Waves · 10 min'), emptyComputed, chipCard(/^\s*wavelet-filter\s*$/)) },
  { group: 'Chart', name: 'chart-stretch-lanes',
    title: 'Stretches: the History of a scheme and its pane Spectrum are lanes at the foot of the prices, each as ' +
      'long as the prices it is made from; the pane has the stripe of its lane along its top',
    mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6), robotLines(3),
      stretchesAre([['Spectrum · 8.1 min', true], ['history · 10m', false]])) },
  { group: 'Chart', name: 'chart-stretch-pane',
    title: 'Stretches: the pointer in the pane Spectrum shows what it is a picture of: a dashed frame around the ' +
      'prices of its stretch with its name in the corner and a funnel from its lane down to the pane',
    storage: QUIET, mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6), robotLines(3),
      restStretch('Spectrum · 8.1 min')) },
  { group: 'Chart', name: 'chart-stretch-pane-light', title: 'Stretches: the frame and the funnel of a pane, light ' +
    'theme', theme: 'themeModernLight', storage: QUIET, mock: OVERLAY, size: TALL, run: steps(emulated,
    chart(EURUSD), replayed(26, 6), robotLines(3), restStretch('Spectrum · 8.1 min')) },
  { group: 'Chart', name: 'chart-stretch-history',
    title: 'Stretches: the pointer on the lane of the History frames the prices it keeps; a History has no pane, ' +
      'so there is no funnel',
    storage: QUIET, mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6), robotLines(3),
      restStretch('history · 10m', true)) },
  { group: 'Chart', name: 'chart-stretch-lane',
    title: 'Stretches: the pointer on the lane of a pane links the pane too; the pointer back over the prices ' +
      'takes the frame and the funnel away',
    mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6), robotLines(3),
      restStretch('Spectrum · 8.1 min'), restStretch(), restStretch('Spectrum · 8.1 min', true)) },
  { group: 'Chart', name: 'chart-stretch-edge',
    title: 'Stretches: a stretch that begins before the window is cut at the edge of the plot, its name stands ' +
      'over its lane and the name of its frame under the legend of the prices',
    storage: QUIET, mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(5, 3), robotLines(3),
      stretchesAre([['Spectrum · 8.1 min', true], ['history · 10m', false]]), restStretch('Spectrum · 8.1 min')) },
  { group: 'Chart', name: 'chart-stretch-two',
    title: 'Stretches: the panes of two robots have a lane each in the color of the pane; the funnel of the lower ' +
      'pane crosses the panes above it',
    storage: QUIET, mock: WAVES.mock, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6),
      robotLines(4), paneOrder(WAVE_PANES), stretchesAre([['Fourier spectrum · 8.1 min', true], ['Waves · 8.1 min', true]]),
      restStretch('Waves · 8.1 min')) },
  { group: 'Chart', name: 'chart-stretch-off',
    title: 'Stretches: the switch "Stretches of Robot Panes" takes the lanes away, the pane keeps no stripe',
    storage: { 'metabox.chart.options': JSON.stringify({ stretches: false }) },
    mock: OVERLAY, size: TALL, run: steps(emulated, chart(EURUSD), replayed(26, 6), robotLines(3),
      stretchesAre([])) },
  { group: 'Chart', name: 'chart-inspector',
    title: 'The chip of a robot of a scheme opens the inspector at the right edge: the blocks of the scheme, their ' +
      'settings, where every input comes from and what the outputs hold',
    mock: INSPECTED, size: WIDE_TALL, run: steps(emulated, chart(EURUSD), robotLines(3),
      chipButton(/^\s*fourier-filter\s*$/, 'Inspect the blocks of the scheme'),
      inspected(mock.SYNAPSE_FOURIER_FILTER.blocks.map((block) => block.id), { 'history.Conf.Span': '10m',
        'history.In.In': 'bid.Bid 1.08436', 'history.Out.Out': '[1024] 1.08435 · 10m',
        'fourier.In.In': 'history.Out [1024] 1.08435 · 10m', 'fourier.Out.Out': '[64] waves 9.38s…10m',
        'filter.Conf.Pass': 'lowpass', 'filter.In.Period': 'not linked' })) },
  { group: 'Chart', name: 'chart-inspector-light', title: 'The inspector of a scheme, light theme',
    theme: 'themeModernLight', mock: INSPECTED, size: WIDE_TALL, run: steps(emulated, chart(EURUSD), robotLines(3),
      call('showInspector'), inspected(mock.SYNAPSE_FOURIER_FILTER.blocks.map((block) => block.id))) },
  { group: 'Chart', name: 'chart-inspector-block',
    title: 'The list of blocks of the inspector leaves one block; the link of an input goes to the block it comes from',
    mock: INSPECTED, size: WIDE_TALL, run: steps(emulated, chart(EURUSD), robotLines(3), call('showInspector'),
      inspected(mock.SYNAPSE_FOURIER_FILTER.blocks.map((block) => block.id)),
      (page) => page.locator('.inspector-blocks').selectOption('restore'), inspected(['restore']),
      (page) => page.locator('.inspector-from', { hasText: 'history.Out' }).click(),
      inspected(mock.SYNAPSE_FOURIER_FILTER.blocks.map((block) => block.id)), keysExpect(() =>
        document.querySelector('.inspector-block[data-block="history"]').classList.contains('flash') &&
        document.querySelector('.inspector-blocks').value === '',
      'the link of the input must bring all blocks back and mark the block history')) },
  { group: 'Chart', name: 'chart-inspector-folded',
    title: 'Fold All Blocks of the inspector leaves the heads of the blocks, a click on a head opens its block',
    mock: INSPECTED, size: WIDE_TALL, run: steps(emulated, chart(EURUSD), robotLines(3), call('showInspector'),
      inspected(mock.SYNAPSE_FOURIER_FILTER.blocks.map((block) => block.id)),
      (page) => page.locator('.header-actions button[title="Fold All Blocks"]').click(),
      (page) => page.locator('.inspector-block[data-block="filter"] .inspector-head').click(), keysExpect(() =>
        [...document.querySelectorAll('.inspector-block:not(.folded)')].map((box) => box.dataset.block).join() ===
        'filter' && document.querySelectorAll('.inspector-rows:not([hidden])').length === 1,
      'only the block filter must be open'), wait(LAYOUT_PAUSE)) },
  { group: 'Chart', name: 'chart-inspector-empty',
    title: 'A chart without a robot of a scheme: the inspector tells what it is for and offers to attach a robot',
    mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(2), side('inspector'),
      (page) => page.waitForSelector('.inspector-side .empty-state'), keysExpect(() =>
      document.querySelector('.inspector-side .empty-state').textContent.includes('No scheme works on the chart') &&
      document.querySelector('.inspector-blocks').hidden && document.querySelector('.inspector-robots').hidden,
    'the inspector must tell that no scheme works on the chart'), wait(LAYOUT_PAUSE)) },
  { group: 'Chart', name: 'chart-test-robot-spectrum-past',
    title: 'Test data: a chart scrolled back still shows the last window and spectrum of the robot',
    mock: PAIR, run: steps(emulated, chart(EURUSD), earlier(0.3)) },
  { group: 'Chart', name: 'chart-test-robot-curve',
    title: 'Test data: the dashed line is the price a robot restored with hindsight from its window, the solid ' +
      'one is its filter that trades',
    mock: PAIR, run: steps(emulated, chart(EURUSD), replayed(14, 2), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-window',
    title: 'Test data: the shaded stretch of the prices is the window of a robot without a band, it ends at ' +
      'its last tick',
    mock: TURNS, run: steps(emulated, chart(EURUSD), replayed(40, 4), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-band',
    title: 'Test data: the band of the noise of the robot is filled between its two levels along the whole ' +
      'chart, its window is the brighter stretch',
    mock: PAIR, run: steps(emulated, chart(EURUSD), replayed(14, 2), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-band-light', title: 'Test data: band of the noise of a robot, light theme',
    theme: 'themeModernLight', mock: PAIR, run: steps(emulated, chart(EURUSD), replayed(14, 2), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-band-waits',
    title: 'Test data: a robot that waits for the price to leave its band tells so in the strip',
    mock: BAND_WAIT, run: steps(emulated, chart(EURUSD), replayed(14, 2), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-chip', title: 'Test data: the chip of a robot under the pointer has ' +
      'the buttons of the robot: hide, lines, inputs, remove',
    mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(3), chipOf('Minimax')) },
  { group: 'Chart', name: 'chart-test-robot-chip-inputs', title: 'Test data: the inputs button of the chip of a ' +
      'robot opens its inputs',
    size: TALL, mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(3), chipOf('Minimax'),
      (page) => page.locator('button[title="Inputs of the robot…"]:visible').last().click()) },
  { group: 'Chart', name: 'chart-test-robot-remove', title: 'Test data: the remove button of the chip of a robot ' +
      'asks before the robot is taken off its terminal',
    mock: PAIR, run: steps(emulated, chart(EURUSD), robotLines(3), chipOf('Minimax'),
      (page) => page.locator('button[title="Remove the robot…"]:visible').last().click()) },
  { group: 'Chart', name: 'chart-test-robot-waits',
    title: 'Test data: a robot that has not traded yet tells in the strip what it waits for',
    mock: WAITING, run: steps(emulated, chart(EURUSD), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-curve-light', title: 'Test data: restored price of a robot, light theme',
    theme: 'themeModernLight', mock: PAIR, run: steps(emulated, chart(EURUSD), replayed(14, 2), robotLines(3)) },
  { group: 'Chart', name: 'chart-test-robot-money',
    title: 'Test data: the replay stopped for lack of money, the error of the robot at its time, a stop out',
    mock: BROKE, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robot-money-light', title: 'Test data: replay stopped for lack of money, light theme',
    theme: 'themeModernLight', mock: BROKE, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robot-pick', title: 'Test data: choosing the moment the replay starts from',
    mock: BENCH, run: steps(emulated, chart(EURUSD), (page) => page.locator('.strip-pick-start').click()) },
  { group: 'Chart', name: 'chart-test-robot-breaks',
    title: 'Test data: the replay stands at a breakpoint, other breakpoints wait on the chart; the buttons of ' +
      'the replay are icons with hints',
    mock: STOPPED, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robot-breaks-light', title: 'Test data: breakpoints, light theme',
    theme: 'themeModernLight', mock: STOPPED, run: steps(emulated, chart(EURUSD)) },
  { group: 'Chart', name: 'chart-test-robot-breaks-pick',
    title: 'Test data: setting breakpoints by clicks on the chart, the mode stays for many',
    mock: STOPPED, run: steps(emulated, chart(EURUSD), (page) => page.locator('.strip-pick-break').click()) },
  { group: 'Chart', name: 'chart-test-robot-breaks-hover',
    title: 'Test data: a breakpoint under the pointer shows its time and a button that takes it away',
    mock: STOPPED, run: steps(emulated, chart(EURUSD), handle(0)) },
  { group: 'Chart', name: 'chart-test-robot-breaks-drag',
    title: 'Test data: a breakpoint is dragged to another moment, a line and the time follow the pointer',
    mock: STOPPED, run: steps(emulated, chart(EURUSD), handle(2, -90)) },
  { group: 'Chart', name: 'chart-test-robot-start-drag',
    title: 'Test data: the start of the replay is dragged to another moment',
    theme: 'themeModernLight', mock: STOPPED, run: steps(emulated, chart(EURUSD), handle(4, 160)) },
  { group: 'Chart', name: 'chart-test-robot-breaks-menu', title: 'Test data: the menu of the replay removes all breakpoints',
    mock: STOPPED, run: steps(emulated, chart(EURUSD), (page) =>
      page.locator('.strip-replay .icon-button[title="Replay and terminal"]').click()) },
  { group: 'Chart', name: 'chart-live-candles', title: 'Live candles: position lines, signals, notes',
    run: steps(chart(LIVE, 'm5'), command('view.panel')) },
  { group: 'Chart', name: 'chart-test-ticks', title: 'Test data: ticks', run: chart(EURUSD) },
  { group: 'Chart', name: 'chart-drag', title: 'Drag Multiplier 1x: the window moves as far as the mouse went',
    storage: { 'metabox.chart.options': '{"dragMultiplier":1}' }, run: steps(chart(EURUSD, 'm15'), narrow(0.25),
      dragBy(80)) },
  { group: 'Chart', name: 'chart-drag-default', title: 'Drag Multiplier by default: 3x',
    run: steps(chart(EURUSD, 'm15'), narrow(0.25), dragBy(80, false, 3)) },
  { group: 'Chart', name: 'chart-drag-multiplier', title: 'Drag Multiplier 4x: the window moves four times farther ' +
    'than the mouse', storage: { 'metabox.chart.options': '{"dragMultiplier":4}' },
  run: steps(chart(EURUSD, 'm15'), narrow(0.25), dragBy(80)) },
  { group: 'Chart', name: 'chart-drag-ticks', title: 'Drag Multiplier 3x on a tick chart',
    storage: { 'metabox.chart.options': '{"dragMultiplier":3}' }, run: steps(chart(EURUSD), narrow(0.25), dragBy(60)) },
  { group: 'Chart', name: 'chart-test-ticks-history', title: 'Test data: the whole history of ticks, reduced by the server',
    run: steps(chart(EURUSD), wholeHistory()) },
  { group: 'Chart', name: 'chart-pauses', title: 'Ticks with pauses and spikes: the pauses are cut out, the scale ' +
    'ignores the spikes', run: steps(chart(PAUSED), wholeHistory()) },
  { group: 'Chart', name: 'chart-pauses-off', title: 'The same ticks with the pauses and the spikes as they are',
    storage: { 'metabox.chart.options': JSON.stringify({ pauses: false, calm: false }) },
    run: steps(chart(PAUSED), wholeHistory()) },
  { group: 'Chart', name: 'chart-pauses-candles', title: 'Hourly candles: the weekends are marked on the time scale',
    run: chart(HOURLY) },
  { group: 'Chart', name: 'chart-test-candles', title: 'Test data: candles with the preview of a robot',
    run: steps(chart(EURUSD, 'm5'), command('view.panel')) },
  { group: 'Chart', name: 'chart-native', title: 'Candle database (M1)', run: chart(NATIVE) },
  { group: 'Chart', name: 'chart-panes', title: 'Indicators on the price and in linked panes', size: TALL,
    run: steps(chart(LIVE, 'm5'), indicators('ema', 'bands', 'macd', 'rsi', 'spectrum'), command('view.panel')) },
  { group: 'Chart', name: 'chart-panes-more', title: 'Channel, momentum, range and ATR', size: TALL,
    run: steps(chart(EURUSD, 'm15'), indicators('channel', 'momentum', 'range', 'atr'),
      command('view.panel')) },
  { group: 'Chart', name: 'chart-fourier-window', title: 'Fourier spectrum of the visible window in its own pane',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), command('view.panel')) },
  { group: 'Chart', name: 'chart-fourier-zoomed', title: 'The spectrum of the window after a zoom to a quarter',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), narrow(0.25), command('view.panel')) },
  { group: 'Chart', name: 'chart-fourier-filter', title: 'A click on a frequency of the spectrum puts a low-pass filter on the price',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), command('view.panel'), clickPane(1, 0.12)) },
  { group: 'Chart', name: 'chart-fourier-settings', title: 'Settings of the spectrum: waves, filter type, order',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), command('view.panel'),
      (page) => page.locator('.chart-chip-name', { hasText: 'FT' }).click()) },
  { group: 'Chart', name: 'chart-fourier-day', title: 'Spectrum of the last day (window D1) on M15 bars',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), inputsOf('spectrum', { window: 7 }),
      command('view.panel')) },
  { group: 'Chart', name: 'chart-fourier-ticks-custom', title: 'Spectrum of the last 2 hours of ticks (custom window)',
    size: TALL, run: steps(chart(EURUSD), indicators('spectrum'), inputsOf('spectrum', { window: 10, custom: '2h' }),
      command('view.panel')) },
  { group: 'Chart', name: 'chart-fourier-custom-settings', title: 'Settings of the spectrum with a custom window',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'),
      inputsOf('spectrum', { window: 10, custom: '6h' }), command('view.panel'),
      (page) => page.locator('.chart-chip-name', { hasText: 'FT' }).click()) },
  { group: 'Chart', name: 'chart-fourier-short', title: 'A window shorter than a few bars: the legend says so',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), inputsOf('spectrum', { window: 1 }),
      command('view.panel')) },
  { group: 'Chart', name: 'chart-remove-pane', title: 'The upper of two panes removed: the other stays, the window too',
    size: TALL, run: steps(chart(EURUSD), indicators('spectrum', 'rsi'), command('view.panel'), clickPane(1, 0.3),
      async (page) => {
        const chip = page.locator('.chart-chip', { has: page.locator('.chart-chip-name', { hasText: 'FT' }) });
        await chip.hover();
        await chip.locator('button[title="Remove the indicator…"]').click();
        await page.locator('dialog[open] button.danger, dialog[open] button.primary').last().click();
        await page.waitForFunction(() => !document.querySelector('dialog[open]'));
      }) },
  { group: 'Chart', name: 'chart-chip-actions', title: 'A chip under the pointer: a short name, the values and ' +
      'its buttons (hide, settings, remove)',
    size: TALL, run: steps(chart(EURUSD), indicators('spectrum', 'rsi'), command('view.panel'), chipOf('FT')) },
  { group: 'Chart', name: 'chart-remove-indicator', title: 'Removing an indicator asks first',
    size: TALL, run: steps(chart(EURUSD), indicators('spectrum', 'rsi'), command('view.panel'), chipOf('FT'),
      (page) => page.locator('button[title="Remove the indicator…"]:visible').click()) },
  { group: 'Chart', name: 'chart-tabs-switch', title: 'Back to a chart tab after another chart: the chart is drawn',
    size: TALL, run: async (page) => {
      const first = await chart(EURUSD, 'm15')(page);
      await indicators('spectrum')(page, first);
      await chart({ kind: 'test', provider: 'dukascopy', symbol: 'GBPUSD' })(page);
      await page.waitForTimeout(LAYOUT_PAUSE);
      for (const symbol of ['EURUSD', 'GBPUSD', 'EURUSD']) {
        await page.locator('.mb-tab', { hasText: symbol }).first().click();
        await page.waitForTimeout(LAYOUT_PAUSE);
      }
      const height = await page.evaluate((id) => views.get(id).chart.getHeight(), first);
      if (height === 0) {
        throw new Error('the chart of the tab has no height');
      }
      return first;
    } },
  { group: 'Chart', name: 'chart-fourier-filter-zoomed', title: 'The filtered price follows a zoom to a quarter',
    size: TALL, run: steps(chart(EURUSD, 'm15'), indicators('spectrum'), command('view.panel'), clickPane(1, 0.12),
      narrow(0.25)) },
  { group: 'Chart', name: 'chart-nested', title: 'An oscillator inside the price chart, an average in its own pane',
    run: steps(chart(LIVE, 'm5'), indicators('rsi@main', 'sma@pane', 'momentum@main'), command('view.panel')) },
  { group: 'Chart', name: 'chart-hover', title: 'Crosshair across all panes with the tooltip',
    run: steps(chart(LIVE, 'm5'), indicators('sma', 'bands', 'macd'), command('view.panel'), hover(0.55, 0.4)) },
  { group: 'Chart', name: 'chart-hover-reload', title: 'The pointer over the chart while another timeframe loads',
    run: steps(chart(EURUSD, 'm15'), indicators('sma', 'macd'), command('view.panel'), hoverWhileLoading('h1')) },
  { group: 'Chart', name: 'chart-heikin', title: 'Strong smoothing: Heikin-Ashi candles',
    storage: { 'metabox.chart.options': '{"smoothing":2}' }, run: steps(chart(LIVE, 'm5'), command('view.panel')) },
  { group: 'Chart', name: 'chart-smooth-ticks', title: 'Light smoothing of ticks',
    storage: { 'metabox.chart.options': '{"smoothing":1}' }, run: steps(chart(LIVE), command('view.panel')) },
  { group: 'Chart', name: 'chart-plain', title: 'No marks, no fills, no indicators',
    storage: { 'metabox.chart.options': '{"trades":false,"signals":false,"notes":false,"lines":false,"fill":false,' +
      '"last":false}' }, run: steps(chart(LIVE, 'm5'), indicators(), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-bare', title: 'Ticks with every decoration switched off',
    storage: { 'metabox.chart.options': '{"ask":false,"area":false,"gradient":false,"spread":false,"bands":false,' +
      '"zones":false,"grid":false,"crosshair":false,"slider":false,"last":false}' },
    run: steps(chart(LIVE), indicators('bands', 'rsi'), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-steps', title: 'Ticks close up: steps, a price stands until the next tick',
    run: steps(chart(LIVE), indicators(), closer(0.012), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-steps-mid', title: 'Ticks close up: the middle price as steps',
    storage: { 'metabox.chart.options': '{"prices":"mid"}' },
    run: steps(chart(LIVE), indicators(), closer(0.012), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-lines-near', title: 'Ticks close up: lines from tick to tick',
    storage: { 'metabox.chart.options': '{"shape":"lines"}' },
    run: steps(chart(LIVE), indicators(), closer(0.012), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-lines', title: 'Ticks drawn as lines from tick to tick, light smoothing',
    storage: { 'metabox.chart.options': '{"shape":"lines","smoothing":1}' },
    run: steps(chart(LIVE), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-mid', title: 'Ticks: the middle price only, as steps',
    storage: { 'metabox.chart.options': '{"prices":"mid"}' }, run: steps(chart(LIVE), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-colors', title: 'Ticks and candles in the colors of the user',
    storage: { 'metabox.chart.options': '{"bidColor":"#e2b93d","askColor":"#b388ff","upColor":"#4fc1ff",' +
      '"downColor":"#ff8a65"}' }, run: steps(chart(LIVE), command('view.panel')) },
  { group: 'Chart', name: 'chart-ticks-flat', title: 'Ticks: flat area, no band between bid and ask',
    storage: { 'metabox.chart.options': '{"gradient":false,"spread":false}' },
    run: steps(chart(LIVE), command('view.panel')) },
  { group: 'Chart', name: 'chart-draw-menu', title: 'Chart options menu: what is drawn',
    run: steps(chart(LIVE), async (page) => {
      await page.locator('.view-toolbar .icon-button[title="Chart options"]').click();
      await item(page, 'Draw');
    }) },
  { group: 'Chart', name: 'chart-note-warning', title: 'Robot note: warning with a switch and the way to the journal',
    run: steps(chart(LIVE, 'm5'), command('view.panel'), clickMark('note', 'warning')) },
  { group: 'Chart', name: 'chart-note-error', title: 'Robot note: error',
    run: steps(chart(EURUSD, 'm5'), command('view.panel'), showMark('note', 'error'), clickMark('note', 'error')) },
  { group: 'Chart', name: 'chart-signal', title: 'Signal of a robot',
    run: steps(chart(LIVE, 'm5'), command('view.panel'), clickMark('signal')) },
  { group: 'Chart', name: 'chart-trade', title: 'Trade of the robot preview on test data',
    run: steps(chart(EURUSD, 'm5'), command('view.panel'), clickMark('trade')) },
  { group: 'Chart', name: 'chart-position', title: 'Position line: profit and Close Position',
    run: steps(chart(LIVE, 'm5'), command('view.panel'), clickLine()) },
  { group: 'Chart', name: 'chart-journal', title: 'From a mark to its journal entry', run: steps(chart(LIVE, 'm5'),
    clickMark('note'), (page) => page.locator('.popover button', { hasText: 'Show in Journal' }).click(),
    (page) => page.locator('.output-line.focus').waitFor()) },
  { group: 'Chart', name: 'chart-picker', title: 'Indicator picker', run: steps(chart(LIVE, 'm5'), (page) =>
    page.locator('.view-toolbar .text-button', { hasText: 'Indicators' }).click()) },
  { group: 'Chart', name: 'chart-picker-filter', title: 'Indicator picker completes the typed name',
    run: steps(chart(LIVE, 'm5'), (page) => page.locator('.view-toolbar .text-button', { hasText: 'Indicators' }).click(),
      (page) => page.locator('.picker-popover input').fill('fou')) },
  { group: 'Chart', name: 'chart-indicator', title: 'Indicator settings', run: steps(chart(LIVE, 'm5'),
    indicators('bands', 'macd'), (page) => page.locator('.chart-chip-name', { hasText: 'MACD' }).click()) },
  { group: 'Chart', name: 'chart-options', title: 'Chart options menu', run: steps(chart(LIVE, 'm5'), async (page) => {
    await page.locator('.view-toolbar .icon-button[title="Chart options"]').click();
    await item(page, 'Smoothing');
  }) },
  { group: 'Chart', name: 'chart-marks-menu', title: 'Marks menu', run: steps(chart(LIVE, 'm5'), (page) =>
    page.locator('.view-toolbar .icon-button[title^="Marks"]').click()) },
  { group: 'Chart', name: 'chart-light', title: 'Chart in the light theme', theme: 'themeModernLight', size: TALL,
    run: steps(chart(LIVE, 'm5'), indicators('ema', 'bands', 'macd', 'rsi'), command('view.panel')) },
  { group: 'Chart', name: 'quotes-ticks', title: 'Quotes table: ticks', run: open('quotes', EURUSD) },
  { group: 'Chart', name: 'quotes-candles', title: 'Quotes table: candles', run: open('quotes', NATIVE) },

  { group: 'Menus', name: 'menu-file', title: 'File menu', run: menu('File') },
  { group: 'Menus', name: 'menu-edit', title: 'Edit menu without a scheme: all disabled', run: menu('Edit') },
  { group: 'Menus', name: 'menu-view', title: 'View menu', run: steps(desk, menu('View')) },
  { group: 'Menus', name: 'menu-chart', title: 'Chart menu with the Draw submenu', run: steps(desk, menu('Chart'),
    (page) => item(page, 'Draw')) },
  { group: 'Menus', name: 'menu-trade', title: 'Trade menu', run: menu('Trade') },
  { group: 'Menus', name: 'menu-robots', title: 'Robots menu', run: menu('Robots') },
  { group: 'Menus', name: 'menu-tester', title: 'Tester menu without a replay: its commands disabled',
    run: menu('Tester') },
  { group: 'Menus', name: 'menu-tools', title: 'Tools menu: Provider Catalog opens Settings → Providers',
    run: steps(menu('Tools'), async (page) => {
      const labels = await page.locator('.menu-item').allInnerTexts();
      if (!labels.some((label) => label.includes('Provider Catalog'))) {
        throw new Error(`the Tools menu must hold Provider Catalog: ${JSON.stringify(labels)}`);
      }
      await item(page, 'Provider Catalog');
    }) },
  { group: 'Menus', name: 'menu-tools-theme', title: 'Tools menu with the Theme submenu', run: steps(menu('Tools'),
    (page) => item(page, 'Theme')) },
  { group: 'Menus', name: 'menu-window-color', title: 'Window menu with the Color submenu', run: steps(desk,
    menu('Window'), (page) => item(page, 'Color')) },
  { group: 'Menus', name: 'menu-help', title: 'Help menu', run: menu('Help') },
  // NOTE: The order of the menus, no label twice in the menu bar, and every command with keys stands in a menu.
  { group: 'Menus', name: 'menu-rules', title: 'Menu bar: ten menus, no command twice, keys are in the menus',
    run: steps(menu('Tools'), async (page) => {
      const problem = await page.evaluate(() => {
        const entries = menubarEntries();
        const order = entries.map((entry) => entry.label).join(' ');
        if (order !== 'File Edit View Chart Trade Robots Tester Tools Window Help') {
          return `menus are ${order}`;
        }
        const seen = new Map();
        for (const entry of entries) {
          for (const row of entry.items()) {
            if (row !== '-' && seen.has(row.label)) {
              return `"${row.label}" is in ${seen.get(row.label)} and in ${entry.label}`;
            } else if (row !== '-') {
              seen.set(row.label, entry.label);
            }
          }
          if (entry.items().filter((row) => row !== '-').length > 25) {
            return `${entry.label} has more than 25 items`;
          }
        }
        const hidden = ['view.sidebar', 'view.panel', 'view.nextTheme', 'file.demo'];
        const side = Object.values(SIDE_VIEWS).map((view) => view.title);
        const lost = commands.filter((command) => keybindings.label(command.id) && !hidden.includes(command.id) &&
          !seen.has(command.label) && !side.includes(command.label.replace('Show ', '')) &&
          !seen.has(command.label.replace('Show ', '')));
        return lost.length ? `not in a menu: ${lost.map((command) => command.id).join(', ')}` : '';
      });
      if (problem) {
        throw new Error(problem);
      }
    }) },
  { group: 'Menus', name: 'menu-context-quote', title: 'Context menu of a live symbol', run: (page) =>
    page.locator('.quote-row', { hasText: 'GBPUSD' }).first().click({ button: 'right' }) },
  { group: 'Menus', name: 'menu-context-robot', title: 'Context menu of a robot', run: steps(side('robots'), (page) =>
    page.locator('.list-row', { hasText: 'Grid Master' }).first().click({ button: 'right' })) },
  { group: 'Menus', name: 'menu-context-run', title: 'Context menu of a test run', run: steps(side('tester'), (page) =>
    page.locator('.list-row').first().click({ button: 'right' })) },
  { group: 'Menus', name: 'menu-context-terminal', title: 'Context menu of a terminal', run: steps(side('terminals'),
    (page) => page.locator('.list-row', { hasText: 'MT5 Hedge' }).first().click({ button: 'right' })) },
  { group: 'Menus', name: 'menu-context-symbol', title: 'Context menu of a test symbol', run: steps(side('data'),
    async (page) => {
      await page.locator('.tree-row.symbol').nth(1).click({ button: 'right' });
      await item(page, 'Open Chart to the Side');
    }) },
  { group: 'Menus', name: 'menu-context-tab', title: 'Tab context menu', run: steps(desk, (page) =>
    page.locator('.mb-tab', { hasText: 'EURUSD' }).click({ button: 'right' })) },
  { group: 'Menus', name: 'menu-context-chart', title: 'Chart context menu', run: steps(desk, (page) =>
    page.locator('.chart-canvas').click({ button: 'right', position: { x: 300, y: 150 } })) },
  { group: 'Menus', name: 'menu-status-theme-system', title: 'Theme menu of the status bar, System Default',
    theme: 'system', scheme: 'light', run: (page) => page.locator('#status-theme').click() },
  { group: 'Menus', name: 'menu-status-theme', title: 'Theme menu of the status bar', run: (page) =>
    page.locator('#status-theme').click() },
  { group: 'Menus', name: 'menu-text-field', title: 'Text field of a dialog: Undo, Redo, Cut, Copy, Paste, ' +
    'Delete, Select All; the menu belongs to the dialog and Escape closes only the menu',
    run: steps(textMenus, command('file.newProvider'), typeName('Dukascopy Bank'), selectChars(PROVIDER_NAME, 0, 9),
      rightClick(PROVIDER_NAME, 24, 12), menuRows('+Undo -Redo +Cut +Copy +Paste +Delete +Select All'),
      async (page) => {
        const problem = await page.evaluate(() => {
          const menu = document.querySelector('.menu');
          const rect = menu.getBoundingClientRect();
          const top = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2);
          if (menu.parentElement.tagName !== 'DIALOG') {
            return 'the menu is not inside the dialog';
          } else if (!menu.contains(top)) {
            return 'the menu is covered';
          }
          return document.activeElement.matches('dialog[open] input[required]') ? '' : 'the field lost the focus';
        });
        if (problem) {
          throw new Error(problem);
        }
        await page.keyboard.press('Escape');
        if (await page.locator('.menu').count() !== 0 || await page.locator('dialog[open]').count() !== 1) {
          throw new Error('Escape must close the menu and leave the dialog open');
        }
      }, rightClick(PROVIDER_NAME, 24, 12)) },
  { group: 'Menus', name: 'menu-text-field-edit', title: 'Text field: Cut, Paste, Undo, Redo, Delete and ' +
    'Select All of the menu do what the keys do',
    run: withClipboard(textMenus, command('file.newProvider'), typeName('Alpha Beta'),
      selectChars(PROVIDER_NAME, 0, 6), rightClick(PROVIDER_NAME, 12, 12), menuPick('Cut'),
      fieldValue(PROVIDER_NAME, 'Beta'), clipboardText('Alpha '),
      (page) => page.keyboard.press('End'), rightClick(PROVIDER_NAME, 120, 12),
      menuRows('+Undo -Redo -Cut -Copy +Paste -Delete +Select All'), menuPick('Paste'),
      (page) => page.waitForFunction((selector) => document.querySelector(selector).value === 'BetaAlpha ',
        PROVIDER_NAME),
      rightClick(PROVIDER_NAME, 120, 12), menuPick('Undo'), fieldValue(PROVIDER_NAME, 'Beta'),
      rightClick(PROVIDER_NAME, 120, 12), menuPick('Redo'), fieldValue(PROVIDER_NAME, 'BetaAlpha '),
      (page) => page.evaluate(() => {
        window.clipboardNote = 'one\r\ntwo\n';
      }),
      selectChars(PROVIDER_NAME, 4, 10), rightClick(PROVIDER_NAME, 40, 12), menuPick('Delete'),
      fieldValue(PROVIDER_NAME, 'Beta'), rightClick(PROVIDER_NAME, 120, 12), menuPick('Paste'),
      (page) => page.waitForFunction((selector) => document.querySelector(selector).value === 'Betaone two',
        PROVIDER_NAME),
      rightClick(PROVIDER_NAME, 120, 12), menuPick('Select All'), async (page) => {
        const picked = await page.locator(PROVIDER_NAME).first().evaluate((field) =>
          `${field.selectionStart}-${field.selectionEnd}`);
        if (picked !== '0-11') {
          throw new Error(`Select All picked ${picked}`);
        }
      }, rightClick(PROVIDER_NAME, 24, 12), menuRows('+Undo -Redo +Cut +Copy +Paste +Delete +Select All')) },
  { group: 'Menus', name: 'menu-text-field-locked', title: 'A field that cannot be changed: only Copy and ' +
    'Select All; a password is never copied',
    size: TALL, storage: NO_DEMO, mock: METATRADER, run: withClipboard(textMenus, connected,
      call('openTerminalDialog', 'mt5-1'), rightClick('dialog[open] input[readonly]', 200, 12),
      menuRows('-Copy +Select All'), menuPick('Select All'), rightClick('dialog[open] input[readonly]', 24, 12),
      menuRows('+Copy +Select All'), menuPick('Copy'), async (page) => {
        const path = await page.locator('dialog[open] input[readonly]').first().inputValue();
        await clipboardText(path)(page);
        const secret = page.locator('dialog[open] input[type=password]').first();
        if (await secret.isVisible()) {
          await secret.fill('secret');
          await secret.evaluate((field) => field.select());
          await secret.click({ button: 'right', position: { x: 12, y: 12 } });
          await menuRows('+Undo -Redo -Cut -Copy +Paste +Delete +Select All')(page);
          await page.keyboard.press('Escape');
        }
      }, rightClick('dialog[open] input[readonly]', 24, 12)) },
  { group: 'Menus', name: 'menu-text-field-system', title: 'In a browser a text field keeps the menu of the ' +
    'browser: the page draws none',
    run: steps(command('file.newProvider'), typeName('Dukascopy'), rightClick(PROVIDER_NAME, 24, 12),
      async (page) => {
        if (await page.locator('.menu').count() !== 0) {
          throw new Error('the page must not draw a menu over the one of the browser');
        }
      }) },
  { group: 'Menus', name: 'menu-text-field-main', title: 'Text field of the main window: the command palette ' +
    'stays open under the menu of its field',
    run: steps(textMenus, command('view.palette'), (page) => page.keyboard.type('robot'),
      rightClick('#palette-input', 24, 12), menuRows('+Undo -Redo -Cut -Copy +Paste -Delete +Select All'),
      async (page) => {
        const problem = await page.evaluate(() => {
          const menu = document.querySelector('.menu');
          const rows = [...menu.querySelectorAll('.menu-item')].map((row) => row.getBoundingClientRect());
          if (menu.parentElement !== document.body) {
            return 'the menu is not a child of the page';
          } else if (rows.some((rect) => !menu.contains(document.elementFromPoint(rect.left + rect.width / 2,
            rect.top + rect.height / 2)))) {
            return 'the palette covers the menu';
          }
          return byId('palette').hidden ? 'the palette closed' : '';
        });
        if (problem) {
          throw new Error(problem);
        }
      }) },
  { group: 'Menus', name: 'menu-text-block', title: 'Text that is only read (an example of a file): Copy and ' +
    'Select All of that text',
    run: withClipboard(command('help.formats'), rightClick('dialog[open] .sample-code', 60, 30),
      menuRows('-Copy +Select All'), menuPick('Select All'), rightClick('dialog[open] .sample-code', 60, 30),
      menuRows('+Copy +Select All'), menuPick('Copy'), async (page) => {
        const lines = await page.evaluate(() => window.clipboardNote.trim().split('\n').length);
        const expected = await page.locator('dialog[open] .sample-code .sample-line').count();
        if (lines !== expected || expected < 2) {
          throw new Error(`${lines} lines are copied of ${expected}`);
        }
      }, rightClick('dialog[open] .sample-code', 60, 30)) },
  { group: 'Menus', name: 'menu-text-selection', title: 'Selected text of a dialog: Copy under the pointer, ' +
    'no menu next to it',
    run: withClipboard(command('file.newProvider'), async (page) => {
      const lead = page.locator('dialog[open] .dialog-lead').first();
      const text = (await lead.innerText()).trim();
      await lead.evaluate((node) => getSelection().selectAllChildren(node));
      await page.locator('dialog[open] h2').first().click({ button: 'right' });
      if (await page.locator('.menu').count() !== 0) {
        throw new Error('no menu is expected next to the selected text');
      }
      await lead.click({ button: 'right', position: { x: 100, y: 24 } });
      await menuRows('+Copy')(page);
      await menuPick('Copy')(page);
      const copied = (await page.evaluate(() => window.clipboardNote)).trim();
      if (copied !== text) {
        throw new Error(`copied "${copied}", expected "${text}"`);
      }
      await lead.click({ button: 'right', position: { x: 100, y: 24 } });
    }) },
  { group: 'Menus', name: 'menu-text-view', title: 'Selected text of a view: Copy goes first in the menu of ' +
    'the view; Output keeps its own Copy',
    run: withClipboard(bottom('journal'), async (page) => {
      const cell = page.locator('.journal-list .output-line span:last-child').first();
      const text = (await cell.innerText()).trim();
      await cell.evaluate((node) => getSelection().selectAllChildren(node));
      const box = await cell.evaluate((node) => {
        const rect = getSelection().getRangeAt(0).getClientRects()[0];
        const own = node.getBoundingClientRect();
        return { x: rect.left - own.left + 4, y: rect.top - own.top + rect.height / 2 };
      });
      await cell.click({ button: 'right', position: box });
      const first = await page.evaluate(() => {
        const rows = [...document.querySelectorAll('.menu .menu-item .menu-label')].map((row) => row.textContent);
        return rows.length > 1 ? rows[0] : `only ${rows.join()}`;
      });
      if (first !== 'Copy') {
        throw new Error(`the first row is "${first}", not Copy`);
      }
      await menuPick('Copy')(page);
      await clipboardText(text)(page);
      await bottom('output')(page);
      const line = page.locator('.output-line').last();
      await line.evaluate((node) => getSelection().selectAllChildren(node));
      await line.click({ button: 'right', position: { x: 20, y: 8 } });
      const copies = await page.locator('.menu .menu-label', { hasText: /^Copy$/ }).count();
      if (copies !== 1) {
        throw new Error(`Output shows Copy ${copies} times`);
      }
      await page.keyboard.press('Escape');
      await bottom('journal')(page);
      await cell.evaluate((node) => getSelection().selectAllChildren(node));
      await cell.click({ button: 'right', position: box });
    }) },
  { group: 'Menus', name: 'palette', title: 'Command palette', run: command('view.palette') },
  { group: 'Menus', name: 'palette-filter', title: 'Command palette with a filter', run: async (page) => {
    await command('view.palette')(page);
    await page.locator('#palette-input').fill('robot');
  } },

  { group: 'Dialogs', name: 'dialog-order', title: 'New order: market', run: (page) =>
    page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'EURUSD' })) },
  { group: 'Dialogs', name: 'dialog-order-limit', title: 'New order: limit with stop loss and take profit',
    run: async (page) => {
      await page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'XAUUSD' }));
      await page.locator('dialog[open] .option-title', { hasText: 'Limit' }).click();
    } },
  { group: 'Dialogs', name: 'dialog-order-offline', title: 'New order without a connected terminal', run: steps(
    command('terminals.disconnectAll'), command('trade.newOrder')) },
  { group: 'Dialogs', name: 'dialog-attach', title: 'Attach a robot to a symbol', run: (page) =>
    page.evaluate(() => openAttachDialog({ robot: 'grid-master', terminal: 'mt5-main', symbol: 'XAUUSD' })) },
  { group: 'Dialogs', name: 'dialog-attach-groups', size: TALL,
    title: 'Attach Robot: robots, schemes and the sample robots of the demo in groups, names in alphabetical order',
    run: steps((page) => page.evaluate(() => openAttachDialog({ robot: 'standard:minimax', terminal: 'mt5-main',
      symbol: 'EURUSD' })), robotGroups(['Robots', 'Standard Schemes', 'Test Schemes', 'Demo: sample robots'])) },
  { group: 'Dialogs', name: 'dialog-attach-no-demo', size: TALL,
    title: 'Attach Robot with the demo off: only the robots of the server, in their groups',
    storage: NO_DEMO, mock: EMULATOR, run: steps(emulated, (page) => page.evaluate(() =>
      openAttachDialog({ robot: 'standard:minimax' })), robotGroups(['Robots', 'Standard Schemes', 'Test Schemes'])) },
  { group: 'Dialogs', name: 'dialog-robot-inputs', size: TALL,
    title: 'Inputs of a robot that works already: every number is tuned in the window, the replay starts again',
    mock: PAIR, run: steps(emulated, call('openInputsDialog', 'bot-5002')) },
  { group: 'Dialogs', name: 'dialog-robot-inputs-wavelets', size: TALL,
    title: 'Inputs of Minimax with wavelets: the section of the spectrum shows the length of a wavelet',
    mock: PAIR, run: steps(emulated, call('openInputsDialog', 'bot-5002'), choose('Transform', '1')) },
  { group: 'Dialogs', name: 'dialog-robot-inputs-plain', size: TALL,
    title: 'Inputs of Minimax without smoothing: the numbers of the filter are gone',
    mock: PAIR, run: steps(emulated, call('openInputsDialog', 'bot-5002'), choose('Filter', '3')) },
  { group: 'Dialogs', name: 'dialog-robot-inputs-protection', size: TALL,
    title: 'Inputs of Minimax, section Protection: the stop loss, the take profit and the entry after a stop',
    mock: PAIR, run: steps(emulated, call('openInputsDialog', 'bot-5002'), (page) => page.locator(
      'dialog[open] .field', { hasText: 'After a stop' }).first().scrollIntoViewIfNeeded()) },
  { group: 'Dialogs', name: 'dialog-robot-inputs-light', title: 'Inputs of a working robot, light theme', size: TALL,
    theme: 'themeModernLight', mock: PAIR, run: steps(emulated, call('openInputsDialog', 'bot-5002')) },
  { group: 'Dialogs', name: 'dialog-run', title: 'New test run', run: (page) =>
    page.evaluate(() => openRunDialog({ robot: 'ma-cross', provider: 'dukascopy', symbol: 'EURUSD' })) },
  { group: 'Dialogs', name: 'dialog-terminal', title: 'Add a terminal', run: command('terminals.add') },
  { group: 'Dialogs', name: 'dialog-terminal-emulator', title: 'Add a terminal: emulator on test data', size: TALL,
    run: async (page) => {
      await command('terminals.add')(page);
      await page.locator('dialog[open] .option-title', { hasText: 'Terminal emulator' }).click();
      await page.locator('dialog[open] input[required]').fill('Emulator');
      await page.locator('dialog[open] .source-row input').nth(0).check();
      await page.locator('dialog[open] .source-row input').nth(2).check();
      await page.locator('dialog[open] .source-chip', { hasText: 'BTCUSDT M1' }).click();
    } },
  { group: 'Dialogs', name: 'dialog-terminal-no-demo', title: 'Add a terminal without the demo: only an emulator',
    size: TALL, storage: NO_DEMO, run: command('terminals.add') },
  { group: 'Dialogs', name: 'dialog-terminal-emulator-edit', title: 'Edit a terminal emulator', mock: EMULATOR,
    size: [TALL[0], TALL[1] + 40], run: steps(emulated, call('openTerminalDialog', 'emu-1')) },
  { group: 'Dialogs', name: 'dialog-terminal-demo-edit', title: 'Edit a demo terminal: only its account',
    mock: DEMO_SERVER, run: steps(served, call('openTerminalDialog', 'mt5-main')) },
  { group: 'Dialogs', name: 'dialog-terminal-mt5', title: 'Add a MetaTrader 5 terminal by its UDP connector',
    size: TALL, storage: NO_DEMO, run: async (page) => {
      await command('terminals.add')(page);
      await page.locator('dialog[open] .option-title', { hasText: 'UDP connector' }).click();
      await page.locator('dialog[open] input[required]').fill('Office PC');
    } },
  { group: 'Dialogs', name: 'dialog-terminal-mt5-edit', title: 'Edit a MetaTrader 5 terminal added by hand',
    size: TALL, storage: NO_DEMO, mock: METATRADER, run: steps(connected, call('openTerminalDialog', 'mt5-2')) },
  { group: 'Dialogs', name: 'dialog-terminal-mt5-imported', title: 'Edit a MetaTrader 5 terminal of this computer',
    size: TALL, storage: NO_DEMO, mock: METATRADER, run: steps(connected, call('openTerminalDialog', 'mt5-1')) },
  { group: 'Dialogs', name: 'dialog-attach-demo', title: 'Attach a robot of the server to a demo terminal',
    mock: DEMO_SERVER, run: steps(served, (page) => page.evaluate(() =>
      openAttachDialog({ robot: 'minimax', terminal: 'mt5-hedge', symbol: 'XAUUSD' }))) },
  { group: 'Dialogs', name: 'dialog-order-emulator', title: 'New order on a terminal emulator', mock: EMULATOR,
    run: steps(emulated, (page) => page.evaluate(() => openOrderDialog({ terminal: 'emu-1', symbol: 'XAUUSD' }))) },
  { group: 'Dialogs', name: 'dialog-terminal-edit', title: 'Edit a terminal', run: (page) =>
    page.evaluate(() => openTerminalDialog('binance-futures')) },
  { group: 'Dialogs', name: 'dialog-provider-add', title: 'Add a provider to the catalog', run: (page) =>
    page.evaluate(() => openProviderEditor()) },
  { group: 'Dialogs', name: 'dialog-provider-copy', title: 'Add a provider: a copy of an existing one',
    run: (page) => page.evaluate(() => openProviderEditor('', { copy: 'dukascopy' })) },
  { group: 'Dialogs', name: 'dialog-provider-taken', title: 'Add a provider: the identifier is taken',
    run: async (page) => {
      await page.evaluate(() => openProviderEditor('', { copy: 'dukascopy' }));
      await page.locator('dialog[open] input[pattern]').fill('binance');
      await page.locator('dialog[open] button.primary').click();
    } },
  { group: 'Dialogs', name: 'dialog-close-all', title: 'Confirmation: close all positions',
    run: command('trade.closeAll') },
  { group: 'Dialogs', name: 'dialog-provider', title: 'New data provider', run: command('file.newProvider') },
  { group: 'Dialogs', name: 'dialog-remove-symbol', title: 'Delete a symbol of the test data: all files',
    run: steps(side('data'), (page) => page.evaluate((params) => {
      requestSymbolInfo(params);
    }, EURUSD), (page) => page.waitForFunction((params) => !!state.infos.get(symbolKey(params)), EURUSD),
    call('openRemoveDialog', EURUSD)) },
  { group: 'Dialogs', name: 'dialog-remove-symbol-keep', title: 'Delete a symbol: only from the list',
    run: steps(side('data'), call('openRemoveDialog', EURUSD), (page) =>
      page.locator('dialog[open] .option-title', { hasText: 'Remove from the List Only' }).click()) },
  { group: 'Dialogs', name: 'dialog-remove-provider', title: 'Delete a provider of the test data',
    run: steps(side('data'), call('openRemoveDialog', { kind: 'test', provider: 'dukascopy' })) },
  { group: 'Dialogs', name: 'dialog-remove-error', title: 'Delete a symbol: the server refused',
    mock: { 'DELETE /api/test/providers/dukascopy/symbols/EURUSD$':
      { status: 409, json: { error: 'catalog.RemoveSymbol failed to remove \'eurusd\': import is already running' } } },
    run: steps(side('data'), call('openRemoveDialog', EURUSD), (page) =>
      page.locator('dialog[open] button.danger').click(), (page) =>
      page.locator('dialog[open] p.error:not(:empty)').waitFor()) },
  { group: 'Workbench', name: 'main-symbol-removed', title: 'A symbol was removed: its chart is closed, the message tells where the files are',
    run: steps(chart(EURUSD), side('data'), call('openRemoveDialog', EURUSD), (page) =>
      page.locator('dialog[open] .option-title', { hasText: 'Remove from the List Only' }).click(), (page) =>
      page.locator('dialog[open] button.danger').click(), (page) =>
      page.waitForFunction(() => !document.querySelector('dialog[open]'))) },
  { group: 'Dialogs', name: 'dialog-provider-error', title: 'New data provider: server error',
    mock: { 'POST /api/test/providers$': { status: 409, json: { error: 'provider "dukascopy" already exists' } } },
    run: async (page) => {
      await command('file.newProvider')(page);
      await page.locator('dialog[open] input[placeholder="My Broker"]').fill('My Broker');
      await page.locator('dialog[open] button.primary').click();
      await page.locator('dialog[open] p.error:not(:empty)').waitFor();
    } },
  { group: 'Dialogs', name: 'dialog-disk-folder', title: 'Import test data: a folder', run: disk('Folder',
    '/home/user/quotes') },
  { group: 'Dialogs', name: 'dialog-disk-file', title: 'Import test data: one file', run: disk('File',
    '/home/user/quotes/EURUSD_ticks_2024.csv') },
  { group: 'Dialogs', name: 'dialog-disk-archive', title: 'Import test data: an archive', run: disk('Archive',
    '/home/user/quotes/histdata_2002_2024.zip') },
  { group: 'Dialogs', name: 'dialog-disk-provider', title: 'Import test data: a provider chosen by hand',
    run: disk('Folder', '/home/user/quotes', 'dukascopy') },
  { group: 'Dialogs', name: 'dialog-disk-catalog', title: 'Import test data: a provider from the catalog',
    run: steps(disk('Folder', '/home/user/quotes', 'dukascopy'), (page) =>
      page.locator('#disk-provider').selectOption('kibot')) },
  { group: 'Dialogs', name: 'dialog-disk-provider-new', title: 'Import test data: the form of a new provider',
    run: steps(disk('Folder', '/home/user/quotes'), (page) => page.locator('#disk-provider-new').click()) },
  { group: 'Dialogs', name: 'dialog-disk-database-levels', title: 'Import test data: New Database tab, the levels ' +
    'of S2', run: steps(disk('Folder', '/home/user/quotes'), (page) => page.locator('#disk-dialog .database-tabs ' +
      'button', { hasText: 'New Database' }).click(), (page) => page.locator('#disk-dialog .database-form select')
      .nth(2).selectOption('s2'), checkLevels('s2', LEVELS.s2, ['Fastest', 'Better', 'Best'], '#disk-dialog'),
    (page) => page.locator('#disk-dialog .compression-level').scrollIntoViewIfNeeded()) },
  { group: 'Dialogs', name: 'dialog-disk-plan', title: 'Import test data: preview, providers by file format',
    run: steps(disk('Folder', '/home/user/quotes'), scanDisk) },
  { group: 'Dialogs', name: 'dialog-disk-plan-provider', title: 'Import test data: preview for one provider',
    mock: { 'POST /api/import/scan$': mock.planFor('dukascopy') },
    run: steps(disk('Folder', '/home/user/quotes', 'dukascopy'), scanDisk) },
  { group: 'Dialogs', name: 'dialog-disk-plan-separate', title: 'Import test data: preview without merging',
    run: steps(disk('Folder', '/home/user/quotes'), (page) => page.locator('#disk-separate').check(), scanDisk) },
  { group: 'Dialogs', name: 'dialog-disk-databases', title: 'Import test data: preview of MetaBox databases',
    mock: { 'POST /api/import/scan$': mock.DATABASE_PLAN },
    run: steps(disk('Folder', '/media/backup/metabox/data'), scanDisk) },
  { group: 'Dialogs', name: 'dialog-disk-series-file', title: 'Import test data: series.toml of one database',
    run: disk('File', '/media/backup/metabox/data/test/histdata/eurusd/series.toml') },
  { group: 'Dialogs', name: 'dialog-disk-databases-done', title: 'Import test data: MetaBox databases imported',
    mock: { 'POST /api/import/scan$': mock.DATABASE_PLAN, 'GET /api/import/jobs/1$': mock.databaseJob() },
    run: steps(disk('Folder', '/media/backup/metabox/data'), scanDisk, async (page) => {
      await page.locator('#disk-run').click();
      await page.waitForFunction(() => /^done/i.test(document.getElementById('disk-state').textContent));
    }) },
  { group: 'Dialogs', name: 'dialog-disk-progress', title: 'Import test data: running', run: steps(disk('Folder',
    '/home/user/quotes'), async (page) => {
    await page.locator('#disk-scan').click();
    await page.locator('#disk-run').click();
    await page.locator('#disk-status:not(:empty)').waitFor();
  }) },
  { group: 'Dialogs', name: 'dialog-disk-done', title: 'Import test data: finished with errors',
    mock: { 'GET /api/import/jobs/1$': mock.jobStatus('done') }, run: steps(disk('Folder', '/home/user/quotes'),
      async (page) => {
        await page.locator('#disk-scan').click();
        await page.locator('#disk-run').click();
        await page.waitForFunction(() => /^done/i.test(document.getElementById('disk-state').textContent));
      }) },
  { group: 'Dialogs', name: 'dialog-web', title: 'Import from web: symbols of the site', run: webImport() },
  { group: 'Dialogs', name: 'dialog-web-filter', title: 'Import from web: filter, keep the archives',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-filter').fill('usd');
      await page.locator('#web-keep').check();
      await page.locator('#web-data').selectOption('candles');
      await page.locator('#web-symbols tbody tr').first().waitFor();
    }) },
  { group: 'Dialogs', name: 'dialog-web-dukascopy', title: 'Import from web: the second site, Dukascopy',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-source').selectOption('dukascopy');
      await page.locator('#web-symbols tbody tr').first().waitFor();
    }) },
  { group: 'Dialogs', name: 'dialog-web-serial', title: 'Import from web: one archive at a time',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-parallel').uncheck();
      await page.waitForFunction(() => document.getElementById('web-threads').disabled);
    }) },
  { group: 'Dialogs', name: 'dialog-web-retries', title: 'Import from web: no retries, stop on a download error',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-retries').fill('0');
      await page.locator('#web-retries').blur();
      await page.locator('#web-stop').check();
      await page.waitForFunction(() => /not downloaded again; then the import stops/.test(
        document.getElementById('web-threads-hint').textContent));
    }) },
  { group: 'Dialogs', name: 'dialog-web-threads', title: 'Import from web: too many threads are cut to 16',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-threads').fill('40');
      await page.locator('#web-threads').blur();
      await page.waitForFunction(() => document.getElementById('web-threads').value === '16');
    }) },
  { group: 'Dialogs', name: 'dialog-web-parts', title: 'Import from web: threads share the files of one archive',
    run: steps(webImport(), async (page) => {
      await page.locator('#web-source').selectOption('dukascopy');
      await page.waitForFunction(() => /many files/.test(document.getElementById('web-threads-hint').textContent));
    }) },
  { group: 'Dialogs', name: 'dialog-web-empty', title: 'Import from web: the site does not answer',
    mock: { 'GET /api/import/web/histdata/symbols': { status: 500, json: { error: 'catalog.DownloadSymbols failed: ' +
      'download.Symbols failed to read the list of symbols: unexpected status \'503 Service Unavailable\'' } } },
    run: command('file.importWeb') },
  { group: 'Dialogs', name: 'dialog-web-listing', title: 'Import from web: reading the list of archives',
    mock: { 'POST /api/import/web/histdata$': { status: 202, json: mock.webStatus('running', 'listing') },
      'GET /api/import/jobs/1$': mock.webStatus('running', 'listing') }, run: startWeb(/^running/i) },
  { group: 'Dialogs', name: 'dialog-web-progress', title: 'Import from web: downloading an archive',
    mock: { 'GET /api/import/jobs/1$': mock.webStatus('running', 'downloading') }, run: startWeb(/^running/i) },
  { group: 'Dialogs', name: 'dialog-web-importing', title: 'Import from web: importing an archive',
    mock: { 'POST /api/import/web/histdata$': { status: 202, json: mock.webStatus('running', 'importing') },
      'GET /api/import/jobs/1$': mock.webStatus('running', 'importing') }, run: startWeb(/^running/i) },
  { group: 'Dialogs', name: 'dialog-web-done', title: 'Import from web: finished with an error',
    mock: { 'GET /api/import/jobs/1$': mock.webStatus('done', '') }, run: startWeb(/^done/i) },
  { group: 'Dialogs', name: 'dialog-import', title: 'Upload a quotes file: empty', run: command('file.importSymbol') },
  { group: 'Dialogs', name: 'dialog-import-detected', title: 'Upload a quotes file: one format detected',
    run: chooseFile('EURUSD_ticks_2024.csv') },
  { group: 'Dialogs', name: 'dialog-import-ambiguous', title: 'Upload a quotes file: several formats fit',
    run: chooseFile('GBPUSD_M1_2024.csv') },
  { group: 'Dialogs', name: 'dialog-import-unknown', title: 'Upload a quotes file: unknown format',
    run: chooseFile('unknown.csv') },
  { group: 'Dialogs', name: 'dialog-import-provider', title: 'Upload a quotes file: a provider chosen by hand',
    run: steps(chooseFile('EURUSD_ticks_2024.csv'), async (page) => {
      await page.locator('#import-provider-auto').uncheck();
      await page.locator('#import-provider').selectOption('histdata');
      await page.locator('#import-separate').check();
    }) },
  { group: 'Dialogs', name: 'dialog-about', title: 'About metabox: libraries', run: command('help.about') },
  { group: 'Dialogs', name: 'dialog-about-art', title: 'About metabox: fonts, icons and themes, light theme',
    theme: 'themeModernLight', run: steps(command('help.about'), (page) =>
      page.locator('#about-dialog .dialog-tab', { hasText: 'Fonts' }).click()) },
  { group: 'Dialogs', name: 'dialog-about-legal', title: 'About metabox: license and trademarks',
    run: steps(command('help.about'), (page) =>
      page.locator('#about-dialog .dialog-tab', { hasText: 'Legal' }).click()) },
  { group: 'Dialogs', name: 'dialog-about-narrow', title: 'About metabox in a narrow window', size: [900, 700],
    run: command('help.about') },
  { group: 'Dialogs', name: 'dialog-about-window', title: 'About metabox: a long license name wraps in its column',
    run: steps(command('help.about'), (page) =>
      page.locator('#about-dialog .about-row', { hasText: 'WebView2' }).scrollIntoViewIfNeeded()) },
  { group: 'Dialogs', name: 'dialog-about-slim', title: 'About metabox in a slim window: the description has its own line',
    size: [620, 700], run: steps(command('help.about'), (page) =>
      page.locator('#about-dialog .about-row', { hasText: 'WebView2' }).scrollIntoViewIfNeeded()) },
  { group: 'Dialogs', name: 'dialog-formats', title: 'Supported import formats', run: command('help.formats') },
  { group: 'Dialogs', name: 'dialog-formats-tabs', title: 'Import formats: example of a tab separated file',
    run: steps(command('help.formats'), (page) =>
      page.locator('#formats-list .side-nav-item', { hasText: 'MetaTrader 5 exported ticks' }).click()) },
  { group: 'Dialogs', name: 'dialog-formats-binary', title: 'Import formats: MetaTrader 5 tick file decoded from binary',
    run: steps(command('help.formats'), (page) =>
      page.locator('#formats-list .side-nav-item', { hasText: 'MetaTrader 5 tick file' }).click()) },
  { group: 'Dialogs', name: 'dialog-formats-wide', title: 'Import formats: example with long lines, light theme',
    theme: 'themeModernLight', run: steps(command('help.formats'), (page) =>
      page.locator('#formats-list .side-nav-item', { hasText: 'Binance klines' }).click()) },
  { group: 'Dialogs', name: 'dialog-dictionary', title: 'Symbol dictionary: currencies',
    run: command('tools.dictionary') },
  { group: 'Dialogs', name: 'dialog-dictionary-crypto', title: 'Symbol dictionary: downloadable list',
    run: async (page) => {
      await command('tools.dictionary')(page);
      await page.locator('#dictionary-tabs .side-nav-item', { hasText: 'Crypto' }).click();
    } },
  { group: 'Dialogs', name: 'dialog-dictionary-rules', title: 'Symbol dictionary: rules', run: async (page) => {
    await command('tools.dictionary')(page);
    await page.locator('#dictionary-tabs .side-nav-item', { hasText: 'Rules' }).click();
  } },
  { group: 'Dialogs', name: 'dialog-dictionary-check', title: 'Symbol dictionary: path check', run: async (page) => {
    await command('tools.dictionary')(page);
    await page.locator('#dictionary-check').fill('audjpy/DAT_ASCII_EURUSD_T_200208.csv');
    await page.locator('.dictionary-candidate').first().waitFor();
  } },
  { group: 'Dialogs', name: 'dialog-moved', title: 'A dialog dragged by its title bar', run: steps((page) =>
    page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'GBPUSD' })),
  drag('dialog[open] > form > h2', -330, -90)) },
  { group: 'Dialogs', name: 'dialog-resized', title: 'A dialog resized by its corner', run: steps(
    command('help.formats'), drag('dialog[open] .dialog-grip', 150, 90)) },
  { group: 'Dialogs', name: 'dialog-split', title: 'A dialog with a moved splitter', run: steps(
    command('tools.dictionary'), drag('dialog[open] .split-handle', 110, 0)) },
  { group: 'Dialogs', name: 'dialog-message-error', title: 'Server message: error with details',
    messages: [mock.MESSAGES.error] },
  { group: 'Dialogs', name: 'dialog-message-info', title: 'Server message: information',
    messages: [mock.MESSAGES.info, mock.MESSAGES.console] },

  { group: 'Settings', name: 'settings-appearance', title: 'Settings: appearance', run: settings('appearance') },
  { group: 'Settings', name: 'settings-appearance-system', title: 'Settings: appearance, System Default, dark system',
    theme: 'system', run: settings('appearance') },
  { group: 'Settings', name: 'settings-appearance-system-light',
    title: 'Settings: appearance, System Default, light system', theme: 'system', scheme: 'light',
    run: settings('appearance') },
  { group: 'Settings', name: 'settings-appearance-arc', title: 'Settings: appearance, VS Code theme Arc+',
    theme: 'vscode:bundled/arcplus', run: settings('appearance') },
  { group: 'Settings', name: 'settings-appearance-arc-light', title: 'Settings: appearance, VS Code theme Arc+ (Light)',
    theme: 'vscode:bundled/arcplus-light', run: settings('appearance') },
  { group: 'Settings', name: 'settings-appearance-added', title: 'Settings: a theme file is added, another one is broken',
    run: steps(settings('appearance'), (page) => page.setInputFiles('.theme-zone input[type=file]', [
      { name: 'night-owl.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(USER_THEME)) },
      { name: 'notes.json', mimeType: 'application/json', buffer: Buffer.from('{ "name": "Notes" }') }])) },
  { group: 'Settings', name: 'settings-appearance-removed', title: 'Settings: an added theme is removed, undo is offered',
    storage: { 'metabox.themes.user': JSON.stringify([{ id: 'night-owl', name: 'Night Owl', type: 'dark',
      file: 'night-owl.json', colors: USER_THEME.colors }]) },
    run: steps(settings('appearance'), async (page) => {
      await page.locator('.theme-card', { hasText: 'Night Owl' }).hover();
      await page.locator('.theme-card', { hasText: 'Night Owl' }).locator('.icon-button').click();
    }) },
  { group: 'Settings', name: 'settings-interface', title: 'Settings: interface, the three switches of the wave and ' +
    'the one of dialog values are on',
    run: steps(settings('interface'), keysExpect(() => [...document.querySelectorAll(
      'dialog.settings-dialog[open] button.switch[data-option]')].map((control) =>
      `${control.dataset.option} ${control.getAttribute('aria-checked')}`).join() ===
      'waveActivation true,waveNavigation true,waveStill true,dialogMemory true', 'four switches, all on')) },
  { group: 'Settings', name: 'settings-interface-play', title: 'Settings: interface, the button of a row plays its ' +
    'wave in the small window', run: steps(settings('interface'), waveHold,
    click('.settings-row:has([data-option="waveNavigation"]) .icon-button'),
    waveOver('theme-window-side', 'right')) },
  { group: 'Settings', name: 'settings-interface-switch', title: 'Settings: interface, a switch is stored at once: ' +
    'off shows nothing, on again plays its wave, light theme', theme: 'themeModernLight',
  run: steps(settings('interface'), waveHold, click('[data-option="waveActivation"]'), waveNone('a switch off'),
    keysExpect(() => localStorage.getItem('metabox.interface.options') ===
      '{"waveActivation":false,"waveNavigation":true,"waveStill":true,"fieldHistory":5,"dialogMemory":true}' &&
      !interfaceOptions.waveActivation,
    'the switch must be stored'),
    click('[data-option="waveActivation"]'), waveOver('theme-window-panel', 'top'),
    keysExpect(() => interfaceOptions.waveActivation, 'the switch must be on again')) },
  { group: 'Settings', name: 'settings-charts', title: 'Settings: charts', run: settings('charts') },
  { group: 'Settings', name: 'settings-charts-drag', title: 'Settings: Drag Multiplier 3x, the preview is dragged ' +
    'three times farther than the mouse', storage: { 'metabox.chart.options': '{"dragMultiplier":3}' },
  run: steps(settings('charts'), dragBy(60, true)) },
  { group: 'Settings', name: 'settings-charts-prices', title: 'Settings: prices of a tick chart and colors',
    storage: { 'metabox.chart.options': '{"askColor":"#b388ff"}' },
    run: steps(settings('charts'), (page) => page.locator('.settings-row', { hasText: 'Falling Candle' })
      .scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-charts-animation', title: 'Settings: speeds of the chart and the quote highlight',
    run: steps(settings('charts'), (page) => page.locator('.settings-row', { hasText: 'Quote Highlight' })
      .scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-charts-animation-custom', title: 'Settings: custom times of the animation',
    storage: { 'metabox.chart.options': '{"animationSpeed":"custom","animationMove":120,"flashSpeed":"custom"}' },
    run: steps(settings('charts'), (page) => page.locator('.settings-row', { hasText: 'Stays Lit' })
      .scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-providers', title: 'Settings: provider catalog', run: settings('providers') },
  { group: 'Settings', name: 'settings-providers-live', title: 'Settings: providers with live trading', run: steps(
    settings('providers'), (page) => page.locator('.provider-toolbar .segment', { hasText: 'Live trading' }).click()) },
  { group: 'Settings', name: 'settings-providers-filter', title: 'Settings: providers found by a market', run: steps(
    settings('providers'), (page) => page.locator('.provider-toolbar input').fill('futures')) },
  { group: 'Settings', name: 'settings-terminals', title: 'Settings: terminals', run: settings('terminals') },
  { group: 'Settings', name: 'settings-terminals-mt5', title: 'Settings: MetaTrader 5 terminals and Import',
    storage: NO_DEMO, mock: METATRADER, run: steps(connected, settings('terminals'), (page) =>
      page.locator('.provider-toolbar button', { hasText: 'Import from System' }).click(), (page) =>
      page.locator('.settings-status', { hasText: 'Found 2 terminals' }).waitFor()) },
  { group: 'Settings', name: 'settings-terminals-mt5-monitor', title: 'Settings: MetaTrader 5 terminals: ' +
    'process and ping', storage: NO_DEMO, mock: METATRADER_MONITOR, run: steps((page) =>
      page.waitForFunction(() => desk.model.terminals.filter((item) => item.kind === 'mt5').length === 4),
    settings('terminals')) },
  { group: 'Settings', name: 'settings-terminals-mt5-monitor-end', title: 'Settings: MetaTrader 5 terminals: ' +
    'refused events, silent ping, busy connector', storage: NO_DEMO, mock: METATRADER_MONITOR, run: steps((page) =>
      page.waitForFunction(() => desk.model.terminals.filter((item) => item.kind === 'mt5').length === 4),
    settings('terminals'), (page) => page.locator('.provider-card[data-terminal="mt5-4"]').scrollIntoViewIfNeeded())
  },
  { group: 'Settings', name: 'settings-metatrader', title: 'Settings: MetaTrader ports, search paths, connector',
    size: TALL, run: steps(settings('metatrader'), (page) => page.locator('.settings-paths').waitFor()) },
  { group: 'Settings', name: 'settings-metatrader-connector', title: 'Settings: MetaTrader connector and screen',
    run: steps(settings('metatrader'), (page) => page.locator('.settings-row', { hasText: 'MetaEditor Screen' })
      .scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database', title: 'Settings: database', run: settings('database') },
  { group: 'Settings', name: 'settings-database-filters', title: 'Settings: database filters, a card for each type',
    size: TALL, run: steps(settings('database'), (page) => page.locator('.database-filters').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-filter-key', title: 'Settings: ticks with filter 2, candles without one',
    size: TALL, run: steps(settings('database'), (page) => page.locator('.database-filters .settings-row',
      { hasText: 'Ticks' }).locator('select').selectOption('2'), (page) => page.locator('.database-filters .settings-row',
      { hasText: 'Candles' }).locator('select').selectOption('0'),
    (page) => page.locator('.database-filters').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-filter-off', title: 'Settings: compression off, filters wait',
    size: TALL, run: steps(settings('database'), (page) => page.locator('.database-form select').nth(2)
      .selectOption('none'), (page) => page.locator('.database-filters').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-levels-s2', title: 'Settings: S2 shows its own three levels',
    run: steps(settings('database'), (page) => page.locator('.database-form select').nth(2).selectOption('s2'),
      (page) => page.locator('.compression-level select').selectOption('best'), checkLevels('s2', 'best',
        ['Fastest', 'Better', 'Best']), (page) => page.locator('.compression-level').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-levels-zstd', title: 'Settings: Zstandard shows four levels and ' +
    'keeps its level while S2 is tried', run: steps(settings('database'), (page) =>
      page.locator('.compression-level select').selectOption('better'), (page) =>
      page.locator('.database-form select').nth(2).selectOption('s2'), checkLevels('s2', LEVELS.s2), (page) =>
      page.locator('.database-form select').nth(2).selectOption('none'), checkLevels('none', ''), (page) =>
      page.locator('.database-form select').nth(2).selectOption('zstd'), checkLevels('zstd', 'better',
      ['Fastest (≈ level 1)', 'Default (≈ level 3)', 'Better (≈ level 7)', 'Best (≈ level 11)']), (page) =>
      page.locator('.compression-level').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-levels-misa77ec', title: 'Settings: misa77ec starts at its default ' +
    'level, misa77 shows four levels', run: steps(settings('database'), (page) =>
      page.locator('.database-form select').nth(2).selectOption('misa77'), checkLevels('misa77', LEVELS.misa77,
      ['Fastest (level 1)', 'Default (level 3)', 'Better (level 5)', 'Best (level 6)']), (page) =>
      page.locator('.database-form select').nth(2).selectOption('misa77ec'), checkLevels('misa77ec', LEVELS.misa77ec,
      ['Fastest (level 11)', 'Better (level 12)', 'Best (level 13)']), (page) =>
      page.locator('.compression-level').scrollIntoViewIfNeeded()) },
  { group: 'Settings', name: 'settings-database-running', title: 'Settings: benchmark is running',
    mock: { 'GET /api/database/benchmark$': mock.benchmarkStatus('running') }, run: async (page) => {
      await settings('database')(page);
      await page.locator('.benchmark-panel').scrollIntoViewIfNeeded();
      await page.evaluate(() => document.querySelector('.settings-page').scrollTo(0, 1e6));
    } },
  { group: 'Settings', name: 'settings-database-done', title: 'Settings: benchmark result',
    mock: { 'GET /api/database/benchmark$': mock.benchmarkStatus('done') }, run: async (page) => {
      await settings('database')(page);
      await page.locator('.benchmark-panel').waitFor();
      await page.evaluate(() => document.querySelector('.settings-page').scrollTo(0, 1e6));
    } },
  { group: 'Settings', name: 'settings-keyboard', title: 'Settings: keyboard', run: settings('keyboard') },

  { group: 'Keys', name: 'keys-search', title: 'Keyboard: commands found by a word of the name',
    run: steps(settings('keyboard'), keysSearch('panel')) },
  { group: 'Keys', name: 'keys-search-keys', title: 'Keyboard: commands found by keys typed as text',
    run: steps(settings('keyboard'), keysSearch('alt+5'), keysExpect(() => document.querySelectorAll('.keys-row')
      .length === 1, 'alt+5 must find Show Terminals only')) },
  { group: 'Keys', name: 'keys-record', title: 'Keyboard: Record Keys, Ctrl+B pressed into the search',
    run: steps(settings('keyboard'), (page) => page.locator('.keys-record').click(), press('Control+b'),
      keysExpect(() => document.querySelector('.keys-toolbar input').value === '"Ctrl+B"' &&
        document.querySelectorAll('.keys-row').length === 1, 'Ctrl+B must be recorded and find one row')) },
  { group: 'Keys', name: 'keys-define', title: 'Keyboard: new keys of Toggle Panel are taken by Next Theme',
    run: steps(settings('keyboard'), keysEdit('Toggle Panel'), press('Control+Alt+k')) },
  { group: 'Keys', name: 'keys-define-free', title: 'Keyboard: free keys for a command without keys',
    run: steps(settings('keyboard'), keysSearch('close all positions'), keysEdit('Close All Positions'),
      press('Control+Shift+x')) },
  { group: 'Keys', name: 'keys-define-chord', title: 'Keyboard: a chord of two combinations',
    run: steps(settings('keyboard'), keysSearch('reset layout'), keysEdit('Reset Layout'), press('Control+k',
      'Control+l')) },
  { group: 'Keys', name: 'keys-define-reserved', title: 'Keyboard: keys that a web browser keeps for itself',
    run: steps(settings('keyboard'), keysSearch('close panel'), keysEdit('Close Panel'), press('Control+w')) },
  { group: 'Keys', name: 'keys-define-saved', title: 'Keyboard: Ctrl+Alt+P saved for Command Palette, F1 replaced',
    run: steps(settings('keyboard'), keysSearch('"F1"'), keysEdit('Command Palette'), press('Control+Alt+p',
      'Enter'), keysSearch('palette'), keysExpect(() => JSON.parse(localStorage.getItem('metabox.keybindings'))
      .length === 2 && keybindings.keysOf('view.palette').join() === 'Ctrl+Shift+P,Ctrl+Alt+P',
    'the new keys must be stored and replace F1')) },
  { group: 'Keys', name: 'keys-define-cancel', title: 'Keyboard: Escape cancels the keys and keeps the dialog',
    run: steps(settings('keyboard'), keysEdit('Toggle Panel'), press('Control+Alt+k', 'Escape'),
      keysExpect(() => !!document.querySelector('dialog.settings-dialog[open]') &&
        !document.querySelector('.keys-capture') && !localStorage.getItem('metabox.keybindings'),
      'Escape must close the field only')) },
  { group: 'Keys', name: 'keys-rules', title: 'Keyboard: keys are read in any spelling, the rules of the user stay short',
    run: steps(settings('keyboard'), keysExpect(() => {
      const spelled = [['control+shift+alt+k', 'Ctrl+Shift+Alt+K'], ['ctrl+k  CTRL+s', 'Ctrl+K Ctrl+S'],
        ['esc', 'Escape'], ['super+a', 'Meta+A'], ['Ctrl+', ''], ['Ctrl+Foo', ''], ['a b c', '']];
      if (spelled.some(([text, key]) => keybindings.normalize(text) !== key)) {
        return false;
      }
      const rules = () => JSON.stringify(keybindings.user());
      const panel = () => keybindings.rules().find((entry) => entry.command === 'view.panel');
      keybindings.change(panel(), 'Ctrl+Alt+J');
      if (rules() !== JSON.stringify([{ key: 'Ctrl+J', command: '-view.panel' },
        { key: 'Ctrl+Alt+J', command: 'view.panel' }])) {
        return false;
      }
      keybindings.change(panel(), 'Ctrl+J');
      if (rules() !== '[]') {
        return false;
      }
      keybindings.add('view.panel', 'Ctrl+Alt+J');
      keybindings.remove(keybindings.rules().find((entry) => entry.command === 'view.panel' && entry.key === 'Ctrl+J'));
      if (keybindings.keysOf('view.panel').join() !== 'Ctrl+Alt+J' || keybindings.label('view.panel') !== 'Ctrl+Alt+J') {
        return false;
      }
      keybindings.reset('view.panel');
      return rules() === '[]' && keybindings.label('view.panel') === 'Ctrl+J' &&
        !localStorage.getItem('metabox.keybindings');
    }, 'keys must be read in any spelling and the rules must stay short')) },
  { group: 'Keys', name: 'keys-changed', title: 'Keyboard: rules of the user, a removed key and the same keys twice',
    storage: KEYS_CHANGED, run: steps(settings('keyboard'), keysFilter('Changed')) },
  { group: 'Keys', name: 'keys-conflicts', title: 'Keyboard: commands that share their keys',
    storage: KEYS_CHANGED, run: steps(settings('keyboard'), keysFilter('Conflicts')) },
  { group: 'Keys', name: 'keys-reset', title: 'Keyboard: Reset All gives the defaults back, undo is offered',
    storage: KEYS_CHANGED, run: steps(settings('keyboard'), (page) => page.locator('.keys-toolbar .settings-button',
      { hasText: 'Reset All' }).click(), keysExpect(() => !localStorage.getItem('metabox.keybindings'),
      'Reset All must clear the rules')) },
  { group: 'Keys', name: 'keys-remove', title: 'Keyboard: Delete takes the keys of the selected row away',
    run: steps(settings('keyboard'), keysSearch('toggle side bar'), (page) => page.locator('.keys-row').first()
      .click(), press('Delete'), keysExpect(() => keybindings.keysOf('view.sidebar').length === 0,
      'Delete must remove Ctrl+B')) },
  { group: 'Keys', name: 'keys-light', title: 'Keyboard: light theme, keys being changed', theme: 'themeModernLight',
    storage: KEYS_CHANGED, run: steps(settings('keyboard'), keysEdit('Toggle Panel'), press('Control+Alt+k')) },
  { group: 'Keys', name: 'keys-small', title: 'Keyboard: a small window', size: [1000, 640],
    run: steps(settings('keyboard'), keysEdit('Command Palette'), press('Control+Alt+p')) },
  { group: 'Keys', name: 'keys-applied', title: 'Keys of the user at work: Ctrl+Alt+P opens the palette, F9 is free',
    storage: KEYS_CHANGED, run: steps(press('F9'), keysExpect(() => !document.querySelector('dialog[open]'),
      'F9 was removed and must not open the order dialog'), press('Control+Alt+p'), keysExpect(() =>
      !document.getElementById('palette').hidden, 'Ctrl+Alt+P must open the palette')) },
  { group: 'Keys', name: 'keys-menu', title: 'Menus show the keys of the user: View with Ctrl+B for Panel',
    storage: KEYS_CHANGED, run: menu('View') },
  { group: 'Keys', name: 'keys-chord', title: 'Ctrl+K pressed: the status bar waits for the second key',
    run: steps(press('Control+k'), keysExpect(() => document.getElementById('status').textContent
      .includes('Waiting for the second key'), 'the status bar must wait for the second key')) },
  { group: 'Keys', name: 'keys-chord-done', title: 'Ctrl+K Ctrl+S opens the keyboard shortcuts',
    run: steps(press('Control+k', 'Control+s'), keysExpect(() => !!document.querySelector(
      'dialog.settings-dialog[open] .keys-table'), 'Ctrl+K Ctrl+S must open Settings → Keyboard')) },
  { group: 'Keys', name: 'keys-debug', title: 'Debug keys on a test chart: F5 start, F10 step, F11 ten ticks, F2 restart',
    mock: BENCH, run: steps(emulated, chart(EURUSD), keysSpy, press('F5', 'F10', 'F11', 'F2'), keysExpect(() =>
      window.keysCalls.join() === 'setTerminalStatus,stepTerminal:1,stepTerminal:10,restartTerminal',
    'F5, F10, F11 and F2 must drive the replay of the chart')) },
  { group: 'Keys', name: 'keys-debug-menu', title: 'Debug: the menu of the replay shows the keys (Restart Replay F2)',
    mock: BENCH, run: steps(emulated, chart(EURUSD), keysExpect(() => /\(F5\)$/.test(document.querySelector(
      '.robot-strip .strip-play').title) && document.querySelector('.robot-strip .strip-step').title
      .startsWith('Step (F10). '), 'the hints of Start and Step must show F5 and F10'), (page) => page.locator(
      '.robot-strip .icon-button[title="Replay and terminal"]').click()) },
  { group: 'Keys', name: 'keys-debug-editor', title: 'Keyboard: the commands of Debug',
    run: steps(settings('keyboard'), keysSearch('debug')) },
  { group: 'Keys', name: 'keys-scheme-delete', title: 'Scheme: Delete removes the selected block',
    run: steps(minimax, schemeBlock('fourier1'), press('Delete'), schemeCount(7, 'Delete must remove the block')) },
  { group: 'Keys', name: 'keys-scheme-undo', title: 'Scheme: Ctrl+Z brings the removed block back, Ctrl+A selects all',
    run: steps(minimax, schemeBlock('fourier1'), press('Delete', 'Control+z'), schemeCount(8,
      'Ctrl+Z must bring the block back'), press('Control+a'), keysExpect(() => SchemeView.last.selection
      .getSelectedCells().length === SchemeView.last.graph.getCells().length, 'Ctrl+A must select every cell')) },
  { group: 'Settings', name: 'settings-schemes', title: 'Settings: schemes, the look of the editor',
    run: steps(settings('schemes'), keysExpect(() => document.querySelectorAll(
      'dialog.settings-dialog[open] button.switch[data-option]').length === 6, 'six switches')) },
  { group: 'Settings', name: 'settings-schemes-shapes', title: 'Settings: schemes, Shapes by Kind switched off redraws the open scheme',
    run: steps(minimax, settings('schemes'), schemeSwitch('Shapes'), keysExpect(() =>
      JSON.parse(localStorage.getItem('metabox.scheme.options')).shapes === false &&
      SchemeView.last.graph.getNodes().every((node) => node.getSize().width === 188) &&
      SchemeView.last.graph.getEdges().length === 5, 'every block of the open scheme must turn into a card')) },
  { group: 'Settings', name: 'settings-schemes-light', title: 'Settings: schemes, light theme',
    theme: 'themeModernLight', run: steps(settings('schemes'), schemeSwitch('Types on the Links')) },
  { group: 'Settings', name: 'settings-misc', title: 'Settings: miscellaneous, the demo mode is on',
    run: settings('misc') },
  { group: 'Settings', name: 'settings-misc-off', title: 'Settings: miscellaneous, the demo mode is off',
    storage: NO_DEMO, run: settings('misc') },
  { group: 'Settings', name: 'settings-misc-log', title: 'Settings: log file and Wine debug mode',
    run: steps(settings('misc'), (page) => page.locator('.settings-row', { hasText: 'Wine Debug Mode' })
      .scrollIntoViewIfNeeded()) },

  ...THEMES.map((theme) => ({ group: 'Themes', name: `theme-${theme.replace(/^theme/, '').toLowerCase()}`,
    title: `Theme ${theme.replace(/^theme/, '')}: workbench`, theme, run: workspace })),
  ...['themeModernLight', 'themeGithubLight', 'themeDracula'].map((theme) => ({ group: 'Themes',
    name: `theme-${theme.replace(/^theme/, '').toLowerCase()}-settings`,
    title: `Theme ${theme.replace(/^theme/, '')}: settings`, theme, run: settings('providers') })),
  ...['themeModernLight', 'themeNord'].map((theme) => ({ group: 'Themes',
    name: `theme-${theme.replace(/^theme/, '').toLowerCase()}-order`,
    title: `Theme ${theme.replace(/^theme/, '')}: new order`, theme, run: (page) =>
      page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'EURUSD' })) })),
  { group: 'Themes', name: 'theme-modernlight-home', title: 'Theme ModernLight: home page', theme: 'themeModernLight' },
  { group: 'Themes', name: 'theme-modernlight-robot', title: 'Theme ModernLight: robot page', theme: 'themeModernLight',
    run: steps(side('robots'), firstRobot) },
  ...[['arcplus', 'Arc+'], ['arcplus-light', 'Arc+ (Light)']].flatMap(([id, label]) => [
    { group: 'Themes', name: `theme-${id}-desk`, title: `VS Code theme ${label}: chart and side bar`,
      theme: `vscode:bundled/${id}`, run: steps(side('data'), desk) },
    { group: 'Themes', name: `theme-${id}-home`, title: `VS Code theme ${label}: home page`,
      theme: `vscode:bundled/${id}` },
    { group: 'Themes', name: `theme-${id}-order`, title: `VS Code theme ${label}: new order`,
      theme: `vscode:bundled/${id}`, run: (page) =>
        page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'EURUSD' })) },
    { group: 'Themes', name: `theme-${id}-menu`, title: `VS Code theme ${label}: menu`,
      theme: `vscode:bundled/${id}`, run: menu('View') },
  ]),
  { group: 'Themes', name: 'theme-modernlight-data', title: 'Theme ModernLight: test data with an opened symbol',
    theme: 'themeModernLight', run: steps(side('data'), (page) =>
      page.locator('.tree-row.symbol', { hasText: 'BTCUSDT' }).last().click()) },
  { group: 'Themes', name: 'theme-modernlight-disk', title: 'Theme ModernLight: import test data',
    theme: 'themeModernLight', run: disk('Folder', '/home/user/quotes') },

  { group: 'Scheme', name: 'scheme-blocks', title: 'Blocks: the palette, a stencil of tiles with pictograms per group',
    run: steps(side('blocks'), keysExpect(() => document.querySelectorAll('.blocks-side .block-tile').length ===
      synapse.catalog.length && !document.querySelector('.blocks-side .scheme-row') &&
      [...document.querySelectorAll('.blocks-side .block-tile')].every((tile) => tile.querySelector('.block-icon') &&
        !tile.title), 'the palette must show a tile with a pictogram for every block and no schemes')) },
  { group: 'Scheme', name: 'scheme-blocks-wide',
    title: 'Blocks in a wide side bar: the filter on top, the stencils under it, both as wide as the bar',
    run: steps(side('blocks'), (page) => page.evaluate(() => sideGroup().api.setSize({ width: 560 })),
      keysExpect(() => {
        const [body, filter, list] = ['', ' .side-filter', ' .side-scroll'].map((part) =>
          document.querySelector(`.blocks-side${part}`).getBoundingClientRect());
        return body.width > 500 && filter.width === body.width && list.width === body.width &&
          list.top >= filter.bottom;
      }, 'the filter and the stencils must stand one under the other and fill the width of the side bar')) },
  { group: 'Scheme', name: 'scheme-blocks-light', title: 'Blocks: the palette, light theme', theme: 'themeModernLight',
    run: minimax },
  { group: 'Scheme', name: 'scheme-blocks-list', title: 'Blocks as a list: ports, types and what the block does',
    storage: BLOCKS_LIST, run: steps(side('blocks'), keysExpect(() => !document.querySelector('.blocks-side .block-tile') &&
      [...document.querySelectorAll('.blocks-side .block-row')].every((row) => row.querySelector('.block-about')),
    'the list must tell what every block does')) },
  { group: 'Scheme', name: 'scheme-blocks-mode', title: 'Blocks: the button of the header turns the tiles into a list',
    run: steps(side('blocks'), (page) => page.locator('button[title="Show as a List with Details"]').click(),
      keysExpect(() => localStorage.getItem('metabox.blocks.view') === 'list' &&
        !!document.querySelector('button[title="Show as Tiles"]') &&
        !document.querySelector('.blocks-side .block-tile'), 'the list must be shown and remembered')) },
  { group: 'Scheme', name: 'scheme-blocks-filter', title: 'Blocks filtered by "hist": History only',
    run: steps(side('blocks'), (page) => page.locator('.blocks-side input[type=search]').fill('hist')) },
  { group: 'Scheme', name: 'scheme-blocks-hint',
    title: 'The hint of a tile: what Fourier does, its inputs, outputs and values',
    run: steps(minimax, restTile('transform.Fourier'), hintShown('Fourier', 'Transform · transform.Fourier',
      'The spectrum of a series', 'Inputs', 'In []Point', 'Outputs', 'Out []Wave', 'Values', 'Waves 64',
      'Drag it onto the scheme')) },
  { group: 'Scheme', name: 'scheme-blocks-hint-generic',
    title: 'The hint of a generic block: Add takes its type from the links',
    run: steps(minimax, restTile('math.Add'), hintShown('Add[T, U]', 'A T', 'B U', 'optional',
      'The type comes from the links: ([]Point, Double), (Double, Double), ([]Point, []Point)')) },
  { group: 'Scheme', name: 'scheme-blocks-hint-off', title: 'Settings, Schemes: the hints are switched off',
    storage: SCHEME_NO_HINTS, run: steps(minimax, restTile('transform.Fourier'), hintHidden) },
  { group: 'Scheme', name: 'scheme-blocks-about',
    title: 'What a block does: in the hint of its tile and under its title in Configure Block',
    run: steps(minimax, async (page) => {
      const missing = await page.evaluate(() => synapse.catalog.filter((block) => !block.description ||
        !document.querySelector(`.blocks-side .block-row[data-block="${synapseBase(block)}"]`)
          .getAttribute('aria-label').endsWith(block.description)).map((block) => block.name));
      if (missing.length !== 0) {
        throw new Error(`blocks without a description in the palette: ${missing}`);
      }
    }, schemeBlock('fourier1', 'double'), async (page) => {
      const about = await page.locator('dialog[open] .scheme-conf-about').textContent();
      if (!about.startsWith('The spectrum of a series')) {
        throw new Error(`Configure Block must tell what Fourier does: ${about}`);
      }
    }) },
  { group: 'Scheme', name: 'scheme-blocks-cycles',
    title: 'Blocks of the group Cycles, the parts of Minimax, beside the standard scheme Minimax',
    run: steps(minimaxStandard, (page) => page.locator('.blocks-side input[type=search]').fill('cycles'),
      async (page) => {
        const names = await page.locator('.blocks-side .block-row').evaluateAll((rows) =>
          rows.map((row) => row.dataset.block).filter((name) => name.startsWith('cycles.')));
        if (names.join() !== 'cycles.Samples,cycles.Dip,cycles.Lowpass,cycles.Noise') {
          throw new Error(`the group Cycles must list Samples, Dip, Lowpass and Noise: ${names}`);
        }
      }) },
  { group: 'Scheme', name: 'scheme-blocks-math',
    title: 'Blocks of the group Math: Const, the blocks of two operands with three variants, Function',
    storage: BLOCKS_LIST, run: steps(side('blocks'), (page) => page.locator('.blocks-side input[type=search]')
      .fill('math.'), async (page) => {
      const rows = await page.locator('.blocks-side .block-row').evaluateAll((items) =>
        items.map((row) => [row.dataset.block, row.textContent]));
      const names = rows.map(([block]) => block.replace('math.', '')).join();
      if (names !== 'Const,Add,Sub,Mul,Div,Mod,Pow,Min,Max,Function') {
        throw new Error(`the group Math lists ${names}`);
      } else if (!rows[1][1].includes('T, U → T') || !rows[1][1].includes('3 types') ||
        !rows[1][1].includes('[]Point, Double')) {
        throw new Error(`Add must tell its ports and types: ${rows[1][1]}`);
      }
    }) },
  { group: 'Scheme', name: 'scheme-schemes',
    title: 'Schemes: the schemes of the user, the standard and the test ones, apart from the blocks',
    run: steps(side('schemes'), (page) => page.waitForSelector('.schemes-side .scheme-row'), keysExpect(() => {
      const tests = document.querySelectorAll('.schemes-side .scheme-row.test').length;
      return tests !== 0 && tests === synapse.standard.filter((item) => item.group === 'test').length &&
        document.querySelectorAll('.schemes-side .scheme-row').length === 5 + tests &&
        document.querySelectorAll('.schemes-side .side-section').length === 3 &&
        !document.querySelector('.schemes-side .block-row');
    }, 'three schemes of the user, two standard ones and the test ones')) },
  { group: 'Scheme', name: 'scheme-schemes-hint', title: 'Schemes: the hint of a standard scheme',
    run: steps(side('schemes'), async (page) => {
      const box = await schemeRow('MA Cross', 'standard')(page).boundingBox();
      await rest(page, { x: box.x + 80, y: box.y + box.height / 2 });
    }, hintShown('MA Cross', 'Standard scheme', 'read-only', 'Copy to My Schemes')) },
  { group: 'Scheme', name: 'scheme-schemes-test',
    title: 'Schemes: the group Test at the bottom holds the test schemes of docs/scheme_samples',
    run: steps(side('schemes'), (page) => page.waitForSelector('.schemes-side .scheme-row.test'),
      (page) => page.locator('.schemes-side .scheme-row.test').last().scrollIntoViewIfNeeded(), keysExpect(() => {
        const sections = [...document.querySelectorAll('.schemes-side .side-section')];
        const last = sections[sections.length - 1];
        const rows = [...document.querySelectorAll('.schemes-side .scheme-row.test')];
        return last.textContent.startsWith('Test') && rows.every((row) => row.querySelector('.codicon-beaker') &&
          last.compareDocumentPosition(row) & Node.DOCUMENT_POSITION_FOLLOWING) &&
          rows.map((row) => row.dataset.scheme).join() ===
          synapse.standard.filter((item) => item.group === 'test').map((item) => item.name).join() &&
          rows.some((row) => row.dataset.scheme === 'Fourier Filter');
      }, 'the last group is Test with every test scheme, each with a beaker')) },
  { group: 'Scheme', name: 'scheme-schemes-test-hint', title: 'Schemes: the hint of a test scheme names its blocks and its file',
    run: steps(side('schemes'), async (page) => {
      const row = schemeRow('Fourier Filter', 'standard')(page);
      await row.scrollIntoViewIfNeeded();
      const box = await row.boundingBox();
      await rest(page, { x: box.x + 80, y: box.y + box.height / 2 });
    }, hintShown('Fourier Filter', 'Test scheme', 'read-only', 'Blocks: Bid, History, Fourier',
      'docs/scheme_samples/fourier-filter.msh')) },
  { group: 'Scheme', name: 'scheme-test', title: 'Test scheme Fourier Filter: read-only, Copy to My Schemes in the toolbar',
    run: steps(side('schemes'), standard('Fourier Filter'), keysExpect(() => {
      const view = views.get('standard:Fourier Filter');
      return view.readOnly && !view.copyButton.hidden && view.program() === 'standard:fourier-filter' &&
        [...document.querySelectorAll('.dv-tab')].some((tab) => tab.textContent.includes('Fourier Filter · Test'));
    }, 'the test scheme must open read-only in a tab "Fourier Filter · Test"')) },
  { group: 'Scheme', name: 'scheme-test-noise',
    title: 'Test scheme Noise Peaks: the price less the price without noise is the noise, Peak gives its band',
    run: steps(side('schemes'), standard('Noise Peaks'), keysExpect(() => {
      const view = views.get('standard:Noise Peaks');
      const ids = view.graph.getNodes().map((node) => node.getData().id);
      return view.readOnly && ids.length === 16 && ids.includes('peak') && ids.includes('level') &&
        view.graph.getEdges().length === 19;
    }, 'the test scheme Noise Peaks must open with its 16 blocks and 19 links')) },
  { group: 'Scheme', name: 'scheme-test-copy', title: 'Copy Scheme: the test scheme Fourier Filter becomes "Fourier Filter copy"',
    run: steps(side('schemes'), standard('Fourier Filter'), (page) => page.locator('.scheme-view .text-button',
      { hasText: 'Copy to My Schemes' }).click(), (page) => page.waitForSelector('dialog[open]'), keysExpect(() =>
      document.querySelector('dialog[open]').innerText.includes('Test scheme "Fourier Filter"') &&
      document.querySelector('dialog[open] input').value === 'Fourier Filter copy' &&
      [...document.querySelectorAll('.dv-tab')].some((tab) => tab.textContent.includes('Fourier Filter · Test')),
    'the copy dialog must name the test scheme and offer "Fourier Filter copy"')) },
  { group: 'Scheme', name: 'scheme-schemes-rename', title: 'Schemes: F2 renames a scheme in place',
    run: steps(side('schemes'), (page) => schemeRow('Minimax')(page).focus(), press('F2'), type('Minimax 2'),
      keysExpect(() => document.activeElement.classList.contains('scheme-rename') &&
        document.activeElement.value === 'Minimax 2' && !document.querySelector('dialog[open]'),
      'F2 must put the name into a field of the row, without a dialog')) },
  { group: 'Scheme', name: 'scheme-schemes-rename-error', title: 'Schemes: a name that is taken stays in the field',
    run: steps(side('schemes'), (page) => schemeRow('Minimax')(page).focus(), press('F2'), type('Waves lab'),
      press('Enter'), keysExpect(() => document.querySelector('.scheme-rename-error').textContent ===
        'The scheme "Waves lab" exists already.' && document.activeElement.classList.contains('scheme-rename'),
      'the reason must be told under the field')) },
  { group: 'Scheme', name: 'scheme-schemes-renamed', title: 'Schemes: Minimax renamed to "Minimax 2", its open page follows',
    mock: RENAMED.mock, run: steps(side('schemes'), scheme('Minimax'), (page) => schemeRow('Minimax')(page).hover(),
      (page) => schemeRow('Minimax')(page).locator('button[title="Rename (F2)"]').click(), type('Minimax 2'),
      press('Enter'), (page) => page.waitForFunction(() => views.get('scheme:Minimax 2') &&
        !views.get('scheme:Minimax 2').loading && !views.get('scheme:Minimax')), wait(LAYOUT_PAUSE),
      keysExpect(() => !!document.querySelector('.scheme-row[data-scheme="Minimax 2"]') &&
        !document.querySelector('.scheme-row:not(.standard)[data-scheme="Minimax"]') &&
        !document.querySelector('.scheme-rename') &&
        views.get('scheme:Minimax 2').graph.getNodes().length === 8, 'the list and the page must show the new name')) },
  { group: 'Scheme', name: 'scheme-schemes-rename-escape', title: 'Schemes: Escape keeps the old name',
    run: steps(side('schemes'), (page) => schemeRow('Minimax')(page).focus(), press('F2'), type('Other'),
      press('Escape'), keysExpect(() => !document.querySelector('.scheme-rename') &&
        !!document.querySelector('.scheme-row:not(.standard)[data-scheme="Minimax"]'), 'Escape must close the field')) },
  { group: 'Scheme', name: 'scheme-toolbar', title: 'The toolbar of a scheme: groups Palette, File, Edit, Block, View',
    run: steps(minimax, keysExpect(() => {
      const groups = [...document.querySelectorAll('.scheme-view .view-toolbar .toolbar-group')].filter((group) =>
        !group.hidden).map((group) => `${group.getAttribute('aria-label')} ${[...group.children].filter((item) =>
        !item.hidden).length}`);
      return groups.join(', ') === 'Palette 1, File 2, Edit 3, Block 2, View 3';
    }, 'the buttons must stand in their groups')) },
  { group: 'Scheme', name: 'scheme-hint-block', title: 'The hint of a block: what it is, its links and its values',
    run: steps(minimax, restPart('history1', '.scheme-block-head'), hintShown('History[Point]',
      'history1 · Series · series.History', 'In Point', '← bid1.Bid', 'Out []Point', '→ 2 links', 'Span 10m',
      'A click on a value changes it in place')) },
  { group: 'Scheme', name: 'scheme-hint-gate', title: 'The hint of a gate: Sub dropped open tells its types',
    run: steps(minimax, schemeDrop('math.Sub', 1000, 560), restPart('sub1', '.scheme-block-body'),
      hintShown('Sub[T, U]', 'not linked', 'The type comes from the first link')) },
  { group: 'Scheme', name: 'scheme-hint-port', title: 'The hint of an output: its type and where it goes',
    run: steps(minimax, restPort('history1', 'out:Out'), hintShown('history1.Out', 'Output of History[Point]',
      'Type []Point', 'to fourier1.In, wavelet1.In', 'Drag from the output')) },
  { group: 'Scheme', name: 'scheme-hint-input', title: 'The hint of an input that is not linked',
    run: steps(minimax, restPort('wavelet1', 'in:In'), hintShown('wavelet1.In', 'Input of Wavelet',
      'from history1.Out')) },
  { group: 'Scheme', name: 'scheme-hint-value', title: 'The hint of a value: its limits and how it is changed',
    run: steps(minimax, restPart('fourier1', '[data-conf="Waves"]'), hintShown('Waves = 64', 'Value of fourier1',
      'A click changes it in place')) },
  { group: 'Scheme', name: 'scheme-hint-link', title: 'The hint of a link: its ends and the type it carries',
    run: steps(minimax, restLink('history1', 'fourier1'), hintShown('history1.Out → fourier1.In', 'Type []Point',
      'a series', 'Delete removes it'), keysExpect(() => [...document.querySelectorAll(
      '.scheme-view .scheme-surface .scheme-link-label')].map((item) => item.textContent).join() === '[]Point',
    'the link under the mouse must be labelled with its type')) },
  { group: 'Scheme', name: 'scheme-hint-standard', title: 'Standard scheme: the hints tell that it is read-only',
    run: steps(maCross, restPart('trade', '.scheme-block-head'), hintShown('trade · Trade · trade.Trade',
      'A standard scheme is read-only')) },
  { group: 'Scheme', name: 'scheme-link-types', title: 'Settings, Schemes: the type is written beside the links',
    storage: SCHEME_LABELS, run: steps(minimax, keysExpect(() => [...document.querySelectorAll(
      '.scheme-view .scheme-surface .scheme-link-label')].map((item) => item.textContent).join() ===
      'Point,Point,[]Point,[]Wave' && document.querySelector('.scheme-view .view-toolbar ' +
      'button[aria-pressed]').getAttribute('aria-pressed') === 'true',
    'one label per output and the button of the toolbar is pressed'), schemeLabels(4)) },
  { group: 'Scheme', name: 'scheme-link-types-beside',
    title: 'Types on the links of the test scheme Wavelet Filter: every type stands beside its link, not on it',
    storage: SCHEME_LABELS, run: steps(side('schemes'), standard('Wavelet Filter'), schemeLabels(6)) },
  { group: 'Scheme', name: 'scheme-link-types-crowded',
    title: 'Types on the links of MA Cross: a type with no room beside its link stands off it with a leader',
    storage: SCHEME_LABELS, run: steps(maCross, schemeLabels()) },
  { group: 'Scheme', name: 'scheme-link-types-large',
    title: 'Types on the links of the test scheme Noise Peaks: one type per output, none on a link or a block',
    storage: SCHEME_LABELS, run: steps(side('schemes'), standard('Noise Peaks'), schemeLabels()) },
  { group: 'Scheme', name: 'scheme-link-types-moved',
    title: 'A block moved next to its neighbour: the types of the links find a new place beside them',
    storage: SCHEME_LABELS, run: steps(minimax, async (page) => {
      const from = await schemePart(page, 'fourier1', '.scheme-block-head');
      await mouseDrag(page, from, { x: from.x + 60, y: from.y + 40 });
    }, schemeLabels(4)) },
  { group: 'Scheme', name: 'scheme-link-type-hover',
    title: 'The type of the link under the mouse stands beside the link, not under the mouse',
    run: steps(minimax, restLink('ask1', 'history2'), schemeLabels(1)) },
  { group: 'Scheme', name: 'scheme-link-types-button', title: 'The button Types of the toolbar writes the types beside the links',
    run: steps(minimax, (page) => page.locator('.scheme-view .view-toolbar button[aria-pressed]').click(),
      wait(LAYOUT_PAUSE), keysExpect(() => document.querySelectorAll('.scheme-view .scheme-surface .scheme-link-label').length === 4 &&
        JSON.parse(localStorage.getItem('metabox.scheme.options')).labels === true,
      'the labels must show and the choice must be kept')) },
  { group: 'Scheme', name: 'scheme-legend', title: 'The legend of a scheme: the types by their colors, a series is thick',
    run: steps(wavesLab, keysExpect(() => {
      const legend = document.querySelector('.scheme-view .scheme-legend');
      return !legend.hidden && legend.textContent.includes('[]Point') &&
        legend.querySelectorAll('.scheme-legend-line.many').length >= 2;
    }, 'the legend must name the types')) },
  { group: 'Scheme', name: 'scheme-plain', title: 'Settings, Schemes: all blocks as cards, no shadows, thin links, no legend',
    storage: SCHEME_PLAIN, run: steps(maCross, keysExpect(() => document.documentElement.classList.contains('scheme-flat') &&
      document.querySelector('.scheme-view .scheme-legend').hidden &&
      !document.querySelector('.scheme-view .scheme-block-body.compact') &&
      SchemeView.last.graph.getNodes().every((node) => node.getSize().width === 188),
    'every block must be a card')) },
  { group: 'Scheme', name: 'scheme-edit-value', title: 'A click on a value opens a field over it',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), editExpect((field) => field &&
      field.tag === 'input' && field.value === '64', 'the field must hold 64'), type('128')) },
  { group: 'Scheme', name: 'scheme-edit-value-taken', title: 'Enter takes the value: Waves 128 on the block, no dialog',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), type('128'), press('Enter'),
      editExpect((field) => field === null, 'Enter must close the field'), blockExpect('fourier1', (found) =>
        found.record.conf.Waves === 128 && found.texts.includes('Waves 128'), 'Waves must be 128'),
      press('Control+z'), blockExpect('fourier1', (found) => found.record.conf.Waves === 64 &&
        found.texts.includes('Waves 64'), 'Undo must bring 64 back'), press('Control+Shift+z')) },
  { group: 'Scheme', name: 'scheme-edit-value-error', title: 'A value out of its limits stays in the field with the reason',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), type('0'), press('Enter'),
      editExpect((field) => field && field.value === '0' && field.error !== '', 'the reason must be told'),
      blockExpect('fourier1', (found) => found.record.conf.Waves === 64, 'Waves must stay 64')) },
  { group: 'Scheme', name: 'scheme-edit-value-escape', title: 'Escape leaves the value as it was',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), type('128'), press('Escape'),
      editExpect((field) => field === null, 'Escape must close the field'), blockExpect('fourier1', (found) =>
        found.record.conf.Waves === 64, 'Waves must stay 64')) },
  { group: 'Scheme', name: 'scheme-edit-value-tab', title: 'Tab takes the value and goes to the next one',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), type('128'), press('Tab'), wait(LAYOUT_PAUSE),
      editExpect((field) => field && field.tag === 'select' && field.value === 'window',
        'Tab must open the next value, Grid'), blockExpect('fourier1', (found) => found.record.conf.Waves === 128,
        'Waves must be 128')) },
  { group: 'Scheme', name: 'scheme-edit-choice', title: 'A value with choices opens a list in place',
    run: steps(minimax, clickPart('wavelet1', '[data-conf="Trend"]'), editExpect((field) => field &&
      field.tag === 'select' && field.value === 'fit', 'the list must hold fit'), async (page) => {
      await page.locator('.scheme-view .scheme-edit select').selectOption('mean');
      await page.waitForTimeout(LAYOUT_PAUSE);
    }, editExpect((field) => field === null, 'a choice must close the list'), blockExpect('wavelet1', (found) =>
      found.record.conf.Trend === 'mean' && found.texts.includes('Trend mean'), 'Trend must be mean')) },
  { group: 'Scheme', name: 'scheme-edit-switch', title: 'A click on a switch turns it: Line of Restore',
    run: steps(wavesLab, clickPart('restore1', '[data-conf="Line"]'), editExpect((field) => field === null,
      'a switch needs no field'), blockExpect('restore1', (found) => found.record.conf.Line === false &&
      found.texts.includes('Line false'), 'Line must be off')) },
  { group: 'Scheme', name: 'scheme-edit-name', title: 'F2 renames the selected block in place',
    run: steps(minimax, schemeBlock('history1'), press('F2'), editExpect((field) => field &&
      field.value === 'history1', 'the field must hold the name'), keysExpect(() =>
      !document.querySelector('dialog[open]'), 'no dialog may open'), type('bids')) },
  { group: 'Scheme', name: 'scheme-edit-name-click',
    title: 'A click on the name of the selected block renames it; a double click still configures the block',
    run: steps(minimax, clickPart('history1', '[data-edit]'), wait(SLOW_CLICK), editExpect((field) => field === null,
      'the first click only selects'), clickPart('history1', '[data-edit]'), wait(SLOW_CLICK),
    editExpect((field) => field && field.value === 'history1', 'the second click must open the field'),
    press('Escape'), clickPart('history1', '[data-edit]', true), wait(SLOW_CLICK), editExpect((field) => field === null,
      'a double click must not rename'), keysExpect(() => !!document.querySelector('dialog[open] .scheme-conf-about'),
      'a double click must open Configure Block')) },
  { group: 'Scheme', name: 'scheme-edit-name-button', title: 'The button Rename of the toolbar renames the selected block',
    run: steps(minimax, schemeBlock('wavelet1'), (page) => page.locator(
      '.scheme-view .view-toolbar button[title^="Rename the Block"]').click(), editExpect((field) => field &&
      field.value === 'wavelet1', 'the field must hold the name')) },
  { group: 'Scheme', name: 'scheme-edit-name-taken', title: 'The new name of a block: its links follow it',
    run: steps(minimax, schemeBlock('history1'), press('F2'), type('bids'), press('Enter'),
      blockExpect('bids', (found) => found && found.links === 3 && found.texts.includes('bids'),
        'the block bids must keep its three links'), blockExpect('history1', (found) => found === null,
        'no block history1 may be left')) },
  { group: 'Scheme', name: 'scheme-edit-name-error', title: 'A name that another block has stays in the field',
    run: steps(minimax, schemeBlock('history1'), press('F2'), type('history2'), press('Enter'),
      editExpect((field) => field && field.error === 'The block "history2" is on the scheme already.',
        'the reason must be told'), blockExpect('history1', (found) => found !== null, 'the name must stay')) },
  { group: 'Scheme', name: 'scheme-edit-name-gate', title: 'The name of a gate stands under it and is changed there',
    run: steps(minimax, schemeDrop('math.Sub', 1000, 560), schemeBlock('sub1'), press('F2'),
      editExpect((field) => field && field.value === 'sub1', 'the field must hold sub1'), type('spread')) },
  { group: 'Scheme', name: 'scheme-edit-const', title: 'A constant is a pill with its value: a click changes it',
    run: steps(minimax, schemeDrop('math.Const', 1000, 560), clickPart('const1', '[data-conf="Value"]'),
      type('1.5'), press('Enter'), blockExpect('const1', (found) => found.record.conf.Value === 1.5 &&
        found.texts.includes('1.5'), 'the constant must be 1.5')) },
  { group: 'Scheme', name: 'scheme-edit-function', title: 'Function shows its function as the sign of the gate: a click chooses it',
    run: steps(minimax, schemeDrop('math.Function', 1000, 560), clickPart('function1', '[data-conf]'),
      editExpect((field) => field && field.tag === 'select', 'the functions must come as a list')) },
  { group: 'Scheme', name: 'scheme-edit-standard', title: 'Standard scheme: a click on a value changes nothing',
    run: steps(maCross, clickPart('fast', '[data-conf="Period"]'), editExpect((field) => field === null,
      'a standard scheme has no fields'), schemeBlock('fast'), press('F2'), editExpect((field) =>
      field === null, 'a standard scheme keeps its names')) },
  { group: 'Scheme', name: 'scheme-edit-drag', title: 'A drag of a block by a value moves it and opens no field',
    run: steps(minimax, async (page) => {
      const point = await schemePart(page, 'fourier1', '[data-conf="Waves"]');
      await mouseDrag(page, point, { x: point.x + 60, y: point.y + 200 });
    }, editExpect((field) => field === null, 'a drag must not open the field')) },
  { group: 'Scheme', name: 'scheme-math-link',
    title: 'Sub dropped open (Sub[T, U]), linked from a series (Sub[[]Point, Double]), then from another one ' +
      '(Sub[[]Point, []Point])',
    run: steps(minimax, schemeDrop('math.Sub', 1000, 560),
      schemeTyped('sub1', 'Sub[T, U]', { 'in:A': '*T', 'in:B': '*U', 'out:Out': 'T' }),
      schemeLink('bid1', 'out:Bid', 'sub1', 'in:A'),
      schemeTyped('sub1', 'Sub[T, U]', { 'in:A': '*T' }),
      schemeLink('history1', 'out:Out', 'sub1', 'in:A'),
      schemeTyped('sub1', 'Sub[[]Point, Double]', { 'in:A': '*synapse.Array[quote.Point]', 'in:B': '*quote.Double',
        'out:Out': 'synapse.Array[quote.Point]' }),
      schemeLink('history2', 'out:Out', 'sub1', 'in:B'),
      schemeTyped('sub1', 'Sub[[]Point, []Point]', { 'in:B': '*synapse.Array[quote.Point]',
        'out:Out': 'synapse.Array[quote.Point]' }),
      (page) => page.waitForTimeout(LAYOUT_PAUSE)) },
  { group: 'Scheme', name: 'scheme-waves-lab',
    title: 'Scheme Waves lab: History, Fourier, Hann, Dip, Filter, Restore, Sub and the chart blocks Pane, Curve and ' +
      'Spectrum',
    run: steps(wavesLab, schemeTyped('sub1', 'Sub[[]Point, []Point]', {}), schemeTyped('restore1', 'Restore', {}),
      schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-waves-lab-arrange', title: 'Arrange of Waves lab keeps the links off the blocks',
    run: steps(wavesLab, schemeArrange, schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-page', title: 'Scheme Minimax: blocks, typed ports, links and the zoom controls',
    run: minimax },
  { group: 'Scheme', name: 'scheme-page-light', title: 'Scheme Minimax, light theme', theme: 'themeModernLight',
    run: minimax },
  { group: 'Scheme', name: 'scheme-page-arcplus', title: 'Scheme Minimax, VS Code theme Arc+',
    theme: 'vscode:bundled/arcplus', run: minimax },
  { group: 'Scheme', name: 'scheme-drop-link',
    title: 'History dropped from the palette, linked from Tick (it becomes History[Tick]) and arranged',
    run: steps(minimax, schemeDrop('series.History', 1000, 560), schemeLink('tick1', 'out:Tick', 'history3', 'in:In'),
      (page) => page.locator('.scheme-view .text-button', { hasText: 'Arrange' }).click(),
      (page) => page.waitForTimeout(LAYOUT_PAUSE)) },
  { group: 'Scheme', name: 'scheme-spectrum',
    title: 'Spectrum dropped from the group Chart and linked from Wavelet, then arranged',
    run: steps(minimax, schemeDrop('chart.Spectrum', 1000, 540),
      schemeLink('wavelet1', 'out:Out', 'spectrum2', 'in:In'),
      (page) => page.locator('.scheme-view .text-button', { hasText: 'Arrange' }).click(),
      (page) => page.waitForTimeout(LAYOUT_PAUSE)) },
  { group: 'Scheme', name: 'scheme-select', title: 'Two blocks selected: Configure is off, Delete is on',
    run: steps(minimax, schemeBlock('fourier1'), (page) => page.keyboard.down('Control'),
      schemeBlock('wavelet1'), (page) => page.keyboard.up('Control')) },
  { group: 'Scheme', name: 'scheme-rubberband', title: 'Rubberband over blocks: the blocks show through',
    run: steps(minimax, schemeBand('history2')) },
  { group: 'Scheme', name: 'scheme-rubberband-arcplus', title: 'Rubberband over blocks, VS Code theme Arc+',
    theme: 'vscode:bundled/arcplus', run: steps(minimax, schemeBand('history2')) },
  { group: 'Scheme', name: 'scheme-menu', title: 'Menu of a block',
    run: steps(minimax, schemeBlock('history1', 'right')) },
  { group: 'Scheme', name: 'scheme-conf', title: 'Configure Block: Wavelet with periods, cycles and trend',
    run: steps(minimax, schemeBlock('wavelet1', 'double')) },
  { group: 'Scheme', name: 'scheme-conf-error', title: 'Configure Block: a value out of its limits',
    run: steps(minimax, schemeBlock('history1', 'double'), async (page) => {
      await page.locator('dialog[open] input').nth(1).fill('1');
      await page.locator('dialog[open] button.primary').click();
    }) },
  { group: 'Scheme', name: 'scheme-conf-auto',
    title: 'Configure Block: Wavelet takes its count of waves and its periods from its input (auto)',
    run: steps(minimax, schemeBlock('wavelet1', 'double'), async (page) => {
      for (const index of [0, 1, 2]) {
        await page.locator('dialog[open] input').nth(index).fill('auto');
      }
      await page.locator('dialog[open] button.primary').click();
      await page.waitForFunction(() => {
        const conf = views.get('scheme:Minimax').graph.getNodes().find((node) => node.getData().id === 'wavelet1')
          .getData().conf;
        return conf.Waves === 'auto' && conf.PeriodMin === 'auto' && conf.PeriodMax === 'auto';
      });
    }, schemeBlock('wavelet1', 'double'), async (page) => {
      const hints = await page.locator('dialog[open] .field').allTextContents();
      if (!hints.some((text) => text.includes('count or auto')) || !hints.some((text) =>
        text.includes('period or auto'))) {
        throw new Error(`Configure Block must tell that a value may be auto: ${hints}`);
      }
    }) },
  { group: 'Scheme', name: 'scheme-conf-auto-error', title: 'Configure Block: a period that is neither a period nor auto',
    run: steps(minimax, schemeBlock('wavelet1', 'double'), async (page) => {
      await page.locator('dialog[open] input').nth(2).fill('soon');
      await page.locator('dialog[open] button.primary').click();
      await page.locator('dialog[open]', { hasText: 'PeriodMax: a period like 30s, 10m, 1h30m, 2d or 1w, or auto.' })
        .waitFor({ timeout: 2000 });
    }) },
  { group: 'Scheme', name: 'scheme-conf-days',
    title: 'Configure Block: periods in days and weeks, History 1w 2d and Wavelet 36h written back as 1w2d and 1d12h',
    run: steps(minimax, async (page) => {
      const wrong = await page.evaluate(() => [['1d', 86400e6, '1d'], ['1w 2d', 777600e6, '1w2d'],
        ['36h', 129600e6, '1d12h'], ['0.5w', 302400e6, '3d12h'], ['1h0m5s', 3605e6, '1h5s'], ['1500us', 1500, '1.5ms'],
        ['1mo', NaN, ''], ['-1d', NaN, ''], ['15251w', NaN, ''], ['auto', NaN, '']]
        .filter(([text, micro, back]) => !Object.is(parsePeriod(text), micro) ||
          (back !== '' && formatPeriodText(micro) !== back)).map(([text]) => text));
      if (wrong.length !== 0) {
        throw new Error(`parsePeriod and formatPeriodText must read and write these as Go does: ${wrong.join(', ')}`);
      }
    }, schemeBlock('history1', 'double'), async (page) => {
      await page.locator('dialog[open] input').nth(0).fill('1w 2d');
      await page.locator('dialog[open] button.primary').click();
    }, schemeBlock('wavelet1', 'double'), async (page) => {
      const field = page.locator('dialog[open] input').nth(2);
      await field.fill('1mo');
      await field.press('Tab');
      if (await field.getAttribute('aria-invalid') !== 'true') {
        throw new Error('a field of a period must turn red on 1mo (no months)');
      }
      await field.fill('36h');
      await field.press('Tab');
      if (await field.inputValue() !== '1d12h' || await field.getAttribute('aria-invalid') !== 'false') {
        throw new Error(`a field of a period must write 36h back as 1d12h: '${await field.inputValue()}'`);
      }
      await page.locator('dialog[open] button.primary').click();
      await page.waitForFunction(() => {
        const conf = (id) => views.get('scheme:Minimax').graph.getNodes().find((node) => node.getData().id === id)
          .getData().conf;
        return conf('history1').Span === '1w2d' && conf('wavelet1').PeriodMax === '1d12h';
      });
    }, schemeBlock('history1', 'double')) },
  { group: 'Scheme', name: 'scheme-conf-none', title: 'Configure Block: Bid has no configuration',
    run: steps(minimax, schemeBlock('bid1'), (page) => page.locator('.scheme-view .icon-button[title^="Configure"]')
      .click()) },
  { group: 'Scheme', name: 'scheme-new', title: 'New Scheme', run: steps(side('blocks'), command('robots.newScheme')) },
  { group: 'Scheme', name: 'scheme-empty', title: 'An empty scheme asks for blocks',
    run: steps(side('blocks'), scheme('Empty')) },
  { group: 'Scheme', name: 'scheme-delete', title: 'Delete Scheme asks first',
    run: steps(side('blocks'), (page) => page.evaluate(() => openDeleteSchemeDialog('Minimax'))) },
  { group: 'Scheme', name: 'scheme-small', title: '1000×640: scheme Minimax', size: [1000, 640], run: minimax },
  { group: 'Scheme', name: 'scheme-standard',
    title: 'Standard scheme MA Cross: read-only, Copy to My Schemes in the toolbar', run: maCross },
  { group: 'Scheme', name: 'scheme-watch',
    title: 'Standard scheme MA Cross watches its running robot: the values of the outputs next to the ports',
    mock: SCHEME_ROBOT, run: steps(emulated, maCross, watchValues({ 'bid:Bid': '1.08436',
      'tick:Tick': '1.08436/1.08441', 'bars:Out': '[1024] 1.08429', 'fast:Out': '1.08431', 'slow:Out': '—',
      'cross:Signal': '0', 'trade:Position': 'buy 0.1 @ 1.08342' })) },
  { group: 'Scheme', name: 'scheme-watch-types',
    title: 'Watched robot and the types on the links: a type stands off the values of the outputs',
    mock: SCHEME_ROBOT, storage: SCHEME_LABELS, run: steps(emulated, maCross, watchValues({ 'bid:Bid': '1.08436',
      'bars:Out': '[1024] 1.08429', 'trade:Position': 'buy 0.1 @ 1.08342' }), wait(LAYOUT_PAUSE), schemeLabels(7)) },
  { group: 'Scheme', name: 'scheme-standard-behind',
    title: 'Standard scheme opened behind the home page fits the window once shown',
    run: steps(side('blocks'), standardBehind('MA Cross')) },
  { group: 'Scheme', name: 'scheme-file-open',
    title: 'Open Scheme File: the file becomes a scheme of the user named after it and opens',
    mock: FILE_OPEN.mock, run: steps(side('schemes'), openFile('MA Cross lab.msh', SCHEME_FILE), async (page) => {
      await page.waitForFunction(() => {
        const view = views.get('scheme:MA Cross lab');
        return view && !view.loading && view.graph.getNodes().length === 10;
      });
      const puts = FILE_OPEN.puts;
      if (puts.length !== 1 || puts[0].blocks.length !== 10 || puts[0].links.length !== 11) {
        throw new Error(`the scheme sent to the server is ${JSON.stringify(puts).slice(0, 200)}`);
      }
      await page.waitForTimeout(LAYOUT_PAUSE);
    }) },
  { group: 'Scheme', name: 'scheme-file-problems',
    title: 'A scheme file with a block the program does not know: the dialog lists the problems and asks',
    mock: SCHEME_FILES, run: steps(side('schemes'), openFile('Broken.msh', SCHEME_FILE_BROKEN),
      problemsDialog('Problems in the Scheme File', ["Unknown block 'math.Abs'",
        "Block 'abs1' (math.Abs) is missing: the link is dropped"])) },
  { group: 'Scheme', name: 'scheme-file-bad',
    title: 'A file that is not JSON: the scheme is not loaded, the dialog tells where the file is wrong',
    mock: SCHEME_FILES, run: steps(minimax, loadFile('Bad.msh', SCHEME_FILE_BAD),
      problemsDialog('Scheme Not Loaded', ['line 1, column 1']), schemeCount(8, 'Minimax must stay as it was')) },
  { group: 'Scheme', name: 'scheme-file-load',
    title: 'Load puts the blocks of a file in place of the scheme, saves it, Undo brings the old blocks back',
    mock: FILE_LOAD.mock, run: steps(minimax, loadFile('MA Cross lab.msh', SCHEME_FILE),
      schemeCount(10, 'Load must put the 10 blocks of the file'), schemeStatus('Loaded from MA Cross lab.msh'),
      async (page) => {
        await page.waitForFunction(() => !SchemeView.last.saveTimer);
        await page.waitForTimeout(LAYOUT_PAUSE);
        const last = FILE_LOAD.puts[FILE_LOAD.puts.length - 1];
        if (!last || last.blocks.length !== 10 || last.links.length !== 11) {
          throw new Error(`the loaded scheme is not saved: ${JSON.stringify(last).slice(0, 200)}`);
        }
        await page.locator('.scheme-view .view-toolbar button[title^="Undo"]').click();
      }, schemeCount(8, 'Undo must bring the 8 blocks of Minimax back'), async (page) => {
        await page.locator('.scheme-view .view-toolbar button[title^="Redo"]').click();
      }, schemeCount(10, 'Redo must put the blocks of the file again'), wait(LAYOUT_PAUSE)) },
  { group: 'Scheme', name: 'scheme-file-save',
    title: 'Save in the desktop window: the system dialog asks where, the status tells where the file went',
    mock: SCHEME_FILES, run: steps(minimax, (page) => page.evaluate(() => {
      window.metaboxGui = Object.assign(window.metaboxGui || {}, { saveFile: (name, text, folder, kind) => {
        window.savedScheme = { name, text, folder, kind };
        return Promise.resolve(`/home/user/Schemes/${name}`);
      } });
    }), (page) => page.locator('.scheme-view .view-toolbar button[title^="Save the scheme"]').click(),
    async (page) => {
      await page.waitForFunction(() => window.savedScheme);
      const saved = await page.evaluate(() => window.savedScheme);
      const scheme = JSON.parse(saved.text);
      if (saved.name !== 'Minimax.msh' || saved.kind !== 'MetaBox Scheme' || scheme.blocks.length !== 8 ||
        scheme.links.length !== 5 || !saved.text.endsWith('}\n')) {
        throw new Error(`the page saved ${JSON.stringify(saved).slice(0, 300)}`);
      }
    }, schemeStatus('Saved to /home/user/Schemes/Minimax.msh')) },
  { group: 'Scheme', name: 'scheme-file-download',
    title: 'Save in a browser that cannot ask where: the read-only standard scheme is downloaded as a file',
    mock: SCHEME_FILES, run: steps(maCross, async (page) => {
      await page.evaluate(() => {
        delete window.showSaveFilePicker;
      });
      if (await page.locator('.scheme-view .view-toolbar button[title^="Load a scheme file"]').isVisible()) {
        throw new Error('a read-only scheme must not offer Load');
      }
      const [download] = await Promise.all([page.waitForEvent('download'),
        page.locator('.scheme-view .view-toolbar button[title^="Save the scheme"]').click()]);
      const text = fs.readFileSync(await download.path(), 'utf8');
      if (download.suggestedFilename() !== 'MA Cross.msh' || JSON.parse(text).blocks.length !== 10) {
        throw new Error(`the download is ${download.suggestedFilename()}: ${text.slice(0, 200)}`);
      }
    }, schemeStatus('Saved to MA Cross.msh')) },
  { group: 'Scheme', name: 'scheme-zoom-buttons', title: 'Zoom In twice: 125% of 100% and more, the scroll bars show',
    run: steps(maCross, schemeControl('Actual Size'), schemeControl('Zoom In'), schemeControl('Zoom In'),
      schemeExpect((state) => Math.abs(state.scale - 1.56) < 0.01, 'Zoom In twice must give 156%'),
      (page) => page.locator('.scheme-view .scheme-scrollbar.horizontal').hover()) },
  { group: 'Scheme', name: 'scheme-zoom-reset', title: 'The button 1:1 sets 100% and is off at 100%',
    run: steps(maCross, schemeControl('Zoom In'), schemeControl('Zoom 100%'),
      schemeExpect((state) => state.scale === 1, '1:1 must set 100%'), async (page) => {
        if (await page.locator('.scheme-view .scheme-controls [title="Zoom 100%"]').isEnabled()) {
          throw new Error('1:1 must be off at 100%');
        }
      }) },
  { group: 'Scheme', name: 'scheme-zoom-limit', title: 'Zoom Out to 25%: the button is off at the limit',
    run: steps(maCross, async (page) => {
      const button = page.locator('.scheme-view .scheme-controls [title^="Zoom Out"]');
      for (let count = 0; count < 12 && await button.isEnabled(); count++) {
        await button.click();
      }
    }, schemeExpect((state) => Math.abs(state.scale - 0.25) < 0.001, 'Zoom Out must stop at 25%')) },
  { group: 'Scheme', name: 'scheme-zoom-wheel', title: 'The wheel zooms at the mouse, Shift and Ctrl with it scroll',
    run: steps(maCross, schemeControl('Actual Size'), schemeWheel(-300),
      schemeExpect((state) => state.scale > 1, 'Wheel up must zoom in'), schemeScrolled('Shift', 0, -120),
      schemeScrolled('Control', -120, 0), (page) => page.locator('.scheme-view .scheme-scrollbar.vertical').hover()) },
  { group: 'Scheme', name: 'scheme-pan', title: 'A drag over the blank moves the scheme',
    run: steps(maCross, schemeControl('Actual Size'), schemePan(-260, -90)) },
  { group: 'Scheme', name: 'scheme-pan-edit', title: 'A drag over the blank moves a scheme that can be changed too',
    run: steps(minimax, schemePan(180, 60)) },
  { group: 'Scheme', name: 'scheme-scrollbar-drag', title: 'The thumb of the scroll bar is dragged to the right',
    run: steps(maCross, schemeControl('Actual Size'), async (page) => {
      const thumb = page.locator('.scheme-view .scheme-scrollbar.horizontal .scheme-scrollbar-thumb');
      await thumb.waitFor({ state: 'visible', timeout: 5000 });
      const before = await schemeState(page);
      const box = await thumb.boundingBox();
      await mouseDrag(page, { x: box.x + box.width / 2, y: box.y + box.height / 2 },
        { x: box.x + box.width / 2 + 160, y: box.y + box.height / 2 });
      const after = await schemeState(page);
      if (after.x >= before.x || after.y !== before.y) {
        throw new Error(`the thumb did not move the scheme: ${JSON.stringify([before, after])}`);
      }
    }, (page) => page.locator('.scheme-view .scheme-scrollbar.horizontal').hover()) },
  { group: 'Scheme', name: 'scheme-minimap-hover', title: 'The minimap opens while the mouse is on its button',
    run: steps(maCross, schemeExpect((state) => !state.map, 'the minimap must be closed at first'),
      (page) => page.locator('.scheme-view .scheme-controls [title^="Minimap"]').hover(),
      (page) => page.waitForTimeout(LAYOUT_PAUSE), schemeExpect((state) => state.map, 'hover must open the minimap')) },
  { group: 'Scheme', name: 'scheme-minimap-pinned', title: 'A click keeps the minimap open after the mouse leaves',
    run: steps(maCross, schemeControl('Minimap'), (page) => page.mouse.move(600, 300),
      (page) => page.waitForTimeout(LAYOUT_PAUSE + 300),
      schemeExpect((state) => state.map, 'a pinned minimap must stay open')) },
  { group: 'Scheme', name: 'scheme-standard-routes',
    title: 'Standard MA Cross as saved: links do not lie on each other',
    run: steps(maCross, schemeRoutes(Infinity)) },
  { group: 'Scheme', name: 'scheme-standard-arrange',
    title: 'Arrange of MA Cross: Fast over Slow, no links on each other, even ends of the links',
    run: steps(maCross, schemeArrange, schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-arrange-minimax', title: 'Arrange of Minimax: even ends of the links',
    run: steps(minimax, schemeArrange, schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-standard-minimax',
    title: 'Standard Minimax as saved: long links take detours in lanes, no link passes a block',
    run: steps(minimaxStandard, schemeRoutes(Infinity)) },
  { group: 'Scheme', name: 'scheme-standard-minimax-arrange',
    title: 'Arrange of standard Minimax: long links in lanes, even ends of the short links',
    run: steps(minimaxStandard, schemeArrange, schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-detour-backward',
    title: 'A link back to the left goes around the blocks in its own lanes',
    run: steps(minimax, async (page) => {
      const from = await schemePoint(page, 'spectrum1');
      const column = await schemePoint(page, 'history2');
      const row = await schemePoint(page, 'tick1');
      await mouseDrag(page, from, { x: column.x, y: row.y });
      const route = await page.evaluate(() => {
        const view = views.get(dock.activePanel.id);
        return view.route(view.graph.getEdges().find((item) => item.getTargetCell().getData().id === 'spectrum1'));
      });
      if (!route || typeof route !== 'object') {
        throw new Error(`the link back must take a detour: ${JSON.stringify(route)}`);
      }
    }, schemeRoutes(Infinity)) },
  { group: 'Scheme', name: 'scheme-narrow-gap',
    title: 'An input just right of the output: one trunk in the middle of the narrow gap, no detour',
    run: steps(minimax, async (page) => {
      const route = await page.evaluate(() => {
        const view = views.get(dock.activePanel.id);
        const places = { bid1: [63, 212], tick1: [63, 344], ask1: [63, 460], history2: [353, 460], history1: [353, 33],
          fourier1: [673, 153], wavelet1: [561, 265], spectrum1: [927, 322] };
        for (const node of view.graph.getNodes()) {
          node.position(...places[node.getData().id]);
        }
        view.fit();
        const edge = view.graph.getEdges().find((item) => item.getTargetCell().getData().id === 'wavelet1');
        return view.route(edge);
      });
      if (typeof route !== 'number' || route <= 541 || route >= 561) {
        throw new Error(`the link into wavelet1 must turn once between the blocks: ${JSON.stringify(route)}`);
      }
      await page.waitForTimeout(LAYOUT_PAUSE);
    }, schemeRoutes(12)) },
  { group: 'Scheme', name: 'scheme-link-hover', title: 'The link under the mouse is drawn on top in its own color',
    run: steps(maCross, schemeArrange, async (page) => {
      const box = await page.evaluate(() => {
        const view = views.get(dock.activePanel.id);
        const edge = view.graph.getEdges().find((item) => item.getTargetPortId() === 'in:Slow');
        const cell = view.graph.findViewByCell(edge);
        const [, bend, after] = [cell.sourceAnchor, ...cell.routePoints, cell.targetAnchor];
        const point = view.graph.localToClient((bend.x + after.x) / 2, (bend.y + after.y) / 2);
        return { x: point.x, y: point.y };
      });
      await page.mouse.move(box.x - 30, box.y);
      await page.mouse.move(box.x, box.y, { steps: 4 });
      await page.waitForTimeout(LAYOUT_PAUSE);
      if (await page.locator('.scheme-view .x6-edge.scheme-link-hover').count() !== 1) {
        throw new Error('the link under the mouse must be marked');
      }
    }) },
  { group: 'Scheme', name: 'scheme-standard-light', title: 'Standard scheme MA Cross, light theme',
    theme: 'themeModernLight', run: maCross },
  { group: 'Scheme', name: 'scheme-standard-conf', title: 'Standard scheme: the values of Trade are shown, not changed',
    run: steps(maCross, schemeBlock('trade', 'double')) },
  { group: 'Scheme', name: 'scheme-standard-menu', title: 'Standard scheme: Delete is off in the menu of a block',
    run: steps(maCross, schemeBlock('trade', 'right')) },
  { group: 'Scheme', name: 'scheme-standard-copy', title: 'Copy Scheme: the standard MA Cross becomes "MA Cross copy"',
    run: steps(maCross, (page) => page.locator('.scheme-view .text-button', { hasText: 'Copy to My Schemes' })
      .click()) },
  { group: 'Scheme', name: 'scheme-standard-copied', title: 'The copy of MA Cross (My Cross) is open and can be changed',
    mock: COPIED, run: steps(maCross, (page) => page.locator('.scheme-view .text-button', { hasText: 'Copy' })
      .click(), (page) => page.locator('dialog[open] input').fill('My Cross'),
    (page) => page.locator('dialog[open] button.primary').click(), (page) =>
      page.waitForFunction(() => views.get('scheme:My Cross') && !views.get('scheme:My Cross').loading),
    (page) => page.waitForTimeout(LAYOUT_PAUSE)) },
  { group: 'Scheme', name: 'scheme-standard-robot', title: 'Attach Robot: the standard scheme is a robot too',
    run: steps(side('blocks'), (page) => page.evaluate(() => openAttachDialog({ robot: 'standard:ma-cross' }))) },

  { group: 'Fields', name: 'fields-history-order', title: 'New Order: the volume comes back with the dialog, a ' +
    'click lists the values typed before, typing keeps the ones that hold the text',
    run: steps(orderDialog, typeInto('Volume, lots', '0.25'), typeInto('Volume, lots', '0.5'),
      typeInto('Volume, lots', '1.00'), historyOf(VOLUME_HISTORY, ['1.00', '0.5', '0.25']), closeDialog('Close'),
      orderDialog, keysExpect(() => {
        const field = document.activeElement;
        return field.value === '1.00' && field.selectionStart === 0 && field.selectionEnd === 4 &&
          !document.querySelector('.suggest');
      }, 'the volume must come back selected, with no list'),
      (page) => dialogField(page, 'Volume, lots').click(), suggestRows('1.00*|0.5|0.25'),
      suggestOn('dialog[open]', 'dialog[open] input'), type('0.'), suggestRows('0.5|0.25'),
      keysExpect(() => [...document.querySelectorAll('.suggest .suggest-match')].every((part) =>
        part.textContent === '0.'), 'the typed text must be marked')) },
  { group: 'Fields', name: 'fields-history-keys', title: 'Keys of the list: Alt+Down opens it, arrows pick, ' +
    'Shift+Delete forgets a value, Enter takes one, Escape closes only the list',
    storage: { [HISTORY_KEY]: JSON.stringify({ [VOLUME_HISTORY]: ['1.00', '0.5', '0.25'] }) },
    run: steps(orderDialog, suggestRows(''), press('Alt+ArrowDown'), suggestRows('1.00|0.5|0.25'),
      press('ArrowDown', 'ArrowDown'), suggestRows('1.00|0.5<|0.25'), press('Shift+Delete'),
      suggestRows('1.00|0.25'), historyOf(VOLUME_HISTORY, ['1.00', '0.25']), press('ArrowUp', 'Enter'),
      suggestRows(''), keysExpect(() => document.activeElement.value === '0.25' &&
        document.querySelectorAll('dialog[open]').length === 1, 'Enter must take 0.25 and keep the dialog'),
      press('Alt+ArrowDown', 'Escape'), suggestRows(''), keysExpect(() =>
        document.querySelectorAll('dialog[open]').length === 1, 'Escape must close only the list'),
      press('Alt+ArrowDown', 'ArrowDown'), suggestRows('0.25*<|1.00')) },
  { group: 'Fields', name: 'fields-dialog-memory', title: 'New Test Run opens with the values it was closed with: ' +
    'timeframe H1, deposit 25000, price model, fast period 20',
    run: steps(runDialog, (page) => page.locator('dialog[open] label.field', { hasText: 'Timeframe' })
      .locator('select').selectOption('H1'), typeInto('Deposit, USD', '25000'), typeInto('Fast period', '20'),
    click('dialog[open] .option-card', 'Every tick'), closeDialog('Cancel'), runDialog,
    keysExpect(() => {
      const value = (label) => [...document.querySelectorAll('dialog[open] label.field')].find((box) =>
        box.querySelector('.field-label').textContent === label).querySelector('input, select').value;
      return value('Timeframe') === 'H1' && value('Deposit, USD') === '25000' && value('Fast period') === '20' &&
        document.querySelector('dialog[open] .option-card.active').dataset.key === 'Every tick';
    }, 'the values of the last time must come back')) },
  { group: 'Fields', name: 'fields-dialog-memory-off', title: 'Remember Dialog Values off: New Test Run opens ' +
    'with its own values', storage: { 'metabox.interface.options': '{"dialogMemory":false}' },
  run: steps(runDialog, typeInto('Deposit, USD', '25000'), closeDialog('Cancel'), runDialog,
    keysExpect(() => [...document.querySelectorAll('dialog[open] label.field')].find((box) =>
      box.textContent.includes('Deposit')).querySelector('input').value === '10000', 'the deposit must be 10000'),
    keysExpect(() => !localStorage.getItem('metabox.dialog.memory'), 'nothing must be kept')) },
  { group: 'Fields', name: 'fields-history-settings', title: 'Settings: a field of Settings keeps its history too',
    run: steps(settings('providers'), click('input[aria-label="Filter providers"]'), type('dukas'), press('Tab'),
      click('input[aria-label="Filter providers"]'), type(''), press('Backspace'), suggestRows('dukas'),
      suggestOn('dialog[open]', 'input[aria-label="Filter providers"]')) },
  { group: 'Fields', name: 'fields-history-side', title: 'A field of a side view: its list is a child of the page',
    run: steps(side('data'), click('input[placeholder="Filter symbols and providers"]'), type('EURUSD'),
      press('Tab'), click('input[placeholder="Filter symbols and providers"]'), type('USD'),
      suggestRows('EURUSD'), suggestOn('body', 'input[placeholder="Filter symbols and providers"]')) },
  { group: 'Fields', name: 'fields-history-scheme', title: 'A value of a block changed in place keeps its history: ' +
    'the Configure Block dialog shares it, Escape closes only the list',
    run: steps(minimax, clickPart('fourier1', '[data-conf="Waves"]'), type('128'), press('Enter'),
      clickPart('fourier1', '[data-conf="Waves"]'), type('96'), press('Enter'),
      historyOf('block transform.Fourier / Waves', ['96', '128']), clickPart('fourier1', '[data-conf="Waves"]'),
      press('Alt+ArrowDown'), suggestRows('96*|128'), press('Escape'), suggestRows(''),
      editExpect((field) => field && field.value === '96', 'Escape must keep the field open'), type('1'),
      suggestRows('128')) },
  { group: 'Fields', name: 'settings-interface-fields', title: 'Settings: interface, Fields: history of 5 values, ' +
    'dialog values on, Clear forgets them', storage: { [HISTORY_KEY]: JSON.stringify({ [VOLUME_HISTORY]: ['1.00'],
    'scheme name': ['Night'] }), 'metabox.dialog.memory': JSON.stringify({ 'New Order': {} }) },
  run: steps(settings('interface'), (page) => page.locator('.settings-row', { hasText: 'Clear History' })
    .scrollIntoViewIfNeeded(), keysExpect(() => document.querySelector('[data-option="dialogMemory"]')
    .getAttribute('aria-checked') === 'true' && [...document.querySelectorAll('.settings-row')].find((row) =>
    row.textContent.includes('Field History')).querySelector('input').value === '5', 'the defaults must be shown'),
  keysExpect(() => [...document.querySelectorAll('.settings-row')].find((row) => row.textContent
    .includes('Clear History')).textContent.includes('2 fields, 1 dialog'), 'the kept values must be counted'),
  click('.settings-row button', 'Clear'), keysExpect(() => !localStorage.getItem('metabox.field.history') &&
    !localStorage.getItem('metabox.dialog.memory') && [...document.querySelectorAll('.settings-row')].find((row) =>
    row.textContent.includes('Clear History')).querySelector('button').disabled, 'Clear must forget everything')) },

  { group: 'Sizes', name: 'size-small-workbench', title: '1000×640: workbench', size: [1000, 640], run: workspace },
  { group: 'Sizes', name: 'size-small-home', title: '1000×640: home page', size: [1000, 640] },
  { group: 'Sizes', name: 'size-small-data', title: '1000×640: test data with an opened symbol', size: [1000, 640],
    run: steps(side('data'), (page) => page.locator('.tree-row.symbol', { hasText: 'EURUSD' }).first().click()) },
  { group: 'Sizes', name: 'size-small-settings', title: '1000×640: settings', size: [1000, 640],
    run: settings('providers') },
  { group: 'Sizes', name: 'size-small-disk', title: '1000×640: import test data', size: [1000, 640],
    run: disk('Folder', '/home/user/quotes') },
  { group: 'Sizes', name: 'size-small-order', title: '1000×640: new order', size: [1000, 640], run: (page) =>
    page.evaluate(() => openOrderDialog({ terminal: 'mt5-main', symbol: 'EURUSD' })) },
  { group: 'Sizes', name: 'size-tiny-workbench', title: '760×520: workbench', size: [760, 520], run: desk },
  { group: 'Sizes', name: 'size-large-workbench', title: '1920×1080: workbench', size: [1920, 1080], run: workspace },
  { group: 'Sizes', name: 'size-large-home', title: '1920×1080: home page', size: [1920, 1080] },
];

module.exports = { scenes };
