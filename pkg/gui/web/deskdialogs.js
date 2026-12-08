"use strict";

// NOTE: Dialogs of the trading desk: manual order, robot on a symbol, test run, terminal,
// provider of the catalog. They change the model of desk.js: the demo part of it at once, a
// terminal emulator through a request to the server (the action then returns a promise).

const TIMEFRAME_LABELS = ["M1", "M5", "M15", "M30", "H1", "H4", "D1"];
const ROBOT_GROUPS = [["robot", "Robots"], ["scheme", "My Schemes"], ["standard", "Standard Schemes"],
  ["test", "Test Schemes"], ["", "Demo: sample robots"]];
const RUN_MODELS = [
  { key: "Real ticks", icon: "pulse", title: "Real ticks", text: "Stored ticks, exactly as they came." },
  { key: "Every tick", icon: "graph-scatter", title: "Every tick", text: "Ticks are built from M1 candles." },
  { key: "1 minute OHLC", icon: "graph-line", title: "1 minute OHLC", text: "Four prices of every minute." },
  { key: "Open prices only", icon: "debug-step-over", title: "Open prices", text: "Fastest, for bar-open robots." },
];
const ORDER_TYPES = [
  { key: "market", icon: "zap", title: "Market" },
  { key: "limit", icon: "target", title: "Limit" },
  { key: "stop", icon: "milestone", title: "Stop" },
];
const TERMINAL_LINKS = [
  { key: "direct", icon: "chip", title: "DLL in the terminal", placeholder: "metabox.dll",
    text: "Fastest. The terminal runs on this computer." },
  { key: "remote", icon: "radio-tower", title: "UDP connector", placeholder: "",
    text: `The connector expert of MetaTrader 5 talks to ${APP_NAME} over UDP.` },
  { key: "emulator", icon: "beaker", title: "Terminal emulator", placeholder: "",
    text: "A virtual trade server that replays test data." },
  { key: "api", icon: "cloud", title: "Broker or exchange API", placeholder: "api.example.com",
    text: "REST and WebSocket with an API key." },
];
const EMULATOR_LINK = "emulator";
const EMULATOR_DEFAULTS = { sources: [], balance: DEFAULTS.emulator.balance,
  currency: DEFAULTS.emulator.currency, leverage: DEFAULTS.emulator.leverage, hedging: DEFAULTS.emulator.hedging,
  speed: DEFAULTS.emulator.speed, from: "" };
const MARGIN_MODES = [["netting", "Netting: one position per symbol"],
  ["hedging", "Hedging: several positions per symbol"]];
const ACCOUNT_MODES = [
  { key: "demo", icon: "beaker", title: "Demo account", text: "Paper money: safe to experiment." },
  { key: "real", icon: "shield", title: "Real account", text: "Real money: orders reach the market.",
    tone: "warning" },
];
const PROVIDER_ICONS = { broker: "briefcase", exchange: "law", vendor: "package", platform: "window",
  custom: "organization" };

function confirmRemoveRobot(id) {
  const worker = desk.instance(id);
  if (worker) {
    confirmDialog({ title: "Remove Robot", icon: "trash", tone: "error", danger: true, label: "Remove",
      labelIcon: "trash", question: `Remove “${desk.instanceTitle(worker)}” from ${terminalName(worker.terminal)}?`,
      text: "The robot stops and leaves the list. Its open positions stay on the account.",
      action: () => desk.removeRobot(id) });
  }
}

function confirmRemoveTerminal(id) {
  const item = desk.terminal(id);
  if (item) {
    confirmDialog({ title: "Remove Terminal", icon: "trash", tone: "error", danger: true, label: "Remove",
      labelIcon: "trash", question: `Remove “${item.name}” with its robots from ${APP_NAME}?`,
      text: item.kind === desk.DEMO_KIND ? "The demo terminal stops: its virtual account, positions and history " +
        "are dropped." : item.remote ? "The emulator stops: its virtual account, positions and history are " +
        "dropped. The test data stays." : "Nothing changes in the terminal itself: positions, orders and the " +
        "account stay as they are.",
      action: () => desk.removeTerminal(id) });
  }
}

function connectedTerminals() {
  return desk.model.terminals.filter((item) => item.status === "connected");
}

function terminalOptions(list) {
  return list.map((item) => [item.id, item.name]);
}

function numberValue(input, label, minimum) {
  const value = Number(input.value);
  if (input.value.trim() === "" || Number.isNaN(value) || value < minimum) {
    input.focus();
    throw new Error(`${label}: enter a number${minimum > 0 ? ` from ${minimum}` : ""}.`);
  }
  return value;
}

function optionalPrice(input) {
  const value = Number(input.value);
  return input.value.trim() === "" || Number.isNaN(value) ? 0 : value;
}

