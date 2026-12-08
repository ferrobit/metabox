"use strict";

// NOTE: The study layer of a chart. It adds indicators (on the price or in linked panes below it),
// smoothing, marks of trades, signals and robot notes, and the popover that a mark opens.
// SymbolView in app.js loads the data; ChartStudy turns it into one ECharts option.

const CHART_OPTIONS_KEY = "metabox.chart.options";
const CHART_STUDY_KEY = "metabox.chart.study";
const CHART_ROBOT_KEY = "metabox.chart.robots";
const CHART_OPTION_DEFAULTS = DEFAULTS.charts.options;
// NOTE: Everything a chart draws beyond the price itself has its own switch: [option, label, description].
// Settings and the chart menu are built from this list, so a new decoration is one line here.
const CHART_DECORATIONS = [
  ["ask", "Ask Line", "The second line of a tick chart, above the bid. The middle price has no such line."],
  ["area", "Area under the Price Line", "The tone between the bid line and the bottom of a tick chart."],
  ["gradient", "Gradient in the Area", "The area fades to the bottom. Off: one flat tone."],
  ["spread", "Fill between Bid and Ask", "The spread as a band between the two lines of a tick chart."],
  ["bands", "Fill inside Channels and Bands", "The cloud between the lines of Bollinger Bands and channels."],
  ["zones", "Oscillator Zones", "The shaded middle zone of RSI and similar indicators."],
  ["grid", "Grid Lines", "The lines of the price and time scales behind the plot."],
  ["crosshair", "Crosshair", "The lines that follow the mouse, with the values under it in the legend and the " +
    "tooltip. Off: the legend shows the last values."],
  ["slider", "Zoom Bar under the Chart", "The small copy of the whole chart with the visible part marked."],
  ["pauseMarks", "Marks of Market Pauses", "A small notch on the time scale with the length of the pause, where " +
    "the market stood still for more than an hour."],
];
// NOTE: A speed sets all the times of one animation at once: [value, label, share of the time of Slow].
// Slow is the speed of the old versions. Custom takes the times the user set with the sliders.
const ANIMATION_SPEEDS = [["off", "Off", 0], ["slow", "Slow", 1], ["normal", "Normal", 0.5], ["fast", "Fast", 0.25],
  ["custom", "Custom", 0]];
// NOTE: The times of the animation of a chart in milliseconds: [option, label, description, slow, limit, step].
// 0 ms switches that one animation off.
const ANIMATION_TIMES = [
  ["animationAppear", "Appearing", "How long the lines and marks take to come in when a chart opens or " +
    "gets new data from a step of the time frame, the zoom or a new indicator.", 450, 900, 25],
  ["animationMove", "Moving", "How long the lines and marks take to move to their new place after the " +
    "zoom, a click or a changed setting.", 120, 240, 10],
  ["animationScale", "Price Scale", "How long the price scale glides to its new range while the chart is " +
    "zoomed or dragged. 0 ms: it jumps at once.", 160, 320, 10],
];
// NOTE: The times of the quote highlight of Market Watch in seconds, in the same form.
const FLASH_TIMES = [
  ["flashHold", "Stays Lit", "How long a row stays lit after its price changed.", 0.2, 1, 0.05],
  ["flashFade", "Fades", "How long the light fades after that. 0 s: it goes out at once. Both at 0 s: no " +
    "highlight.", 0.5, 1, 0.05],
];
// NOTE: How the animations of a chart start and stop: [value, label] of the easing names of ECharts.
const ANIMATION_EASINGS = [["linear", "Even"], ["quadraticOut", "Soft Stop"], ["cubicOut", "Smooth Stop"],
  ["quinticOut", "Quick Start, Long Stop"]];
// NOTE: How a chart treats its data: [option, label, description]. Settings and the chart menu are built
// from this list too.
const CHART_BEHAVIORS = [
  ["pauses", "Hide Market Pauses", "A tick chart cuts out every pause that is longer than an hour (a weekend, a " +
    "holiday): the ticks before and after it stand side by side, as candles do."],
  ["calm", "Ignore Price Spikes in the Scale", "A short spike far away from the other prices does not squeeze " +
    "the chart: the price scale fits the rest and the spike runs out of the plot."],
];
// NOTE: What a tick chart draws as its price and how: [value, label]. The fine tuning of a chart lives
// in Settings only, the chart itself keeps its short menu.
const PRICE_MODES = [["quotes", "Bid and Ask"], ["mid", "Middle Price only"]];
const PRICE_SHAPES = [["steps", "Steps"], ["lines", "Lines"]];
// NOTE: The colors of a chart that the user may set: [option, label, color of the palette]. An empty
// option takes the color of the theme.
const PRICE_COLORS = [["bidColor", "Bid Line", "bid"], ["askColor", "Ask Line", "ask"],
  ["midColor", "Middle Price Line", "mid"], ["upColor", "Rising Candle", "rise"],
  ["downColor", "Falling Candle", "fall"]];
const AREA_TONE = 0.22;
const AREA_FLAT = 0.1;
const SPREAD_TONE = 0.14;
const FLASH_LEAST = 0.001;
const CHART_OPTION_LABELS = [["trades", "Trades"], ["signals", "Signals"], ["notes", "Robot Notes"],
  ["lines", "Position and Order Lines"], ["last", "Last Price Line"], ["robotLines", "Lines of Robots"],
  ["stretches", "Stretches of Robot Panes"]];
const SMOOTHING_LABELS = ["No smoothing", "Light smoothing", "Strong smoothing"];
const SMOOTHING_TICKS = [0, 6, 24];
const DEFAULT_STUDY = DEFAULTS.charts.study;
const NUMBER_DIGITS = 8;
const STUDY_COLORS = ["#e2b93d", "#b388ff", "#4fc1ff", "#ff8a65", "#4dd0b1", "#f06292"];
const SCALE_PAD = 0.06;
const SCALE_TAIL = 5;
const SCALE_NEAR = 0.002;
const SCALE_HOLD = 600;
const SCALE_FRAME = 16;
const SCALE_STEP = 64;
const ZOOM_THROTTLE = 16;
const WHEEL_ZOOM = [1.1, 1.2, 1.4];
const CANDLES_LEAST = 10;
const TICKS_LEAST = 1;
const APPEND_NEAR = 0.005;
const MONTH_CANDLES = 800;
const CALM_LEAST = 32;
const CALM_SAMPLE = 512;
const CALM_SHARE = 0.02;
const CALM_REACH = 1;
const CALM_RUN = 2;
const CALM_RUN_SHARE = 256;
const PAUSE_CANDLES = 3;
const PAUSE_NOTCH = 7;
const PAUSE_NEAR = 6;
const PAUSE_LABEL = 44;
const TICK_ROOM = 96;
const TICK_REACH = 2;
const TICK_LIMIT = 400;
const TICK_DAY = 86400000;
const TICK_MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
// NOTE: The steps of the time scale: [milliseconds, months]. A step in months follows the calendar.
const TICK_STEPS = [[1, 0], [2, 0], [5, 0], [10, 0], [20, 0], [50, 0], [100, 0], [200, 0], [500, 0], [1000, 0],
  [2000, 0], [5000, 0], [10000, 0], [15000, 0], [30000, 0], [60000, 0], [120000, 0], [300000, 0], [600000, 0],
  [900000, 0], [1800000, 0], [3600000, 0], [7200000, 0], [10800000, 0], [14400000, 0], [21600000, 0],
  [43200000, 0], [TICK_DAY, 0], [2 * TICK_DAY, 0], [7 * TICK_DAY, 0], [30 * TICK_DAY, 1], [91 * TICK_DAY, 3],
  [182 * TICK_DAY, 6], [365 * TICK_DAY, 12], [730 * TICK_DAY, 24], [1826 * TICK_DAY, 60], [3652 * TICK_DAY, 120]];
const CURSOR_LABEL = 16;
const HANDLE_SLACK = 3;
const HANDLE_STAMP = 23;
const REVEAL_EDGE = 0.04;
const REVEAL_PLACE = 0.7;
const PAN_START = 4;
const DRAG_MOST = 10;
const PANE_HEIGHT = 104;
const EMPTY_LINE = 20;
const EMPTY_TOP = 56;
const WAITING_HEIGHT = 260;
const WAITING_NAME = 22;
// NOTE: The picture of a chart that waits for its terminal: the window of the terminal with candles, the window
// of the program with an empty chart, and between them a wire with an unplugged plug. Colors and the animation
// come from chart.css (the plug of the program reaches for the socket and falls back, dashes run along the
// wire); the wires lie under the windows, so the moving one has no loose end. The two texts are the names
// under the windows.
const WAITING_PICTURE = `<svg class="chart-waiting-picture" viewBox="0 0 264 104" aria-hidden="true">
  <path class="waiting-wire" d="M90 40h20"/>
  <g class="waiting-jack">
    <path class="waiting-wire" d="M154 40h34"/>
    <g class="waiting-plug">
      <rect x="140" y="32" width="14" height="16" rx="3"/>
      <path d="M146 37v6"/>
    </g>
  </g>
  <g class="waiting-plug">
    <rect x="110" y="32" width="12" height="16" rx="3"/>
    <path d="M122 36h5M122 44h5"/>
    <path class="waiting-spark" d="M133 27v-5M129 29l-3-4M137 29l3-4"/>
  </g>
  <g class="waiting-window">
    <rect x="6" y="8" width="84" height="64" rx="6"/>
    <path d="M6 22h84"/>
    <circle cx="14" cy="15" r="1.5"/><circle cx="20" cy="15" r="1.5"/><circle cx="26" cy="15" r="1.5"/>
  </g>
  <g class="waiting-candles">
    <path class="up" d="M22 34v26M36 30v22M64 32v20"/>
    <rect class="up" x="19" y="40" width="6" height="14" rx="1"/>
    <rect class="up" x="33" y="34" width="6" height="12" rx="1"/>
    <rect class="up" x="61" y="36" width="6" height="10" rx="1"/>
    <path class="down" d="M50 32v28M78 36v26"/>
    <rect class="down" x="47" y="38" width="6" height="16" rx="1"/>
    <rect class="down" x="75" y="42" width="6" height="14" rx="1"/>
  </g>
  <g class="waiting-window">
    <rect x="174" y="8" width="84" height="64" rx="6"/>
    <path d="M174 22h84"/>
    <circle cx="182" cy="15" r="1.5"/><circle cx="188" cy="15" r="1.5"/><circle cx="194" cy="15" r="1.5"/>
  </g>
  <g class="waiting-blank">
    <path d="M184 34h64M184 46h64M184 58h64"/>
    <path class="waiting-trace" d="M184 54l12-8 10 5 12-12 10 6 10-9 10 4"/>
  </g>
  <text x="48" y="92"></text>
  <text x="216" y="92"></text>
</svg>`;
const PANE_MIN = 48;
const PANE_GAP = 8;
const PANE_DRAG = 4;
const MAIN_MIN = 140;
const PANE_SHARE = 0.58;
const CHART_TOP = 8;
const CHART_BOTTOM = 50;
const CHART_BOTTOM_BARE = 28;
const CHART_LEFT = 8;
const AXIS_MIN = 56;
const FOURIER_LEAST = 8;
const SPECTRUM_SAMPLES = 4096;
const SPECTRUM_POINTS = 600;
const SPECTRUM_TICKS = 6;
const ROBOT_LABEL_GAP = 0.06;
const ZONE_TONE = 0.1;
const ZONE_EDGE = 0.45;
const WINDOW_TONE = 0.22;
const STRETCH_ROW = 14;
const STRETCH_LANE = 4;
const STRETCH_EDGE = 2;
const STRETCH_TAG = 6;
const STRETCH_REACH = 3;
const STRETCH_PAD = 4;
const STRETCH_TONE = 0.08;
const STRETCH_LINK = 0.55;
const SPECTRUM_SAME = 0.04;
const SPECTRUM_FLOOR = -60;
// NOTE: A price a robot restored over the prices (a curve, see robotLines) is told from the price by a wide pale
// stroke of its color under the price and a solid line of its color over the price: it stays clear over a dense
// price and over the lines of other robots, and the price stays seen through the stroke.
const RESTORED_STYLE = { type: "solid", width: 2 };
const RESTORED_HALO = { width: 9, opacity: 0.24, cap: "round", join: "round" };
// NOTE: How far the color of a restored price keeps from the colors of the lines of the price: in degrees of hue,
// for grays in RGB.
const RESTORED_HUE = 30;
const RESTORED_GRAY = 64;
const WINDOW_EDGE = 0.08;
const FILTER_FAMILIES = ["Bessel", "Butterworth", "Chebyshev"];
const SPECTRUM_WINDOWS = ["Visible area", "M1", "M5", "M15", "M30", "H1", "H4", "D1", "W1", "MN1", "Custom"];
const SPECTRUM_CUSTOM = SPECTRUM_WINDOWS.length - 1;
const DURATION_UNITS = { s: 1, sec: 1, second: 1, m: 60, min: 60, minute: 60, h: 3600, hr: 3600, hour: 3600,
  d: 86400, day: 86400, w: 604800, week: 604800, mn: 2592000, mo: 2592000, month: 2592000 };
const CHEBYSHEV_RIPPLE = 0.5;
const FILTER_PAD = 3;
const REFIT_GAP = 60;
const MARK_ICONS = { info: "info", warning: "warning", error: "error", success: "pass" };
const MARK_GLYPHS = { info: "", warning: "", error: "", success: "" };
const MARK_TYPES = { trade: "trades", signal: "signals", note: "notes" };
const TRADE_ENTRY_SIZE = 14;
const TRADE_EXIT_SIZE = 13;
const TRADE_ENTRY_GAP = 12;

// NOTE: "fill" was one switch for every fill before each decoration got its own.
const chartOptions = (() => {
  const values = { ...CHART_OPTION_DEFAULTS };
  try {
    const stored = JSON.parse(localStorage.getItem(CHART_OPTIONS_KEY) || "{}");
    if (stored.fill === false && stored.area === undefined) {
      Object.assign(stored, { area: false, spread: false, bands: false, zones: false });
    }
    delete stored.fill;
    Object.assign(values, stored);
  } catch (error) {
    console.warn("metabox: chart options ignored", error);
  }
  return values;
})();

// NOTE: The rows of Market Watch read the times of their highlight from the root element (desk.css):
// how long a changed quote stays lit and how long it fades. A fade of 0 s is one step.
function applyHighlight() {
  const root = document.documentElement;
  const hold = speedTime(FLASH_TIMES, "flashSpeed", "flashHold");
  const fade = speedTime(FLASH_TIMES, "flashSpeed", "flashFade");
  root.style.setProperty("--flash-hold", `${hold}s`);
  root.style.setProperty("--flash-fade", `${Math.max(fade, FLASH_LEAST)}s`);
  root.dataset.quoteHighlight = hold + fade > 0 ? "on" : "off";
}

// NOTE: The time of one animation by its speed: a share of the time of Slow, or the time of the slider for
// Custom. A share is taken to the step of its slider.
function speedTime(times, option, name) {
  const [, , , slow, limit, step] = times.find((entry) => entry[0] === name);
  const value = Number(chartOptions[name]);
  if (chartOptions[option] === "custom") {
    return Number.isFinite(value) ? Math.min(Math.max(value, 0), limit) : CHART_OPTION_DEFAULTS[name];
  }
  const speed = ANIMATION_SPEEDS.find((entry) => entry[0] === chartOptions[option]) || ANIMATION_SPEEDS[2];
  return Number((Math.round(slow * speed[2] / step) * step).toFixed(3));
}

// NOTE: The speed of a chart is Off while the switch Animation of the chart menu is off.
function chartSpeed() {
  return chartOptions.animation ? chartOptions.animationSpeed : "off";
}

// NOTE: Custom starts from the times of the speed it replaces. Off of a chart is the switch Animation.
function chooseSpeed(times, option, value) {
  if (value === "custom") {
    for (const [name] of times) {
      chartOptions[name] = speedTime(times, option, name);
    }
  }
  if (option === "animationSpeed" && value === "off") {
    setChartOption("animation", false);
    return;
  } else if (option === "animationSpeed") {
    chartOptions.animation = true;
  }
  setChartOption(option, value);
}

// NOTE: How many times farther than the mouse a drag moves the time scale of a chart, 1 to DRAG_MOST.
function dragMultiplier() {
  const value = Math.round(Number(chartOptions.dragMultiplier));
  return Number.isFinite(value) ? Math.min(Math.max(value, 1), DRAG_MOST) : CHART_OPTION_DEFAULTS.dragMultiplier;
}

// NOTE: A chart is dragged by this code, not by the `inside` zoom of ECharts: the time scale moves by the
// way of the mouse times the drag multiplier, 1 is the way of the mouse itself. As in ECharts a drag starts
// with the left button inside a plot (`plots()` gives their rectangles), the window keeps its width, stops
// at an end of the axis and is set in percent ("Follow the Latest Price"). The moves of one frame make one
// shift.
function dragWindow(chart, plots) {
  const zr = chart.getZr();
  let last = null;
  let way = 0;
  let frame = 0;
  const shift = () => {
    frame = 0;
    const zoom = chart.isDisposed() ? null : chart.getModel().getComponent("dataZoom", 0);
    const [start, end] = (zoom && zoom.getPercentRange()) || [];
    const offset = Math.min(Math.max(-way * (end - start) * dragMultiplier(), -start), 100 - end);
    way = 0;
    if (Number.isFinite(offset) && offset !== 0) {
      chart.dispatchAction({ type: "dataZoom", start: start + offset, end: end + offset });
    }
  };
  zr.on("mousedown", (event) => {
    const plot = event.event.button > 0 ? null :
      plots().find((rect) => rect.contain(event.offsetX, event.offsetY));
    last = plot ? { x: event.offsetX, width: plot.width } : null;
  });
  zr.on("mousemove", (event) => {
    if (!last || event.gestureEvent === "pinch") {
      return;
    } else if (event.event.buttons === 0) {
      last = null;
      return;
    }
    way += (event.offsetX - last.x) / last.width;
    last.x = event.offsetX;
    event.event.preventDefault();
    if (!frame) {
      frame = requestAnimationFrame(shift);
    }
  });
  zr.on("mouseup", () => {
    last = null;
  });
}

function animationTime(name) {
  return speedTime(ANIMATION_TIMES, "animationSpeed", name);
}

function animationEasing() {
  const value = chartOptions.animationEasing;
  return ANIMATION_EASINGS.some((entry) => entry[0] === value) ? value : CHART_OPTION_DEFAULTS.animationEasing;
}

function robotChoices() {
  try {
    const kept = JSON.parse(localStorage.getItem(CHART_ROBOT_KEY) || "null");
    return kept && typeof kept === "object" ? kept : {};
  } catch (error) {
    return {};
  }
}

function chartStore(key, value) {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch (error) {
    return;
  }
}

function setChartOption(name, value) {
  chartOptions[name] = value;
  chartStore(CHART_OPTIONS_KEY, chartOptions);
  if (name === "flashHold" || name === "flashFade" || name === "flashSpeed") {
    applyHighlight();
    return;
  } else if (name === "dragMultiplier") {
    return;
  }
  eachView("chart", (view) => view.syncOptions());
}

function resetChartOptions() {
  Object.assign(chartOptions, CHART_OPTION_DEFAULTS, { muted: [] });
  chartStore(CHART_OPTIONS_KEY, chartOptions);
  applyHighlight();
  eachView("chart", (view) => view.syncOptions());
}

applyHighlight();

function muteSource(source, muted) {
  const list = chartOptions.muted.filter((item) => item !== source);
  setChartOption("muted", muted ? [...list, source] : list);
}

function emptySeries(count) {
  return new Float64Array(count).fill(NaN);
}

// NOTE: A source without records has every field of the source of a chart (see ChartStudy.prepare): an indicator
// may read any of them, a robot reads the times even when there are none.
function emptySource() {
  return { count: 0, candles: false, data: EMPTY_SERIES, digits: 0, timeframe: "", point: 1, interval: 0,
    time: EMPTY_SERIES, x: EMPTY_SERIES, open: EMPTY_SERIES, high: EMPTY_SERIES, low: EMPTY_SERIES,
    close: EMPTY_SERIES, top: EMPTY_SERIES, bottom: EMPTY_SERIES };
}

function firstValid(values) {
  let index = 0;
  while (index < values.length && Number.isNaN(values[index])) {
    index++;
  }
  return index;
}

function smaOf(values, period) {
  const result = emptySeries(values.length);
  const start = firstValid(values);
  let sum = 0;
  for (let index = start; index < values.length; index++) {
    sum += values[index] - (index - start >= period ? values[index - period] : 0);
    if (index - start >= period - 1) {
      result[index] = sum / period;
    }
  }
  return result;
}

function emaOf(values, period, warm = true) {
  const result = emptySeries(values.length);
  const start = firstValid(values);
  const factor = 2 / (period + 1);
  let value = values[start];
  for (let index = start; index < values.length; index++) {
    value += (values[index] - value) * factor;
    if (!warm || index - start >= period - 1) {
      result[index] = value;
    }
  }
  return result;
}

function deviationOf(values, period) {
  const result = emptySeries(values.length);
  let sum = 0;
  let squares = 0;
  for (let index = 0; index < values.length; index++) {
    const leaving = index >= period ? values[index - period] : 0;
    sum += values[index] - leaving;
    squares += values[index] * values[index] - leaving * leaving;
    if (index >= period - 1) {
      const mean = sum / period;
      result[index] = Math.sqrt(Math.max(0, squares / period - mean * mean));
    }
  }
  return result;
}

function extremeOf(values, period, pick) {
  const result = emptySeries(values.length);
  for (let index = period - 1; index < values.length; index++) {
    let value = values[index];
    for (let offset = 1; offset < period; offset++) {
      value = pick(value, values[index - offset]);
    }
    result[index] = value;
  }
  return result;
}

function rsiOf(values, period) {
  const result = emptySeries(values.length);
  let gain = 0;
  let loss = 0;
  for (let index = 1; index < values.length; index++) {
    const change = values[index] - values[index - 1];
    const up = Math.max(change, 0);
    const down = Math.max(-change, 0);
    if (index <= period) {
      gain += up / period;
      loss += down / period;
    } else {
      gain = (gain * (period - 1) + up) / period;
      loss = (loss * (period - 1) + down) / period;
    }
    if (index >= period) {
      result[index] = loss === 0 ? 100 : 100 - 100 / (1 + gain / loss);
    }
  }
  return result;
}

function atrOf(source, period) {
  const result = emptySeries(source.count);
  let value = 0;
  for (let index = 1; index < source.count; index++) {
    const range = Math.max(source.high[index], source.close[index - 1]) -
      Math.min(source.low[index], source.close[index - 1]);
    value = index <= period ? value + range / period : (value * (period - 1) + range) / period;
    if (index >= period) {
      result[index] = value;
    }
  }
  return result;
}

function formatPeriod(period) {
  return period < 10 ? period.toFixed(1) : String(Math.round(period));
}

// NOTE: A duration typed by the user in milliseconds: "90s", "2m", "1h30m", "2 hours", "3d", or a timeframe
// name ("m15", "h4", "mn1"). A month is 30 days. Zero when the text is not a duration of a second or more.
function parseDuration(text) {
  const value = String(text || "").trim().toLowerCase();
  const frame = /^(mn|[smhdw])(\d+)$/.exec(value);
  if (frame) {
    return DURATION_UNITS[frame[1]] * Number(frame[2]) * 1000;
  }
  let result = 0;
  let rest = value;
  for (const [token, amount, unit] of value.matchAll(/(\d+(?:\.\d+)?)\s*([a-z]+)/g)) {
    const seconds = DURATION_UNITS[unit] || DURATION_UNITS[unit.replace(/s$/, "")];
    if (!seconds) {
      return 0;
    }
    result += Number(amount) * seconds * 1000;
    rest = rest.replace(token, "");
  }
  return rest.trim() === "" && result >= 1000 ? result : 0;
}

