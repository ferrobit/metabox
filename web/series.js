"use strict";

// NOTE: Quotes on the side of the browser: the cache of what the server has answered and the level
// of detail of a tick chart. A tick chart never holds all ticks of its window. It asks the server
// for as many as its width can show: the server cuts the time into buckets and sends the first, the
// last, the lowest and the highest tick of each (GET .../quotes?from&to&step), so the line looks the
// same as the line through all ticks. A zoom or a shift of the window asks for the new window; what
// was asked once comes from the cache.

const SERIES_CACHE_BYTES = 64 << 20;
const SERIES_ENTRY_BYTES = 256;
const RECORDS_HEADER = "X-Source-Records";
const DETAIL_TILE = 512;
const DETAIL_LEAST = 1024;
const DETAIL_DELAY = 120;
const DETAIL_WAIT = 400;
const DETAIL_WIDTH = 200;

// NOTE: An entry lives under the version of its database (see seriesVersion) and its request, so
// new records of the database are never mixed with old answers. The entry that was used longest ago
// leaves first. A request that is on its way is shared by everybody who asks for the same.
const seriesCache = (() => {
  const entries = new Map();
  const counters = { hits: 0, misses: 0 };
  let bytes = 0;

  function drop(key) {
    const entry = entries.get(key);
    if (entry) {
      bytes -= entry.bytes;
      entries.delete(key);
    }
  }

  function trim() {
    for (const key of entries.keys()) {
      if (bytes <= SERIES_CACHE_BYTES || entries.size <= 1) {
        break;
      }
      drop(key);
    }
  }

  function get(key, load) {
    const known = entries.get(key);
    if (known) {
      counters.hits++;
      entries.delete(key);
      entries.set(key, known);
      return known.promise;
    }
    counters.misses++;
    const entry = { promise: null, bytes: 0 };
    entry.promise = Promise.resolve().then(load).then((value) => {
      if (entries.get(key) === entry) {
        const payload = value && (value.byteLength || (value.data && value.data.byteLength));
        entry.bytes = SERIES_ENTRY_BYTES + (payload || 0);
        bytes += entry.bytes;
        trim();
      }
      return value;
    }, (error) => {
      if (entries.get(key) === entry) {
        drop(key);
      }
      throw error;
    });
    entries.set(key, entry);
    return entry.promise;
  }

  function clear() {
    entries.clear();
    bytes = 0;
  }

  return { get, clear, stats: () => ({ entries: entries.size, bytes, ...counters }) };
})();

// NOTE: A live series grows all the time and is never cached: its version is null.
function seriesVersion(params, info) {
  if (!info || params.kind === "live") {
    return null;
  }
  const database = info.database || {};
  return `${params.kind}/${params.provider}/${params.symbol}@${info.count}:${database.uuid || ""}:` +
    `${database.modified || ""}`;
}

function cachedSeries(path, version) {
  return version === null ? apiSeries(path) : seriesCache.get(`${version} ${path}`, () => apiSeries(path));
}

async function reducedSeries(path) {
  if (!LITTLE_ENDIAN) {
    throw new Error("binary quotes need a little-endian browser");
  }
  const response = await fetch(path);
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.error || response.statusText);
  }
  const buffer = await response.arrayBuffer();
  if (buffer.byteLength % (TICK_STRIDE * Float64Array.BYTES_PER_ELEMENT) !== 0) {
    throw new Error(`unexpected response size (${buffer.byteLength} bytes)`);
  }
  return { data: new Float64Array(buffer), records: Number(response.headers.get(RECORDS_HEADER) || 0) };
}

// NOTE: The detail of the tick chart of one view. `span` is the whole history of the symbol: the time
// axis of the chart covers it, so the window can be moved anywhere at once. The loaded ticks cover
// the window and one more window on each side, in tiles of DETAIL_TILE buckets that are aligned to
// the clock: the same tile is asked for by the same request and so is found in the cache. A bucket
// is a power of two of microseconds and about one pixel wide.
class TickDetail {
  constructor(view) {
    this.view = view;
    this.span = null;
    this.window = null;
    this.step = 0;
    this.low = 0;
    this.high = -1;
    this.records = 0;
    this.turn = 0;
    this.timer = 0;
    this.since = 0;
    this.pending = null;
  }

  close() {
    this.turn++;
    clearTimeout(this.timer);
    this.timer = 0;
  }

  path(query) {
    return `${symbolPath(this.view.params)}/${query}`;
  }

  version() {
    return seriesVersion(this.view.params, this.view.info);
  }