function openOrderDialog(preset) {
  const terminals = connectedTerminals();
  if (terminals.length === 0) {
    log("Connect a terminal first: orders go to a connected terminal.", "error");
    showSide("terminals");
    return;
  }
  const start = preset || {};
  const spread = pill("spread");
  formDialog({ title: "New Order", icon: "arrow-swap", className: "order-dialog", cancel: "Close",
    lead: { icon: "arrow-swap", aside: spread }, build: (context) => {
      const owner = selectOf(terminalOptions(terminals), start.terminal);
      const symbol = selectOf([]);
      const volume = inputOf("text", DEFAULTS.order.volume.toFixed(2), { inputMode: "decimal" });
      const price = inputOf("text", "", { inputMode: "decimal" });
      const stop = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
      const take = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
      const comment = inputOf("text", "", { placeholder: "manual", maxLength: 31 });
      // NOTE: Prices belong to the market of the moment: they keep a history, never come back by themselves.
      for (const control of [price, stop, take]) {
        control.dataset.remember = "off";
      }
      const sell = element("button", "order-side sell");
      const buy = element("button", "order-side buy");
      const sides = element("div", "order-sides");
      const note = menuNote("beaker", "");
      const paint = () => {
        const quote = desk.quote(owner.value, symbol.value);
        const item = desk.terminal(owner.value);
        note.lastChild.textContent = item.kind === desk.DEMO_KIND ?
          "Demo terminal: the order is executed on generated ticks by the server." : item.remote ?
            "Emulator: the order is executed on test data by the server." :
            "Demo: only the demo account of this window changes.";
        if (!quote) {
          return;
        }
        const pending = type.value !== "market";
        context.lead.set({ title: quote.symbol, text: `${quote.info.description} · ${quote.info.category}`,
          icon: quote.direction < 0 ? "triangle-down" : quote.direction > 0 ? "triangle-up" : "arrow-swap",
          tone: quote.direction < 0 ? "down" : quote.direction > 0 ? "up" : "" });
        spread.textContent = `spread ${Math.round((quote.ask - quote.bid) / quote.info.point)}`;
        const glyph = quote.direction > 0 ? "codicon codicon-triangle-up" : quote.direction < 0 ?
          "codicon codicon-triangle-down" : "codicon";
        sell.children[0].textContent = pending ? `Sell ${type.value}` : "Sell at market";
        buy.children[0].textContent = pending ? `Buy ${type.value}` : "Buy at market";
        sell.children[1].textContent = pending ? price.value || DASH : priceText(quote.info, quote.bid);
        buy.children[1].textContent = pending ? price.value || DASH : priceText(quote.info, quote.ask);
        sell.children[2].className = glyph;
        buy.children[2].className = glyph;
        price.disabled = !pending;
        price.placeholder = priceText(quote.info, quote.bid);
      };
      const type = optionCards(ORDER_TYPES, "market", paint);
      for (const [button, side] of [[sell, "sell"], [buy, "buy"]]) {
        button.type = "button";
        button.append(element("span", "order-side-label"), element("span", "order-side-price number"),
          element("span", "codicon"));
        button.addEventListener("click", () => {
          try {
            const order = { terminal: owner.value, symbol: symbol.value, side, type: type.value,
              volume: numberValue(volume, "Volume", 0.01), stop: optionalPrice(stop), take: optionalPrice(take),
              comment: comment.value.trim() || "manual" };
            if (order.type !== "market") {
              order.price = numberValue(price, "Price", 0);
            }
            const done = () => {
              context.close();
              showBottom(order.type === "market" ? "positions" : "orders");
            };
            const placed = desk.placeOrder(order);
            if (placed && typeof placed.then === "function") {
              placed.then(done, context.fail);
            } else {
              done();
            }
          } catch (reason) {
            context.fail(reason);
          }
        });
        sides.append(button);
      }
      const fillSymbols = () => {
        const item = desk.terminal(owner.value);
        symbol.replaceChildren(...sortSymbols(item.symbols).map((value) => new Option(value)));
        if (start.symbol && item.symbols.includes(start.symbol)) {
          symbol.value = start.symbol;
        }
      };
      owner.addEventListener("change", () => {
        fillSymbols();
        paint();
      });
      for (const control of [symbol, price]) {
        control.addEventListener("input", paint);
      }
      context.body.append(
        group("plug", "Instrument", fieldRow(field("Terminal", owner), field("Symbol", symbol))),
        group("checklist", "Order", type, fieldRow(field("Volume, lots", volume), field("Price", price))),
        group("shield", "Protection and comment", "optional",
          fieldRow(field("Stop loss", stop), field("Take profit", take), field("Comment", comment))),
        sides);
      context.side.append(note);
      context.onClose(desk.on("quotes", paint));
      fillSymbols();
      paint();
      volume.autofocus = true;
    } });
}

// NOTE: Inputs of a server robot are numbers. A number that picks one of a few names (the filter of
// Minimax) is shown as a list of the names.
const INPUT_CHOICES = { minimax: { family: ["Bessel", "Butterworth", "Chebyshev", "No smoothing"],
  clock: ["Number of the tick", "Clock"], method: ["Fourier of the window", "Running wavelets"],
  restore: ["Off", "On"], entry: ["Follow the breakout", "Trade the return"],
  stops: ["None", "Fixed", "Trailing"], takes: ["None", "Fixed", "Trailing"],
  again: ["Back inside the band", "Other side only", "At once"] } };