function formatDuration(millis) {
  const seconds = millis / 1000;
  const short = (value) => value < 10 ? value.toFixed(1).replace(/\.0$/, "") : String(Math.round(value));
  for (const [unit, size] of [["d", 86400], ["h", 3600], ["min", 60]]) {
    if (seconds >= size) {
      return `${short(seconds / size)} ${unit}`;
    }
  }
  return `${short(seconds)} s`;
}

// NOTE: The window of a spectrum: the bars on the screen, or the last `duration` of trading time that ends at
// the right edge of the screen. Pauses do not count: a tick chart measures on its packed time axis, a candle
// chart counts bars of its timeframe. `step` is the trading time of one sample, `cut` says that the loaded
// history is shorter than the window.
function spectrumWindow(source, frame, inputs) {
  const [shown, last] = frame || [0, source.count - 1];
  const duration = inputs.window === SPECTRUM_CUSTOM ? parseDuration(inputs.custom) :
    inputs.window > 0 ? parseDuration(SPECTRUM_WINDOWS[inputs.window]) : 0;
  const result = { first: shown, last, duration, step: 0, cut: false };
  if (last < 0) {
    return result;
  }
  if (duration > 0 && source.candles) {
    const bars = Math.round(duration / (source.interval || duration));
    result.first = Math.max(0, last - bars);
    result.cut = last - bars < 0;
  } else if (duration > 0) {
    result.first = Math.min(last, TimeGaps.below(source.x, source.x[last] - duration));
    result.cut = result.first === 0 && source.x[last] - source.x[0] < duration;
  }
  const length = result.last - result.first;
  result.step = length <= 0 ? 0 : source.candles && source.interval ? source.interval :
    ((source.candles ? source.time : source.x)[result.last] - (source.candles ? source.time :
      source.x)[result.first]) / length;
  return result;
}

// NOTE: The amplitude spectrum of the window. The line through the first and the last price is taken away
// first, so the trend does not cover the spectrum. A long window is averaged down to SPECTRUM_SAMPLES points,
// a Hann window keeps the waves between whole harmonics from leaking. The spectrum is sampled at `points`
// frequencies from 1 to `top` waves per window: the period of the frequency f is length / f bars.
// With `moments` (a tick chart) the samples stand at their real places in time: a price holds until the
// next tick, the window is cut into even cells of time and a cell takes the mean of the prices by the time
// each of them held. Ticks of one moment weigh nothing, a long pause weighs as long as it lasted.
function spectrumOf(values, first, last, harmonics, points, moments) {
  const size = last - first + 1;
  const length = size - 1;
  const samples = Math.min(length, SPECTRUM_SAMPLES);
  const top = Math.min(harmonics, Math.floor(samples / 2));
  const result = { first, last, size, length, top, slope: 0, amplitude: new Float64Array(0) };
  if (first < 0 || size < FOURIER_LEAST || top < 2) {
    return result;
  }
  result.slope = (values[last] - values[first]) / length;
  const residual = new Float64Array(samples);
  const counts = new Float64Array(samples);
  const span = moments ? moments[last] - moments[first] : 0;
  for (let index = 0; index < length && !(span > 0); index++) {
    const bin = Math.floor(index * samples / length);
    residual[bin] += values[first + index] - values[first] - result.slope * index;
    counts[bin]++;
  }
  for (let index = 0; index < length && span > 0; index++) {
    const start = (moments[first + index] - moments[first]) / span * samples;
    const end = Math.min(samples, (moments[first + index + 1] - moments[first]) / span * samples);
    for (let bin = Math.min(samples - 1, Math.floor(start)); bin < end; bin++) {
      const share = Math.min(end, bin + 1) - Math.max(start, bin);
      if (share > 0) {
        residual[bin] += (values[first + index] - values[first] - (values[last] - values[first]) *
          (bin + 0.5) / samples) * share;
        counts[bin] += share;
      }
    }
  }
  let weights = 0;
  for (let index = 0; index < samples; index++) {
    const weight = 0.5 - 0.5 * Math.cos(2 * Math.PI * index / samples);
    residual[index] = counts[index] > 0 ? residual[index] / counts[index] * weight : 0;
    weights += weight;
  }
  result.amplitude = new Float64Array(points);
  for (let point = 0; point < points; point++) {
    const frequency = top ** (point / (points - 1));
    const step = 2 * Math.PI * frequency / samples;
    const turnCos = Math.cos(step);
    const turnSin = Math.sin(step);
    let cos = 1;
    let sin = 0;
    let real = 0;
    let imaginary = 0;
    for (let index = 0; index < samples; index++) {
      real += residual[index] * cos;
      imaginary += residual[index] * sin;
      const next = cos * turnCos - sin * turnSin;
      sin = sin * turnCos + cos * turnSin;
      cos = next;
    }
    result.amplitude[point] = 2 * Math.hypot(real, imaginary) / weights;
  }
  return result;
}

// NOTE: Low-pass filters of the price. The poles of an analog prototype with the cut-off at 1 rad/s (-3 dB)
// are moved to the cut-off of the picked period and turned into digital sections by the bilinear transform.
// The price runs through the sections forward and backward: the line has no lag (and the cut-off falls to
// -6 dB). The ends are padded with the price mirrored around its first and last value.
function besselPoles(order) {
  const coefficients = [];
  for (let power = 0; power <= order; power++) {
    coefficients.push(factorial(2 * order - power) / (2 ** (order - power) * factorial(power) *
      factorial(order - power)));
  }
  const roots = [];
  for (let index = 0; index < order; index++) {
    roots.push([0.4 * Math.cos(2.1 * index + 0.3) - 0.9, 0.9 * Math.sin(2.1 * index + 0.3)]);
  }
  for (let round = 0; round < 500; round++) {
    for (let index = 0; index < order; index++) {
      let value = [coefficients[order], 0];
      for (let power = order - 1; power >= 0; power--) {
        value = complexAdd(complexMultiply(value, roots[index]), [coefficients[power], 0]);
      }
      let divisor = [coefficients[order], 0];
      for (let other = 0; other < order; other++) {
        if (other !== index) {
          divisor = complexMultiply(divisor, complexAdd(roots[index], [-roots[other][0], -roots[other][1]]));
        }
      }
      const step = complexDivide(value, divisor);
      roots[index] = [roots[index][0] - step[0], roots[index][1] - step[1]];
    }
  }
  const gain = (frequency) => {
    let result = 1;
    for (const root of roots) {
      result *= Math.hypot(root[0], root[1]) / Math.hypot(root[0], frequency - root[1]);
    }
    return result;
  };
  let low = 0;
  let high = 10;
  for (let round = 0; round < 100; round++) {
    const middle = (low + high) / 2;
    if (gain(middle) > Math.SQRT1_2) {
      low = middle;
    } else {
      high = middle;
    }
  }
  return roots.map((root) => [root[0] / low, root[1] / low]);
}

function butterworthPoles(order) {
  const result = [];
  for (let index = 0; index < order; index++) {
    const angle = Math.PI * (2 * index + order + 1) / (2 * order);
    result.push([Math.cos(angle), Math.sin(angle)]);
  }
  return result;
}

function chebyshevPoles(order) {
  const epsilon = Math.sqrt(10 ** (CHEBYSHEV_RIPPLE / 10) - 1);
  const spread = Math.asinh(1 / epsilon) / order;
  const scale = Math.cosh(Math.acosh(1 / epsilon) / order);
  const result = [];
  for (let index = 0; index < order; index++) {
    const angle = Math.PI * (2 * index + 1) / (2 * order);
    result.push([-Math.sinh(spread) * Math.sin(angle) / scale, Math.cosh(spread) * Math.cos(angle) / scale]);
  }
  return result;
}

function factorial(count) {
  let result = 1;
  for (let index = 2; index <= count; index++) {
    result *= index;
  }
  return result;
}

function complexAdd(left, right) {
  return [left[0] + right[0], left[1] + right[1]];
}

function complexMultiply(left, right) {
  return [left[0] * right[0] - left[1] * right[1], left[0] * right[1] + left[1] * right[0]];
}

function complexDivide(left, right) {
  const size = right[0] * right[0] + right[1] * right[1];
  return [(left[0] * right[0] + left[1] * right[1]) / size, (left[1] * right[0] - left[0] * right[1]) / size];
}

// NOTE: Sections [b0, b1, b2, a1, a2] with the gain of 1 at zero frequency; a real pole gives a section of
// the first order (b2 = a2 = 0).
function lowPassSections(family, order, period) {
  const poles = FILTER_POLES[family](order);
  const warped = 2 * Math.tan(Math.PI / period);
  const result = [];
  for (const pole of poles) {
    if (pole[1] < -1e-9) {
      continue;
    }
    const real = pole[0] * warped;
    if (Math.abs(pole[1]) <= 1e-9) {
      const base = 2 - real;
      result.push([-real / base, -real / base, 0, (-real - 2) / base, 0]);
    } else {
      const imaginary = pole[1] * warped;
      const square = real * real + imaginary * imaginary;
      const base = 4 - 4 * real + square;
      result.push([square / base, 2 * square / base, square / base, (2 * square - 8) / base,
        (4 + 4 * real + square) / base]);
    }
  }
  return result;
}

function lowPass(values, family, order, period) {
  const count = values.length;
  const result = emptySeries(count);
  if (count < 2 || !(period > 2)) {
    return result;
  }
  const sections = lowPassSections(family, order, period);
  const pad = Math.min(count - 1, Math.ceil(period * FILTER_PAD));
  const signal = new Float64Array(count + 2 * pad);
  for (let index = 0; index < pad; index++) {
    signal[index] = 2 * values[0] - values[pad - index];
    signal[pad + count + index] = 2 * values[count - 1] - values[count - 2 - index];
  }
  signal.set(values, pad);
  for (const backward of [false, true]) {
    for (const [b0, b1, b2, a1, a2] of sections) {
      const start = signal[backward ? signal.length - 1 : 0];
      let first = start * (1 - b0);
      let second = start * (b2 - a2);
      for (let step = 0; step < signal.length; step++) {
        const index = backward ? signal.length - 1 - step : step;
        const input = signal[index];
        const output = b0 * input + first;
        first = b1 * input - a1 * output + second;
        second = b2 * input - a2 * output;
        signal[index] = output;
      }
    }
  }
  result.set(signal.subarray(pad, pad + count));
  return result;
}

function toneOf(values) {
  const result = new Float64Array(values.length);
  for (let index = 0; index < values.length; index++) {
    const value = values[index];
    const growing = index === 0 || Number.isNaN(values[index - 1]) || Math.abs(value) >= Math.abs(values[index - 1]);
    result[index] = (value >= 0 ? 1 : -1) * (growing ? 2 : 1);
  }
  return result;
}

function line(name, values, extra) {
  return { kind: "line", name, values, ...extra };
}

const FILTER_POLES = [besselPoles, butterworthPoles, chebyshevPoles];

const INDICATORS = [
  { key: "sma", short: "SMA", title: "Simple Moving Average", group: "price", format: "price",
    about: "The average of the last N prices. Rising parts take the up color, falling parts the down color.",
    inputs: [["period", "Period", 20, 2, 2000, 1]],
    compute: (source, inputs) => ({ parts: [line("SMA", smaOf(source.close, inputs.period), { colored: true })] }) },
  { key: "ema", short: "EMA", title: "Exponential Moving Average", group: "price", format: "price",
    about: "An average that follows fresh prices faster than the simple one.",
    inputs: [["period", "Period", 50, 2, 2000, 1]],
    compute: (source, inputs) => ({ parts: [line("EMA", emaOf(source.close, inputs.period), { colored: true })] }) },
  { key: "bands", short: "BB", title: "Bollinger Bands", group: "price", format: "price",
    about: "A middle average with a band of N standard deviations around it. The band is filled.",
    inputs: [["period", "Period", 20, 2, 2000, 1], ["deviation", "Deviations", 2, 0.5, 6, 0.5]],
    compute: (source, inputs) => {
      const middle = smaOf(source.close, inputs.period);
      const spread = deviationOf(source.close, inputs.period);
      return { parts: [{ kind: "band", name: "Band", values: middle.map((value, index) => value -
        inputs.deviation * spread[index]), upper: middle.map((value, index) => value + inputs.deviation *
        spread[index]) }, line("Middle", middle, { colored: true })] };
    } },
  { key: "channel", short: "DC", title: "Donchian Channel", group: "price", format: "price",
    about: "The highest high and the lowest low of the last N bars.",
    inputs: [["period", "Period", 20, 2, 500, 1]],
    compute: (source, inputs) => ({ parts: [{ kind: "band", name: "Channel",
      values: extremeOf(source.low, inputs.period, Math.min),
      upper: extremeOf(source.high, inputs.period, Math.max) }] }) },
  { key: "rsi", short: "RSI", title: "Relative Strength Index", group: "pane", format: "number",
    about: "The strength of rises against falls, from 0 to 100. Above 70 is overbought, below 30 is oversold.",
    inputs: [["period", "Period", 14, 2, 500, 1]], levels: [30, 70], bounds: [0, 100], zone: [30, 70],
    compute: (source, inputs) => ({ parts: [line("RSI", rsiOf(source.close, inputs.period), { colored: true })] }) },
  { key: "macd", short: "MACD", title: "MACD", group: "pane", format: "price",
    about: "The difference of two averages with its signal line. The histogram grows from zero: bright bars " +
      "are growing, pale bars are fading.",
    inputs: [["fast", "Fast", 12, 2, 500, 1], ["slow", "Slow", 26, 3, 1000, 1], ["signal", "Signal", 9, 2, 500, 1]],
    levels: [0],
    compute: (source, inputs) => {
      const fast = emaOf(source.close, inputs.fast);
      const slow = emaOf(source.close, inputs.slow);
      const main = slow.map((value, index) => fast[index] - value);
      const signal = emaOf(main, inputs.signal);
      const histogram = main.map((value, index) => value - signal[index]);
      return { parts: [{ kind: "bars", name: "Histogram", values: histogram, tone: toneOf(histogram) },
        line("MACD", main, { color: 2 }), line("Signal", signal, { color: 3 })] };
    } },
  { key: "momentum", short: "MOM", title: "Momentum", group: "pane", format: "price",
    about: "The price now minus the price N bars ago, as bars that grow up or down from zero.",
    inputs: [["period", "Period", 10, 1, 500, 1]], levels: [0],
    compute: (source, inputs) => {
      const values = emptySeries(source.count);
      for (let index = inputs.period; index < source.count; index++) {
        values[index] = source.close[index] - source.close[index - inputs.period];
      }
      return { parts: [{ kind: "bars", name: "Momentum", values, tone: toneOf(values) }] };
    } },
  { key: "range", short: "RNG", title: "Bar Range", group: "pane", format: "points",
    about: "High minus low of every bar in points (the spread for ticks). Bars are painted by the direction " +
      "of the price.",
    inputs: [], levels: [],
    compute: (source) => {
      const values = new Float64Array(source.count);
      const tone = new Float64Array(source.count);
      for (let index = 0; index < source.count; index++) {
        values[index] = (source.top[index] - source.bottom[index]) / source.point;
        tone[index] = source.close[index] >= source.open[index] ? 2 : -2;
      }
      return { parts: [{ kind: "bars", name: "Range", values, tone }] };
    } },
  { key: "spectrum", short: "FT", title: "Fourier Spectrum of the Window", group: "pane", format: "decibel",
    windowed: true, bounds: [SPECTRUM_FLOOR, 0], brief: 1,
    about: "The amplitude spectrum of the price in the window, in dB: long waves on the left, short ones on " +
      "the right. A click on a frequency puts a low-pass filter of that period on the price, one more click " +
      "takes it away.",
    inputs: [["window", "Window", 0, 0, SPECTRUM_CUSTOM, 1, SPECTRUM_WINDOWS], ["custom", "Custom window", "1h",
      { parse: parseDuration, when: (inputs) => inputs.window === SPECTRUM_CUSTOM, replaces: "window",
        hint: "2m, 1h30m, 3d" }], ["harmonics", "Waves", 64, 4, 512, 1], ["family", "Filter", 0, 0,
      FILTER_FAMILIES.length - 1, 1, FILTER_FAMILIES], ["order", "Order", 2, 1, 8, 1]],
    compute: (source, inputs, frame, state) => {
      const window = spectrumWindow(source, frame, inputs);
      const spectrum = spectrumOf(source.close, window.first, window.last, inputs.harmonics, Math.max(2,
        Math.min(window.last - window.first + 1, SPECTRUM_POINTS)), source.candles ? null : source.x);
      const periodText = (period) => window.step > 0 ? formatDuration(period * window.step) :
        formatPeriod(period);
      const points = spectrum.amplitude.length;
      const values = emptySeries(points);
      const frequencyAt = (place) => spectrum.top ** place;
      let loudest = 0;
      for (const amplitude of spectrum.amplitude) {
        loudest = Math.max(loudest, amplitude);
      }
      for (let point = 0; point < points; point++) {
        values[point] = Math.max(SPECTRUM_FLOOR, 20 * Math.log10(spectrum.amplitude[point] / loudest));
      }
      const unit = source.candles ? "bars" : "ticks";
      const labels = [];
      for (let tick = 0; points > 0 && tick < SPECTRUM_TICKS; tick++) {
        const place = tick / (SPECTRUM_TICKS - 1);
        labels.push([place, 0, periodText(spectrum.length / frequencyAt(place)), 0]);
      }
      if (points > 0 && state && state.period > 0) {
        const place = Math.log(spectrum.length / state.period) / Math.log(spectrum.top);
        if (place >= 0 && place <= 1) {
          labels.push([place, 0, periodText(state.period), 1]);
        }
      }
      const cut = window.cut ? `, window cut to ${formatDuration(window.step * spectrum.length)}` : "";
      const detail = (place) => {
        const period = spectrum.length / frequencyAt(place);
        return `Period under the cursor: ${periodText(period)}${window.step > 0 ?
          ` (${formatPeriod(period)} ${unit})` : ""}${cut}`;
      };
      const inside = (place) => place >= 0 && place <= 1 && points > 0;
      const short = window.duration > 0 && points === 0;
      return { still: true, parts: [line("Amplitude", values, { area: true })], labels, spectrum, frequencyAt,
        note: (place) => inside(place) ? periodText(spectrum.length / frequencyAt(place)) :
          short ? "window too short" : "",
        detail: (place) => inside(place) ? detail(place) : short ? "The window is too short: " +
          `${window.last - window.first + 1} of ${FOURIER_LEAST} ${unit}` : "" };
    },
    click: (point, state, inputs, result) => {
      if (!(point.place >= 0 && point.place <= 1) || result.spectrum.amplitude.length === 0) {
        return state;
      }
      const period = result.spectrum.length / result.frequencyAt(point.place);
      return state && Math.abs(state.period - period) <= period * SPECTRUM_SAME ? null : { period };
    },
    atop: (source, inputs, frame, state) => ({ parts: [line("Filter", lowPass(source.close, inputs.family,
      inputs.order, state.period), { style: { width: 2 } })] }) },
  { key: "atr", short: "ATR", title: "Average True Range", group: "pane", format: "price",
    about: "The average size of a bar with gaps: how far the price usually moves.",
    inputs: [["period", "Period", 14, 2, 500, 1]],
    compute: (source, inputs) => ({ parts: [line("ATR", atrOf(source, inputs.period))] }) },
];
const INDICATOR_GROUPS = { price: "On the price", pane: "In a pane below" };

function indicatorOf(key) {
  return INDICATORS.find((item) => item.key === key) || ROBOT_INDICATORS.get(key);
}

// NOTE: A robot draws its own lines on the chart of its symbol: what it looks at when it decides (see
// desk.chartPlots). Every group of them is an indicator without inputs that the chart adds by itself
// and takes away with the robot. A single line over the prices is colored by its direction.
const ROBOT_INDICATORS = new Map();

function robotIndicator(group) {
  let indicator = ROBOT_INDICATORS.get(group.id);
  if (!indicator) {
    indicator = { key: group.id, robot: true, inputs: [],
      compute: (source) => indicator.still ? robotPicture(indicator.plots) : robotLines(source, indicator.plots) };
    ROBOT_INDICATORS.set(group.id, indicator);
  }
  const spectra = group.spectra || [];
  const curves = group.curves || [];
  const elements = robotElements(group);
  const titles = elements.map((entry) => entry.title).join(", ");
  // NOTE: A pane of spectra or of curves alone is a still picture across its width (see robotPicture): in dB
  // while one of its spectra is on, in prices when only its curves are.
  const still = !!group.pane && (spectra.length > 0 || curves.length > 0 && group.lines.length === 0);
  const shown = robotFilter(group);
  const decibels = still && spectra.some((entry) => shown(entry.key));
  const program = group.program || "";
  const scheme = program.startsWith("scheme:") ? "scheme" : program.startsWith("standard:") ? "standard" : "";
  const schemeName = scheme === "scheme" ? program.slice("scheme:".length) : group.name;
  // NOTE: The chip of a robot tells whose lines these are and what they are: the name of the robot (a robot
  // that runs a scheme has the mark of the scheme before it) and, in a pane, the title of the pane.
  return Object.assign(indicator, { plots: group, elements, still, short: group.pane ?
    `${group.name} · ${group.pane}` : group.name,
  scheme, schemeName, title: group.pane ? `${group.name}: ${group.pane}` : `${group.name}: lines over the prices`,
  group: group.pane ? "pane" : "price", format: decibels ? "decibel" : still ? "price" : group.format,
  bounds: decibels ? [SPECTRUM_FLOOR, 0] : undefined,
  about: (still ? `The last picture of the robot across the pane: ${titles}. ${spectra.length > 0 ?
    "The spectra are in dB below the loudest wave, the curves are fitted to the height of the pane; the " +
    "dashed line is the period of its filter." : "The curves are in prices, the oldest point on the left."}` :
    `Drawn by the robot: ${titles}${(group.zones || []).length > 0 ?
      "; its window is the brighter stretch of its band, or a shaded stretch of the prices" : ""}.`) +
    (scheme ? ` The robot runs the ${scheme === "standard" ? "standard " : ""}scheme “${schemeName}”.` : "") +
    (elements.length > 1 ? " Its elements are switched on and off by the button of the layers." : "") });
}

// NOTE: The elements of a group of a robot that are switched on and off one by one, in the order of their
// colors: its lines (a band with the line it fills up to, by the titles of both) or its spectra, then its curves.
function robotElements(group) {
  const fills = new Map(group.lines.filter((plot) => plot.fill).map((plot) => [plot.fill, plot]));
  const lines = group.spectra ? group.spectra.map((plot) => ({ key: plot.key, title: plot.title, kind: "spectrum" })) :
    group.lines.filter((plot) => !plot.fill).map((plot) => fills.has(plot.key) ? { key: plot.key,
      title: `${fills.get(plot.key).title} – ${plot.title}`, kind: "band" } :
      { key: plot.key, title: plot.title, kind: "line" });
  return [...lines, ...(group.curves || []).map((curve) => ({ key: curve.last.key, title: curve.title,
    kind: "curve" })), ...(group.marks || []).map((plot) => ({ key: plot.key, title: plot.title, kind: "mark" }))];
}

// NOTE: Which elements of a robot are on. A chart block of a scheme keeps its switch in the scheme (its setting
// Shown, see synapse.shownOf); the other elements, the standard schemes among them, keep theirs in this browser
// with the choices of the robot (`off`).
function robotFilter(group) {
  const scheme = synapse.shownOf(group.program || "");
  const off = new Set((robotChoices()[group.saved] || {}).off || []);
  return (key) => scheme && scheme.kept.has(key) ? !scheme.off.has(key) : !off.has(key);
}

