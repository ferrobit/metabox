"use strict";

const PAGE_SIZE = 1000;

const state = {
  kind: "test",
  providers: [],
  selected: null,
  quotes: [],
};

const byId = (id) => document.getElementById(id);

async function api(method, path, body, contentType) {
  const options = { method, headers: {} };
  if (body !== undefined) {
    options.body = body;
    options.headers["Content-Type"] = contentType || "application/json";
  }
  const response = await fetch(path, options);
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error || response.statusText);
  }
  return data;
}

function setStatus(text) {
  byId("status").textContent = text;
}

function formatTime(micro) {
  const date = new Date(Math.floor(micro / 1000));
  const rest = String(micro % 1000).padStart(3, "0");
  return date.toISOString().replace("T", " ").slice(0, 23) + rest;
}

function formatPrice(value) {
  return value.toFixed(5);
}

async function loadProviders() {
  try {
    state.providers = await api("GET", `/api/${state.kind}/providers`);
  } catch (error) {
    state.providers = [];
    setStatus(error.message);
  }
  renderTree();
}

function renderTree() {
  const tree = byId("tree");
  tree.replaceChildren();
  const realtime = state.kind === "realtime";
  byId("new-provider").disabled = realtime;
  byId("import-symbol").disabled = realtime || state.providers.length === 0;
  byId("tree-empty").textContent = state.providers.length !== 0 ? "" :
    realtime ? "Real-time quotes are not implemented yet." :
    "No providers yet. Create one with “New provider”.";
  for (const provider of state.providers) {
    const item = document.createElement("li");
    const title = document.createElement("div");
    title.className = "provider";
    title.textContent = provider.name;
    title.addEventListener("click", () => item.classList.toggle("collapsed"));
    const list = document.createElement("ul");
    for (const symbol of provider.symbols) {
      const entry = document.createElement("li");
      entry.className = "symbol";
      entry.textContent = symbol;
      if (state.selected && state.selected.kind === state.kind &&
          state.selected.provider === provider.name && state.selected.symbol === symbol) {
        entry.classList.add("selected");
      }
      entry.addEventListener("click", () => selectSymbol(provider.name, symbol));
      list.append(entry);
    }
    if (provider.symbols.length === 0) {
      const none = document.createElement("li");
      none.className = "none";
      none.textContent = "no symbols";
      list.append(none);
    }
    item.append(title, list);
    tree.append(item);
  }
}

function selectSymbol(provider, symbol) {
  state.selected = { kind: state.kind, provider, symbol };
  byId("symbol-title").textContent = `${symbol} · ${provider}`;
  renderTree();
  loadQuotes(0);
}

async function loadQuotes(from) {
  const selected = state.selected;
  if (!selected) {
    return;
  }
  const path = `/api/${selected.kind}/providers/${encodeURIComponent(selected.provider)}` +
    `/symbols/${encodeURIComponent(selected.symbol)}/quotes?from=${from}&count=${PAGE_SIZE}`;
  try {
    setStatus("Loading…");
    state.quotes = await api("GET", path);
    setStatus(state.quotes.length === 0 ? "No quotes after this time." :
      `${state.quotes.length} quotes from ${formatTime(state.quotes[0].time)}`);
  } catch (error) {
    state.quotes = [];
    setStatus(error.message);
  }
  renderQuotes();
}

function renderQuotes() {
  const rows = byId("rows");
  rows.replaceChildren();
  for (const record of state.quotes) {
    const row = document.createElement("tr");
    for (const text of [formatTime(record.time), formatPrice(record.bid),
        formatPrice(record.ask), Math.round((record.ask - record.bid) * 1e5)]) {
      const cell = document.createElement("td");
      cell.textContent = text;
      row.append(cell);
    }
    rows.append(row);
  }
  byId("next").disabled = state.quotes.length < PAGE_SIZE;
  drawChart();
}