// NOTE: An input that only one mode of a robot reads is shown with that mode only: the length of a wavelet
// with the wavelets, the clock with samples of ticks, the share of the window with a window in time, the
// numbers of the filter and the band of the noise with a filter (not with "No smoothing"), the side of
// an entry beyond the band, the take profit and the multipliers of the stop and of the target with a
// band, the points of the stop without one, the entry after a stop with a stop or a target.
const MINIMAX_PLAIN = 3;
const smoothed = (inputs) => inputs.family !== MINIMAX_PLAIN;
const banded = (inputs) => smoothed(inputs) && inputs.band > 0;
const INPUT_WHEN = { minimax: { cycles: (inputs) => inputs.method === 1, clock: (inputs) => inputs.ticks !== 0,
  least: (inputs) => inputs.window !== 0, order: smoothed, period: smoothed, depth: smoothed, change: smoothed,
  glide: smoothed, restore: smoothed, band: smoothed, entry: banded,
  guard: (inputs) => banded(inputs) && inputs.stops !== 0, stop: (inputs) => !banded(inputs) && inputs.stops !== 0,
  takes: banded, take: (inputs) => banded(inputs) && inputs.takes !== 0,
  back: (inputs) => banded(inputs) && inputs.takes === 2,
  again: (inputs) => banded(inputs) && (inputs.stops !== 0 || inputs.takes !== 0) } };

// NOTE: The inputs of a robot stand in sections of the dialog: the group of an input (the 4th item of
// its record, given by the program of the robot) is the title of its section. No group: "Inputs".
const INPUT_GROUP_ICONS = { Window: "history", Spectrum: "pulse", Smoothing: "filter", Trading: "arrow-swap",
  Protection: "shield" };

// NOTE: Minimax reads the spectrum like the chart indicator FT: a new robot takes the filter, the order
// and the waves of the FT indicator saved with the charts, so it trades the filter set there.
function spectrumInputs() {
  try {
    const list = JSON.parse(localStorage.getItem("metabox.chart.study") || "null");
    const study = Array.isArray(list) ? list.find((record) => record && record.key === "spectrum") : null;
    const inputs = study && study.inputs ? study.inputs : {};
    return Object.fromEntries(["family", "order", "harmonics"].filter((key) =>
      Number.isFinite(Number(inputs[key]))).map((key) => [key, Number(inputs[key])]));
  } catch (error) {
    return {};
  }
}

function inputsGrid(program, values) {
  const box = element("div", "inputs-box");
  box.dataset.historyScope = `robot ${program.id}`;
  const controls = {};
  const choices = INPUT_CHOICES[program.id] || {};
  const when = INPUT_WHEN[program.id] || {};
  const rows = {};
  const sections = new Map();
  for (const [key, label, fallback, title = ""] of program.inputs) {
    if (!sections.has(title)) {
      const grid = element("div", "form-grid inputs-grid");
      const section = group(INPUT_GROUP_ICONS[title] || "symbol-parameter", title || "Inputs", grid);
      sections.set(title, { section, grid, keys: [] });
      box.append(section);
    }
    const value = values && values[key] !== undefined ? values[key] : fallback;
    controls[key] = choices[key] ? selectOf(choices[key].map((name, index) => [String(index), name]),
      String(value)) : inputOf("text", value, { inputMode: typeof fallback === "number" ? "decimal" : "text" });
    rows[key] = field(choices[key] ? label.replace(/\s*\(.*\)$/, "") : label, controls[key]);
    sections.get(title).grid.append(rows[key]);
    sections.get(title).keys.push(key);
  }
  box.read = () => Object.fromEntries(program.inputs.map(([key, , fallback]) => {
    const text = controls[key].value.trim();
    return [key, typeof fallback === "number" && text !== "" && !Number.isNaN(Number(text)) ? Number(text) : text];
  }));
  // NOTE: A section tells how many of its inputs are in use now; a section with none is not shown.
  const fit = () => {
    const inputs = box.read();
    for (const { section, keys } of sections.values()) {
      let shown = 0;
      for (const key of keys) {
        rows[key].hidden = !!when[key] && !when[key](inputs);
        shown += rows[key].hidden ? 0 : 1;
      }
      section.hidden = shown === 0;
      section.setNote(`${shown} ${shown === 1 ? "parameter" : "parameters"}`);
    }
  };
  box.addEventListener("input", fit);
  box.addEventListener("change", fit);
  fit();
  return box;
}

// NOTE: Robots stand in groups: robots of the server, schemes of the user, standard and test schemes, and with
// the demo on the sample robots of the demo. Names are in alphabetical order in a group.
function robotGroups() {
  const key = (item) => !item.server ? "" : ROBOT_GROUPS.some(([group]) => group !== "" && group === item.group) ?
    item.group : "robot";
  return ROBOT_GROUPS.map(([group, label]) => [label, sortByName(desk.robots.filter((item) => key(item) === group))])
    .filter(([, items]) => items.length !== 0);
}

function robotOptions(select, selected) {
  const option = (item) => new Option(`${item.name} · ${item.style}`, item.id);
  const groups = robotGroups();
  select.replaceChildren(...(groups.length < 2 ? groups.flatMap(([, items]) => items.map(option)) :
    groups.map(([label, items]) => {
      const group = document.createElement("optgroup");
      group.label = label;
      group.append(...items.map(option));
      return group;
    })));
  if (selected !== undefined && [...select.options].some((item) => item.value === String(selected))) {
    select.value = selected;
  }
  return select;
}

function robotPicker(context, selected, values) {
  const program = robotOptions(selectOf([]), selected);
  const holder = element("div", "inputs-holder");
  const state = { program, grid: null };
  const fill = () => {
    const item = desk.robot(program.value);
    context.lead.set({ title: item.name, text: item.description });
    context.style.textContent = item.style;
    context.version.textContent = `v${item.version}`;
    state.grid = inputsGrid(item, item.id === selected && values ? values :
      item.id === "minimax" ? spectrumInputs() : null);
    holder.replaceChildren(state.grid);
  };
  program.addEventListener("change", fill);
  fill();
  return { program, inputs: holder, read: () => state.grid.read() };
}