function robotKept(group, key) {
  const scheme = synapse.shownOf(group.program || "");
  return !!scheme && scheme.kept.has(key);
}

async function setRobotShown(group, key, shown) {
  if (robotKept(group, key)) {
    try {
      await synapse.setShown(group.program, key, shown);
    } catch (error) {
      log(`The scheme of ${group.name} is not saved: ${error.message}`, "error");
    }
  } else {
    const kept = robotChoices();
    const choice = kept[group.saved] || {};
    const off = new Set(choice.off || []);
    if (shown) {
      off.delete(key);
    } else {
      off.add(key);
    }
    kept[group.saved] = Object.assign({}, choice, { off: [...off] });
    chartStore(CHART_ROBOT_KEY, kept);
  }
  eachView("chart", (view) => view.draw(false));
}

// NOTE: The lines of a robot over time. A line that names another one to fill up to (`fill`) makes a
// band with it: the space between the two is filled along the whole length, the window of the robot
// (its area) in another color. A single line that is not a band is colored by its direction. An element
// that is off keeps its color for when it is on again.
function robotLines(source, plots) {
  const shown = robotFilter(plots);
  const fills = new Map(plots.lines.filter((plot) => plot.fill).map((plot) => [plot.fill, plot]));
  const lines = plots.lines.filter((plot) => !plot.fill);
  const single = lines.filter((plot) => !fills.has(plot.key)).length === 1;
  const zones = (plots.zones || []).map(robotZone);
  // NOTE: A mark keeps the color of its element (see robotElements): after the lines and the curves.
  const marks = (plots.marks || []).map((plot, index) => [robotZone(plot), plot.title, plots.lines.filter((line) =>
    !line.fill).length + (plots.curves || []).length + index, plot.key])
    .filter(([stretch, title, color, key]) => stretch && shown(key));
  const values = (plot) => robotValues(source, plot, plots.clock);
  const parts = [];
  lines.forEach((plot, index) => {
    if (shown(plot.key)) {
      parts.push(fills.has(plot.key) ? { kind: "band", name: "Band", values: values(plot),
        upper: values(fills.get(plot.key)), color: index, window: zones.find(Boolean) || null } :
        line(plot.title, values(plot), { color: index, colored: !plots.pane && single }));
    }
  });
  (plots.curves || []).forEach((curve, index) => {
    if (shown(curve.last.key)) {
      parts.push(line(curve.title, robotCurve(source, curve.last), { color: lines.length + index,
        style: RESTORED_STYLE, halo: RESTORED_HALO, over: true, apart: true }));
    }
  });
  return { parts, zones, marks };
}

// NOTE: The color of an element of a robot: the color of the robot moved on by the place of the element. An
// element that must not be taken for the price (`apart`: a restored price over the prices) moves on while its color
// is near the color of a line of the price: the bid and the ask of the palette are colors of the robots too.
function elementColor(item, place, apart, colors) {
  let index = item.color + place;
  const near = (color) => [colors.bid, colors.ask, colors.mid].some((price) => colorsNear(color, price));
  for (let step = 0; apart && step < STUDY_COLORS.length && near(STUDY_COLORS[index % STUDY_COLORS.length]);
    step++) {
    index++;
  }
  return STUDY_COLORS[index % STUDY_COLORS.length];
}

// NOTE: Two colors are near when their hues are less than RESTORED_HUE degrees apart, two grays (or a gray and a
// color) when they are less than RESTORED_GRAY apart in RGB. A color that is not known is near none.
function colorsNear(color, other) {
  const [one, two] = [color, other].map((text) => {
    const rgb = parseColor(text);
    if (!rgb) {
      return null;
    }
    const [red, green, blue] = rgb.map((value) => value / 255);
    const high = Math.max(red, green, blue);
    const chroma = high - Math.min(red, green, blue);
    const sector = chroma === 0 ? 0 : high === red ? ((green - blue) / chroma + 6) % 6 :
      high === green ? (blue - red) / chroma + 2 : (red - green) / chroma + 4;
    return { rgb, hue: sector * 60, gray: chroma < 0.2 };
  });
  if (!one || !two) {
    return false;
  } else if (one.gray || two.gray) {
    return Math.hypot(...one.rgb.map((value, channel) => value - two.rgb[channel])) < RESTORED_GRAY;
  }
  const turn = Math.abs(one.hue - two.hue);
  return Math.min(turn, 360 - turn) < RESTORED_HUE;
}

// NOTE: A curve of a robot is a whole line for one moment: its values lie evenly in time over the `span`
// that ends at `time`. The chart draws the last curve of the robot: what it has at its last tick.
function robotCurve(source, shown) {
  const result = emptySeries(source.count);
  const levels = shown.levels;
  const last = levels.length - 1;
  if (last < 1 || !(shown.span > 0)) {
    return result;
  }
  const start = shown.time - shown.span;
  for (let index = TimeGaps.below(source.time, start); index < source.count && source.time[index] <= shown.time;
    index++) {
    const place = (source.time[index] - start) / shown.span * last;
    const below = Math.min(last - 1, Math.floor(place));
    result[index] = shown.base + levels[below] + (levels[below + 1] - levels[below]) * (place - below);
  }
  return result;
}

// NOTE: A pane of a robot with spectra or curves is a still picture (see stillPlaces) of what the robot has at
// its last tick, wherever the chart is scrolled to: a zoom or a move of the prices does not touch it. Its
// spectra are drawn like the indicator FT: the frequencies from 1 to `top` waves per window of the first
// spectrum that is on lie on a log scale over the width of the pane, the levels are in dB below the loudest
// wave of them all, a spectrum of another window stands at its own periods on that scale. The period the
// first spectrum picked gets a marked label with a line across the pane. The periods are told in time when
// the window covers `span` milliseconds. Its curves lie over the whole width (see robotCurves).
function robotPicture(plots) {
  const shown = robotFilter(plots);
  const spectra = [];
  const curves = [];
  (plots.spectra || []).forEach((entry, index) => shown(entry.key) && spectra.push([entry, index]));
  (plots.curves || []).forEach((curve, index) => shown(curve.last.key) &&
    curves.push([curve.last, (plots.spectra || []).length + index]));
  if (spectra.length === 0 && curves.length === 0) {
    return { still: true, parts: [], labels: [], note: () => "every element is off" };
  }
  const stretch = pictureStretch([...spectra, ...curves].map(([entry]) => entry));
  const windows = robotCurves(curves, spectra.length > 0);
  const inside = (place) => place >= 0 && place <= 1;
  if (spectra.length === 0) {
    return { still: true, stretch, parts: windows.parts, labels: windows.labels,
      note: (place) => inside(place) ? windows.clock(windows.at(place)) : "", detail: () => windows.about };
  }
  const usable = spectra.filter(([entry]) => entry.levels.length > 1 && entry.top > 1);
  if (usable.length === 0) {
    return { still: true, stretch, parts: windows.parts, labels: [], note: () => "no spectrum yet" };
  }
  const main = usable[0][0];
  let loudest = 0;
  for (const [entry] of usable) {
    for (const level of entry.levels) {
      loudest = Math.max(loudest, level);
    }
  }
  const parts = usable.map(([entry, color], order) => {
    const values = emptySeries(entry.levels.length);
    for (let point = 0; point < values.length; point++) {
      values[point] = loudest > 0 ? Math.max(SPECTRUM_FLOOR, 20 * Math.log10(entry.levels[point] / loudest)) :
        SPECTRUM_FLOOR;
    }
    return line(entry.title, values, order === 0 ? { color, area: true } :
      { color, places: spectrumPlaces(main, entry), style: { width: 1.25 } });
  });
  const step = main.span > 0 && main.window > 0 ? main.span / main.window : 0;
  const count = (period) => `${formatPeriod(period)} ${main.unit}`;
  const text = (period) => step > 0 ? formatDuration(period * step) : count(period);
  const frequencyAt = (place) => main.top ** place;
  const labels = [];
  let marked = NaN;
  if (main.picked > 0) {
    marked = Math.min(1, Math.max(0, Math.log(main.window / main.picked) / Math.log(main.top)));
    labels.push([marked, 0, text(main.picked), 1]);
  }
  // NOTE: A label of the scale that would stand under the marked one gives way to it.
  for (let tick = 0; tick < SPECTRUM_TICKS; tick++) {
    const place = tick / (SPECTRUM_TICKS - 1);
    if (!(Math.abs(place - marked) <= ROBOT_LABEL_GAP)) {
      labels.push([place, 0, step > 0 ? text(main.window / frequencyAt(place)) :
        formatPeriod(main.window / frequencyAt(place)), 0]);
    }
  }
  // NOTE: The legend is short: the period under the cursor and the period of the filter. The hint of the
  // values tells the rest: why there is no filter and the window the prices cover.
  const window = step > 0 ? ` · window ${windows.clock(main.time - main.span)}–${windows.clock(main.time)}, ${
    formatDuration(main.span)}, ${count(main.window)}` : "";
  const picked = main.picked > 0 ? `filter ${text(main.picked)}` : "no filter";
  const whole = `${main.picked > 0 ? `filter at the period of ${text(main.picked)}` :
    "no filter: no dip in the spectrum yet, or the smoothing is off"}${window}`;
  return { still: true, stretch, parts: [...parts, ...windows.parts], labels,
    note: (place) => inside(place) ? `${text(main.window / frequencyAt(place))} · ${picked}` : picked,
    detail: (place) => inside(place) ? `Period under the cursor: ${text(main.window / frequencyAt(place))} · ` +
      `${whole}` : whole };
}

// NOTE: The stretch of the prices a still pane is a picture of: from the earliest start of its spectra and curves
// that are on to their latest end ([start, end] in milliseconds), null when none of them tells its span.
function pictureStretch(entries) {
  let start = Infinity;
  let end = -Infinity;
  for (const entry of entries) {
    if (entry.span > 0) {
      start = Math.min(start, entry.time - entry.span);
      end = Math.max(end, entry.time);
    }
  }
  return end > start ? [start, end] : null;
}

// NOTE: The places of the points of a spectrum on the scale of the first one (`main`): by their periods in
// time when both windows tell their spans, else in the units of the windows. The same window: no places,
// the points lie evenly.
function spectrumPlaces(main, entry) {
  const count = entry.levels.length;
  if (entry.top === main.top && entry.window === main.window && entry.span === main.span) {
    return undefined;
  }
  const step = (shown) => shown.span > 0 && shown.window > 0 ? shown.span / shown.window : 0;
  const scale = step(entry) > 0 && step(main) > 0 ? step(entry) / step(main) : 1;
  const result = new Float64Array(count);
  for (let point = 0; point < count; point++) {
    const period = entry.window / entry.top ** (point / (count - 1)) * scale;
    result[point] = Math.log(main.window / period) / Math.log(main.top);
  }
  return result;
}

// NOTE: The curves of a pane ([curve, color]) lie by their times over the whole width of the pane, from the
// earliest start of them to the latest end, the oldest point on the left. Under a spectrum (`fitted`) they
// are fitted together into the height of the pane and the legend tells their real prices; without one they
// are drawn in prices with the times of the stretch under them.
function robotCurves(curves, fitted) {
  let start = Infinity;
  let end = -Infinity;
  let low = Infinity;
  let high = -Infinity;
  for (const [curve] of curves) {
    start = Math.min(start, curve.time - curve.span);
    end = Math.max(end, curve.time);
    for (const level of curve.levels) {
      low = Math.min(low, curve.base + level);
      high = Math.max(high, curve.base + level);
    }
  }
  const width = end > start ? end - start : 1;
  const height = high > low ? high - low : 1;
  const clock = (time) => new Date(time).toISOString().slice(11, 19);
  const at = (place) => start + place * width;
  const parts = curves.map(([curve, color]) => {
    const count = curve.levels.length;
    const prices = emptySeries(count);
    const values = emptySeries(count);
    const places = new Float64Array(count);
    for (let point = 0; point < count; point++) {
      prices[point] = curve.base + curve.levels[point];
      places[point] = (curve.time - curve.span * (1 - point / Math.max(1, count - 1)) - start) / width;
      values[point] = fitted ? SPECTRUM_FLOOR * (WINDOW_EDGE + (1 - 2 * WINDOW_EDGE) * (1 - (prices[point] - low) /
        height)) : prices[point];
    }
    return line(curve.title, values, fitted ? { places, shown: prices, format: "price", color, under: true,
      style: { width: 1.25, opacity: 0.9 } } : { places, color });
  });
  const labels = [];
  for (let tick = 0; curves.length > 0 && !fitted && end > start && tick < SPECTRUM_TICKS; tick++) {
    const place = tick / (SPECTRUM_TICKS - 1);
    labels.push([place, low, clock(at(place)), 0]);
  }
  return { parts, labels, clock, at, about: end > start ? `Curves of ${clock(start)}–${clock(end)}, ${
    formatDuration(end - start)}` : "" };
}

// NOTE: The stretch of time a robot works on now (an area of the robot, see desk.chartPlots): [start, end]
// in milliseconds, null when the robot has told none. A robot tells it with every tick, so the stretch
// ends at its last tick.
function robotZone(zone) {
  const index = zone.time.length - 1;
  const length = index >= 0 ? zone.value[index] : NaN;
  return length >= 0 ? [zone.time[index] - length * 1000, zone.time[index]] : null;
}

// NOTE: A line cut by a stretch of time into two that meet at the first point of the stretch: its values
// inside the stretch and its values outside of it, NaN elsewhere. No stretch: all is outside.
function cutSeries(time, values, stretch) {
  const inside = emptySeries(values.length);
  const outside = emptySeries(values.length);
  let met = false;
  for (let index = 0; index < values.length; index++) {
    const within = !!stretch && time[index] >= stretch[0] && time[index] <= stretch[1];
    inside[index] = within ? values[index] : NaN;
    outside[index] = within && met ? NaN : values[index];
    met = met || within;
  }
  return { inside, outside };
}

// NOTE: The point of a part with places of its own (see robotCurves) that is the nearest to a place of its
// pane; -1 out of the stretch of the part.
function nearestPlace(places, place) {
  const last = places.length - 1;
  const gap = last > 0 ? (places[last] - places[0]) / last : 0;
  if (last < 0 || place < places[0] - gap / 2 || place > places[last] + gap / 2) {
    return -1;
  }
  let low = 0;
  let high = last;
  while (low < high) {
    const middle = (low + high) >> 1;
    if (places[middle] < place) {
      low = middle + 1;
    } else {
      high = middle;
    }
  }
  return low > 0 && place - places[low - 1] < places[low] - place ? low - 1 : low;
}

// NOTE: The places of the points of a still picture across its pane: 0 at the left edge, 1 at the right.
// A still picture (a spectrum) is not a line over time. It has an axis of its own in its pane, so a
// zoom or a move of the prices leaves it where it is.
function stillPlaces(count) {
  const result = new Float64Array(count);
  for (let index = 1; index < count; index++) {
    result[index] = index / (count - 1);
  }
  return result;
}

// NOTE: The value of a line of a robot at every bar: its last point before the end of the bar. A line
// holds its value up to the clock of its terminal; a point that is not a number breaks the line.
function robotValues(source, plot, clock) {
  const result = new Float64Array(source.count).fill(NaN);
  const time = plot.time;
  const value = plot.value;
  let point = 0;
  let last = NaN;
  for (let index = 0; index < source.count && (point < time.length || source.time[index] <= clock); index++) {
    const end = index + 1 < source.count ? source.time[index + 1] : Infinity;
    while (point < time.length && time[point] < end) {
      last = value[point++];
    }
    result[index] = last;
  }
  return result;
}

function packSeries(...columns) {
  const stride = columns.length;
  const count = columns[0].length;
  const result = new Float64Array(count * stride);
  for (let index = 0; index < count; index++) {
    for (let column = 0; column < stride; column++) {
      result[index * stride + column] = columns[column][index];
    }
  }
  return result;
}

// NOTE: A line painted by its direction is two lines: one keeps the rising segments, the other
// the falling ones, the rest of each is a gap.
function splitDirection(x, values) {
  const count = values.length;
  const up = new Float64Array(count * 2);
  const down = new Float64Array(count * 2);
  for (let index = 0; index < count; index++) {
    const rises = index > 0 && values[index] >= values[index - 1];
    const falls = index > 0 && values[index] < values[index - 1];
    const risesNext = index + 1 < count && values[index + 1] >= values[index];
    const fallsNext = index + 1 < count && values[index + 1] < values[index];
    up[index * 2] = x[index];
    down[index * 2] = x[index];
    up[index * 2 + 1] = rises || risesNext ? values[index] : NaN;
    down[index * 2 + 1] = falls || fallsNext ? values[index] : NaN;
  }
  return { up, down };
}

// NOTE: The labels of a pane that has an axis of its own (the periods of a spectrum) stand at its bottom; a
// marked one gets a line across the pane in the color of the indicator.
function labelsRenderer(colors, color) {
  return (params, api) => {
    const area = params.coordSys;
    const place = api.coord([api.value(0), 0])[0];
    const marked = api.value(3) > 0;
    const align = place < area.x + 24 ? "left" : place > area.x + area.width - 24 ? "right" : "center";
    const children = [{ type: "text", silent: true, x: place, y: area.y + area.height - 2,
      style: { text: String(api.value(2)), fill: marked ? color : colors.text, fontSize: 10, fontFamily: colors.mono,
        align, verticalAlign: "bottom", opacity: marked ? 1 : 0.7 } }];
    if (marked) {
      children.push({ type: "line", silent: true, shape: { x1: place, y1: area.y, x2: place, y2: area.y + area.height },
        style: { stroke: color, lineWidth: 1, lineDash: [3, 3] } });
    }
    return { type: "group", children };
  };
}

function barsRenderer(colors, candles) {
  return (params, api) => {
    const value = api.value(1);
    if (Number.isNaN(value)) {
      return null;
    }
    const tone = api.value(2);
    const point = api.coord([api.value(0), value]);
    const zero = api.coord([api.value(0), 0]);
    const width = candles ? Math.max(1, Math.floor(api.size([1, 0])[0] * 0.62)) : 1;
    return { type: "rect", silent: true,
      shape: { x: point[0] - width / 2, y: Math.min(point[1], zero[1]), width,
        height: Math.max(1, Math.abs(zero[1] - point[1])) },
      style: { fill: tone > 0 ? colors.up : colors.down, opacity: Math.abs(tone) > 1 ? 0.9 : 0.45 } };
  };
}

function cloudRenderer(color) {
  return (params, api) => {
    const lower = api.value(1);
    const previous = api.value(4);
    if (Number.isNaN(lower) || Number.isNaN(previous)) {
      return null;
    }
    const left = api.value(3);
    const right = api.value(0);
    return { type: "polygon", silent: true, shape: { points: [api.coord([left, previous]),
      api.coord([right, lower]), api.coord([right, api.value(2)]), api.coord([left, api.value(5)])] },
      style: { fill: color } };
  };
}

function shiftSeries(values) {
  const result = emptySeries(values.length);
  result.set(values.subarray(0, Math.max(0, values.length - 1)), 1);
  return result;
}

const popover = (() => {
  let current = null;

  function close() {
    if (current) {
      const closing = current;
      current = null;
      closing.element.remove();
      if (closing.onClose) {
        closing.onClose();
      }
    }
  }

  function place(box, options) {
    const anchor = options.anchor ? options.anchor.getBoundingClientRect() : null;
    const width = box.offsetWidth;
    const height = box.offsetHeight;
    let left = anchor ? anchor.left : options.x + 12;
    let top = anchor ? anchor.bottom + 4 : options.y + 12;
    if (left + width > window.innerWidth - 8) {
      left = anchor ? anchor.right - width : options.x - width - 12;
    }
    if (top + height > window.innerHeight - 8) {
      top = anchor ? anchor.top - height - 4 : options.y - height - 12;
    }
    box.style.left = `${Math.max(8, Math.min(left, window.innerWidth - width - 8))}px`;
    box.style.top = `${Math.max(8, Math.min(top, window.innerHeight - height - 8))}px`;
  }

  function open(options) {
    close();
    const box = element("div", `popover ${options.className || ""}`);
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-label", options.title);
    const head = element("div", "popover-head");
    if (options.icon) {
      head.append(icon(options.icon, `popover-icon ${options.level || ""}`));
    }
    const titles = element("div", "popover-titles");
    titles.append(element("div", "popover-title", options.title));
    if (options.subtitle) {
      titles.append(element("div", "popover-subtitle", options.subtitle));
    }
    head.append(titles, iconButton("close", "Close", close));
    const body = element("div", "popover-body");
    box.append(head, body);
    options.build(body, box);
    box.addEventListener("pointerdown", (event) => event.stopPropagation());
    box.addEventListener("contextmenu", (event) => event.stopPropagation());
    document.body.append(box);
    place(box, options);
    current = { element: box, onClose: options.onClose };
    const focus = box.querySelector("[autofocus]");
    if (focus) {
      focus.focus();
    }
    return box;
  }

  document.addEventListener("pointerdown", close);
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && current) {
      event.preventDefault();
      event.stopPropagation();
      close();
    }
  }, true);
  window.addEventListener("resize", close);
  return {
    open, close,
    get element() {
      return current ? current.element : null;
    },
  };
})();

function popoverFacts(rows) {
  const list = element("dl", "popover-facts");
  for (const [label, value, className] of rows) {
    list.append(element("dt", "", label), element("dd", className || "", value));
  }
  return list;
}

function popoverActions(items) {
  const row = element("div", "popover-actions");
  for (const item of items.filter(Boolean)) {
    const button = element("button", `button compact ${item.className || ""}`);
    button.type = "button";
    if (item.glyph) {
      button.append(icon(item.glyph));
    }
    button.append(item.label);
    button.addEventListener("click", () => {
      if (!item.keep) {
        popover.close();
      }
      item.action();
    });
    row.append(button);
  }
  return row;
}

// NOTE: onChange may return the state that was really reached, e.g. a robot that failed to start.
function switchControl(label, hint, checked, onChange) {
  const row = element("label", "switch-row");
  const text = element("span", "switch-text");
  text.append(element("span", "switch-label", label));
  if (hint) {
    text.append(element("span", "switch-hint", hint));
  }
  const control = element("button", "switch");
  control.type = "button";
  control.setAttribute("role", "switch");
  control.setAttribute("aria-checked", String(!!checked));
  control.addEventListener("click", (event) => {
    event.preventDefault();
    const wanted = control.getAttribute("aria-checked") !== "true";
    const reached = onChange(wanted);
    control.setAttribute("aria-checked", String(reached === undefined ? wanted : !!reached));
  });
  row.append(text, control);
  return row;
}

function markTime(time) {
  return `${new Date(time).toISOString().slice(0, 19).replace("T", " ")} UTC`;
}

function showJournalEntry(mark) {
  const entry = desk.pinJournal(mark);
  showBottom("journal");
  requestAnimationFrame(() => {
    const view = views.get("journal");
    if (view && view.focus) {
      view.focus(entry.id);
    }
  });
}