function drawChart() {
  const canvas = byId("chart");
  const ratio = window.devicePixelRatio || 1;
  const width = canvas.clientWidth;
  const height = canvas.clientHeight;
  canvas.width = Math.round(width * ratio);
  canvas.height = Math.round(height * ratio);
  const context = canvas.getContext("2d");
  context.setTransform(ratio, 0, 0, ratio, 0, 0);
  context.clearRect(0, 0, width, height);
  const quotes = state.quotes;
  if (quotes.length === 0) {
    return;
  }
  const style = getComputedStyle(document.documentElement);
  let low = Infinity;
  let high = -Infinity;
  for (const record of quotes) {
    low = Math.min(low, record.bid, record.ask);
    high = Math.max(high, record.bid, record.ask);
  }
  const padding = { left: 8, right: 64, top: 10, bottom: 10 };
  const range = high - low || 1e-5;
  const x = (index) => padding.left +
    (width - padding.left - padding.right) * (quotes.length === 1 ? 0.5 : index / (quotes.length - 1));
  const y = (price) => padding.top + (height - padding.top - padding.bottom) * (high - price) / range;
  context.font = "11px system-ui, sans-serif";
  context.fillStyle = style.getPropertyValue("--muted");
  context.strokeStyle = style.getPropertyValue("--border");
  context.lineWidth = 1;
  for (let step = 0; step <= 4; step++) {
    const price = low + range * step / 4;
    const level = Math.round(y(price)) + 0.5;
    context.beginPath();
    context.moveTo(padding.left, level);
    context.lineTo(width - padding.right, level);
    context.stroke();
    context.fillText(formatPrice(price), width - padding.right + 6, level + 4);
  }
  for (const [field, color] of [["bid", "--bid"], ["ask", "--ask"]]) {
    context.strokeStyle = style.getPropertyValue(color);
    context.lineWidth = 1.25;
    context.beginPath();
    quotes.forEach((record, index) => {
      if (index === 0) {
        context.moveTo(x(index), y(record[field]));
      } else {
        context.lineTo(x(index), y(record[field]));
      }
    });
    context.stroke();
  }
}

function switchKind(kind) {
  state.kind = kind;
  for (const tab of document.querySelectorAll(".tab")) {
    tab.classList.toggle("active", tab.dataset.kind === kind);
  }
  loadProviders();
}

function openProviderDialog() {
  byId("provider-name").value = "";
  byId("provider-error").textContent = "";
  byId("provider-dialog").showModal();
}

function openImportDialog() {
  const select = byId("import-provider");
  select.replaceChildren(...state.providers.map((provider) => new Option(provider.name)));
  if (state.selected && state.selected.kind === state.kind) {
    select.value = state.selected.provider;
  }
  byId("import-name").value = "";
  byId("import-file").value = "";
  byId("import-error").textContent = "";
  byId("import-dialog").showModal();
}

async function submitProvider(event) {
  if (event.submitter && event.submitter.value === "cancel") {
    return;
  }
  event.preventDefault();
  try {
    await api("POST", `/api/${state.kind}/providers`,
      JSON.stringify({ name: byId("provider-name").value }));
    byId("provider-dialog").close();
    await loadProviders();
  } catch (error) {
    byId("provider-error").textContent = error.message;
  }
}

async function submitImport(event) {
  if (event.submitter && event.submitter.value === "cancel") {
    return;
  }
  event.preventDefault();
  const provider = byId("import-provider").value;
  const name = byId("import-name").value;
  const file = byId("import-file").files[0];
  const button = event.submitter;
  try {
    button.disabled = true;
    byId("import-error").textContent = "Importing…";
    const result = await api("POST", `/api/${state.kind}/providers/` +
      `${encodeURIComponent(provider)}/symbols?name=${encodeURIComponent(name)}`, file, "text/csv");
    byId("import-dialog").close();
    setStatus(`Imported ${result.count} quotes into ${result.name}.`);
    await loadProviders();
    selectSymbol(provider, result.name);
  } catch (error) {
    byId("import-error").textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

function microFromInput() {
  const value = byId("from").value;
  if (!value) {
    return 0;
  }
  const millis = Date.parse(value + "Z");
  return Number.isNaN(millis) ? 0 : millis * 1000;
}

for (const tab of document.querySelectorAll(".tab")) {
  tab.addEventListener("click", () => switchKind(tab.dataset.kind));
}
byId("new-provider").addEventListener("click", openProviderDialog);
byId("import-symbol").addEventListener("click", openImportDialog);
byId("provider-form").addEventListener("submit", submitProvider);
byId("import-form").addEventListener("submit", submitImport);
byId("go").addEventListener("click", () => loadQuotes(microFromInput()));
byId("next").addEventListener("click", () => {
  if (state.quotes.length !== 0) {
    loadQuotes(state.quotes[state.quotes.length - 1].time + 1);
  }
});
window.addEventListener("resize", drawChart);
loadProviders();
renderQuotes();