function robotAside(context) {
  context.style = pill("", "accent");
  context.version = pill("");
  const box = element("span", "pill-row");
  box.append(context.style, context.version);
  return box;
}

// NOTE: The inputs of a robot that is attached already: every number of the robot, to be tuned by hand.
// On a terminal of test data the replay may start again at once, so the whole test shows the new inputs.
function openInputsDialog(id) {
  const worker = desk.instance(id);
  if (!worker) {
    return;
  }
  const program = desk.robot(worker.robot);
  const owner = desk.terminal(worker.terminal);
  const replayed = !!owner && !!owner.remote;
  const aside = {};
  formDialog({ title: "Robot Inputs", icon: "symbol-parameter", className: "wide", submit: "Apply",
    submitIcon: "check", remember: false, lead: { icon: "robot", aside: robotAside(aside) }, build: (context) => {
      Object.assign(context, aside);
      context.lead.set({ title: desk.instanceTitle(worker), text: program.description });
      context.style.textContent = program.style;
      context.version.textContent = `v${program.version}`;
      const grid = inputsGrid(program, worker.inputs);
      const again = element("input");
      again.type = "checkbox";
      again.checked = replayed;
      const check = element("label", "check");
      check.append(again, element("span", "", "Play the test data again from its start"));
      context.body.append(grid);
      if (replayed) {
        context.side.append(check);
      }
      context.read = () => ({ inputs: grid.read(), restart: replayed && again.checked });
    }, onSubmit: (context) => {
      const data = context.read();
      return desk.setRobotInputs(worker.id, data.inputs, data.restart);
    } });
}

// NOTE: A preset may name a terminal that is not connected (a paused emulator of a test data chart) and
// ask to stay where the dialog was opened (`stay`) instead of going to the page of the new robot.
function openAttachDialog(preset) {
  const terminals = connectedTerminals();
  const pinned = preset && preset.terminal ? desk.terminal(preset.terminal) : null;
  if (pinned && !terminals.includes(pinned)) {
    terminals.unshift(pinned);
  }
  if (terminals.length === 0) {
    log("Connect a terminal first: a robot is attached to a symbol of a connected terminal.", "error");
    showSide("terminals");
    return;
  } else if (desk.robots.length === 0) {
    log("The server offers no robots to attach.", "error");
    showSide("robots");
    return;
  }
  const start = preset || {};
  const aside = {};
  formDialog({ title: "Attach Robot", icon: "robot", className: "wide", submit: "Attach", submitIcon: "add",
    lead: { icon: "robot", aside: robotAside(aside) }, build: (context) => {
      Object.assign(context, aside);
      const picker = robotPicker(context, start.robot, start.inputs);
      const owner = selectOf(terminalOptions(terminals), start.terminal);
      const symbol = selectOf([]);
      const timeframe = selectOf(TIMEFRAME_LABELS, TIMEFRAME_LABELS.includes(start.timeframe) ? start.timeframe :
        DEFAULTS.testRun.timeframe);
      const run = element("input");
      run.type = "checkbox";
      run.checked = true;
      const check = element("label", "check");
      check.append(run, element("span", "", "Start the robot right away"));
      const fillSymbols = () => {
        const item = desk.terminal(owner.value);
        symbol.replaceChildren(...sortSymbols(item.symbols).map((value) => new Option(value)));
        if (start.symbol && item.symbols.includes(start.symbol)) {
          symbol.value = start.symbol;
        }
      };
      owner.addEventListener("change", fillSymbols);
      fillSymbols();
      context.body.append(
        group("robot", "Robot", field("Program", picker.program)),
        group("graph-line", "Chart", "where the robot trades",
          fieldRow(field("Terminal", owner), field("Symbol", symbol), field("Timeframe", timeframe))),
        picker.inputs);
      context.side.append(check);
      context.read = () => ({ robot: picker.program.value, terminal: owner.value, symbol: symbol.value,
        timeframe: timeframe.value, inputs: picker.read(), start: run.checked });
    }, onSubmit: (context) => {
      const done = (worker) => {
        if (start.stay) {
          return;
        }
        showSide("robots");
        if (worker) {
          openRobot(worker.id);
        }
      };
      const attached = desk.attachRobot(context.read());
      if (attached && typeof attached.then === "function") {
        return attached.then(done);
      }
      return done(attached);
    } });
}

function parseDay(input, label) {
  const time = Date.parse(`${input.value.trim()}T00:00:00Z`);
  if (!/^\d{4}-\d{2}-\d{2}$/.test(input.value.trim()) || Number.isNaN(time)) {
    input.focus();
    throw new Error(`${label}: enter a date as YYYY-MM-DD.`);
  }
  return time;
}