function openMarkPopover(view, mark, x, y) {
  const worker = mark.robot ? desk.instance(mark.robot) : null;
  const target = mark.target || { terminal: view.params.provider, symbol: view.params.symbol };
  const kind = mark.type === "signal" ? "Signal" : mark.type === "trade" ? "Trade" : "Note";
  popover.open({ x, y, className: "mark-popover", icon: mark.type === "signal" ? (mark.side === "buy" ? "arrow-up" :
    "arrow-down") : mark.type === "trade" ? "arrow-swap" : MARK_ICONS[mark.level] || "info",
  level: mark.type === "signal" || (mark.type === "trade" && mark.entry === "in") ?
    (mark.side === "buy" ? "success" : "error") : mark.level, title: mark.title,
  subtitle: `${kind} from ${mark.source} · ${markTime(mark.time)}`, build: (body) => {
    body.append(element("p", "popover-text", mark.text));
    if (mark.facts && mark.facts.length) {
      body.append(popoverFacts(mark.facts));
    }
    for (const toggle of mark.toggles || []) {
      body.append(switchControl(toggle.label, toggle.hint, desk.flag(mark.flagOwner, toggle.name),
        (value) => desk.setFlag(mark.flagOwner, toggle.name, value)));
    }
    if (worker) {
      body.append(switchControl("Robot is running", `${desk.instanceTitle(worker)} on ` +
        `${desk.terminal(worker.terminal).name}.`, worker.status === "running", (value) => {
        desk.setRobotStatus(worker.id, value ? "running" : "stopped");
        return worker.status === "running";
      }));
    }
    body.append(switchControl("Show marks of this source", "Signals and notes of this source on every chart.",
      !chartOptions.muted.includes(mark.source), (value) => muteSource(mark.source, !value)));
    body.append(popoverActions([
      { label: "Show in Journal", glyph: "output", className: "primary", action: () => showJournalEntry(mark) },
      worker ? { label: "Open Robot", glyph: "robot", action: () => openRobot(worker.id) } : null,
      !worker && mark.live ? { label: "Attach Robot…", glyph: "robot",
        action: () => openAttachDialog({ ...target, robot: mark.program }) } : null,
      !mark.live ? { label: "New Test Run…", glyph: "beaker", action: () => openRunDialog({ robot: mark.program,
        provider: view.params.provider, symbol: view.params.symbol }) } : null,
      mark.live && mark.type === "signal" ? { label: "New Order…", glyph: "arrow-swap",
        action: () => openOrderDialog(target) } : null,
    ]));
  } });
}

function openLinePopover(view, entry, x, y) {
  const info = desk.spec(view.params.symbol);
  const position = entry.kind === "position";
  const record = position ? desk.model.positions.find((item) => item.id === entry.id) :
    desk.model.orders.find((item) => item.id === entry.id);
  if (!record) {
    return;
  }
  const worker = record.robot ? desk.instance(record.robot) : null;
  const profit = position ? desk.positionProfit(record) : 0;
  popover.open({ x, y, className: "mark-popover", icon: "arrow-swap", level: record.side === "buy" ? "success" :
    "error", title: position ? `${record.side === "buy" ? "Buy" : "Sell"} ${record.volume.toFixed(2)} ` +
    `${record.symbol}` : `${record.type} ${record.volume.toFixed(2)} ${record.symbol}`,
  subtitle: `${position ? "Position" : "Pending order"} #${record.id} · ` +
    `${worker ? desk.instanceTitle(worker) : "manual"} · ${markTime(record.time)}`, build: (body) => {
    body.append(popoverFacts([[position ? "Open price" : "Price", record.price.toFixed(info.digits)],
      ["Stop loss", priceText(info, record.stop)], ["Take profit", priceText(info, record.take)],
      ...(position ? [["Profit", money(profit, true), `number ${signClass(profit)}`]] : [])]));
    body.append(popoverActions([
      position ? { label: "Close Position", className: "danger", action: () => desk.closePosition(record.id) } :
        { label: "Cancel Order", className: "danger", action: () => desk.cancelOrder(record.id) },
      { label: position ? "Show in Positions" : "Show in Orders", glyph: "list-flat",
        action: () => showBottom(position ? "positions" : "orders") },
      worker ? { label: "Open Robot", glyph: "robot", action: () => openRobot(worker.id) } : null,
    ]));
  } });
}

function pauseText(millis) {
  const minutes = Math.round(millis / 60000);
  const days = Math.floor(minutes / 1440);
  const hours = Math.floor(minutes % 1440 / 60);
  if (days > 0) {
    return hours > 0 ? `${days}d ${hours}h` : `${days}d`;
  }
  return minutes % 60 > 0 ? `${hours}h ${minutes % 60}m` : `${hours}h`;
}

// NOTE: A pause is a notch that rises from the time scale, with its length next to it. Pauses that
// stand closer than a few pixels to a neighbour are not drawn: a history of years would turn into a
// fence. `near` is the distance to the nearest neighbour on the axis.
function pauseRenderer(colors) {
  return (params, api) => {
    const scale = api.size([1, 0])[0];
    const near = api.value(2) * scale;
    if (near < PAUSE_NEAR) {
      return null;
    }
    const box = params.coordSys;
    const x = Math.round(api.coord([api.value(0), 0])[0]) + 0.5;
    const bottom = box.y + box.height;
    const children = [{ type: "line", shape: { x1: x, y1: bottom - PAUSE_NOTCH, x2: x, y2: bottom },
      style: { stroke: colors.text, lineWidth: 1, opacity: 0.9 } },
    { type: "line", shape: { x1: x, y1: box.y, x2: x, y2: bottom - PAUSE_NOTCH - 2 },
      style: { stroke: colors.text, lineWidth: 1, lineDash: [1, 5], opacity: 0.35 } }];
    if (near >= PAUSE_LABEL) {
      children.push({ type: "text", style: { text: pauseText(api.value(1)), x: x + 4, y: bottom - 13,
        fill: colors.text, font: `10px ${colors.font}`, opacity: 0.9 } });
    }
    return { type: "group", silent: true, children };
  };
}

function monthTime(index) {
  return Date.UTC(Math.floor(index / 12), index % 12);
}

// NOTE: `dated`: the label of a time of the day names the day too, as the first label of a day does.
function tickText(time, millis, months, dated) {
  const date = new Date(time);
  const two = (value) => String(value).padStart(2, "0");
  const day = `${date.getUTCDate()} ${TICK_MONTHS[date.getUTCMonth()]}`;
  if (months >= 12) {
    return String(date.getUTCFullYear());
  } else if (months > 0) {
    return date.getUTCMonth() === 0 ? String(date.getUTCFullYear()) : TICK_MONTHS[date.getUTCMonth()];
  } else if (millis >= TICK_DAY || time % TICK_DAY === 0) {
    return millis >= TICK_DAY && date.getUTCDate() === 1 && date.getUTCMonth() === 0 ?
      String(date.getUTCFullYear()) : day;
  }
  const clock = `${two(date.getUTCHours())}:${two(date.getUTCMinutes())}`;
  if (millis >= 60000) {
    return dated ? `${day} ${clock}` : clock;
  }
  const seconds = `${clock}:${two(date.getUTCSeconds())}`;
  return millis >= 1000 ? seconds : `${seconds}.${String(date.getUTCMilliseconds()).padStart(3, "0")}`;
}

// NOTE: The labels of a packed time axis. ECharts would put its ticks at round places of the axis,
// which are no round times once the pauses are cut out, so the ticks are placed here: at round times
// of every stretch between the pauses. The result maps a place to its label.
function timeTicks(gaps, low, high, step) {
  const [millis, months] = step;
  const result = new Map();
  let day = NaN;
  for (const [from, to] of gaps.pieces(low, high)) {
    if (months > 0) {
      const start = new Date(from);
      let index = Math.ceil((start.getUTCFullYear() * 12 + start.getUTCMonth()) / months) * months;
      for (let time = monthTime(index); time <= to && result.size < TICK_LIMIT; time = monthTime(index)) {
        if (time >= from) {
          result.set(gaps.pack(time), tickText(time, millis, months, false));
        }
        index += months;
      }
      continue;
    }
    // NOTE: Weeks start on Monday; the first day of the clock was a Thursday.
    const shift = millis === 7 * TICK_DAY ? 4 * TICK_DAY : 0;
    for (let time = Math.ceil((from - shift) / millis) * millis + shift; time <= to && result.size < TICK_LIMIT;
      time += millis) {
      result.set(gaps.pack(time), tickText(time, millis, months, Math.floor(time / TICK_DAY) !== day));
      day = Math.floor(time / TICK_DAY);
    }
  }
  return result;
}

function shortName(name, limit) {
  return name.length > limit ? `${name.slice(0, limit - 1)}…` : name;
}

class ChartStudy {
  constructor(view) {
    this.view = view;
    this.items = [];
    this.results = new Map();
    this.source = null;
    this.display = EMPTY_SERIES;
    this.middle = null;
    this.marks = [];
    this.cursors = [];
    this.picker = null;
    this.lines = [];
    this.info = null;
    this.chart = null;
    this.hover = -1;
    this.sequence = 0;
    this.legendKey = "";
    this.formats = [];
    this.scales = new Map();
    this.moving = new Set();
    this.lively = [];
    this.pressed = false;
    this.panning = false;
    this.settling = false;
    this.unpainted = false;
    this.origin = [0, 0];
    this.stepped = 0;
    this.driven = 0;
    this.touched = 0;
    this.settleFrame = 0;
    this.margin = [0, 0];
    this.target = null;
    this.wheelFrame = 0;
    this.gaps = TimeGaps.none;
    this.pauses = EMPTY_SERIES;
    this.ticks = null;
    this.tickFrame = 0;
    this.refitFrame = 0;
    this.refitTimer = 0;
    this.refitted = 0;
    this.fitted = "";
    this.placed = new Map();
    this.stills = new Map();
    this.atop = new Map();
    this.stretches = [];
    this.linked = null;
    this.legend = null;
    this.plot = element("div", "chart-plot");
    // NOTE: The tooltip of ECharts sets `position: relative` on a plot whose computed position is not
    // absolute. A plot of a hidden tab is out of the document and has no computed style, so an update
    // there turned the plot relative: zero height, an empty chart until the tab was opened again. The
    // inline value keeps ECharts away from it.
    this.plot.style.position = "absolute";
    this.overlay = element("div", "chart-overlay");
    this.trade = element("div", "chart-trade");
    this.trade.hidden = true;
    this.handles = element("div", "chart-overlay chart-handles");
    this.guide = element("div", "chart-handle-guide");
    this.guide.hidden = true;
    this.handles.append(this.guide);
    this.grips = [];
    this.gripKey = "";
    this.dragged = null;
    this.revealed = undefined;
    view.host.append(this.plot, this.overlay, this.handles);
    if (document.fonts && document.fonts.load) {
      document.fonts.load("12px codicon").then(() => this.chart && this.draw(false)).catch(() => {});
    }
  }

  restore(saved) {
    let list = Array.isArray(saved) ? saved : null;
    if (!list) {
      try {
        list = JSON.parse(localStorage.getItem(CHART_STUDY_KEY) || "null");
      } catch (error) {
        list = null;
      }
    }
    this.items = [];
    for (const record of Array.isArray(list) ? list : DEFAULT_STUDY) {
      if (record && indicatorOf(record.key)) {
        this.items.push(this.make(record.key, record));
      }
    }
  }

  make(key, record) {
    const indicator = indicatorOf(key);
    const inputs = {};
    for (const [name, , fallback, low, high] of indicator.inputs) {
      const saved = record && record.inputs ? record.inputs[name] : fallback;
      const value = Number(saved);
      if (typeof fallback === "string") {
        inputs[name] = typeof saved === "string" && low.parse(saved) ? saved : fallback;
      } else {
        inputs[name] = Number.isFinite(value) ? Math.min(high, Math.max(low, value)) : fallback;
      }
    }
    const used = new Set(this.items.map((item) => item.color));
    let color = record && Number.isInteger(record.color) ? record.color : 0;
    while (!(record && Number.isInteger(record.color)) && used.has(color) && color < STUDY_COLORS.length - 1) {
      color++;
    }
    return { id: `${key}-${++this.sequence}`, key, inputs, color,
      placement: record && (record.placement === "main" || record.placement === "pane") ? record.placement :
        indicator.group === "price" ? "main" : "pane",
      height: record && record.height > 0 ? record.height : PANE_HEIGHT, hidden: !!(record && record.hidden),
      direction: !(record && record.direction === false),
      state: record && record.state !== undefined && indicator.click ? record.state : null };
  }

  // NOTE: The lines of the robots are not kept with the indicators of the chart: the chart adds them by
  // itself. What the user chose for them (hidden, place, height, color) is kept per robot program.
  persist() {
    const saved = this.items.filter((item) => !item.guest)
      .map(({ key, inputs, color, placement, height, hidden, direction, state }) =>
        ({ key, inputs, color, placement, height, hidden, direction, state }));
    const guests = this.items.filter((item) => item.guest);
    if (guests.length !== 0) {
      const kept = robotChoices();
      const panes = this.items.filter((item) => item.placement === "pane");
      for (const guest of guests) {
        const { saved: name, color, placement, height, hidden, direction } = guest;
        kept[name] = Object.assign({}, kept[name], { color, placement, height, hidden, direction,
          order: panes.indexOf(guest) });
      }
      chartStore(CHART_ROBOT_KEY, kept);
    }
    this.view.params.indicators = saved;
    if (this.view.api && this.view.api.updateParameters) {
      this.view.api.updateParameters({ indicators: saved });
    }
    chartStore(CHART_STUDY_KEY, saved);
    scheduleSave();
  }

  add(key) {
    const item = this.make(key, null);
    this.items.push(item);
    this.persist();
    this.draw(false);
    return item;
  }

  remove(id) {
    this.items = this.items.filter((item) => item.id !== id || item.guest);
    this.persist();
    this.draw(false);
  }

  // NOTE: The lines of the robots of this chart become its indicators, the lines of a robot that is
  // gone leave it. A pane of a robot comes back to the place among the panes it had (`order`), the
  // others go after the last one. Returns whether the list of the indicators changed.
  adopt(groups) {
    const wanted = new Map(groups.map((group) => [group.id, group]));
    const count = this.items.length;
    this.items = this.items.filter((item) => !item.guest || wanted.has(item.key));
    let changed = this.items.length !== count;
    const choices = robotChoices();
    const order = (group) => {
      const place = (choices[group.saved] || {}).order;
      return Number.isInteger(place) && place >= 0 ? place : Number.MAX_SAFE_INTEGER;
    };
    for (const group of groups) {
      robotIndicator(group);
    }
    for (const group of groups.filter((entry) => !this.items.some((item) => item.key === entry.id))
      .sort((one, two) => order(one) - order(two))) {
      const choice = choices[group.saved] || {};
      const used = new Set(this.items.map((item) => item.color));
      let color = Number.isInteger(choice.color) ? choice.color : 0;
      while (!Number.isInteger(choice.color) && used.has(color) && color < STUDY_COLORS.length - 1) {
        color++;
      }
      const item = { id: `robot-${++this.sequence}`, key: group.id, guest: true, saved: group.saved, inputs: {},
        color, placement: choice.placement === "main" || choice.placement === "pane" ? choice.placement :
          group.pane ? "pane" : "main",
        height: choice.height > 0 ? choice.height : PANE_HEIGHT, hidden: !!choice.hidden,
        direction: choice.direction !== false, state: null };
      const anchor = item.placement === "pane" ?
        this.items.filter((entry) => entry.placement === "pane")[order(group)] : undefined;
      if (anchor) {
        this.items.splice(this.items.indexOf(anchor), 0, item);
      } else {
        this.items.push(item);
      }
      changed = true;
    }
    return changed;
  }

  change(id, patch) {
    const item = this.items.find((entry) => entry.id === id);
    if (item) {
      Object.assign(item, patch);
      this.persist();
      this.draw(false);
    }
  }

  clear() {
    this.items = this.items.filter((item) => item.guest);
    this.persist();
    this.draw(false);
  }

  // NOTE: The name of an indicator in a chip: its short name and its first `brief` inputs (all of them
  // without it). The whole label is for hints and questions.
  label(item, whole) {
    const indicator = indicatorOf(item.key);
    const values = new Map();
    for (const [name, , fallback, text, , , options] of indicator.inputs) {
      if (typeof fallback !== "string") {
        values.set(name, options ? options[item.inputs[name]] : item.inputs[name]);
      } else if (!text.when || text.when(item.inputs)) {
        values.set(text.replaces || name, item.inputs[name]);
      }
    }
    const result = [...values.values()].slice(0, whole ? undefined : indicator.brief).join(", ");
    return result ? `${indicator.short} ${result}` : indicator.short;
  }

  // NOTE: The hint of a chip tells what the chip leaves out: the full name, every input, what is drawn.
  hint(item) {
    const indicator = indicatorOf(item.key);
    const whole = this.label(item, true);
    return `${indicator.title}${whole === indicator.short ? "" : ` (${whole})`}\n${indicator.about}\n` +
      (item.placement === "pane" && !item.hidden ? "Click: settings · Drag up or down: move the pane" :
        "Click: settings");
  }

  // NOTE: Nothing leaves a chart without a question: an indicator loses its settings, a robot is taken
  // off its terminal.
  confirmRemove(item) {
    if (item.guest) {
      confirmRemoveRobot(indicatorOf(item.key).plots.robot);
      return;
    }
    confirmDialog({ title: "Remove Indicator", icon: "trash", tone: "warning", danger: true, label: "Remove",
      labelIcon: "trash", question: `Remove “${this.label(item, true)}” from this chart?`,
      text: "Its settings go with it. The eye hides an indicator and keeps them.",
      action: () => this.remove(item.id) });
  }

  create() {
    this.chart = echarts.init(this.plot, null, { renderer: "canvas", devicePixelRatio: window.devicePixelRatio || 1 });
    this.view.chart = this.chart;
    this.chart.on("datazoom", () => this.zoomed());
    this.chart.on("updateAxisPointer", (event) => {
      const axis = (event.axesInfo || []).find((item) => item.axisDim === "x");
      this.setHover(axis ? this.indexAt(axis.value) : -1);
    });
    this.chart.on("globalout", () => {
      this.setHover(-1);
      this.link(null);
    });
    const zr = this.chart.getZr();
    dragWindow(this.chart, () => this.plots());
    zr.on("mousedown", (event) => {
      this.origin = [event.offsetX, event.offsetY];
      this.touch(true);
    });
    zr.on("mouseup", () => this.touch(false));
    zr.on("click", (event) => this.press(event));
    zr.on("mousewheel", (event) => {
      this.touch(false);
      this.wheel(event);
    });
    zr.on("pinch", (event) => {
      this.touched = performance.now();
      this.pinch(event);
    });
    zr.on("rendered", () => {
      this.unpainted = false;
    });
    zr.on("mousemove", (event) => {
      if (this.pressed) {
        this.touch(event.event.buttons !== 0);
        this.pan(this.pressed && (this.panning ||
          Math.hypot(event.offsetX - this.origin[0], event.offsetY - this.origin[1]) >= PAN_START));
      }
      this.link(this.panning ? null : this.stretchUnder(event.offsetX, event.offsetY));
    });
    this.chart.on("click", (event) => {
      const native = event.event && event.event.event;
      const x = native ? native.clientX : 0;
      const y = native ? native.clientY : 0;
      if (event.seriesId === "marks" && event.data && event.data.mark) {
        openMarkPopover(this.view, event.data.mark, x, y);
      } else if (event.componentType === "markLine" && /^(position|order):/.test(event.name || "")) {
        const [kind, id] = event.name.split(":");
        openLinePopover(this.view, { kind, id: Number(id) }, x, y);
      }
    });
  }

  resize() {
    if (this.chart) {
      this.chart.resize();
    }
    if (this.chart || this.waiting) {
      this.draw(false);
    }
  }

  dispose() {
    cancelAnimationFrame(this.settleFrame);
    cancelAnimationFrame(this.wheelFrame);
    cancelAnimationFrame(this.tickFrame);
    cancelAnimationFrame(this.refitFrame);
    clearTimeout(this.refitTimer);
    this.settleFrame = 0;
    this.refitFrame = 0;
    this.refitTimer = 0;
    if (this.chart) {
      this.chart.dispose();
      this.chart = null;
    }
  }

  prepare() {
    const view = this.view;
    const count = view.count;
    const data = view.data;
    const level = chartOptions.smoothing;
    const source = { count, candles: view.candles, data, digits: view.digits, timeframe: view.timeframe,
      point: 10 ** -view.digits, interval: view.candles ? parseDuration(view.timeframe) : 0,
      time: new Float64Array(count), x: new Float64Array(count), open: new Float64Array(count),
      high: new Float64Array(count), low: new Float64Array(count), close: new Float64Array(count) };
    this.display = data;
    this.band = null;
    this.middle = null;
    if (view.candles) {
      for (let index = 0; index < count; index++) {
        const offset = index * CANDLE_STRIDE;
        source.time[index] = data[offset];
        source.x[index] = data[offset + 1];
        source.open[index] = data[offset + 2];
        source.close[index] = data[offset + 3];
        source.low[index] = data[offset + 4];
        source.high[index] = data[offset + 5];
      }
      if (level > 0 && count > 0) {
        this.heikinAshi(source, level);
        this.display = packSeries(source.time, source.x, source.open, source.close, source.low, source.high);
      }
      source.top = source.high;
      source.bottom = source.low;
    } else {
      let bid = new Float64Array(count);
      let ask = new Float64Array(count);
      for (let index = 0; index < count; index++) {
        const offset = index * TICK_STRIDE;
        source.time[index] = data[offset];
        bid[index] = data[offset + 1];
        ask[index] = data[offset + 2];
      }
      // NOTE: The pauses of a database come from the server and cover its whole history, a live chart
      // finds them in its own ticks.
      const gaps = !chartOptions.pauses ? TimeGaps.none : view.detail ? view.detail.gaps :
        TimeGaps.of(source.time, count, GAP_LEAST);
      this.gaps = gaps;
      source.x = gaps.count > 0 ? gaps.packAll(source.time, count) : source.time;
      // NOTE: Steps show every tick as it came: a price stands until the next one, nothing is averaged.
      const smoothed = level > 0 && chartOptions.shape !== "steps" && count > 0;
      if (smoothed) {
        bid = emaOf(bid, SMOOTHING_TICKS[level], false);
        ask = emaOf(ask, SMOOTHING_TICKS[level], false);
      }
      if (count > 0 && (smoothed || gaps.count > 0)) {
        this.display = packSeries(source.x, bid, ask);
      }
      for (let index = 0; index < count; index++) {
        source.close[index] = (bid[index] + ask[index]) / 2;
        source.open[index] = index > 0 ? source.close[index - 1] : source.close[index];
        source.high[index] = Math.max(source.open[index], source.close[index]);
        source.low[index] = Math.min(source.open[index], source.close[index]);
      }
      source.top = ask;
      source.bottom = bid;
      if (chartOptions.prices === "mid" && count > 0) {
        this.middle = packSeries(source.x, source.close);
      } else if (chartOptions.spread && count > 0) {
        this.band = packSeries(source.x, bid, ask.map((value, index) => value - bid[index]));
      }
    }
    this.source = source;
    this.pauses = chartOptions.pauseMarks ? this.pauseMarks(source) : EMPTY_SERIES;
    this.results.clear();
    this.adopt(count > 0 && chartOptions.robotLines ? desk.chartPlots(view.params) : []);
    const frame = this.frame();
    this.fitted = frame ? frame.join(":") : "";
    for (const item of this.items) {
      this.results.set(item.id, indicatorOf(item.key).compute(source, item.inputs, frame, item.state));
    }
    this.atop.clear();
    for (const item of this.items) {
      this.fillAtop(item, frame);
    }
    const pack = count > 0 ? desk.chartMarks(view.params, source, view.digits) : { marks: [], lines: [] };
    this.marks = pack.marks.filter((mark) => chartOptions[MARK_TYPES[mark.type]] &&
      !chartOptions.muted.includes(mark.source));
    this.lines = chartOptions.lines ? pack.lines : [];
    this.cursors = pack.cursors || [];
  }