  // NOTE: A fresh chart opens with the first ticks of the history, about CHART_PAGE_SIZE of them. A
  // jump to a time ("Go", "Next Page") keeps the width of the window.
  async open(from) {
    const view = this.view;
    const turn = ++this.turn;
    let data = EMPTY_SERIES;
    clearTimeout(this.timer);
    this.timer = 0;
    view.loading = true;
    try {
      if (view.info.count > 0) {
        const range = await seriesCache.get(`${this.version()} ${this.path("range")}`,
          () => api("GET", this.path("range")));
        const first = range.first / 1000;
        const last = range.last / 1000;
        const zoom = this.span ? view.study.range() : null;
        const width = zoom && zoom.endValue > zoom.startValue ? zoom.endValue - zoom.startValue :
          (last - first) * Math.min(1, CHART_PAGE_SIZE / view.info.count);
        const start = Math.min(Math.max(from ? from / 1000 : first, first), Math.max(first, last - width));
        const window = [start, Math.min(start + width, last)];
        this.span = { min: first, max: last };
        const loaded = await this.read(window[0], window[1]);
        if (turn !== this.turn) {
          return;
        }
        this.window = window;
        data = this.join(loaded);
        log(`${view.params.symbol}: ticks from ${view.formatKey(window[0])}, ` +
          `${data.length / TICK_STRIDE} points for ${this.records} ticks.`);
      }
    } catch (error) {
      if (turn !== this.turn) {
        return;
      }
      this.span = null;
      log(`${view.params.symbol}: ${error.message}`, "error");
    } finally {
      view.loading = false;
    }
    view.data = data;
    view.done = true;
    view.next.disabled = !this.span || this.window[1] >= this.span.max;
    view.digits = priceDigits(data, TICK_STRIDE, 1);
    view.render(true);
  }

  level(start, end) {
    const width = Math.max(this.view.host.clientWidth, DETAIL_WIDTH);
    return 2 ** Math.ceil(Math.log2(Math.max((end - start) * 1000 / width, DETAIL_LEAST)));
  }

  tiles(step, start, end) {
    const size = step * DETAIL_TILE;
    return [Math.floor(Math.max(start, this.span.min) * 1000 / size),
      Math.floor(Math.min(end, this.span.max) * 1000 / size)];
  }

  async read(start, end) {
    const step = this.level(start, end);
    const size = step * DETAIL_TILE;
    const [low, high] = this.tiles(step, start - (end - start), end + (end - start));
    const version = this.version();
    const requests = [];
    for (let index = low; index <= high; index++) {
      const path = this.path(`quotes?from=${index * size}&to=${(index + 1) * size}&step=${step}`);
      requests.push(seriesCache.get(`${version} ${path}`, () => reducedSeries(path)));
    }
    return { step, low, high, parts: await Promise.all(requests) };
  }

  join(loaded) {
    let length = 0;
    let records = 0;
    for (const part of loaded.parts) {
      length += part.data.length;
      records += part.records;
    }
    const data = new Float64Array(length);
    let offset = 0;
    for (const part of loaded.parts) {
      data.set(part.data, offset);
      offset += part.data.length;
    }
    this.step = loaded.step;
    this.low = loaded.low;
    this.high = loaded.high;
    this.records = records;
    return data;
  }

  needs(start, end) {
    const step = this.level(start, end);
    const reach = (end - start) / 3;
    const [low, high] = this.tiles(step, start - reach, end + reach);
    return step !== this.step || low < this.low || high > this.high;
  }

  // NOTE: Called with every change of the window. The ticks are asked for when the window has rested
  // for DETAIL_DELAY, and at least every DETAIL_WAIT while it keeps moving.
  refine(start, end) {
    if (!this.span || !(end > start)) {
      return;
    }
    const now = performance.now();
    if (!this.timer) {
      this.since = now;
    }
    this.pending = [start, end];
    this.view.next.disabled = end >= this.span.max;
    clearTimeout(this.timer);
    this.timer = setTimeout(() => {
      this.timer = 0;
      this.update();
    }, Math.max(0, Math.min(DETAIL_DELAY, this.since + DETAIL_WAIT - now)));
  }

  async update() {
    const view = this.view;
    const [start, end] = this.pending;
    if (view.disposed || view.detail !== this || !this.needs(start, end)) {
      return;
    }
    const turn = ++this.turn;
    try {
      const loaded = await this.read(start, end);
      if (turn !== this.turn || view.disposed) {
        return;
      }
      view.data = this.join(loaded);
      view.updateControls();
      view.study.draw(false, true);
    } catch (error) {
      log(`${view.params.symbol}: ${error.message}`, "error");
    }
  }

  nextKey() {
    const zoom = this.view.study.range();
    return zoom && Number.isFinite(zoom.endValue) ? Math.round(zoom.endValue * 1000) : 0;
  }

  label() {
    const points = this.view.count;
    return this.records > points ? `${compactCount.format(points)} of ${compactCount.format(this.records)} ticks` :
      "ticks";
  }

  title() {
    return this.records > this.view.count ?
      `The chart shows ${this.view.count} of the ${this.records} ticks around its window: the first, the last, the ` +
      `lowest and the highest tick of every ${formatSpan(this.step / 1000)}. Zoom in to see every tick.` :
      "The chart shows every tick around its window.";
  }
}

function formatSpan(millis) {
  if (millis < 1000) {
    return `${+millis.toFixed(1)} ms`;
  } else if (millis < 60000) {
    return `${+(millis / 1000).toFixed(1)} s`;
  } else if (millis < 3600000) {
    return `${+(millis / 60000).toFixed(1)} min`;
  }
  return millis < 86400000 ? `${+(millis / 3600000).toFixed(1)} h` : `${+(millis / 86400000).toFixed(1)} days`;
}