function openRunDialog(preset) {
  if (!desk.demo) {
    log("The tester works in the demo mode only: switch it on in Settings → Miscellaneous.", "error");
    return;
  }
  const start = preset || {};
  const providers = (state.providers || []).filter((item) => item.symbols.length !== 0);
  const aside = {};
  formDialog({ title: "New Test Run", icon: "beaker", className: "wide", submit: "Start Test",
    submitIcon: "play", lead: { icon: "beaker", aside: robotAside(aside) }, build: (context) => {
      Object.assign(context, aside);
      const picker = robotPicker(context, start.robot, start.inputs);
      const provider = selectOf(providers.map((item) => [item.name, desk.providerName(item.name)]),
        start.provider);
      const symbol = selectOf([]);
      const timeframe = selectOf(TIMEFRAME_LABELS, start.timeframe || DEFAULTS.testRun.timeframe);
      const from = inputOf("text", day(start.from || Date.parse(DEFAULTS.testRun.from)), { placeholder: "YYYY-MM-DD" });
      const to = inputOf("text", day(start.to || Date.parse(DEFAULTS.testRun.to)), { placeholder: "YYYY-MM-DD" });
      const deposit = inputOf("text", String(start.deposit || DEFAULTS.testRun.deposit), { inputMode: "decimal" });
      const model = optionCards(RUN_MODELS, RUN_MODELS.some((item) => item.key === start.model) ? start.model :
        RUN_MODELS[0].key);
      model.classList.add("two");
      const fillSymbols = () => {
        const item = providers.find((entry) => entry.name === provider.value);
        symbol.replaceChildren(...sortSymbols(item ? item.symbols : []).map((value) =>
          new Option(symbolLabel(value), value)));
        if (start.symbol && item && item.symbols.includes(start.symbol)) {
          symbol.value = start.symbol;
        }
      };
      provider.addEventListener("change", fillSymbols);
      fillSymbols();
      context.body.append(
        group("robot", "Robot", field("Program", picker.program)),
        group("database", "Test data",
          fieldRow(field("Provider", provider), field("Symbol", symbol), field("Timeframe", timeframe)),
          fieldRow(field("From (UTC)", inputWithIcon("calendar", from)), field("To (UTC)",
            inputWithIcon("calendar", to)), field("Deposit, USD", deposit))),
        group("pulse", "Price model", model),
        picker.inputs);
      if (providers.length === 0) {
        const empty = element("div", "alert");
        const link = element("button", "link-button", "Import Test Data…");
        link.type = "button";
        link.addEventListener("click", () => {
          context.dialog.close("cancel");
          runCommand("file.importDisk");
        });
        empty.append(icon("info"), element("span", "", "There is no test data yet: import quotes first."), link);
        context.body.prepend(empty);
        context.submit.disabled = true;
      }
      context.read = () => {
        const result = { robot: picker.program.value, provider: provider.value, symbol: symbol.value,
          timeframe: timeframe.value, from: parseDay(from, "From"), to: parseDay(to, "To"),
          deposit: numberValue(deposit, "Deposit", 1), model: model.value, inputs: picker.read() };
        if (result.to <= result.from) {
          throw new Error("The end of the period must be after its start.");
        }
        return result;
      };
    }, onSubmit: (context) => {
      const run = desk.startRun(context.read());
      showSide("tester");
      openRun(run.id);
    } });
}

function symbolCount(count) {
  return count === 1 ? "1 symbol" : `${count} symbols`;
}

// NOTE: Test data of a terminal emulator: providers are switched on one by one, and every symbol of
// a provider is a chip. All chips on means the whole provider, with the symbols it gets later.
function sourcePicker(sources, onChange) {
  const list = element("div", "source-list");
  const rows = [];
  for (const provider of (state.providers || []).filter((item) => item.symbols.length !== 0)) {
    const source = sources.find((item) => item.provider === provider.name);
    const chosen = new Set(source && source.symbols && source.symbols.length !== 0 ? source.symbols :
      provider.symbols);
    const check = element("input");
    check.type = "checkbox";
    check.checked = !!source;
    const head = element("label", "check source-head");
    const count = element("span", "source-count");
    head.append(check, element("span", "source-name", desk.providerName(provider.name)), count);
    head.title = provider.name;
    const chips = element("div", "source-symbols");
    const paint = () => {
      const active = provider.symbols.filter((symbol) => chosen.has(symbol)).length;
      chips.hidden = !check.checked;
      count.textContent = !check.checked ? symbolCount(provider.symbols.length) :
        active === provider.symbols.length ? "all symbols" : `${active} of ${provider.symbols.length}`;
    };
    for (const symbol of provider.symbols) {
      const chip = element("button", "source-chip", symbolLabel(symbol));
      chip.type = "button";
      chip.setAttribute("aria-pressed", String(chosen.has(symbol)));
      chip.addEventListener("click", () => {
        if (!chosen.delete(symbol)) {
          chosen.add(symbol);
        }
        chip.setAttribute("aria-pressed", String(chosen.has(symbol)));
        paint();
        onChange();
      });
      chips.append(chip);
    }
    check.addEventListener("change", () => {
      paint();
      onChange();
    });
    const row = element("div", "source-row");
    row.append(head, chips);
    list.append(row);
    rows.push({ provider, check, chosen, paint });
  }
  list.read = () => rows.filter((row) => row.check.checked).map((row) => {
    const symbols = row.provider.symbols.filter((symbol) => row.chosen.has(symbol));
    if (symbols.length === 0) {
      throw new Error(`Test data: choose at least one symbol of ${row.provider.name}.`);
    }
    return { provider: row.provider.name, symbols: symbols.length === row.provider.symbols.length ? [] : symbols };
  });
  list.count = () => rows.filter((row) => row.check.checked).reduce((sum, row) =>
    sum + row.provider.symbols.filter((symbol) => row.chosen.has(symbol)).length, 0);
  list.providers = rows.length;
  rows.forEach((row) => row.paint());
  return list;
}