  // NOTE: The replay that stands at a new place (a step, a breakpoint, a pause) is brought into the
  // window when it is out of it: the window keeps its width and gets the place at REVEAL_PLACE of it,
  // the past on the left. A chart that is opened is not moved, and a held chart is left alone.
  reveal() {
    const cursor = this.cursors.find((item) => item.reveal);
    const known = this.revealed;
    this.revealed = cursor ? cursor.time : null;
    const zoom = this.range();
    const bounds = this.bounds();
    const place = cursor ? this.placeOf(cursor.time) : NaN;
    if (known === undefined || known === this.revealed || this.pressed || !zoom || !bounds ||
      !Number.isFinite(place) || !(zoom.endValue > zoom.startValue)) {
      return;
    }
    const width = zoom.endValue - zoom.startValue;
    if (place >= zoom.startValue + width * REVEAL_EDGE && place <= zoom.endValue - width * REVEAL_EDGE) {
      return;
    }
    const start = Math.min(Math.max(place - width * REVEAL_PLACE, bounds.min), Math.max(bounds.min,
      bounds.max - width));
    this.target = [start, start + width];
    this.zoomTo();
  }

  // NOTE: The time under a place of the plot (pixels from its left edge), NaN outside the records.
  timeUnder(pixel) {
    const grid = this.info.grids[0];
    const [x] = this.chart.convertFromPixel({ xAxisIndex: 0, yAxisIndex: 0 }, [pixel, grid.top + 1]);
    const index = this.indexAt(x);
    return index < 0 ? NaN : this.source.candles ? this.source.time[index] : Math.floor(this.timeAt(x));
  }

  // NOTE: The cursors that are moved by hand (breakpoints, the start of a replay) get a handle over the
  // plot: an element of the page at the foot of the line. It is dragged along the time axis, and under the
  // pointer it shows a small bar with its time and a button that takes the cursor away. The handles are
  // made anew only when the cursors change; a zoom or a shift of the window only moves them.
  renderHandles() {
    if (this.dragged) {
      return;
    }
    const list = this.cursors.filter((cursor) => cursor.handle);
    const key = list.map((cursor) => `${cursor.label}/${cursor.time}/${cursor.level}/${cursor.faint ? 1 : 0}`)
      .join("|");
    if (key !== this.gripKey) {
      this.gripKey = key;
      this.grips = list.map((cursor) => this.makeHandle(cursor));
      this.handles.replaceChildren(this.guide, ...this.grips.map((entry) => entry.node));
    }
    this.grips.forEach((entry, index) => {
      entry.cursor = list[index];
    });
    this.placeHandles();
  }

  makeHandle(cursor) {
    const handle = cursor.handle;
    const node = element("div", `chart-handle ${cursor.level}${cursor.faint ? " faint" : ""}`);
    const grip = element("div", `chart-handle-grip${handle.text ? " plate" : ""}`);
    grip.title = handle.title;
    grip.append(handle.text ? element("span", "", handle.text) : icon(handle.icon));
    const bar = element("div", "chart-handle-bar");
    const box = element("div", "chart-handle-box");
    const time = element("span", "chart-handle-time");
    const entry = { cursor, node, grip, time, pixel: 0 };
    const remove = iconButton("trash", handle.removal, () => entry.cursor.handle.remove());
    box.append(time, remove);
    bar.append(box);
    node.append(grip, bar);
    for (const name of ["pointerdown", "mousedown", "click", "dblclick", "wheel", "contextmenu"]) {
      bar.addEventListener(name, (event) => event.stopPropagation());
    }
    grip.addEventListener("pointerdown", (event) => this.dragHandle(event, entry));
    return entry;
  }

  placeHandles() {
    const info = this.info;
    if (!this.chart || !info || this.dragged) {
      return;
    }
    const grid = info.grids[0];
    const width = this.plot.clientWidth - info.right;
    // NOTE: The cursors of one kind share a line of handles: the breakpoints the lowest one.
    let rows = this.grips.some((entry) => entry.cursor.flat) ? 1 : 0;
    for (const entry of this.grips) {
      const cursor = entry.cursor;
      const x = this.placeOf(cursor.time);
      const row = cursor.flat ? 0 : rows++;
      const pixel = Number.isFinite(x) ? this.chart.convertToPixel({ xAxisIndex: 0 }, x) : NaN;
      entry.pixel = pixel;
      entry.node.hidden = !(pixel >= CHART_LEFT - 1 && pixel <= width + 1);
      entry.node.style.left = `${pixel}px`;
      entry.node.style.top = `${grid.top + grid.height - CURSOR_LABEL * (row + 1) + CURSOR_LABEL / 2}px`;
      entry.time.textContent = this.formatKey(cursor.time).slice(0, HANDLE_STAMP);
    }
  }

  // NOTE: A handle follows the pointer along the time axis with a line over the plot; the cursor goes to
  // the record under the place where it is let go. A press without a move changes nothing.
  dragHandle(event, entry) {
    if (event.button !== 0 || !this.chart || !this.info) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    const grid = this.info.grids[0];
    const width = this.plot.clientWidth - this.info.right;
    const origin = event.clientX;
    const base = entry.pixel;
    const grip = entry.grip;
    let pixel = base;
    let moved = false;
    grip.setPointerCapture(event.pointerId);
    const move = (next) => {
      if (!moved && Math.abs(next.clientX - origin) < HANDLE_SLACK) {
        return;
      }
      moved = true;
      this.dragged = entry;
      pixel = Math.min(width, Math.max(CHART_LEFT, base + next.clientX - origin));
      const time = this.timeUnder(pixel);
      entry.node.classList.add("dragging");
      entry.node.style.left = `${pixel}px`;
      entry.time.textContent = Number.isFinite(time) ? this.formatKey(time).slice(0, HANDLE_STAMP) : "no data here";
      Object.assign(this.guide.style, { left: `${pixel}px`, top: `${grid.top}px`, height: `${grid.height}px` });
      this.guide.hidden = false;
    };
    const stop = (last) => {
      grip.removeEventListener("pointermove", move);
      grip.removeEventListener("pointerup", stop);
      grip.removeEventListener("pointercancel", stop);
      if (grip.hasPointerCapture(last.pointerId)) {
        grip.releasePointerCapture(last.pointerId);
      }
      this.dragged = null;
      this.guide.hidden = true;
      entry.node.classList.remove("dragging");
      const time = moved && last.type === "pointerup" ? this.timeUnder(pixel) : NaN;
      if (Number.isFinite(time) && time !== entry.cursor.time) {
        entry.cursor.handle.move(time);
      }
      this.renderHandles();
    };
    grip.addEventListener("pointermove", move);
    grip.addEventListener("pointerup", stop);
    grip.addEventListener("pointercancel", stop);
  }

  // NOTE: While a picker is set, a click on the price plot gives it the time under the pointer
  // instead of its usual work. Null takes the picker away.
  pick(picker) {
    this.picker = picker;
    this.plot.classList.toggle("picking", !!picker);
  }

  // NOTE: The place of a moment on the time axis, NaN where the chart has no data for it.
  placeOf(time) {
    const source = this.source;
    if (!source || source.count === 0) {
      return NaN;
    } else if (!source.candles) {
      return this.gaps.pack(time);
    }
    const index = TimeGaps.below(source.time, time + 1) - 1;
    return index < 0 ? NaN : source.x[index];
  }

  // NOTE: The first and the last bar of the window, [0, count - 1] before the chart exists. A tick chart with
  // a level of detail knows its window before the first paint.
  frame() {
    const source = this.source;
    if (!source || source.count === 0) {
      return null;
    }
    const zoom = this.chart && this.chart.getModel() ? this.range() : null;
    const window = zoom && zoom.endValue > zoom.startValue ? [zoom.startValue, zoom.endValue] :
      this.view.detail && this.view.detail.window ? this.view.detail.window : null;
    if (!window) {
      return [0, source.count - 1];
    }
    const first = Math.min(TimeGaps.below(source.x, window[0]), source.count - 1);
    let last = TimeGaps.below(source.x, window[1]);
    if (last < source.count && source.x[last] === window[1]) {
      last++;
    }
    return [first, Math.max(first, Math.min(last - 1, source.count - 1))];
  }

  // NOTE: An indicator of the window (Fourier series) is fitted again when the window moves. A drag moves
  // it every frame: the fit runs at most once per REFIT_GAP ms, and once more when the drag stops.
  scheduleRefit() {
    if (this.refitFrame || !this.items.some((item) => !item.hidden && indicatorOf(item.key).windowed)) {
      return;
    }
    const wait = this.refitted + REFIT_GAP - performance.now();
    clearTimeout(this.refitTimer);
    if (wait > 0) {
      this.refitTimer = setTimeout(() => this.scheduleRefit(), wait);
      return;
    }
    this.refitFrame = requestAnimationFrame(() => {
      this.refitFrame = 0;
      this.refitted = performance.now();
      this.refit();
    });
  }

  refit() {
    const frame = this.frame();
    const key = frame ? frame.join(":") : "";
    if (!this.chart || !this.colors || key === this.fitted) {
      return;
    }
    this.fitted = key;
    const series = [];
    for (const item of this.items.filter((entry) => !entry.hidden && indicatorOf(entry.key).windowed)) {
      const place = this.placed.get(item.id);
      this.results.set(item.id, indicatorOf(item.key).compute(this.source, item.inputs, frame, item.state));
      if (place) {
        series.push(...this.seriesOf(item, place[0], place[1], this.colors));
      }
      if (this.fillAtop(item, frame)) {
        series.push(...this.atopSeries(item, this.colors));
      }
    }
    if (series.length !== 0) {
      this.chart.setOption({ series }, { lazyUpdate: true });
    }
    this.renderOverlay(this.colors);
  }

  // NOTE: The marks of the pauses: the place, the length and the distance to the nearest other pause.
  // Candles have no time axis, a pause stands between two of them. A pause between candles is longer
  // than an hour and than PAUSE_CANDLES candles, so the weekends of a daily chart are not marked.
  pauseMarks(source) {
    const places = [];
    const spans = [];
    if (source.candles) {
      let step = Infinity;
      for (let index = 1; index < source.count; index++) {
        step = Math.min(step, source.time[index] - source.time[index - 1]);
      }
      const least = Math.max(GAP_LEAST, step * PAUSE_CANDLES);
      for (let index = 1; index < source.count; index++) {
        if (source.time[index] - source.time[index - 1] > least) {
          places.push(source.x[index] - 0.5);
          spans.push(source.time[index] - source.time[index - 1]);
        }
      }
    } else {
      for (let index = 0; index < this.gaps.count; index++) {
        places.push(this.gaps.places[index]);
        spans.push(this.gaps.ends[index] - this.gaps.starts[index]);
      }
    }
    const result = new Float64Array(places.length * 3);
    for (let index = 0; index < places.length; index++) {
      const before = index > 0 ? places[index] - places[index - 1] : Infinity;
      const after = index + 1 < places.length ? places[index + 1] - places[index] : Infinity;
      result.set([places[index], spans[index], Math.min(before, after, Number.MAX_VALUE)], index * 3);
    }
    return result;
  }

  // NOTE: Heikin-Ashi candles average out the noise. The strong level smooths the prices first.
  heikinAshi(source, level) {
    const fields = ["open", "high", "low", "close"];
    if (level > 1) {
      for (const name of fields) {
        source[name] = emaOf(source[name], 3, false);
      }
    }
    let open = (source.open[0] + source.close[0]) / 2;
    for (let index = 0; index < source.count; index++) {
      const close = (source.open[index] + source.high[index] + source.low[index] + source.close[index]) / 4;
      source.high[index] = Math.max(source.high[index], open, close);
      source.low[index] = Math.min(source.low[index], open, close);
      source.open[index] = open;
      source.close[index] = close;
      open = (open + close) / 2;
    }
  }

  axisWidth(colors) {
    const count = this.view.count;
    const probe = ChartStudy.probe || (ChartStudy.probe = document.createElement("canvas").getContext("2d"));
    probe.font = `11px ${colors.mono}`;
    const sample = count > 0 ? this.source.close[count - 1].toFixed(this.view.digits) : "0.00000";
    return Math.max(AXIS_MIN, Math.ceil(probe.measureText(`${sample}0`).width) + 18);
  }

  layout(colors) {
    const height = this.view.host.clientHeight;
    const panes = this.items.filter((item) => item.placement === "pane" && !item.hidden);
    const room = height - CHART_TOP - (chartOptions.slider ? CHART_BOTTOM : CHART_BOTTOM_BARE);
    let heights = panes.map((item) => item.height);
    const gaps = panes.length * PANE_GAP;
    const wanted = heights.reduce((sum, value) => sum + value, 0);
    const limit = Math.max(0, Math.min(room - MAIN_MIN, room * PANE_SHARE) - gaps);
    if (wanted > limit && wanted > 0) {
      heights = heights.map((value) => Math.max(24, Math.floor(value * limit / wanted)));
    }
    const used = heights.reduce((sum, value) => sum + value, 0);
    const main = Math.max(40, room - used - gaps);
    const grids = [{ top: CHART_TOP, height: main, item: null }];
    let top = CHART_TOP + main;
    panes.forEach((item, index) => {
      top += PANE_GAP;
      grids.push({ top, height: heights[index], item });
      top += heights[index];
    });
    return { height, left: CHART_LEFT, right: this.axisWidth(colors), grids, panes };
  }

  indexAt(value) {
    const source = this.source;
    if (!source || source.count === 0) {
      return -1;
    }
    if (source.candles) {
      const index = Math.round(value) - source.x[0];
      return index >= 0 && index < source.count ? index : -1;
    }
    const low = Math.min(TimeGaps.below(source.x, value), source.count - 1);
    return low > 0 && value - source.x[low - 1] < source.x[low] - value ? low - 1 : low;
  }

  // NOTE: Whatever the pointer reads (values, times, labels) comes from the records the chart was drawn of. A view
  // empties its records when it reads them again (another mode or timeframe, Reload, pauses switched) and fills
  // them some time later: the chart and the pointer over it show the old records until the new ones are drawn.
  record(index) {
    return seriesRecord(this.source.data, this.source.candles, index);
  }

  formatKey(time) {
    return seriesKey(time, this.source.candles, this.source.timeframe);
  }

  // NOTE: The label of a place on the time axis: a candle chart labels only the places of its candles.
  timeLabel(value) {
    if (!this.source.candles) {
      return this.formatKey(this.timeAt(value));
    }
    const index = this.indexAt(value);
    return index < 0 || Math.abs(value - Math.round(value)) > 1e-6 ? "" : this.formatKey(this.source.time[index]);
  }

  // NOTE: The time of a place on the axis of a tick chart.
  timeAt(value) {
    return this.gaps.unpack(value);
  }

  // NOTE: The step of the time scale for a window of the axis: about one label per TICK_ROOM pixels.
  tickStep(width) {
    const room = Math.max(1, (this.plot.clientWidth - CHART_LEFT - AXIS_MIN) / TICK_ROOM);
    return TICK_STEPS.find(([millis]) => width / millis <= room) || TICK_STEPS[TICK_STEPS.length - 1];
  }

  // NOTE: The ticks cover the window and TICK_REACH more windows on each side, so a shift of the
  // window needs new ticks only now and then. Null: the ticks at hand still fit.
  tickSet(start, end, force) {
    const step = this.tickStep(end - start);
    const known = this.ticks;
    if (!force && known && known.step === step && start >= known.low && end <= known.high) {
      return null;
    }
    const reach = (end - start) * TICK_REACH;
    const labels = timeTicks(this.gaps, start - reach, end + reach, step);
    this.ticks = { step, low: start - reach, high: end + reach, labels, values: [...labels.keys()] };
    return this.ticks;
  }

  // NOTE: Called with every change of the window of a tick chart. setOption() waits for the next
  // frame: the event of the zoom comes from inside an update of the chart.
  retick() {
    if (this.tickFrame || !this.source || this.source.candles) {
      return;
    }
    this.tickFrame = requestAnimationFrame(() => {
      this.tickFrame = 0;
      const zoom = this.range();
      if (!this.chart || !zoom || !(zoom.endValue > zoom.startValue) || this.source.candles) {
        return;
      }
      const ticks = this.tickSet(zoom.startValue, zoom.endValue, false);
      if (ticks) {
        this.chart.setOption({ xAxis: this.info.grids.map((grid, index) => ({ id: `x${index}`,
          axisTick: { customValues: ticks.values }, axisLabel: { customValues: ticks.values } })) });
      }
    });
  }

  // NOTE: The price scale without the spikes. A spike is a short run of prices far outside the band
  // of the other prices of the window that comes back into it: a run at an edge of the window or a
  // long one is a move of the market and stays in the scale.
  calm(extent) {
    const source = this.source;
    const zoom = this.range();
    let first = 0;
    let last = source.count - 1;
    if (zoom && Number.isFinite(zoom.startValue) && Number.isFinite(zoom.endValue)) {
      first = TimeGaps.below(source.x, zoom.startValue);
      last = Math.min(last, TimeGaps.below(source.x, zoom.endValue));
    }
    const size = last - first + 1;
    if (!chartOptions.calm || size < CALM_LEAST) {
      return extent;
    }
    const stride = Math.max(1, Math.floor(size / CALM_SAMPLE));
    const sample = new Float64Array(Math.ceil(size / stride));
    for (let index = 0; index < sample.length; index++) {
      sample[index] = source.close[first + index * stride];
    }
    sample.sort();
    const low = sample[Math.floor(sample.length * CALM_SHARE)];
    const high = sample[Math.ceil(sample.length * (1 - CALM_SHARE)) - 1];
    const reach = Math.max(high - low, source.point) * CALM_REACH;
    const limit = Math.max(CALM_RUN, Math.floor(size / CALM_RUN_SHARE));
    const result = { min: Infinity, max: -Infinity };
    const run = { size: 0, start: 0, min: 0, max: 0 };
    let cut = false;
    for (let index = first; index <= last + 1; index++) {
      const top = index <= last ? source.top[index] : 0;
      const bottom = index <= last ? source.bottom[index] : 0;
      if (index <= last && (top > high + reach || bottom < low - reach)) {
        run.start = run.size === 0 ? index : run.start;
        run.min = run.size === 0 ? bottom : Math.min(run.min, bottom);
        run.max = run.size === 0 ? top : Math.max(run.max, top);
        run.size++;
        continue;
      }
      if (run.size > 0 && (run.size > limit || run.start === first || index > last)) {
        result.min = Math.min(result.min, run.min);
        result.max = Math.max(result.max, run.max);
      } else if (run.size > 0) {
        cut = true;
      }
      run.size = 0;
      if (index <= last) {
        result.min = Math.min(result.min, bottom);
        result.max = Math.max(result.max, top);
      }
    }
    return cut && result.max > result.min ? result : extent;
  }

  // NOTE: A part may be drawn in other numbers than it tells (the window of a robot fitted to a pane of dB).
  // NOTE: Where a bar stands across the window: 0 at its left edge, 1 at the right one. A still picture is
  // read there: the pointer over the prices or over its pane tells the point of the picture above it.
  placeAt(index) {
    const zoom = this.range();
    const source = this.source;
    if (!zoom || !(zoom.endValue > zoom.startValue) || !(index >= 0 && index < source.count)) {
      return NaN;
    }
    return Math.min(1, Math.max(0, (source.x[index] - zoom.startValue) / (zoom.endValue - zoom.startValue)));
  }

  partIndex(result, part, index) {
    if (!result.still) {
      return index;
    }
    const place = this.placeAt(index);
    return !(place >= 0) ? -1 : part.places ? nearestPlace(part.places, place) :
      Math.round(place * (part.values.length - 1));
  }

  partText(item, part, index) {
    const format = part.format || indicatorOf(item.key).format;
    return part.kind === "band" ? `${this.formatValue(item, part.values[index], format)} – ` +
      `${this.formatValue(item, part.upper[index], format)}` :
      this.formatValue(item, (part.shown || part.values)[index], format);
  }

  formatValue(item, value, format = indicatorOf(item.key).format) {
    if (Number.isNaN(value) || value === undefined) {
      return "–";
    }
    // NOTE: A number under a tenth keeps the two digits that tell it: the level of the noise of a scheme is
    // a few points of the price, and one digit after the point made it 0.0.
    const size = Math.abs(value);
    const digits = size > 0 && size < 0.1 ? Math.min(NUMBER_DIGITS, Math.ceil(-Math.log10(size)) + 1) : 1;
    return format === "price" ? value.toFixed(this.view.digits) : format === "points" ? value.toFixed(0) :
      format === "decibel" ? `${value.toFixed(0)} dB` : value.toFixed(digits);
  }

  partColor(item, part, index, colors) {
    return elementColor(item, part.color || 0, !!part.apart, colors);
  }

  valueColor(item, part, index, colors) {
    if (part.kind === "bars") {
      return part.tone[index] > 0 ? colors.up : colors.down;
    } else if (part.colored && item.direction && index > 0) {
      return part.values[index] >= part.values[index - 1] ? colors.up : colors.down;
    }
    return this.partColor(item, part, index, colors);
  }

  // NOTE: An interactive indicator: click(point, state, inputs) gets the bar and the value under a click in
  // its own pane and returns its new state (null turns it off; the state is stored with the indicator, so it
  // must be plain JSON). atop(source, inputs, frame, state, result) returns lines drawn over the prices while
  // the state is not null; result is what compute returned for the same frame.
  fillAtop(item, frame) {
    const indicator = indicatorOf(item.key);
    if (item.hidden || item.state === null || !indicator.atop) {
      this.atop.delete(item.id);
      return false;
    }
    this.atop.set(item.id, indicator.atop(this.source, item.inputs, frame, item.state, this.results.get(item.id)));
    return true;
  }

  // NOTE: The lines are not clipped: a clipped line of the price plot vanished after a refit merged its new
  // data (ECharts 6 kept the old clip path). The values outside the window are NaN, so only the edge bars
  // of the window may stick out a little.
  atopSeries(item, colors) {
    const source = this.source;
    return this.atop.get(item.id).parts.map((part, index) => {
      const color = this.partColor(item, part, index, colors);
      return { id: `${item.id}/atop/${index}`, type: "line", xAxisIndex: 0, yAxisIndex: 0, silent: true,
        showSymbol: false, animation: false, clip: false, z: 5, emphasis: { disabled: true }, dimensions: ["x", "value"],
        encode: { x: "x", y: "value" }, data: packSeries(source.x, part.values),
        lineStyle: { width: 1.5, color, ...part.style }, itemStyle: { color } };
    });
  }

  press(event) {
    const pixel = [event.offsetX, event.offsetY];
    if (!this.chart || !this.source || !this.origin ||
      Math.hypot(pixel[0] - this.origin[0], pixel[1] - this.origin[1]) >= PAN_START) {
      return;
    }
    if (this.picker && this.chart.containPixel({ gridIndex: 0 }, pixel)) {
      const [x] = this.chart.convertFromPixel({ xAxisIndex: 0, yAxisIndex: 0 }, pixel);
      const index = this.indexAt(x);
      if (index >= 0) {
        this.picker(this.source.candles ? this.source.time[index] : Math.floor(this.timeAt(x)));
      }
      return;
    }
    for (const item of this.items) {
      const indicator = indicatorOf(item.key);
      const place = this.placed.get(item.id);
      if (!item.hidden && indicator.click && place && place[0] > 0 &&
        this.chart.containPixel({ gridIndex: place[0] }, pixel)) {
        const still = this.stills.get(item.id);
        const [x, value] = this.chart.convertFromPixel({ xAxisIndex: still === undefined ? place[0] : still,
          yAxisIndex: place[1] }, pixel);
        const index = still === undefined ? this.indexAt(x) : -1;
        const state = indicator.click({ index, value, time: index >= 0 ? this.source.time[index] : NaN,
          place: still === undefined ? NaN : x, frame: this.frame() }, item.state, item.inputs,
        this.results.get(item.id));
        this.change(item.id, { state: state === undefined ? null : state });
        return;
      }
    }
  }