// NOTE: A demo terminal makes its own ticks by the clock: only its account can be changed.
function emulatorFields(context, settings, live) {
  const start = settings || EMULATOR_DEFAULTS;
  const data = group("database", "Test data", "");
  const note = () => data.setNote(list.count() === 0 ? "nothing chosen" : symbolCount(list.count()));
  const list = sourcePicker(start.sources, note);
  note();
  if (list.providers === 0) {
    const link = element("button", "link-button", "Import Test Data…");
    link.type = "button";
    link.addEventListener("click", () => {
      context.dialog.close("cancel");
      runCommand("file.importDisk");
    });
    data.append(alertBox("info", "There is no test data yet: import quotes first.", link));
  } else {
    data.append(list);
  }
  const balance = inputOf("text", String(start.balance), { inputMode: "decimal" });
  const currency = inputOf("text", start.currency, { maxLength: 3, placeholder: "USD" });
  const leverage = inputOf("text", String(start.leverage), { inputMode: "numeric" });
  const mode = selectOf(MARGIN_MODES, start.hedging ? "hedging" : "netting");
  const speeds = desk.SPEEDS.some(([value]) => value === start.speed) ? desk.SPEEDS :
    [...desk.SPEEDS, [start.speed, `×${start.speed}`]];
  const speed = selectOf(speeds.map(([value, label]) => [String(value), label]), String(start.speed));
  const from = inputOf("text", start.from, { placeholder: "the first record" });
  const account = group("account", "Account", "virtual money",
    fieldRow(field("Balance", balance), field("Currency", currency), field("Leverage, 1 to", leverage)),
    field("Position accounting", mode));
  const replay = group("history", "Replay", fieldRow(field("Speed", speed, "Model time per real second."),
    field("From (UTC)", inputWithIcon("calendar", from), "A day as YYYY-MM-DD, or empty.")));
  const read = () => {
    const sources = live ? start.sources : list.read();
    if (sources.length === 0) {
      throw new Error("Test data: switch on at least one provider.");
    } else if (!/^[A-Za-z]{3}$/.test(currency.value.trim())) {
      currency.focus();
      throw new Error("Currency: enter three letters, for example USD.");
    } else if (from.value.trim() !== "") {
      parseDay(from, "From");
    }
    return { sources, balance: numberValue(balance, "Balance", 1), currency: currency.value.trim().toUpperCase(),
      leverage: Math.round(numberValue(leverage, "Leverage", 1)), hedging: mode.value === "hedging",
      speed: Number(speed.value), from: from.value.trim() };
  };
  return { groups: live ? [account] : [data, account, replay], read };
}