  seriesOf(item, grid, axis, colors) {
    const result = this.results.get(item.id);
    const indicator = indicatorOf(item.key);
    const source = this.source;
    const smooth = chartOptions.smoothing > 0 ? 0.35 : 0;
    // NOTE: A still picture has an axis of its own (see option): its points lie evenly across the pane, or
    // at the places a part tells.
    const still = result.still ? this.stills.get(item.id) : undefined;
    const across = (part) => still === undefined ? source.x : part.places || stillPlaces(part.values.length);
    const base = { xAxisIndex: still === undefined ? grid : still, yAxisIndex: axis, silent: true,
      animation: this.animated(), z: 3, emphasis: { disabled: true } };
    const lineOf = (id, data, color, style) => ({ ...base, id, type: "line", showSymbol: false,
      dimensions: ["x", "value"], encode: { x: "x", y: "value" }, data, smooth,
      lineStyle: { width: 1.5, color, ...style }, itemStyle: { color } });
    const list = [];
    // NOTE: A part is a series of its own name: a series merges with the one of its id, so a part that takes
    // the place of another one (an element switched off) would keep the area or the style of the one before.
    result.parts.forEach((part, index) => {
      const id = `${item.id}/${index}/${part.name}`;
      const color = this.partColor(item, part, index, colors);
      if (part.kind === "bars") {
        list.push({ ...base, id, type: "custom", dimensions: ["x", "value", "tone"], encode: { x: "x", y: "value" },
          data: packSeries(source.x, part.values, part.tone), renderItem: barsRenderer(colors, source.candles),
          clip: true, animation: false, z: 2 });
      } else if (part.kind === "band") {
        // NOTE: The window of a robot is the stretch of its band in another color.
        if (chartOptions.bands) {
          const lower = cutSeries(source.time, part.values, part.window);
          const upper = cutSeries(source.time, part.upper, part.window);
          const cloud = (name, low, high, tone) => ({ ...base, id: `${id}/${name}`, type: "custom",
            dimensions: ["x", "lower", "upper", "previous", "previousLower", "previousUpper"],
            encode: { x: "x", y: ["lower", "upper"] },
            data: packSeries(source.x, low, high, shiftSeries(source.x), shiftSeries(low), shiftSeries(high)),
            renderItem: cloudRenderer(tone), clip: true, animation: false, z: 1 });
          list.push(cloud("cloud", lower.outside, upper.outside, alphaColor(color, 0.1)));
          if (part.window) {
            list.push(cloud("window", lower.inside, upper.inside, alphaColor(colors.warning, WINDOW_TONE)));
          }
        }
        list.push(lineOf(`${id}/lower`, packSeries(source.x, part.values), color, { width: 1, opacity: 0.8 }),
          lineOf(`${id}/upper`, packSeries(source.x, part.upper), color, { width: 1, opacity: 0.8 }));
      } else if (part.colored && item.direction) {
        const split = splitDirection(source.x, part.values);
        list.push(lineOf(`${id}/up`, split.up, colors.up), lineOf(`${id}/down`, split.down, colors.down));
      } else {
        // NOTE: A part with a halo has a wide pale stroke under the prices (z 3) and, `over`, its line over them.
        const data = packSeries(across(part), part.values);
        if (part.halo) {
          list.push(lineOf(`${id}/halo`, data, color, part.halo));
        }
        list.push({ ...lineOf(id, data, color, part.style),
          ...(part.area ? { areaStyle: { color: alphaColor(color, 0.18), origin: "start" } } : {}),
          ...(part.under ? { z: 2 } : part.over ? { z: 5 } : {}) });
      }
    });
    if (result.labels) {
      list.push({ ...base, id: `${item.id}/labels`, type: "custom", dimensions: ["x", "zero",
        { name: "text", type: "ordinal" }, "marked"], encode: { x: "x", y: "zero" }, data: result.labels, renderItem: labelsRenderer(colors, STUDY_COLORS[item.color %
        STUDY_COLORS.length]), clip: false, animation: false, z: 4 });
    }
    // NOTE: The window of a robot without a band is a shaded stretch of the prices, from its far edge to
    // its last tick. With a band the window is the brighter stretch of the band (see above).
    if (result.zones && result.zones.length > 0 && !(chartOptions.bands && result.parts.some((part) => part.window))) {
      const color = this.partColor(item, {}, 0, colors);
      list.push({ ...base, id: `${item.id}/zones`, type: "line", data: [], animation: false,
        markArea: { silent: true, animation: false, itemStyle: { color: alphaColor(color, ZONE_TONE),
          borderColor: alphaColor(color, ZONE_EDGE), borderWidth: 1 },
        data: result.zones.filter(Boolean).map(([start, end]) => [this.placeOf(start), this.placeOf(end)])
          .filter(([start, end]) => Number.isFinite(start) && end > start)
          .map(([start, end]) => [{ xAxis: start }, { xAxis: end }]) } });
    }
    const levels = indicator.levels || [];
    if (levels.length || indicator.zone) {
      list.push({ ...base, id: `${item.id}/levels`, type: "line", data: [], animation: false,
        markLine: { silent: true, symbol: "none", animation: false, label: { show: false },
          lineStyle: { color: colors.border, type: "dashed", width: 1 },
          data: levels.map((value) => ({ yAxis: value })) },
        markArea: indicator.zone && chartOptions.zones ? { silent: true, animation: false,
          itemStyle: { color: alphaColor(colors.text, 0.06) },
          data: [[{ yAxis: indicator.zone[0] }, { yAxis: indicator.zone[1] }]] } : undefined });
    }
    return list;
  }

  // NOTE: A pane of a robot that is a still picture (a spectrum, a curve) is made from a stretch of the prices,
  // and the History of a scheme keeps one (its mark, robot.KindMark): each is a row here, with the color of its
  // pane or of its element. `grid` is the pane of the row, 0 for a History: it has none. The rows of the panes
  // come first: their lanes are the lowest ones, so a funnel does not cross the lane of a History.
  stretchRows(colors, info) {
    const rows = [];
    const marks = [];
    if (!chartOptions.stretches || !this.source || this.source.count === 0) {
      return rows;
    }
    for (const item of this.items.filter((entry) => !entry.hidden)) {
      const result = this.results.get(item.id);
      const grid = info.grids.findIndex((entry) => entry.item === item);
      for (const [stretch, title, color, key] of result.marks || []) {
        marks.push({ id: `${item.id}/${key}`, stretch, title, grid: 0,
          color: this.partColor(item, { color }, 0, colors) });
      }
      if (result.still && result.stretch && grid > 0 && result.parts.length !== 0) {
        rows.push({ id: item.id, stretch: result.stretch, grid,
          color: this.partColor(item, result.parts[0], 0, colors),
          title: `${indicatorOf(item.key).plots.pane} · ${formatDuration(result.stretch[1] - result.stretch[0])}` });
      }
    }
    return [...rows, ...marks];
  }

  // NOTE: The legend of the prices is a part of the page over the corner of the plot, not of the picture: where
  // it ends ([right, bottom] in pixels of the plot), so that the name of a frame keeps clear of it.
  legendEdge() {
    const legend = this.overlay.querySelector(".chart-legend");
    let right = 0;
    for (const child of legend ? legend.children : []) {
      right = Math.max(right, child.offsetLeft + child.offsetWidth);
    }
    return legend ? [legend.offsetLeft + right, legend.offsetTop + legend.offsetHeight] : [0, 0];
  }

  stretchData() {
    return this.stretches.map((row, index) => [0, 0, index, row.id === this.linked ? 1 : 0]);
  }

  // NOTE: The lowest and the highest price the chart holds in a stretch of time, null when it holds none.
  stretchPrices(stretch) {
    const source = this.source;
    let low = Infinity;
    let high = -Infinity;
    for (let index = TimeGaps.below(source.time, stretch[0]); index < source.count &&
      source.time[index] <= stretch[1]; index++) {
      low = Math.min(low, source.bottom[index]);
      high = Math.max(high, source.top[index]);
    }
    return high >= low ? [low, high] : null;
  }

  // NOTE: A stretch is a lane at the foot of the prices, above the rows of the cursors: a stripe from its start
  // to its end in the color of its row, with its title on a plate before it (over it when there is no room); a
  // pane has the same stripe along its top edge, so the eye joins the two. The row under the pointer (`linked`,
  // see stretchUnder) is shown whole: a dashed frame around its prices with the title in the corner and, for a
  // pane, a funnel from the lane down to the pane and an outline of the pane. All is drawn in pixels by one
  // series that is not clipped: the funnel crosses the panes between. The name of the frame stands on its top
  // edge at its start, under the legend of the prices when the corner is there.
  stretchShape(row, area, colors) {
    const pixel = (time) => this.chart.convertToPixel({ xAxisIndex: 0 }, this.placeOf(time));
    const left = area.x;
    const right = area.x + area.width;
    const clamp = (value, low, high) => Math.min(high, Math.max(low, value));
    if (!row) {
      return null;
    }
    const from = pixel(row.stretch[0]);
    const till = pixel(row.stretch[1]);
    row.box = null;
    if (!Number.isFinite(till)) {
      return null;
    }
    const start = Number.isFinite(from) ? clamp(from, left, right) : left;
    const end = clamp(till, left, right);
    const cursors = (this.cursors.some((cursor) => cursor.flat) ? 1 : 0) +
      this.cursors.filter((cursor) => !cursor.flat).length;
    const middle = area.y + area.height - CURSOR_LABEL * cursors - STRETCH_EDGE -
      STRETCH_ROW * (this.stretches.indexOf(row) + 0.5);
    const probe = ChartStudy.probe || (ChartStudy.probe = document.createElement("canvas").getContext("2d"));
    const font = `10px ${colors.font}`;
    probe.font = font;
    const width = Math.ceil(probe.measureText(row.title).width) + 8;
    const before = start - STRETCH_TAG - width >= left;
    const tag = before ? start - STRETCH_TAG - width : Math.min(start + STRETCH_TAG, right - width);
    const plate = (x, y) => ({ type: "text", silent: true, x, y, style: { text: row.title, fill: colors.strong, font,
      verticalAlign: "middle", backgroundColor: colors.background, borderColor: alphaColor(row.color, STRETCH_LINK),
      borderWidth: 1, borderRadius: 2, padding: [1, 4] } });
    const children = [{ type: "rect", silent: true, shape: { x: start, y: middle - STRETCH_LANE / 2,
      width: Math.max(end - start, 1), height: STRETCH_LANE, r: 1 }, style: { fill: row.color } },
    plate(tag + 4, middle)];
    row.box = [Math.min(tag, start) - STRETCH_REACH, middle - STRETCH_ROW / 2,
      Math.max(end, tag + width) - Math.min(tag, start) + 2 * STRETCH_REACH, STRETCH_ROW];
    const pane = row.grid > 0 ? this.info.grids[row.grid] : null;
    if (pane) {
      children.push({ type: "rect", silent: true, shape: { x: left, y: pane.top, width: area.width,
        height: STRETCH_EDGE }, style: { fill: row.color } });
    }
    if (row.id !== this.linked) {
      return { type: "group", silent: true, children };
    }
    const prices = this.stretchPrices(row.stretch);
    if (prices && end > start) {
      const edge = (price) => clamp(this.chart.convertToPixel({ yAxisIndex: 0 }, price), area.y,
        area.y + area.height);
      const top = Math.max(area.y, edge(prices[1]) - STRETCH_PAD);
      const bottom = Math.min(area.y + area.height, edge(prices[0]) + STRETCH_PAD);
      const corner = Math.min(start + STRETCH_TAG, right - width);
      const legend = this.legend || [0, 0];
      const under = corner < legend[0] + STRETCH_TAG && top - STRETCH_ROW / 2 < legend[1];
      children.push({ type: "rect", name: "stretch-frame", silent: true, shape: { x: start, y: top,
        width: end - start, height: Math.max(bottom - top, 1) }, style: { fill: alphaColor(row.color, STRETCH_TONE),
        stroke: row.color, lineWidth: 1, lineDash: [4, 3] } },
      plate(corner + 4, under ? legend[1] + STRETCH_ROW : Math.max(top, area.y + STRETCH_ROW / 2)));
    }
    if (pane) {
      const foot = middle + STRETCH_LANE / 2;
      children.push({ type: "polygon", name: "stretch-funnel", silent: true, shape: { points: [[start, foot],
        [end, foot], [right, pane.top], [left, pane.top]] }, style: { fill: alphaColor(row.color, STRETCH_TONE) } },
      { type: "polyline", silent: true, shape: { points: [[start, foot], [left, pane.top]] },
        style: { stroke: alphaColor(row.color, STRETCH_LINK), lineWidth: 1, fill: "none" } },
      { type: "polyline", silent: true, shape: { points: [[end, foot], [right, pane.top]] },
        style: { stroke: alphaColor(row.color, STRETCH_LINK), lineWidth: 1, fill: "none" } },
      { type: "rect", silent: true, shape: { x: left + 0.5, y: pane.top + 0.5, width: area.width - 1,
        height: pane.height - 1 }, style: { fill: "none", stroke: row.color, lineWidth: 1 } });
    }
    return { type: "group", silent: true, children };
  }

  // NOTE: The row of the stretches a point of the plot belongs to: the pane of the row or its lane; null: none.
  stretchUnder(x, y) {
    const info = this.info;
    if (!info || x < info.left || x > this.plot.clientWidth - info.right) {
      return null;
    }
    for (const row of this.stretches) {
      const pane = row.grid > 0 ? info.grids[row.grid] : null;
      const box = row.box;
      if ((pane && y >= pane.top && y <= pane.top + pane.height) ||
        (box && x >= box[0] && x <= box[0] + box[2] && y >= box[1] && y <= box[1] + box[3])) {
        return row.id;
      }
    }
    return null;
  }

  // NOTE: The row under the pointer is drawn anew with its frame and funnel, the one before without them.
  link(id) {
    if (id === this.linked || (id !== null && !this.stretches.some((row) => row.id === id))) {
      return;
    }
    this.linked = id;
    this.legend = id === null ? null : this.legendEdge();
    if (this.chart && this.stretches.length !== 0) {
      this.chart.setOption({ series: [{ id: "stretches", data: this.stretchData() }] }, { lazyUpdate: true });
    }
  }

  priceLines(colors) {
    const view = this.view;
    const source = this.source;
    const digits = view.digits;
    const data = [];
    if (chartOptions.last && source.count > 0) {
      const last = source.close[source.count - 1];
      const previous = source.count > 1 ? source.close[source.count - 2] : last;
      const color = last >= previous ? colors.up : colors.down;
      data.push({ name: "last", yAxis: view.candles ? last : source.bottom[source.count - 1],
        lineStyle: { color, type: "dashed", width: 1, opacity: 0.8 },
        label: { show: true, position: "end", distance: 2, formatter: (params) => Number(params.value).toFixed(digits),
          color: "#ffffff", backgroundColor: color, padding: [2, 4], borderRadius: 2, fontFamily: colors.mono,
          fontSize: 11 } });
    }
    for (const entry of this.lines) {
      const color = entry.side === "buy" ? colors.up : colors.down;
      const position = entry.kind === "position";
      const title = position ? `${entry.side === "buy" ? "BUY" : "SELL"} ${entry.volume.toFixed(2)}` :
        `${entry.type.toUpperCase()} ${entry.volume.toFixed(2)}`;
      const label = (text, tone) => ({ show: true, position: "insideStartTop", formatter: text, color: tone,
        fontFamily: colors.font, fontSize: 11, fontWeight: 600 });
      data.push({ name: `${entry.kind}:${entry.id}`, yAxis: entry.price,
        lineStyle: { color, type: position ? "solid" : "dotted", width: 1 }, label: label(title, color) });
      if (position && entry.stop) {
        data.push({ name: `${entry.kind}:${entry.id}`, yAxis: entry.stop,
          lineStyle: { color: colors.down, type: "dashed", width: 1, opacity: 0.7 }, label: label("SL", colors.down) });
      }
      if (position && entry.take) {
        data.push({ name: `${entry.kind}:${entry.id}`, yAxis: entry.take,
          lineStyle: { color: colors.up, type: "dashed", width: 1, opacity: 0.7 }, label: label("TP", colors.up) });
      }
    }
    return { symbol: "none", animation: false, precision: digits, emphasis: { lineStyle: { width: 2 } }, data };
  }

  markSeries(colors) {
    const source = this.source;
    const stacks = new Map();
    const tone = { info: colors.accent, warning: colors.warning, error: colors.error, success: colors.success };
    const data = [];
    const links = [];
    for (const mark of this.marks) {
      const x = source.x[mark.index];
      if (mark.type === "trade") {
        // NOTE: An entry is an arrow that points at its price: a buy from below, a sell from above. An
        // exit is a diamond on its price, so a turn (exit and entry on one tick) shows both. The outline
        // in the color of the text keeps them apart from the price line, which has the same colors.
        const enter = mark.entry === "in";
        const buy = mark.side === "buy";
        const color = enter ? (buy ? colors.up : colors.down) : mark.profit >= 0 ? colors.up : colors.down;
        data.push({ value: [x, mark.price], mark, symbol: enter ? "triangle" : "diamond",
          symbolSize: enter ? TRADE_ENTRY_SIZE : TRADE_EXIT_SIZE, symbolRotate: enter && !buy ? 180 : 0,
          symbolOffset: [0, enter ? (buy ? TRADE_ENTRY_GAP : -TRADE_ENTRY_GAP) : 0],
          itemStyle: { color, borderColor: colors.strong, borderWidth: 1.5, shadowColor: colors.background,
            shadowBlur: 3 } });
        if (mark.link) {
          links.push([{ coord: [source.x[mark.link.index], mark.link.price] }, { coord: [x, mark.price],
            lineStyle: { color, type: "dotted", width: 1, opacity: 0.9 } }]);
        }
        continue;
      }
      const above = mark.type === "note" || mark.side === "sell";
      const key = `${mark.index}/${above}`;
      const level = stacks.get(key) || 0;
      stacks.set(key, level + 1);
      if (mark.type === "signal") {
        const color = mark.side === "buy" ? colors.up : colors.down;
        data.push({ value: [x, above ? source.top[mark.index] : source.bottom[mark.index]], mark, symbol: "triangle",
          symbolSize: 8, symbolRotate: above ? 180 : 0, symbolOffset: [0, (above ? -1 : 1) * (11 + level * 18)],
          itemStyle: { color, borderColor: colors.background, borderWidth: 1 } });
      } else {
        data.push({ value: [x, source.top[mark.index]], mark, symbol: "circle", symbolSize: 18,
          symbolOffset: [0, -(18 + level * 20)],
          itemStyle: { color: tone[mark.level] || colors.accent, borderColor: colors.background, borderWidth: 1.5 },
          label: { show: true, position: "inside", formatter: MARK_GLYPHS[mark.level] || MARK_GLYPHS.info,
            fontFamily: "codicon", fontSize: 12, color: "#ffffff" } });
      }
    }
    // NOTE: The labels of the cursors sit above the bottom edge of the plot, clear of the legend, one
    // line higher each, so two cursors side by side stay readable.
    // Cursors that come in numbers (breakpoints) are `flat`: they share the lowest line and their label is
    // a glyph in their color, with no plate. A cursor with a handle has it for a label (see renderHandles).
    let rows = this.cursors.some((cursor) => cursor.flat) ? 1 : 0;
    for (const cursor of this.cursors) {
      const x = this.placeOf(cursor.time);
      const row = cursor.flat ? 0 : rows++;
      if (Number.isFinite(x)) {
        const color = tone[cursor.level] || colors.accent;
        links.push({ xAxis: x, lineStyle: { color, type: cursor.dashed ? "dashed" : "solid", width: 1,
          opacity: cursor.faint ? 0.6 : 1 },
          label: { show: !cursor.handle, position: "start", distance: -(CURSOR_LABEL * (row + 1)), formatter: cursor.label,
            color: cursor.glyph ? color : "#ffffff", backgroundColor: cursor.glyph ? "transparent" : color,
            padding: cursor.glyph ? 0 : [2, 4], borderRadius: 2, fontFamily: cursor.glyph ? "codicon" : colors.font,
            fontSize: cursor.glyph ? 14 : 11, fontWeight: cursor.glyph ? 400 : 600 } });
      }
    }
    return { id: "marks", type: "scatter", xAxisIndex: 0, yAxisIndex: 0, data, z: 10, cursor: "pointer",
      animation: this.animated(), emphasis: { scale: 1.25 },
      markLine: { silent: true, symbol: "none", animation: false, label: { show: false }, data: links } };
  }

  // NOTE: What a chart without records says stands in the middle of the prices, clear of the legend.
  emptyNote(colors, info) {
    const text = this.view.emptyText();
    const grid = info.grids[0];
    const height = text.split("\n").length * EMPTY_LINE;
    return { type: "text", left: "center", top: Math.max(grid.top + EMPTY_TOP, grid.top + (grid.height - height) / 2),
      style: { text, fill: colors.text, lineHeight: EMPTY_LINE, textAlign: "center" } };
  }