function openTerminalDialog(id, preset) {
  const existing = id ? desk.terminal(id) : null;
  const virtual = !!existing && !!existing.remote;
  const live = virtual && existing.kind === desk.DEMO_KIND;
  const mt5 = virtual && existing.kind === desk.MT5_KIND;
  const options = mt5 ? existing.settings : { path: "", address: "", port: 0, symbol: "" };
  const record = existing || { name: "", provider: (preset && preset.provider) || "metatrader5",
    link: (preset && preset.link) || (desk.demo ? "direct" : EMULATOR_LINK), address: "", server: "", account: "",
    mode: "demo" };
  formDialog({ title: existing ? "Edit Terminal" : "Add Terminal", icon: "plug", className: "wide",
    submit: existing ? "Save" : "Add Terminal", submitIcon: existing ? "save" : "add", remember: !existing,
    lead: { icon: "plug" }, build: (context) => {
      const name = inputOf("text", record.name, { required: true, placeholder: "MT5 Main", maxLength: 40 });
      name.dataset.remember = "off";
      // NOTE: A connection to a real terminal or to an API is a part of the demo: without the demo only an
      // emulator can be added, and an emulator needs a provider with a terminal bridge.
      const provider = selectOf(desk.model.catalog.filter((item) => item.kind !== "vendor" &&
        (desk.demo || item.live === "bridge"))
        .map((item) => [item.id, `${item.name} · ${desk.PROVIDER_KINDS[item.kind] || item.kind}`]), record.provider);
      const address = inputOf("text", record.address);
      const server = inputOf("text", record.server, { placeholder: "Broker-Server" });
      const login = inputOf("text", record.account, { placeholder: "login or account id" });
      const key = inputOf("password", "", { placeholder: "stored on the server, never shown" });
      const keyField = field("API key", inputWithIcon("key", key));
      const emulator = emulatorFields(context, virtual && !mt5 ? existing.settings : null, live);
      const peer = inputOf("text", options.address, { placeholder: "any computer", maxLength: 64 });
      const port = inputOf("number", options.port || "", { placeholder: "auto", min: 1024, max: 65535 });
      const symbol = inputOf("text", options.symbol, { placeholder: "EURUSD", maxLength: 64 });
      const path = inputOf("text", options.path, { readOnly: true });
      const pathField = field("Terminal", path, "Found by Import from System: started with the connector.");
      pathField.hidden = !options.path;
      const udp = [fieldRow(field("Terminal Address", peer, "The IP address the connector sends from, as " +
        "192.168.1.20. Empty takes the first one that comes."), field("UDP Port", port, "The port of this " +
        "terminal. Empty takes a free one of the range of Settings → MetaTrader.")),
      fieldRow(field("Start Symbol", symbol, "The chart the connector is started on."), pathField)];
      const guide = menuNote("info", "In the terminal, drag metabox\\connector onto a chart and set InpServer " +
        `to the address of ${APP_NAME} and InpServerPort to the UDP port of this terminal.`);
      const about = menuNote("beaker", live ? "The name applies at once, another account starts the terminal " +
        "anew from now." : virtual ? "The name and the speed apply at once, anything else restarts the replay." :
        `Runs inside ${APP_NAME}: prices come from test data.`);
      // NOTE: An emulator stays an emulator and a live terminal stays live: the kind is chosen once.
      // NOTE: The UDP connector of MetaTrader 5 is real in both modes: the server listens for it.
      const allowed = (key, bridge) => mt5 ? key === desk.MT5_LINK : virtual ? key === EMULATOR_LINK :
        key === EMULATOR_LINK ? bridge && !existing : key === desk.MT5_LINK ? bridge && !existing :
          desk.demo && (bridge ? key !== "api" : key === "api");
      const paint = () => {
        const item = desk.provider(provider.value);
        const bridge = !!item && item.live === "bridge";
        for (const option of TERMINAL_LINKS) {
          link.enable(option.key, allowed(option.key, bridge));
        }
        if (!allowed(link.value, bridge)) {
          link.select(!desk.demo ? EMULATOR_LINK : bridge ? "direct" : "api");
        }
        const emulated = link.value === EMULATOR_LINK;
        const connector = link.value === desk.MT5_LINK;
        address.placeholder = TERMINAL_LINKS.find((option) => option.key === link.value).placeholder;
        keyField.hidden = link.value !== "api";
        target.hidden = emulated || connector;
        for (const row of udp) {
          row.hidden = !connector;
        }
        guide.hidden = !connector || !!options.path;
        account.hidden = emulated || connector;
        test.hidden = emulated || connector;
        about.hidden = !emulated;
        result.hidden = result.hidden || emulated;
        provider.disabled = virtual;
        connection.hidden = live;
        for (const box of emulator.groups) {
          box.hidden = !emulated;
        }
        context.lead.set({ icon: emulated ? "beaker" : PROVIDER_ICONS[item ? item.kind : "custom"] || "plug",
          title: live ? "Demo terminal" : emulated ? "Terminal emulator" : connector ? "MetaTrader 5 terminal" :
            item ? item.name : "Terminal",
          text: live ? `A virtual trade server inside ${APP_NAME} that makes its own ticks by the clock. Robots ` +
            "of the server and manual orders trade on it for real." : connector ? "A real MetaTrader 5 terminal. " +
            `Its connector expert sends the symbols of the market watch and their ticks to ${APP_NAME} over UDP.` :
            emulated ? "A virtual trade server inside " +
            `${APP_NAME}. It shows the symbols of the test data you choose, replays their history as live quotes ` +
            "and executes orders of robots and manual orders." : providerLine(item) });
      };
      const link = optionCards(TERMINAL_LINKS, record.link, paint);
      link.classList.add("two");
      const mode = optionCards(ACCOUNT_MODES, record.mode);
      const result = menuNote("info", "Demo: the connection is not checked yet.");
      result.hidden = true;
      const test = buttonIcon(element("button", "", "Test Connection"), "debug-disconnect");
      test.type = "button";
      test.addEventListener("click", () => {
        result.hidden = false;
      });
      provider.addEventListener("change", paint);
      const target = fieldRow(field("Address", address), keyField);
      const connection = group("link", "Connection", link, target, ...udp, guide);
      const account = group("account", "Account", fieldRow(field("Server", server), field("Account", login)),
        mode);
      context.body.append(
        group("server", "Terminal", fieldRow(field("Name", name), field("Provider", provider))),
        connection, ...emulator.groups, account);
      context.side.append(test, about);
      if (existing) {
        const remove = buttonIcon(element("button", "", "Remove…"), "trash");
        remove.type = "button";
        remove.addEventListener("click", () => {
          context.dialog.close("cancel");
          confirmRemoveTerminal(existing.id);
        });
        context.side.append(remove);
      }
      context.side.append(result);
      paint();
      context.read = () => ({ id: existing ? existing.id : "", name: name.value.trim(), provider: provider.value,
        link: link.value, ...(link.value === EMULATOR_LINK ? emulator.read() : link.value === desk.MT5_LINK ? {
          address: peer.value.trim(), port: Math.round(Number(port.value) || 0), symbol: symbol.value.trim() } : {
          address: address.value.trim() || address.placeholder, server: server.value.trim() || "not set",
          account: login.value.trim() || "not set", mode: mode.value }) });
    }, onSubmit: (context) => {
      const data = context.read();
      if (data.name === "") {
        throw new Error("Enter a name for the terminal.");
      }
      const saved = desk.saveTerminal(data);
      if (saved && typeof saved.then === "function") {
        return saved.then(() => showSide("terminals"));
      }
      return showSide("terminals");
    } });
}