  option(colors, info, reset) {
    const view = this.view;
    const source = this.source;
    const candles = view.candles;
    const count = source.count;
    const digits = view.digits;
    const animation = this.animated();
    const axisLine = { lineStyle: { color: colors.grid } };
    const all = info.grids.map((grid, index) => index);
    const last = info.grids.length - 1;
    // NOTE: A tick chart with a level of detail holds only the ticks around its window, its time axis
    // covers the whole history of the symbol (view.span).
    const span = view.span;
    const first = span ? span.min : count > 0 ? source.x[0] : 0;
    const final = span ? span.max : count > 0 ? source.x[count - 1] : 1;
    // NOTE: The axis of a tick chart is not a time axis of ECharts: the pauses are cut out of it
    // (TimeGaps), a value of the axis is a place and the labels come from timeTicks().
    const shown = !reset && this.chart ? this.range() : null;
    const frame = candles ? null : shown && shown.endValue > shown.startValue ? [shown.startValue, shown.endValue] :
      span && view.detail.window ? view.detail.window : [first, final];
    const ticks = frame ? this.tickSet(frame[0], frame[1], true) : null;
    const xAxis = info.grids.map((grid, index) => ({
      id: `x${index}`, gridIndex: index, type: "value", scale: true,
      min: candles ? first - 0.5 - this.margin[0] : count > 0 || span ? first - this.margin[0] : undefined,
      max: candles ? final + 0.5 + this.margin[1] : count > 0 || span ? final + this.margin[1] : undefined,
      minInterval: candles ? 1 : undefined,
      axisLine, axisTick: { show: index === last, customValues: ticks ? ticks.values : undefined },
      axisLabel: { show: index === last, color: colors.text, hideOverlap: true, alignMinLabel: "left",
        alignMaxLabel: "right", customValues: ticks ? ticks.values : undefined,
        formatter: candles ? (value) => this.timeLabel(value) : (value) => this.ticks.labels.get(value) || "" },
      splitLine: { show: !candles && chartOptions.grid, lineStyle: { color: colors.grid } },
      axisPointer: { label: { show: index === last } },
    }));
    // NOTE: A still picture (a spectrum) has an axis of its own in its pane, from 0 to 1 and out of the
    // zoom: the prices move and stretch, the picture stays. The time axis of the pane goes on under it.
    this.stills.clear();
    for (const item of this.items.filter((entry) => !entry.hidden && this.results.get(entry.id).still)) {
      this.stills.set(item.id, xAxis.length);
      xAxis.push({ id: `x/${item.id}`, gridIndex: Math.max(0, info.grids.findIndex((grid) => grid.item === item)),
        type: "value", min: 0, max: 1, show: false, axisPointer: { show: false } });
    }
    // NOTE: The stretches have such an axis over the prices: a zoom filters the records out of the window, and a
    // stretch that begins before the window would go with them.
    const lanes = xAxis.length;
    xAxis.push({ id: "x/stretches", gridIndex: 0, type: "value", min: 0, max: 1, show: false,
      axisPointer: { show: false } });
    // NOTE: The scale stretches to the lines of positions and orders that are near the visible prices,
    // far lines stay out of sight instead of flattening the candles.
    const prices = this.lines.flatMap((entry) => [[entry.price, 1.1], [entry.stop, 0.75], [entry.take, 0.75]])
      .filter(([value]) => value);
    const near = (extent) => prices.filter(([value, share]) => Math.abs(value - (extent.min + extent.max) / 2) <=
      (extent.max - extent.min) * share).map(([value]) => value);
    const reach = (extent) => {
      const calm = this.calm(extent);
      return { min: Math.min(calm.min, ...near(calm)), max: Math.max(calm.max, ...near(calm)) };
    };
    const yAxis = [{ id: "y0", gridIndex: 0, type: "value", scale: true, position: "right",
      min: (extent) => this.glide("y0", "min", reach(extent)),
      max: (extent) => this.glide("y0", "max", reach(extent)),
      axisLabel: { color: colors.text, fontFamily: colors.mono, showMinLabel: false, showMaxLabel: false,
        formatter: (value) => value.toFixed(digits) },
      splitLine: { show: chartOptions.grid, lineStyle: { color: colors.grid } } },
    // NOTE: The notches of the pauses have an axis of their own, so they never touch the scale of the
    // prices. The axis is always there: an axis that comes and goes shifts the indexes of the others.
    { id: "y/pauses", gridIndex: 0, type: "value", show: false, min: 0, max: 1, axisPointer: { show: false } }];
    this.formats = [null, null];
    this.placed.clear();
    const series = [];
    const lines = this.priceLines(colors);
    const smooth = chartOptions.smoothing > 0 ? 0.35 : 0;
    if (candles) {
      series.push({ id: "shadow", type: "line", silent: true, showSymbol: false, animation: false,
        dimensions: ["x", "value"], encode: { x: "x", y: "value" }, data: packSeries(source.x, source.close),
        lineStyle: { opacity: 0 }, emphasis: { disabled: true }, z: 0 });
      series.push({ id: "price", name: "candles", type: "custom", dimensions: CANDLE_FIELDS,
        encode: { x: "index", y: ["open", "close", "low", "high"] }, data: this.display,
        renderItem: candleRenderer(state.candleStyle, colors), clip: true, animation: false, z: 4, markLine: lines });
    } else {
      const stepped = chartOptions.shape === "steps";
      const tick = (id, field, color, extra) => ({ id, name: field, type: "line", showSymbol: false,
        sampling: "minmax", dimensions: TICK_FIELDS, encode: { x: "time", y: field }, data: this.display, animation,
        smooth: stepped ? 0 : smooth, step: stepped ? "end" : false, lineStyle: { width: 1.25, color },
        itemStyle: { color }, z: 4, emphasis: { disabled: true }, ...extra });
      const base = this.middle ? colors.mid : colors.bid;
      const tone = chartOptions.gradient ? { type: "linear", x: 0, y: 0, x2: 0, y2: 1, colorStops: [
        { offset: 0, color: alphaColor(base, AREA_TONE) }, { offset: 1, color: alphaColor(base, 0) }] } :
        alphaColor(base, AREA_FLAT);
      const band = this.band;
      const area = chartOptions.area ? { origin: "start", color: tone, opacity: 1 } : undefined;
      if (this.middle) {
        series.push(tick("price", "mid", colors.mid, { dimensions: ["time", "mid"], data: this.middle,
          markLine: lines, areaStyle: area }));
      } else {
        series.push(tick("price", "bid", colors.bid, { markLine: lines, stack: band ? "spread" : undefined,
          areaStyle: area }));
      }
      if (band) {
        // NOTE: The band is the spread stacked on the bid: a line without a stroke, only its area is seen.
        series.push(tick("spread", "spread", colors.ask, { dimensions: ["time", "bid", "spread"], data: band,
          stack: "spread", silent: true, lineStyle: { opacity: 0 }, tooltip: { show: false }, z: 2,
          areaStyle: { color: alphaColor(colors.ask, SPREAD_TONE), opacity: 1 } }));
      }
      if (chartOptions.ask && !this.middle) {
        series.push(tick("ask", "ask", colors.ask));
      }
    }
    for (const item of this.items.filter((entry) => !entry.hidden)) {
      const indicator = indicatorOf(item.key);
      const result = this.results.get(item.id);
      const bars = result.parts.some((part) => part.kind === "bars" || part.area);
      const rest = bars ? 0 : undefined;
      const pane = info.grids.findIndex((grid) => grid.item === item);
      const own = pane > 0 || indicator.group === "pane";
      let axis = 0;
      if (own) {
        axis = yAxis.length;
        this.formats.push(item);
        yAxis.push({ id: `y/${item.id}`, gridIndex: Math.max(0, pane), type: "value", scale: true,
          position: pane > 0 ? "right" : "left", show: pane > 0, splitNumber: 2,
          min: indicator.bounds ? indicator.bounds[0] : (extent) => this.glide(item.id, "min", extent, rest),
          max: indicator.bounds ? indicator.bounds[1] : (extent) => this.glide(item.id, "max", extent, rest),
          axisLabel: { color: colors.text, fontFamily: colors.mono, showMinLabel: false, showMaxLabel: false,
            formatter: (value) => this.formatValue(item, value) },
          splitLine: { show: chartOptions.grid, lineStyle: { color: colors.grid } } });
      }
      this.placed.set(item.id, [Math.max(0, pane), axis]);
      series.push(...this.seriesOf(item, Math.max(0, pane), axis, colors));
    }
    for (const item of this.items.filter((entry) => this.atop.has(entry.id))) {
      series.push(...this.atopSeries(item, colors));
    }
    series.push(this.markSeries(colors));
    this.stretches = this.stretchRows(colors, info);
    this.linked = this.stretches.some((row) => row.id === this.linked) ? this.linked : null;
    if (this.stretches.length !== 0) {
      series.push({ id: "stretches", type: "custom", xAxisIndex: lanes, yAxisIndex: 1, silent: true, clip: false,
        animation: false, z: 6, tooltip: { show: false }, dimensions: ["x", "y", "row", "linked"],
        encode: { x: "x", y: "y" }, data: this.stretchData(),
        renderItem: (params, api) => this.stretchShape(this.stretches[api.value(2)], params.coordSys, colors) });
    }
    if (this.pauses.length !== 0) {
      series.push({ id: "pauses", type: "custom", xAxisIndex: 0, yAxisIndex: 1, silent: true,
        dimensions: ["x", "span", "near"], encode: { x: "x" }, data: this.pauses, clip: true,
        animation: false, z: 2, tooltip: { show: false }, renderItem: pauseRenderer(colors) });
    }
    const option = {
      backgroundColor: "transparent",
      animation,
      animationDuration: animationTime("animationAppear"),
      animationDurationUpdate: animationTime("animationMove"),
      animationEasing: animationEasing(),
      animationEasingUpdate: animationEasing(),
      textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
      grid: info.grids.map((grid, index) => ({ id: `g${index}`, left: info.left, right: info.right, top: grid.top,
        height: grid.height, containLabel: false, outerBoundsMode: "none", show: index > 0, borderWidth: 0,
        backgroundColor: alphaColor(colors.text, 0.03) })),
      axisPointer: { link: [{ xAxisIndex: all }], triggerOn: this.trigger() },
      tooltip: {
        trigger: "axis", triggerOn: this.trigger(), showContent: chartOptions.tooltip, confine: true,
        transitionDuration: 0,
        axisPointer: { type: "cross", animation: false, lineStyle: { color: colors.border },
          crossStyle: { color: colors.border }, label: { backgroundColor: colors.border, color: colors.strong,
            fontFamily: colors.mono, fontSize: 11,
            formatter: (params) => {
              if (params.axisDimension === "x") {
                return this.timeLabel(params.value);
              }
              const item = this.formats[params.axisIndex];
              return item ? this.formatValue(item, Number(params.value)) : Number(params.value).toFixed(digits);
            } } },
        backgroundColor: colors.background, borderColor: colors.border, padding: [6, 10],
        textStyle: { color: colors.strong, fontFamily: colors.mono, fontSize: 12 },
        formatter: (items) => this.tooltip(items, colors),
      },
      xAxis,
      yAxis,
      dataZoom: [
        { id: "inside", type: "inside", xAxisIndex: all, filterMode: "filter", zoomLock: true,
          moveOnMouseMove: false,
          minValueSpan: candles ? CANDLES_LEAST : undefined, throttle: ZOOM_THROTTLE },
        { id: "slider", type: "slider", show: chartOptions.slider, xAxisIndex: all, height: 16, bottom: 6,
          left: info.left, right: info.right,
          showDetail: false, brushSelect: false, throttle: ZOOM_THROTTLE, borderColor: colors.grid,
          backgroundColor: "transparent",
          fillerColor: alphaColor(colors.accent, 0.14), moveHandleSize: 0,
          handleStyle: { color: colors.border, borderColor: colors.border },
          dataBackground: { lineStyle: { color: colors.text, opacity: 0.35 },
            areaStyle: { color: colors.text, opacity: 0.1 } },
          selectedDataBackground: { lineStyle: { color: colors.accent, opacity: 0.7 },
            areaStyle: { color: colors.accent, opacity: 0.12 } } },
      ],
      series,
      graphic: count === 0 && !span ? [this.emptyNote(colors, info)] : [],
    };
    // NOTE: A chart that opens with the last month shows the whole month when its candles are few
    // enough to tell apart, else the latest candles.
    if (reset && candles && count > (view.latest ? MONTH_CANDLES : INITIAL_CANDLES)) {
      const start = view.params.kind === "live" || view.latest ? final - INITIAL_CANDLES + 1 : first;
      option.dataZoom[0].startValue = start;
      option.dataZoom[0].endValue = start + INITIAL_CANDLES - 1;
    } else if (reset && span && view.detail.window) {
      [option.dataZoom[0].startValue, option.dataZoom[0].endValue] = view.detail.window;
    }
    return option;
  }

  // NOTE: The value axes are scaled here, not by ECharts: its own scale snaps to round numbers, so the
  // plot jumps when a high or a low enters the window during a drag. An edge of an axis follows its
  // target like a damped spring and moves by the time that has passed, so every repaint of a drag gets
  // the next step for free; when the repaints stop before the edge has arrived, settle() asks for a few
  // more, one per painted frame. Only a move by the user glides: a new tick or a fresh chart is scaled
  // at once. Bars stand on `rest`, that side gets no margin.
  glide(axis, side, extent, rest) {
    if (!Number.isFinite(extent.min) || !Number.isFinite(extent.max)) {
      return null;
    }
    const low = rest === undefined ? extent.min : Math.min(extent.min, rest);
    const high = rest === undefined ? extent.max : Math.max(extent.max, rest);
    const span = high - low || Math.abs(high) * 0.001 || 1;
    const edge = side === "min" ? low : high;
    const target = edge === rest ? edge : edge + (side === "min" ? -span : span) * SCALE_PAD;
    const key = `${axis}/${side}`;
    const now = performance.now();
    const state = this.scales.get(key);
    this.unpainted = true;
    this.stepped = now;
    if (!this.settling) {
      this.driven = now;
    }
    const glide = animationTime("animationScale");
    if (!state || !chartOptions.animation || glide === 0 || !(this.settling || now - this.touched < SCALE_HOLD)) {
      this.scales.set(key, { value: target, speed: 0, time: now });
      this.moving.delete(key);
      return target;
    }
    const rate = 2 / glide;
    const time = this.moving.has(key) ? Math.min(now - state.time, SCALE_STEP) : SCALE_FRAME;
    const offset = state.value - target;
    const push = (state.speed + rate * offset) * time;
    const fade = Math.exp(-rate * time);
    state.speed = (state.speed - rate * push) * fade;
    state.value = target + (offset + push) * fade;
    state.time = now;
    if (Math.abs(state.value - target) < span * SCALE_NEAR && Math.abs(state.speed) * glide < span * SCALE_NEAR) {
      state.value = target;
      state.speed = 0;
      this.moving.delete(key);
      return target;
    }
    this.moving.add(key);
    if (!this.settleFrame) {
      this.settleFrame = requestAnimationFrame(() => this.settle());
    }
    return state.value;
  }

  touch(pressed) {
    this.pressed = pressed;
    this.touched = performance.now();
    if (!pressed) {
      this.pan(false);
    }
  }

  trigger() {
    return this.panning || !chartOptions.crosshair ? "none" : "mousemove|click";
  }

  // NOTE: The crosshair and the tooltip of every mouse move cost more than the shift of the window
  // itself, so they rest while the chart is dragged and come back with the next move after it. So does
  // the update animation of the lines: every step of a drag would start it again.
  pan(active) {
    if (this.panning === active || !this.chart) {
      return;
    }
    this.panning = active;
    const series = this.chart.getModel().getSeries();
    if (active) {
      this.lively = series.filter((model) => model.get("animation", true)).map((model) => model.id);
    }
    const known = new Set(series.map((model) => model.id));
    const animation = this.animated();
    this.chart.setOption({ axisPointer: { triggerOn: this.trigger() }, tooltip: { triggerOn: this.trigger() },
      series: this.lively.filter((id) => known.has(id)).map((id) => ({ id, animation })) });
    if (active) {
      this.chart.dispatchAction({ type: "hideTip" });
      this.chart.dispatchAction({ type: "updateAxisPointer", currTrigger: "leave" });
      this.setHover(-1);
    }
  }

  // NOTE: getOption() copies the whole option, the model of the zoom answers at once.
  range() {
    const zoom = this.chart ? this.chart.getModel().getComponent("dataZoom", 0) : null;
    if (!zoom) {
      return null;
    }
    const [start, end] = zoom.getPercentRange() || [];
    const [startValue, endValue] = zoom.getValueRange() || [];
    return { start, end, startValue, endValue };
  }

  // NOTE: The time axis covers the records and the empty margins a zoom has asked for.
  bounds() {
    const source = this.source;
    const span = this.view.span;
    if (span) {
      return { min: span.min, max: span.max, least: TICKS_LEAST };
    } else if (!source || source.count === 0) {
      return null;
    }
    const first = source.x[0];
    const final = source.x[source.count - 1];
    return source.candles ? { min: first - 0.5, max: final + 0.5, least: CANDLES_LEAST } :
      { min: first, max: final, least: TICKS_LEAST };
  }

  zoomed() {
    popover.close();
    this.placeHandles();
    this.updateValues();
    this.retick();
    this.scheduleRefit();
    const zoom = this.range();
    const bounds = this.bounds();
    if (zoom && bounds && zoom.endValue >= bounds.max - (bounds.max - bounds.min) * APPEND_NEAR) {
      this.view.append();
    }
    this.view.refine(zoom);
  }

  // NOTE: The rectangles of the plots of the prices and of every pane, in pixels of the chart.
  plots() {
    const model = this.chart && this.info ? this.chart.getModel() : null;
    return model ? this.info.grids.map((grid, index) => model.getComponent("grid", index)).filter(Boolean)
      .map((grid) => grid.coordinateSystem.getRect()) : [];
  }

  // NOTE: The wheel zooms around the pointer: the record under it stays under it. The zoom of ECharts
  // slides the window instead, as soon as the window is at an edge of the records or as narrow as it
  // may be. Here the window keeps its place: at an edge the axis gets an empty margin, at a limit the
  // wheel does nothing. A pointer over the empty margin holds the nearest edge of the records in its
  // place, so the records never leave the window. Several turns within one frame make one repaint.
  wheel(event) {
    const turn = Math.abs(event.wheelDelta || 0);
    const step = WHEEL_ZOOM[turn > 3 ? 2 : turn > 1 ? 1 : 0];
    if (turn !== 0) {
      this.zoomAround(event, event.offsetX, event.offsetY, event.wheelDelta > 0 ? 1 / step : step);
    }
  }

  pinch(event) {
    if (event.pinchScale > 0 && event.pinchScale !== 1) {
      this.zoomAround(event, event.pinchX, event.pinchY, 1 / event.pinchScale);
    }
  }

  zoomAround(event, x, y, factor) {
    const bounds = this.bounds();
    const zoom = this.range();
    if (!bounds || !zoom || !Number.isFinite(zoom.startValue) || !Number.isFinite(zoom.endValue)) {
      return;
    }
    const rect = this.plots().find((item) => item.contain(x, y));
    if (!rect) {
      return;
    }
    event.event.preventDefault();
    event.event.stopPropagation();
    const [start, end] = this.target || [zoom.startValue, zoom.endValue];
    if (!(end > start)) {
      return;
    }
    const most = bounds.max - bounds.min;
    const span = Math.min(Math.max((end - start) * factor, Math.min(bounds.least, most)), most);
    const anchor = Math.min(Math.max(start + (end - start) * (x - rect.x) / rect.width, bounds.min),
      bounds.max);
    const origin = anchor - (anchor - start) * span / (end - start);
    this.target = [origin, origin + span];
    if (!this.wheelFrame) {
      this.wheelFrame = requestAnimationFrame(() => this.zoomTo());
    }
  }

  // NOTE: The window is set in percent of the axis, as the zoom of ECharts sets it: a window at the
  // right end stays there when new records come ("Follow the Latest Price").
  zoomTo() {
    const bounds = this.bounds();
    const target = this.target;
    this.wheelFrame = 0;
    this.target = null;
    if (!this.chart || !bounds || !target) {
      return;
    }
    const margin = [Math.max(0, bounds.min - target[0]), Math.max(0, target[1] - bounds.max)];
    const low = bounds.min - margin[0];
    const whole = bounds.max + margin[1] - low;
    const share = { start: (target[0] - low) / whole * 100, end: (target[1] - low) / whole * 100 };
    if (margin[0] === this.margin[0] && margin[1] === this.margin[1]) {
      this.chart.dispatchAction({ type: "dataZoom", ...share });
      return;
    }
    this.margin = margin;
    this.chart.setOption({ xAxis: this.info.grids.map((grid, index) => ({ id: `x${index}`, min: low,
      max: low + whole })), dataZoom: [{ id: "inside", ...share }] });
    this.zoomed();
  }

  // NOTE: An empty zoom action repaints the chart without its update animation and without an event.
  // It waits while the drag itself repaints the chart: every frame belongs to the shift of the window.
  // A chart that is not painted any more (a hidden tab) ends the wait.
  settle() {
    this.settleFrame = 0;
    if (!this.chart || this.moving.size === 0) {
      return;
    }
    const start = performance.now();
    if (start - this.stepped > Math.max(SCALE_HOLD, SCALE_TAIL * animationTime("animationScale"))) {
      this.moving.clear();
      return;
    }
    if (!this.unpainted && start - this.driven >= SCALE_STEP) {
      this.settling = true;
      try {
        this.chart.dispatchAction({ type: "dataZoom", animation: { duration: 0 } }, { silent: true });
      } finally {
        this.settling = false;
      }
      for (const key of this.moving) {
        if (this.scales.get(key).time < start) {
          this.moving.delete(key);
        }
      }
    }
    if (this.moving.size !== 0) {
      this.settleFrame = requestAnimationFrame(() => this.settle());
    }
  }

  // NOTE: A redraw that the user did not ask for (a new tick, a deal of a robot) is not animated:
  // an animation of 60 ms paints the whole canvas six times more per tick.
  animated() {
    return chartOptions.animation && !this.still && !this.panning;
  }

  draw(reset, still) {
    const view = this.view;
    if (!view.host || typeof echarts === "undefined") {
      return;
    }
    this.still = !!still && !reset;
    // NOTE: A chart in a background tab has no size yet: it is drawn when the tab is shown. So is a chart
    // whose panel is not in the window yet (a view that had nothing to wait for when it was made).
    if (!view.host.isConnected || view.host.clientHeight === 0) {
      this.waiting = true;
      this.fresh = this.fresh || reset;
      return;
    }
    // NOTE: A view that reloads (another timeframe or mode) has no records until its new page comes and
    // keeps the old picture: a redraw before that (a resize, a theme) would draw the empty data.
    if (view.reloading && this.chart) {
      this.fresh = this.fresh || reset;
      return;
    }
    reset = reset || !!this.fresh || !this.chart;
    this.waiting = false;
    this.fresh = false;
    if (reset) {
      this.scales.clear();
      this.moving.clear();
      this.margin = [0, 0];
      this.target = null;
    }
    if (!this.chart) {
      this.create();
    }
    this.prepare();
    const colors = view.palette();
    this.colors = colors;
    this.info = this.layout(colors);
    // NOTE: replaceMerge keeps the index of an axis that stays and leaves a hole for a removed one, so the
    // indices of the series no longer match when a pane in the middle goes away: ECharts throws inside
    // setOption and the chart stops. A new set of axes is drawn from scratch with the window kept.
    const option = this.option(colors, this.info, reset);
    const axes = [option.xAxis, option.yAxis].map((list) => [].concat(list).map((axis) => axis.id).join(","))
      .join("|");
    const rebuild = !reset && axes !== this.axes;
    const zoom = rebuild ? this.range() : null;
    if (zoom && zoom.endValue > zoom.startValue) {
      for (const entry of option.dataZoom) {
        Object.assign(entry, { startValue: zoom.startValue, endValue: zoom.endValue });
      }
    }
    this.axes = axes;
    // NOTE: An update animation of a line that still runs (the window has just changed) goes on over the
    // shape a draw without animation sets, and the line stays between its old and its new records until
    // the next repaint: such animations are taken to their end first.
    if (this.still) {
      for (const shape of this.chart.getZr().storage.getDisplayList(false)) {
        if (shape.animators.length !== 0) {
          shape.stopAnimation(null, true);
        }
      }
    }
    this.chart.setOption(option, reset || rebuild ? { notMerge: true } :
      { replaceMerge: ["series", "grid", "xAxis", "yAxis", "graphic"] });
    this.renderOverlay(colors);
    this.renderHandles();
    this.reveal();
    this.scheduleRefit();
  }

  tooltip(items, colors) {
    const entry = (Array.isArray(items) ? items : [items]).find((item) => item.axisDim === "x");
    const index = entry ? this.indexAt(entry.axisValue) : -1;
    if (index < 0) {
      return "";
    }
    const source = this.source;
    const record = this.record(index);
    const digits = source.digits;
    const rows = [`<b>${this.formatKey(record.time)}</b>`];
    if (source.candles) {
      const change = record.close - record.open;
      rows.push(`Open ${record.open.toFixed(digits)}`, `High ${record.high.toFixed(digits)}`,
        `Low ${record.low.toFixed(digits)}`, `Close ${record.close.toFixed(digits)}`,
        `Change ${change >= 0 ? "+" : ""}${change.toFixed(digits)}`);
    } else {
      rows.push(...(this.middle ? [`Middle ${((record.bid + record.ask) / 2).toFixed(digits + 1)}`] : []),
        `Bid ${record.bid.toFixed(digits)}`, `Ask ${record.ask.toFixed(digits)}`,
        `Spread ${Math.round((record.ask - record.bid) * 10 ** digits)}`);
    }
    for (const item of this.items.filter((study) => !study.hidden)) {
      const result = this.results.get(item.id);
      const parts = result.parts.map((part, order) => {
        const place = this.partIndex(result, part, index);
        const color = this.valueColor(item, part, place, colors);
        const text = this.partText(item, part, place);
        return `<span style="color:${color}">${text}</span>`;
      });
      rows.push(`${this.label(item)} ${parts.join(" ")}`);
    }
    return rows.join("<br>");
  }