function providerSite(item) {
  const site = document.createElement("a");
  site.href = item.website;
  site.target = "_blank";
  site.rel = "noopener";
  site.textContent = item.website.replace(/^https?:\/\//, "");
  return site;
}

function providerLine(item) {
  if (!item) {
    return "";
  }
  const pills = element("span", "pill-row");
  pills.append(pill(desk.PROVIDER_KINDS[item.kind] || item.kind), ...item.markets.map((market) =>
    pill(market, "accent")), providerSite(item));
  return [pills, element("span", "", item.description)];
}

function providerFacts(item) {
  if (!item) {
    return [];
  }
  return [iconTile(PROVIDER_ICONS[item.kind] || "organization"), element("strong", "", item.name),
    pill(desk.PROVIDER_KINDS[item.kind] || item.kind), ...item.markets.map((market) => pill(market, "accent")),
    providerSite(item), element("span", "provider-about", item.description)];
}

// NOTE: The identifier of a provider is its folder name: it is never used twice.
function freeProviderId(base) {
  const taken = (id) => !!desk.provider(id) || (state.providers || []).some((item) => item.name === id);
  let result = `${base}-copy`.slice(0, 64);
  for (let index = 2; taken(result); index++) {
    result = `${base}-copy${index}`.slice(0, 64);
  }
  return result;
}

// NOTE: options.copy names the provider the form starts from, options.data also creates the folder of test
// data on the server, options.onSave gets the saved record.
function openProviderEditor(id, options = {}) {
  const existing = id ? desk.provider(id) : null;
  const blank = { id: "", name: "", website: "", kind: "broker", markets: [], description: "" };
  const record = existing || blank;
  formDialog({ title: existing ? "Edit Provider" : options.data ? "New Data Provider" : "Add Provider",
    icon: "organization", className: "wide", remember: false,
    submit: existing ? "Save" : "Add Provider", submitIcon: existing ? "save" : "add",
    lead: { icon: "organization", title: existing ? existing.name : "A new provider of the catalog",
      text: "A provider is a broker, an exchange, a trading platform or a data vendor. Test data and terminals " +
        "refer to it by its identifier; people read its name." }, build: (context) => {
      const name = inputOf("text", record.name, { required: true, placeholder: "My Broker" });
      const key = inputOf("text", record.id, { required: true, placeholder: "mybroker", disabled: !!existing,
        pattern: "[a-z0-9][a-z0-9._\\-]{0,63}" });
      const website = inputOf("url", record.website, { placeholder: "https://example.com" });
      const kind = selectOf(Object.entries(desk.PROVIDER_KINDS), record.kind);
      const markets = inputOf("text", record.markets.join(", "), { placeholder: "Forex, CFD, Futures" });
      const description = element("textarea", "input");
      description.rows = 3;
      description.value = record.description;
      description.placeholder = "What it is and what is special about its data.";
      const source = selectOf([["", "Empty form"], ...desk.model.catalog.map((item) => [item.id, item.name])], "");
      const paint = () => {
        context.lead.set({ icon: PROVIDER_ICONS[kind.value] || "organization" });
      };
      const fill = () => {
        const origin = desk.provider(source.value);
        const from = origin || blank;
        name.value = origin ? `Copy of ${origin.name}` : "";
        key.value = origin ? freeProviderId(origin.id) : "";
        key.dataset.edited = origin ? "true" : "";
        website.value = from.website;
        kind.value = from.kind;
        markets.value = from.markets.join(", ");
        description.value = from.description;
        paint();
      };
      source.addEventListener("change", fill);
      name.addEventListener("input", () => {
        if (!existing && !key.dataset.edited) {
          key.value = name.value.toLowerCase().replace(/[^a-z0-9]+/g, "");
        }
      });
      key.addEventListener("input", () => {
        key.dataset.edited = "true";
      });
      kind.addEventListener("change", paint);
      if (!existing) {
        context.body.append(group("copy", "Source", "optional", field("Copy of", source,
          "Take an existing provider as the starting point and edit the copy.")));
      }
      context.body.append(
        group("tag", "Identity", fieldRow(field("Name", name, "The readable name that is shown everywhere."),
          field("Identifier", inputWithIcon("folder", key), "Lowercase letters, digits, dot, dash. The folder of " +
            "the test data; it is not used by another provider."))),
        group("globe", "Business", fieldRow(field("Kind", kind), field("Website", inputWithIcon("globe", website))),
          field("Markets", markets, "What it trades or sells data for, comma separated.")),
        group("note", "Description", "optional", description));
      context.side.append(menuNote("beaker", options.data ? "The folder of test data is created on the server; " +
        "the card is kept in this browser." : "Demo: kept in this browser until the server stores it."));
      if (!existing && options.copy && desk.provider(options.copy)) {
        source.value = options.copy;
        fill();
      }
      paint();
      context.read = () => ({ id: key.value.trim(), name: name.value.trim(), website: website.value.trim(),
        kind: kind.value, description: description.value.trim(),
        markets: markets.value.split(",").map((text) => text.trim()).filter(Boolean) });
    }, onSubmit: (context) => {
      const data = context.read();
      if (!/^[a-z0-9][a-z0-9._-]{0,63}$/.test(data.id)) {
        throw new Error("Identifier: lowercase letters, digits, dot, dash and underscore.");
      } else if (!existing && desk.provider(data.id)) {
        throw new Error(`The identifier “${data.id}” belongs to ${desk.providerName(data.id)}. Choose another one.`);
      }
      const saved = desk.saveProvider(data);
      const done = () => {
        if (options.onSave) {
          options.onSave(saved);
        }
      };
      if (!options.data) {
        return done();
      }
      // NOTE: The card of a provider whose folder the server refused is not kept.
      return ensureDataProvider(saved.id).then(done, (reason) => {
        if (!existing) {
          desk.removeProvider(saved.id);
        }
        throw reason;
      });
    } });
}