  lastVisible() {
    const zoom = this.range();
    const index = zoom && zoom.endValue !== undefined ? this.indexAt(Math.floor(zoom.endValue)) : -1;
    return index >= 0 ? index : this.source.count - 1;
  }

  setHover(index) {
    if (index !== this.hover) {
      this.hover = index;
      this.updateValues();
    }
  }

  renderOverlay(colors) {
    const view = this.view;
    const info = this.info;
    const key = JSON.stringify([this.items.map((item) => [item.id, this.label(item, true), item.hidden, item.placement,
      item.direction, item.color]), info.grids.map((grid) => [grid.top, grid.height]), info.right,
    view.params.symbol, view.mode, view.timeframe, view.params.kind, view.offline ? view.link.label : ""]);
    if (key !== this.legendKey) {
      this.legendKey = key;
      this.overlay.replaceChildren();
      this.chips = [];
      info.grids.forEach((grid, index) => {
        const legend = element("div", "chart-legend");
        legend.style.top = `${grid.top + 4}px`;
        legend.style.right = `${info.right + 8}px`;
        if (index === 0) {
          const title = element("div", "chart-title");
          const frame = view.candles ? view.timeframe.toUpperCase() : "ticks";
          this.ohlc = element("span", "chart-ohlc");
          title.append(element("strong", "", symbolBase(view.params.symbol)),
            element("span", "muted", view.params.kind === "live" ? `${terminalName(view.params.provider)} · ${frame}` :
              `${desk.providerName(view.params.provider)} · ${frame}`));
          if (view.offline) {
            // NOTE: The terminal of the chart is not connected: what is drawn is what was read before.
            const mark = pill(view.link.label, "warn chart-link");
            mark.prepend(icon(OFFLINE_ICON));
            mark.title = view.linkTitle();
            title.append(mark);
          }
          title.append(this.ohlc);
          legend.append(title);
          for (const item of this.items.filter((entry) => entry.placement === "main" || entry.hidden)) {
            legend.append(this.chip(item, colors));
          }
        } else {
          legend.append(this.chip(grid.item, colors));
          legend.addEventListener("mousemove", () => this.link(grid.item.id));
          const splitter = element("div", "chart-splitter");
          splitter.style.top = `${grid.top - PANE_GAP}px`;
          splitter.title = "Drag to resize the pane";
          splitter.addEventListener("pointerdown", (event) => this.startResize(event, grid.item, splitter));
          this.overlay.append(splitter);
        }
        this.overlay.append(legend);
      });
      this.trade.style.right = `${info.right + 8}px`;
      this.overlay.append(this.trade);
    }
    this.renderWaiting(info);
    this.updateValues();
    this.updateTrade();
  }

  // NOTE: A chart without records whose terminal is not connected shows what it waits for: a picture of the
  // terminal and the program with the link between them broken, the reason and what happens next. The picture
  // moves while the animation of charts is on. A low chart has the words alone.
  renderWaiting(info) {
    const view = this.view;
    const shown = view.offline && this.source.count === 0 && !view.span;
    if (!shown) {
      if (this.waitingNote) {
        this.waitingNote.remove();
        this.waitingNote = null;
      }
      return;
    }
    const link = view.link;
    const key = `${link.label}|${link.name}`;
    if (!this.waitingNote || this.waitingNote.dataset.key !== key) {
      if (this.waitingNote) {
        this.waitingNote.remove();
      }
      const known = link.label === "No connection";
      this.waitingNote = element("div", "chart-waiting");
      this.waitingNote.dataset.key = key;
      this.waitingNote.innerHTML = WAITING_PICTURE;
      const [left, right] = this.waitingNote.querySelectorAll("text");
      left.textContent = shortName(link.name, WAITING_NAME);
      right.textContent = APP_NAME;
      this.waitingNote.append(element("strong", "", known ? `Waiting for ${link.name}` : link.label),
        element("span", "chart-waiting-reason"),
        element("span", "muted", "The chart loads by itself when the terminal connects."));
    }
    const grid = info.grids[0];
    this.waitingNote.children[2].textContent = link.note;
    this.waitingNote.classList.toggle("low", grid.height < WAITING_HEIGHT);
    this.waitingNote.classList.toggle("animated", !!chartOptions.animation);
    Object.assign(this.waitingNote.style, { top: `${grid.top}px`, height: `${grid.height}px`,
      left: `${info.left}px`, right: `${info.right}px` });
    if (this.waitingNote.parentNode !== this.overlay) {
      this.overlay.append(this.waitingNote);
    }
  }

  chip(item, colors) {
    const indicator = indicatorOf(item.key);
    const chip = element("div", `chart-chip${item.hidden ? " off" : ""}`);
    chip.dataset.id = item.id;
    const name = element("button", "chart-chip-name");
    name.type = "button";
    name.title = this.hint(item);
    const swatch = element("span", "chart-swatch");
    swatch.style.background = STUDY_COLORS[item.color % STUDY_COLORS.length];
    name.append(swatch);
    if (indicator.scheme) {
      const mark = icon(indicator.scheme === "standard" ? STANDARD_ICON : SCHEME_ICON, "chart-chip-scheme");
      mark.title = `${indicator.scheme === "standard" ? "Standard scheme" : "Scheme"} “${indicator.schemeName}”`;
      name.append(mark);
    }
    name.append(this.label(item));
    name.addEventListener("click", () => {
      if (!this.paneDragged) {
        openIndicatorPopover(this, item.id, name);
      }
      this.paneDragged = false;
    });
    const values = element("span", "chart-chip-values");
    const actions = element("span", "chart-chip-actions");
    const panes = this.items.filter((entry) => entry.placement === "pane" && !entry.hidden);
    const place = panes.indexOf(item);
    if (place >= 0) {
      name.addEventListener("pointerdown", (event) => this.dragPane(event, item, chip));
    }
    if (place >= 0 && panes.length > 1) {
      const up = iconButton("arrow-up", "Move the pane up", () => this.movePane(item, place - 1));
      const down = iconButton("arrow-down", "Move the pane down", () => this.movePane(item, place + 2));
      up.disabled = place === 0;
      down.disabled = place === panes.length - 1;
      actions.append(up, down);
    }
    if (item.guest && indicator.elements.length > 1) {
      const layers = iconButton("layers", `Elements of the ${item.placement === "pane" ? "pane" : "lines"}…`,
        () => openElementsPopover(item, layers, colors));
      actions.append(layers);
    }
    actions.append(iconButton(item.hidden ? "eye-closed" : "eye", item.hidden ? "Show" : "Hide",
      () => this.change(item.id, { hidden: !item.hidden })),
    iconButton("settings-gear", item.guest ? "Settings of the lines" : "Settings",
      () => openIndicatorPopover(this, item.id, name)));
    if (item.guest && indicator.scheme) {
      actions.append(iconButton("list-tree", "Inspect the blocks of the scheme",
        () => showInspector(indicator.plots.robot)));
    }
    if (item.guest) {
      actions.append(iconButton("settings", "Inputs of the robot…",
        () => openInputsDialog(indicatorOf(item.key).plots.robot)));
    }
    actions.append(iconButton("trash", item.guest ? "Remove the robot…" : "Remove the indicator…",
      () => this.confirmRemove(item)));
    chip.append(name, values, actions);
    this.chips.push({ item, values });
    return chip;
  }

  updateValues() {
    const source = this.source;
    const colors = this.colors;
    if (!source || !colors || !this.ohlc) {
      return;
    }
    const index = this.hover >= 0 && this.hover < source.count ? this.hover : this.lastVisible();
    if (index < 0) {
      this.ohlc.textContent = "";
      return;
    }
    const record = this.record(index);
    const digits = source.digits;
    if (source.candles) {
      const change = (record.close - record.open) / record.open * 100;
      this.ohlc.textContent = `O ${record.open.toFixed(digits)}  H ${record.high.toFixed(digits)}  ` +
        `L ${record.low.toFixed(digits)}  C ${record.close.toFixed(digits)}  ` +
        `${change >= 0 ? "+" : "−"}${Math.abs(change).toFixed(2)}%`;
      this.ohlc.style.color = record.close >= record.open ? colors.up : colors.down;
    } else {
      this.ohlc.textContent = `Bid ${record.bid.toFixed(digits)}  Ask ${record.ask.toFixed(digits)}  ` +
        `Spread ${Math.round((record.ask - record.bid) * 10 ** digits)}`;
      this.ohlc.style.color = "";
    }
    for (const { item, values } of this.chips) {
      const result = this.results.get(item.id);
      if (!result || item.hidden) {
        values.replaceChildren();
        continue;
      }
      values.replaceChildren(...result.parts.map((part, order) => {
        const place = this.partIndex(result, part, index);
        const value = element("span", "", this.partText(item, part, place));
        value.style.color = this.valueColor(item, part, place, colors);
        return value;
      }));
      const place = result.still ? this.placeAt(index) : index;
      if (result.note) {
        values.append(element("span", "muted", result.note(place)));
      }
      const detail = result.detail ? result.detail(place) : "";
      if (values.title !== detail) {
        values.title = detail;
      }
    }
  }

  updateTrade() {
    const view = this.view;
    // NOTE: A terminal that is not connected takes no orders and its prices are old: no trade buttons.
    const live = view.params.kind === "live" && !!view.info && !view.offline;
    this.trade.hidden = !live;
    if (!live) {
      return;
    }
    const quote = desk.quote(view.params.provider, view.params.symbol);
    if (!quote) {
      this.trade.hidden = true;
      return;
    }
    if (!this.sell) {
      const target = { terminal: view.params.provider, symbol: view.params.symbol };
      const make = (side, label) => {
        const button = element("button", `chart-trade-button ${side}`);
        button.type = "button";
        button.title = `${label} ${symbolBase(view.params.symbol)}: opens the order dialog`;
        const price = element("span", "chart-trade-price");
        button.append(element("span", "chart-trade-side", label), price);
        button.addEventListener("click", () => openOrderDialog(target));
        this.trade.append(button);
        return price;
      };
      this.sell = make("sell", "Sell");
      this.buy = make("buy", "Buy");
    }
    this.sell.textContent = quote.bid.toFixed(quote.info.digits);
    this.buy.textContent = quote.ask.toFixed(quote.info.digits);
  }

  // NOTE: The panes stand in the order of the indicators of the chart: the pane goes before the shown pane
  // number `slot` (after the last one when there is none), the indicators over the prices keep their places.
  movePane(item, slot) {
    const panes = this.items.filter((entry) => entry.placement === "pane" && !entry.hidden);
    const place = panes.indexOf(item);
    if (place < 0 || slot < 0 || slot > panes.length || slot === place || slot === place + 1) {
      return;
    }
    const rest = this.items.filter((entry) => entry !== item);
    const index = slot < panes.length ? rest.indexOf(panes[slot]) : rest.indexOf(panes[panes.length - 1]) + 1;
    rest.splice(index, 0, item);
    this.items = rest;
    this.persist();
    this.draw(false);
  }

  // NOTE: The gap between the panes nearest to a height over the chart: `slot` 0 is over the first pane,
  // `slot` N under the last one; `top` is the middle of the gap.
  paneSlot(y) {
    const grids = this.info.grids;
    let result = { slot: 0, top: grids[1].top - PANE_GAP / 2 };
    for (let slot = 1; slot < grids.length; slot++) {
      const grid = grids[slot];
      const top = grid.top + grid.height + (slot + 1 < grids.length ? PANE_GAP / 2 : 0);
      if (Math.abs(y - top) < Math.abs(y - result.top)) {
        result = { slot, top };
      }
    }
    return result;
  }

  // NOTE: The name in the chip of a pane drags the pane up or down: a move of a few pixels starts it (less is
  // a click, the settings), the pane is shaded and a line shows the gap it goes to, the release puts it there.
  dragPane(event, item, chip) {
    if (event.button !== 0) {
      return;
    }
    const handle = event.currentTarget;
    const start = event.clientY;
    const info = this.info;
    const grid = info.grids.find((entry) => entry.item === item);
    const place = info.grids.indexOf(grid) - 1;
    const shade = element("div", "chart-pane-shade");
    const line = element("div", "chart-pane-drop");
    Object.assign(shade.style, { top: `${grid.top}px`, height: `${grid.height}px`, left: `${info.left}px`,
      right: `${info.right}px` });
    Object.assign(line.style, { left: `${info.left}px`, right: `${info.right}px` });
    let target = null;
    const move = (step) => {
      if (!target && Math.abs(step.clientY - start) < PANE_DRAG) {
        return;
      } else if (!target) {
        this.paneDragged = true;
        chip.classList.add("dragged");
        this.overlay.append(shade, line);
      }
      target = this.paneSlot(step.clientY - this.overlay.getBoundingClientRect().top);
      line.hidden = target.slot === place || target.slot === place + 1;
      line.style.top = `${target.top - 1}px`;
    };
    const stop = (step) => {
      handle.removeEventListener("pointermove", move);
      handle.removeEventListener("pointerup", stop);
      handle.removeEventListener("pointercancel", stop);
      handle.removeEventListener("lostpointercapture", stop);
      shade.remove();
      line.remove();
      chip.classList.remove("dragged");
      if (target && step.type === "pointerup") {
        this.movePane(item, target.slot);
      }
    };
    handle.setPointerCapture(event.pointerId);
    handle.addEventListener("pointermove", move);
    handle.addEventListener("pointerup", stop);
    handle.addEventListener("pointercancel", stop);
    handle.addEventListener("lostpointercapture", stop);
  }

  startResize(event, item, splitter) {
    event.preventDefault();
    const start = event.clientY;
    const height = this.info.grids.find((grid) => grid.item === item).height;
    const room = this.info.grids[0].height + height - MAIN_MIN;
    let frame = 0;
    const move = (step) => {
      item.height = Math.max(PANE_MIN, Math.min(Math.max(PANE_MIN, room), height + start - step.clientY));
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => this.draw(false));
    };
    const stop = () => {
      splitter.removeEventListener("pointermove", move);
      splitter.removeEventListener("pointerup", stop);
      splitter.removeEventListener("pointercancel", stop);
      this.persist();
    };
    splitter.setPointerCapture(event.pointerId);
    splitter.addEventListener("pointermove", move);
    splitter.addEventListener("pointerup", stop);
    splitter.addEventListener("pointercancel", stop);
  }
}

function openIndicatorPopover(study, id, anchor) {
  const item = study.items.find((entry) => entry.id === id);
  if (!item) {
    return;
  }
  const indicator = indicatorOf(item.key);
  const colored = indicator.compute(emptySource(), item.inputs).parts.some((part) => part.colored);
  popover.open({ anchor, className: "study-popover", icon: "pulse", title: indicator.title, subtitle: indicator.about,
    build: (body) => {
      if (indicator.inputs.length) {
        const grid = element("div", "popover-inputs");
        const dependent = [];
        const reveal = () => {
          for (const [field, when] of dependent) {
            field.hidden = !when(item.inputs);
          }
        };
        for (const [name, label, fallback, low, high, step, options] of indicator.inputs) {
          if (typeof fallback === "string") {
            const input = element("input", "input compact");
            input.type = "text";
            input.value = item.inputs[name];
            input.placeholder = low.hint || "";
            input.spellcheck = false;
            input.addEventListener("change", () => {
              const valid = low.parse(input.value.trim()) > 0;
              input.setAttribute("aria-invalid", String(!valid));
              input.title = valid ? "" : `Not a duration, try ${low.hint || fallback}`;
              if (valid) {
                study.change(item.id, { inputs: { ...item.inputs, [name]: input.value.trim() } });
              }
            });
            const field = element("label", "field");
            field.append(element("span", "field-label", label), input);
            if (low.when) {
              dependent.push([field, low.when]);
            }
            grid.append(field);
            continue;
          }
          const input = element(options ? "select" : "input", options ? "select compact" : "input compact");
          if (options) {
            input.append(...options.map((option, index) => {
              const entry = element("option", "", option);
              entry.value = index;
              return entry;
            }));
          } else {
            input.type = "number";
            input.min = low;
            input.max = high;
            input.step = step;
          }
          input.value = item.inputs[name];
          input.addEventListener("change", () => {
            const value = Math.min(high, Math.max(low, Number(input.value) || low));
            input.value = value;
            study.change(item.id, { inputs: { ...item.inputs, [name]: value } });
            reveal();
          });
          const field = element("label", "field");
          field.append(element("span", "field-label", label), input);
          grid.append(field);
        }
        reveal();
        body.append(grid);
      }
      const place = element("div", "segmented compact");
      for (const [value, label] of [["main", "On the price chart"], ["pane", "In its own pane"]]) {
        const button = element("button", `segment${item.placement === value ? " active" : ""}`, label);
        button.type = "button";
        button.addEventListener("click", () => {
          study.change(item.id, { placement: value });
          for (const other of place.children) {
            other.classList.toggle("active", other === button);
          }
        });
        place.append(button);
      }
      const placeField = element("div", "field");
      placeField.append(element("span", "field-label", "Where to draw"), place);
      body.append(placeField);
      if (colored) {
        body.append(switchControl("Color by direction", "Rising parts take the up color, falling parts the down color.",
          item.direction, (value) => study.change(item.id, { direction: value })));
      }
      body.append(switchControl("Visible", "A hidden indicator keeps its settings.", !item.hidden,
        (value) => study.change(item.id, { hidden: !value })));
      body.append(popoverActions([{ label: item.guest ? "Remove Robot…" : "Remove…", className: "danger",
        action: () => study.confirmRemove(item) }, ...(item.guest ? [{ label: "Robot Inputs…",
        action: () => openInputsDialog(indicatorOf(item.key).plots.robot) }] : []), { label: "Add Another…", action: () =>
        openIndicatorPicker(study, anchor.isConnected ? anchor : study.view.indicatorButton), keep: true }]));
    } });
}

// NOTE: The elements of a robot in one place (see robotElements), each with a switch: what is off is not drawn and
// keeps its color. The hint of a switch tells where the switch is kept: in the scheme of the robot or in this
// browser.
function openElementsPopover(item, anchor, colors) {
  const indicator = indicatorOf(item.key);
  const group = indicator.plots;
  const shown = robotFilter(group);
  const kinds = { line: "Line", band: "Band", spectrum: "Spectrum", curve: "Curve", mark: "Mark" };
  const scheme = indicator.elements.some((entry) => robotKept(group, entry.key));
  const standard = indicator.scheme === "standard" ? ": the standard scheme does not change" : "";
  popover.open({ anchor, className: "elements-popover", icon: "layers", title: indicator.short,
    subtitle: `Switch the ${item.placement === "pane" ? "elements of the pane" : "lines of the robot"} on and ` +
      `off. ${scheme ? "A chart block keeps its switch in the scheme (its setting Shown), the rest is kept in " +
      "this browser." : indicator.scheme === "standard" ? "The standard scheme does not change: the switches " +
      "are kept in this browser." : "The switches are kept in this browser."}`,
    build: (body) => {
      const list = element("div", "elements-list");
      indicator.elements.forEach((entry, index) => {
        const row = switchControl(entry.title, `${kinds[entry.kind]} · ${robotKept(group, entry.key) ?
          `kept in the scheme, block ${entry.key}` : `kept in this browser${standard}`}`, shown(entry.key),
        (value) => {
          setRobotShown(group, entry.key, value);
        });
        row.dataset.key = entry.key;
        const swatch = element("span", "chart-swatch");
        swatch.style.background = elementColor(item, index, entry.kind === "curve" && !group.pane, colors);
        row.prepend(swatch);
        list.append(row);
      });
      body.append(list);
    } });
}

// NOTE: The picker completes what is typed: Enter adds the first match, arrows move the choice.
function openIndicatorPicker(study, anchor) {
  popover.open({ anchor, className: "picker-popover", icon: "pulse", title: "Add indicator",
    subtitle: "Type a name: Enter adds the first match.", build: (body) => {
      const input = element("input", "input");
      input.type = "search";
      input.placeholder = "Moving average, RSI, Fourier…";
      input.setAttribute("autofocus", "");
      input.setAttribute("aria-label", "Indicator name");
      const list = element("div", "picker-list");
      let matches = [];
      let active = 0;
      const pick = (indicator) => {
        popover.close();
        study.add(indicator.key);
      };
      const paint = () => {
        const query = input.value.trim().toLowerCase();
        matches = INDICATORS.filter((indicator) => `${indicator.title} ${indicator.short} ${indicator.key} ` +
          `${indicator.about}`.toLowerCase().includes(query));
        active = Math.min(active, Math.max(0, matches.length - 1));
        list.replaceChildren();
        for (const [group, title] of Object.entries(INDICATOR_GROUPS)) {
          const rows = matches.filter((indicator) => indicator.group === group);
          if (rows.length) {
            list.append(element("div", "picker-group", title));
          }
          for (const indicator of rows) {
            const row = element("button", `picker-row${matches[active] === indicator ? " active" : ""}`);
            row.type = "button";
            const used = study.items.filter((item) => item.key === indicator.key).length;
            const head = element("span", "picker-name");
            head.append(element("strong", "", indicator.title), element("span", "muted", indicator.short));
            if (used) {
              head.append(pill(used === 1 ? "on the chart" : `${used} on the chart`, "accent"));
            }
            row.append(head, element("span", "picker-about", indicator.about));
            row.addEventListener("click", () => pick(indicator));
            list.append(row);
          }
        }
        if (matches.length === 0) {
          list.append(element("p", "hint", "No indicator with this name."));
        }
      };
      input.addEventListener("input", () => {
        active = 0;
        paint();
      });
      input.addEventListener("keydown", (event) => {
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
          event.preventDefault();
          active = (active + (event.key === "ArrowDown" ? 1 : -1) + matches.length) % Math.max(1, matches.length);
          paint();
          const row = list.querySelector(".picker-row.active");
          if (row) {
            row.scrollIntoView({ block: "nearest" });
          }
        } else if (event.key === "Enter" && matches[active]) {
          event.preventDefault();
          pick(matches[active]);
        }
      });
      body.append(input, list);
      paint();
    } });
}

function chartOptionItems(study) {
  const toggle = (name, label) => ({ label, checked: chartOptions[name],
    action: () => setChartOption(name, !chartOptions[name]) });
  return [
    { label: "Smoothing", submenu: SMOOTHING_LABELS.map((label, level) => ({ label,
      checked: chartOptions.smoothing === level, action: () => setChartOption("smoothing", level) })) },
    toggle("animation", "Animation"),
    toggle("follow", "Follow the Latest Price"),
    ...CHART_BEHAVIORS.map(([name, label]) => toggle(name, label)),
    toggle("tooltip", "Tooltip near the Cursor"),
    { label: "Draw", submenu: CHART_DECORATIONS.map(([name, label]) => toggle(name, label)) },
    "-",
    ...chartMarkItems(),
    "-",
    { label: "Remove All Indicators", disabled: !study || study.items.length === 0, action: () => study.clear() },
    { label: "Reset Chart Settings", action: resetChartOptions },
  ];
}

function chartMarkItems() {
  const items = CHART_OPTION_LABELS.map(([name, label]) => ({ label, checked: chartOptions[name],
    action: () => setChartOption(name, !chartOptions[name]) }));
  if (chartOptions.muted.length) {
    items.push("-", ...chartOptions.muted.map((source) => ({ label: `Show marks of ${source}`,
      action: () => muteSource(source, false) })));
  }
  return items;
}
