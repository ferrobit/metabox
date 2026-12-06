"use strict";

// NOTE: Views of the trading desk: side bar pages (market, robots, tester, terminals), bottom
// tables (positions, orders, history, journal) and editor pages (home, robot, test run).
// All of them show the demo model of desk.js.

const MINUS = "−";
const DASH = "—";
const SIDE_VIEW_KEY = "metabox.side.view";

function icon(name, className) {
  return element("span", `codicon codicon-${name}${className ? ` ${className}` : ""}`);
}

function money(value, signed) {
  const text = Math.abs(value).toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  return value < 0 ? MINUS + text : signed && value > 0 ? `+${text}` : text;
}

function signClass(value) {
  return value > 0 ? "up" : value < 0 ? "down" : "";
}

function stamp(time) {
  return new Date(time).toISOString().replace("T", " ").slice(0, 19);
}

function clock(time) {
  return new Date(time).toISOString().slice(11, 19);
}

function day(time) {
  return new Date(time).toISOString().slice(0, 10);
}

function duration(milliseconds) {
  const minutes = Math.floor(milliseconds / 60000);
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const hours = Math.floor(minutes / 60);
  return hours < 48 ? `${hours} h ${minutes % 60} min` : `${Math.floor(hours / 24)} d ${hours % 24} h`;
}

function priceText(info, value) {
  return value ? value.toFixed(info.digits) : DASH;
}

function changePercent(quote) {
  return (quote.bid - quote.open) / quote.open * 100;
}

function pill(text, kind) {
  return element("span", kind ? `pill ${kind}` : "pill", text);
}

function statusDot(kind, title) {
  const dot = element("span", `dot ${kind}`);
  dot.title = title || "";
  return dot;
}

const ROBOT_STATUS = { running: ["ok", "Running"], stopped: ["idle", "Stopped"], error: ["bad", "Error"] };
const TERMINAL_STATUS = { connected: ["ok", "Connected"], connecting: ["warn", "Connecting"],
  disconnected: ["idle", "Disconnected"] };
const RUN_STATUS = { done: ["ok", "Done"], running: ["accent", "Running"], queued: ["", "Queued"],
  failed: ["bad", "Failed"], stopped: ["warn", "Stopped"] };

function listRow(options) {
  const row = element("div", "list-row");
  row.tabIndex = 0;
  const main = element("div", "list-main");
  const first = element("div", "list-line");
  first.append(element("span", "list-title", options.title));
  for (const item of options.pills || []) {
    first.append(item);
  }
  const value = element("span", `list-value number ${options.valueClass || ""}`, options.value || "");
  first.append(value);
  const second = element("div", "list-line list-sub");
  second.append(element("span", "list-text", options.sub || ""), element("span", "list-note", options.note || ""));
  main.append(first, second);
  if (options.progress !== undefined) {
    const bar = element("progress", "list-progress");
    bar.max = 1;
    bar.value = options.progress;
    main.append(bar);
  }
  row.append(options.mark, main);
  if (options.actions && options.actions.length) {
    const actions = element("div", "list-actions");
    actions.append(...options.actions);
    row.append(actions);
  }
  if (options.open) {
    row.addEventListener("click", options.open);
    row.addEventListener("keydown", (event) => {
      if (event.key === "Enter" && event.target === row) {
        options.open();
      }
    });
  }
  if (options.menu) {
    row.addEventListener("contextmenu", (event) => menus.context(event, options.menu));
  }
  return row;
}

function sideSection(title, count, key, body) {
  const collapsed = storageGet(`metabox.side.${key}`) === "collapsed";
  const head = element("div", collapsed ? "side-section collapsed" : "side-section");
  const chevron = element("span", "chevron");
  chevron.append(icon("chevron-right"));
  head.append(chevron, element("span", "", title));
  if (count !== "") {
    head.append(element("span", "side-count", String(count)));
  }
  body.hidden = collapsed;
  head.addEventListener("click", () => {
    const hidden = !body.hidden;
    body.hidden = hidden;
    head.classList.toggle("collapsed", hidden);
    storageSet(`metabox.side.${key}`, hidden ? "collapsed" : null);
  });
  return head;
}

function emptyState(text, buttons) {
  const box = element("div", "empty-state");
  box.append(element("p", "", text));
  for (const [label, action, primary] of buttons || []) {
    const button = element("button", primary ? "button primary" : "button", label);
    button.type = "button";
    button.addEventListener("click", action);
    box.append(button);
  }
  return box;
}

// NOTE: The tester exists in the demo only (see desk.setDemo): without the demo its buttons and menu
// items are left out, so that what is on the screen is what the server can do.
function demoOnly(...items) {
  return desk.demo ? items : [];
}

function symbolMenuLive(terminal, symbol) {
  const params = { kind: "live", provider: terminal, symbol };
  return [
    { label: "New Order…", shortcut: keybindings.label("trade.newOrder"),
      action: () => openOrderDialog({ terminal, symbol }) },
    { label: "Attach Robot…", action: () => openAttachDialog({ terminal, symbol }) },
    "-",
    { label: "Open Chart", action: () => openSymbol("chart", params) },
    { label: "Open Quotes Table", action: () => openSymbol("quotes", params) },
    { label: "Open Chart to the Side", action: () => openSymbol("chart", params, { fresh: true, side: "right" }) },
    "-",
    { label: "Copy Name", action: () => copyText(symbol) },
  ];
}

class MarketSide {
  constructor() {
    this.title = "Market Watch";
    this.element = element("div", "side-body market");
    this.filter = element("input", "input compact");
    this.filter.type = "search";
    this.filter.placeholder = "Filter symbols";
    this.filter.spellcheck = false;
    this.filter.addEventListener("input", () => this.render());
    const filterRow = element("div", "side-filter");
    filterRow.append(this.filter);
    const head = element("div", "quote-row quote-head");
    head.append(element("span", ""), element("span", "", "Symbol"), element("span", "", "Bid"),
      element("span", "", "Ask"), element("span", "", "Day %"));
    this.list = element("div", "side-scroll");
    this.element.append(filterRow, head, this.list);
    this.rows = new Map();
    this.actions = [
      iconButton("add", "New Order… (F9)", () => runCommand("trade.newOrder")),
      iconButton("plug", "Add Terminal…", () => runCommand("terminals.add")),
      iconButton("collapse-all", "Collapse All", () => this.collapse()),
    ];
    this.stop = [desk.on("quotes", (changed) => this.update(changed)), desk.on("terminals", () => this.render())];
    this.render();
  }

  collapse() {
    for (const item of desk.model.terminals) {
      storageSet(`metabox.side.market.${item.id}`, "collapsed");
    }
    this.render();
  }

  render() {
    const filter = this.filter.value.trim().toLowerCase();
    this.rows.clear();
    this.list.replaceChildren();
    for (const item of desk.model.terminals) {
      const symbols = item.symbols.filter((symbol) => !filter || symbol.toLowerCase().includes(filter) ||
        desk.spec(symbol, item.id).description.toLowerCase().includes(filter));
      if (filter && symbols.length === 0) {
        continue;
      }
      const body = element("div", item.status === "connected" ? "quote-list" : "quote-list offline");
      const head = sideSection(item.name, symbols.length, `market.${item.id}`, body);
      const [kind, title] = TERMINAL_STATUS[item.status];
      head.children[1].before(statusDot(kind, title));
      head.addEventListener("contextmenu", (event) => menus.context(event, () => terminalMenu(item)));
      for (const symbol of symbols) {
        body.append(this.row(item, symbol));
      }
      this.list.append(head, body);
    }
    if (desk.model.terminals.length === 0) {
      this.list.append(emptyState("No terminals yet. Add a terminal to see its symbols and live quotes.",
        [["Add Terminal…", () => runCommand("terminals.add"), true]]));
    }
  }

  row(item, symbol) {
    const quote = desk.quote(item.id, symbol);
    const row = element("div", "quote-row");
    row.tabIndex = 0;
    row.title = `${quote.info.description} · ${quote.info.category}`;
    const cells = { arrow: element("span", "quote-arrow"), bid: element("span", "number"),
      ask: element("span", "number"), change: element("span", "number") };
    const actions = element("div", "list-actions");
    actions.append(iconButton("arrow-swap", "New Order…", () => openOrderDialog({ terminal: item.id, symbol })),
      iconButton("robot", "Attach Robot…", () => openAttachDialog({ terminal: item.id, symbol })));
    row.append(cells.arrow, element("span", "quote-symbol", symbol), cells.bid, cells.ask, cells.change, actions);
    const open = () => openSymbol("chart", { kind: "live", provider: item.id, symbol });
    row.addEventListener("click", open);
    row.addEventListener("keydown", (event) => {
      if (event.key === "Enter" && event.target === row) {
        open();
      }
    });
    row.addEventListener("contextmenu", (event) => menus.context(event, () => symbolMenuLive(item.id, symbol)));
    this.rows.set(`${item.id}/${symbol}`, { row, cells });
    this.paint(quote, false);
    return row;
  }

  paint(quote, flash) {
    const entry = this.rows.get(`${quote.terminal}/${quote.symbol}`);
    if (!entry) {
      return;
    }
    const { row, cells } = entry;
    const change = changePercent(quote);
    cells.bid.textContent = priceText(quote.info, quote.bid);
    cells.ask.textContent = priceText(quote.info, quote.ask);
    cells.change.textContent = `${change >= 0 ? "+" : MINUS}${Math.abs(change).toFixed(2)}`;
    cells.change.className = `number ${signClass(change)}`;
    cells.arrow.className = `quote-arrow codicon ${quote.direction > 0 ? "codicon-triangle-up up" :
      quote.direction < 0 ? "codicon-triangle-down down" : "codicon-dash muted"}`;
    cells.bid.className = `number ${quote.direction > 0 ? "up" : quote.direction < 0 ? "down" : ""}`;
    // NOTE: The other name of the same animation starts it again without a forced layout of the row.
    if (flash) {
      row.classList.remove("flash-up", "flash-down");
      row.classList.add(quote.direction > 0 ? "flash-up" : "flash-down");
      row.classList.toggle("again");
    }
  }

  update(changed) {
    for (const quote of changed) {
      this.paint(quote, true);
    }
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

// NOTE: A terminal emulator is real and says what its replay does; the other terminals are a demo.
function terminalPill(item) {
  return item.remote && item.kind !== desk.MT5_KIND ? pill("emulator", "accent") :
    pill(item.mode === "demo" ? "demo" : "real", item.mode === "demo" ? "" : "warn");
}

function terminalNote(item) {
  if (item.kind === desk.MT5_KIND) {
    return metaTraderNote(item);
  }
  return item.remote ? item.note : item.status === "connected" ? `${item.ping} ms` : "offline";
}

// NOTE: A MetaTrader terminal in a list says its state in a few words: the ping of its connector when it is
// connected, as the other terminals do; the whole story is on its card in Settings and in the journal.
function metaTraderNote(item) {
  const monitor = item.monitor || {};
  if (item.state === "error" || item.settings.paused) {
    return item.note;
  } else if (item.status === "connected") {
    return monitor.answered ? desk.pingLabel(monitor.ping) : "connected";
  } else if (monitor.process === "stopped") {
    return "terminal64.exe is not running";
  } else if (monitor.problem) {
    return "the connector of another version";
  }
  return item.note;
}

// NOTE: A demo terminal plays by the clock and has no replay: it is paused, started and restarted itself. A
// MetaTrader terminal is connected and disconnected; orders and robots on it are not there yet.
function terminalMenu(item) {
  const real = item.kind === desk.MT5_KIND;
  const connected = item.status === "connected";
  const active = real ? item.status !== "disconnected" : connected;
  const what = item.kind === desk.DEMO_KIND || real ? "Terminal" : "Replay";
  return [
    { label: item.remote && !real ? `${connected ? "Pause" : "Start"} ${what}` : active ? "Disconnect" : "Connect",
      action: () => desk.setTerminalStatus(item.id, active ? "disconnected" : "connected") },
    ...(item.remote ? [{ label: `Restart ${what}`, action: () => desk.restartTerminal(item.id) }] : []),
    { label: "Edit Terminal…", action: () => openTerminalDialog(item.id) },
    "-",
    { label: "New Order…", disabled: !connected || real, action: () => openOrderDialog({ terminal: item.id }) },
    { label: "Attach Robot…", disabled: !connected || real,
      action: () => openAttachDialog({ terminal: item.id }) },
    "-",
    { label: "Remove Terminal…", action: () => confirmRemoveTerminal(item.id) },
  ];
}

function robotMenu(worker) {
  const running = worker.status === "running";
  return [
    { label: "Open", action: () => openRobot(worker.id) },
    { label: running ? "Stop" : "Start", action: () => desk.setRobotStatus(worker.id, running ? "stopped" : "running") },
    { label: "Inputs…", action: () => openInputsDialog(worker.id) },
    "-",
    { label: "Open Chart", action: () => openSymbol("chart", { kind: "live", provider: worker.terminal,
      symbol: worker.symbol }) },
    ...demoOnly({ label: "Run in Tester…", action: () => openRunDialog({ robot: worker.robot,
      inputs: worker.inputs }) }),
    "-",
    { label: "Remove Robot…", action: () => confirmRemoveRobot(worker.id) },
  ];
}

class RobotsSide {
  constructor() {
    this.title = "Robots";
    this.element = element("div", "side-body");
    this.list = element("div", "side-scroll");
    this.element.append(this.list);
    this.actions = [
      iconButton("add", "Attach Robot…", () => runCommand("robots.attach")),
      iconButton("run-all", "Start All", () => runCommand("robots.startAll")),
      iconButton("stop-circle", "Stop All", () => runCommand("robots.stopAll")),
    ];
    this.stop = [desk.on("robots", () => this.render()), desk.on("trade", () => this.render()),
      desk.on("terminals", () => this.render())];
    this.render();
  }

  render() {
    const running = element("div", "list");
    for (const worker of desk.model.instances) {
      const [kind, title] = ROBOT_STATUS[worker.status];
      const owner = desk.terminal(worker.terminal);
      const active = worker.status === "running";
      running.append(listRow({
        mark: statusDot(kind, title), title: desk.robot(worker.robot).name,
        value: money(worker.profit, true), valueClass: signClass(worker.profit),
        sub: `${worker.symbol} · ${worker.timeframe} · ${owner ? owner.name : "no terminal"}`,
        note: worker.status === "error" ? worker.error : title,
        actions: [
          iconButton(active ? "debug-stop" : "play", active ? "Stop" : "Start", () =>
            desk.setRobotStatus(worker.id, active ? "stopped" : "running")),
          iconButton("trash", "Remove Robot…", () => confirmRemoveRobot(worker.id)),
        ],
        open: () => openRobot(worker.id), menu: () => robotMenu(worker),
      }));
    }
    if (desk.model.instances.length === 0) {
      running.append(emptyState("No robots are attached. Pick a robot from the library and attach it to a symbol.",
        [["Attach Robot…", () => runCommand("robots.attach"), true]]));
    }
    const library = element("div", "list");
    if (desk.robots.length === 0) {
      library.append(emptyState("The server offers no robots. The demo mode shows a library of sample robots.",
        [["Settings…", () => openSettings("misc")]]));
    }
    for (const program of desk.robots) {
      library.append(listRow({
        mark: icon("robot"), title: program.name, pills: [pill(program.style)], value: "",
        sub: program.description, note: `v${program.version}`,
        actions: [
          iconButton("add", "Attach to a Symbol…", () => openAttachDialog({ robot: program.id })),
          ...demoOnly(iconButton("beaker", "Run in Tester…", () => openRunDialog({ robot: program.id }))),
        ],
        open: () => openAttachDialog({ robot: program.id }),
        menu: () => [
          { label: "Attach to a Symbol…", action: () => openAttachDialog({ robot: program.id }) },
          ...demoOnly({ label: "Run in Tester…", action: () => openRunDialog({ robot: program.id }) }),
        ],
      }));
    }
    this.list.replaceChildren(sideSection("On terminals", desk.model.instances.length, "robots.instances", running),
      running, sideSection("Library", desk.robots.length, "robots.library", library), library);
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

function runTitle(run) {
  return `#${run.id} ${desk.robot(run.robot).name}`;
}

function runPeriod(run) {
  return `${day(run.from)} ${DASH} ${day(run.to)}`;
}

function runMenu(run) {
  return [
    { label: "Open Report", action: () => openRun(run.id) },
    { label: "Run Again…", action: () => openRunDialog(run) },
    { label: "Stop", disabled: run.status !== "running", action: () => desk.stopRun(run.id) },
    "-",
    { label: "Remove", action: () => desk.removeRun(run.id) },
  ];
}

function runRow(run) {
  const [kind, title] = RUN_STATUS[run.status];
  const done = run.status === "done";
  const row = listRow({
    mark: icon(run.status === "failed" ? "error" : run.status === "running" ? "sync" : "beaker",
      run.status === "failed" ? "down" : ""),
    title: runTitle(run), value: done ? money(run.result.profit, true) : "",
    valueClass: done ? signClass(run.result.profit) : "",
    sub: `${desk.providerName(run.provider)} · ${run.symbol} · ${run.timeframe} · ${runPeriod(run)}`,
    note: run.status === "running" ? `${Math.round(run.progress * 100)}%` : title,
    progress: run.status === "running" ? run.progress : undefined,
    actions: [run.status === "running" ?
      iconButton("debug-stop", "Stop", () => desk.stopRun(run.id)) :
      iconButton("debug-restart", "Run Again…", () => openRunDialog(run)),
    iconButton("trash", "Remove", () => desk.removeRun(run.id))],
    open: () => openRun(run.id), menu: () => runMenu(run),
  });
  row.dataset.status = kind;
  return row;
}

class TesterSide {
  constructor() {
    this.title = "Tester";
    this.element = element("div", "side-body");
    this.list = element("div", "side-scroll");
    this.element.append(this.list);
    this.actions = [
      iconButton("add", "New Test Run…", () => runCommand("tester.newRun")),
      iconButton("desktop-download", "Import Test Data…", () => runCommand("file.importDisk")),
    ];
    this.stop = [desk.on("runs", () => this.render())];
    this.render();
  }

  render() {
    const runs = element("div", "list");
    for (const run of desk.model.runs) {
      runs.append(runRow(run));
    }
    this.actions[0].hidden = !desk.demo;
    if (!desk.demo) {
      runs.append(emptyState("The tester is a part of the demo for now: the server cannot play a robot over test " +
        "data yet. Switch the demo mode on to see how test runs and their reports will look.",
      [["Settings…", () => openSettings("misc")]]));
    } else if (desk.model.runs.length === 0) {
      runs.append(emptyState("No test runs yet. A run plays a robot over stored test data and builds a report.",
        [["New Test Run…", () => runCommand("tester.newRun"), true]]));
    }
    this.list.replaceChildren(sideSection("Runs", desk.model.runs.length, "tester.runs", runs), runs);
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

class TerminalsSide {
  constructor() {
    this.title = "Terminals";
    this.element = element("div", "side-body");
    this.list = element("div", "side-scroll");
    this.element.append(this.list);
    this.actions = [
      iconButton("add", "Add Terminal…", () => runCommand("terminals.add")),
      iconButton("desktop-download", "Import Terminals from System", () => runCommand("terminals.import")),
      iconButton("plug", "Connect All", () => runCommand("terminals.connectAll")),
      iconButton("library", "Provider Catalog…", () => runCommand("terminals.providers")),
    ];
    this.stop = [desk.on("terminals", () => this.render()), desk.on("trade", () => this.render())];
    this.render();
  }

  render() {
    const terminals = element("div", "list");
    for (const item of desk.model.terminals) {
      const [kind, title] = TERMINAL_STATUS[item.status];
      const connected = item.status === "connected";
      const active = item.status !== "disconnected";
      const provider = desk.provider(item.provider);
      const state = desk.account(item.id);
      terminals.append(listRow({
        mark: statusDot(kind, title), title: item.name,
        pills: [terminalPill(item)],
        value: connected ? `${money(state.equity)} ${item.currency}` : "",
        sub: `${provider ? provider.name : item.provider} · ${item.server} · ${item.account}`,
        note: terminalNote(item),
        actions: [
          iconButton(active ? "debug-disconnect" : "plug", active ? "Disconnect" : "Connect", () =>
            desk.setTerminalStatus(item.id, active ? "disconnected" : "connected")),
          iconButton("edit", "Edit Terminal…", () => openTerminalDialog(item.id)),
        ],
        open: () => openTerminalDialog(item.id), menu: () => terminalMenu(item),
      }));
    }
    if (desk.model.terminals.length === 0) {
      terminals.append(emptyState(!desk.demo ? "No terminals yet. Without the demo a terminal is an emulator: a " +
        "virtual trade server that replays test data." :
        "No terminals yet. A terminal is a live connection: a MetaTrader 5 instance, " +
        "a broker or an exchange.", [["Add Terminal…", () => runCommand("terminals.add"), true]]));
    }
    const catalog = element("div", "list");
    const kinds = new Map();
    for (const provider of desk.model.catalog) {
      kinds.set(provider.kind, (kinds.get(provider.kind) || 0) + 1);
    }
    for (const [kind, count] of kinds) {
      catalog.append(listRow({ mark: icon("library"), title: desk.PROVIDER_KINDS[kind] || kind, value: String(count),
        sub: desk.model.catalog.filter((provider) => provider.kind === kind).map((provider) => provider.name)
          .join(", "), open: () => runCommand("terminals.providers") }));
    }
    this.list.replaceChildren(sideSection("Connections", desk.model.terminals.length, "terminals.list", terminals),
      terminals, sideSection("Provider catalog", desk.model.catalog.length, "terminals.catalog", catalog), catalog);
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

const SIDE_VIEWS = {
  market: { title: "Market Watch", icon: "graph-line", create: () => new MarketSide() },
  robots: { title: "Robots", icon: "robot", create: () => new RobotsSide() },
  tester: { title: "Tester", icon: "beaker", create: () => new TesterSide() },
  data: { title: "Test Data", icon: "database", create: () => new NavigatorView() },
  terminals: { title: "Terminals", icon: "plug", create: () => new TerminalsSide() },
  schemes: { title: "Schemes", icon: "type-hierarchy-sub", create: () => new SchemesSide() },
  blocks: { title: "Blocks", icon: "circuit-board", create: () => new BlocksSide() },
  inspector: { title: "Inspector", icon: "list-tree", create: () => new InspectorSide() },
};

// NOTE: A view of the side bar is a panel of the workbench like the panels at the bottom: its tab is
// dragged to another group, to an edge or out into a floating window. The buttons of the view are shown
// in the header of its group (HeaderActions in app.js).
class SidePanel {
  constructor() {
    this.element = element("div", "view sidebar");
    this.current = null;
    this.view = "";
  }

  init(parameters) {
    this.id = parameters.api.id;
    const wanted = parameters.params && parameters.params.view;
    this.view = SIDE_VIEWS[wanted] ? wanted : "market";
    this.current = SIDE_VIEWS[this.view].create();
    this.current.name = this.view === "data" ? "navigator" : `side-${this.view}`;
    views.set(this.id, this.current);
    this.element.replaceChildren(this.current.element);
    refreshHeaders();
  }

  dispose() {
    this.current.dispose();
    if (views.get(this.id) === this.current) {
      views.delete(this.id);
    }
  }
}

function tableOf(columns, className) {
  const table = element("table", `grid-table ${className || ""}`);
  const head = element("tr");
  for (const [title, kind] of columns) {
    head.append(element("th", kind || "", title));
  }
  const header = element("thead");
  header.append(head);
  const body = element("tbody");
  table.append(header, body);
  return { table, body };
}

function cell(text, className) {
  return element("td", className || "", text);
}

function sideCell(side) {
  const result = element("td");
  result.append(element("span", side.startsWith("buy") ? "side buy" : "side sell", side));
  return result;
}

function robotCell(id) {
  const worker = desk.instance(id);
  const result = element("td", worker ? "" : "muted", worker ? desk.instanceTitle(worker) : id ? "removed" : "manual");
  if (worker) {
    result.classList.add("cell-link");
    result.addEventListener("click", () => openRobot(worker.id));
  }
  return result;
}

function terminalName(id) {
  const item = desk.terminal(id);
  return item ? item.name : id;
}

function actionCell(name, title, action) {
  const result = element("td", "cell-action");
  result.append(iconButton(name, title, action));
  return result;
}

const JOURNAL_LEVELS = [["all", "All"], ["warning", "Warnings"], ["error", "Errors"]];

class TradeView {
  constructor(name) {
    this.name = name;
    this.element = element("div", `view trade-view ${name}`);
    this.wrap = element("div", "table-wrap");
    this.footer = element("div", "trade-footer");
    if (name === "journal") {
      this.element.append(this.journalToolbar());
    }
    this.element.append(this.wrap, this.footer);
    this.live = new Map();
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () => [
      { label: "New Order…", shortcut: keybindings.label("trade.newOrder"),
        action: () => runCommand("trade.newOrder") },
      { label: "Close All Positions…", disabled: desk.model.positions.length === 0,
        action: () => runCommand("trade.closeAll") },
      "-",
      ...panelLayoutItems(dock.getPanel(this.id)),
    ]));
  }

  init(parameters) {
    this.id = parameters.api.id;
    views.set(this.id, this);
    this.stop = [desk.on("trade", () => this.render()), desk.on("quotes", () => this.update()),
      desk.on("terminals", () => this.render())];
    if (this.name === "journal") {
      this.stop.push(desk.on("journal", () => this.render()));
    }
    this.render();
  }

  render() {
    this.live.clear();
    if (this.name === "positions") {
      this.renderPositions();
    } else if (this.name === "orders") {
      this.renderOrders();
    } else if (this.name === "history") {
      this.renderHistory();
    } else {
      this.renderJournal();
    }
  }

  empty(text, label, command) {
    this.footer.replaceChildren();
    this.wrap.replaceChildren(emptyState(text, label ? [[label, () => runCommand(command), true]] : []));
    this.wrap.firstChild.classList.add("empty-center");
  }

  renderPositions() {
    if (desk.model.positions.length === 0) {
      this.empty("No open positions.", "New Order…", "trade.newOrder");
      return;
    }
    const { table, body } = tableOf([["Symbol"], ["Ticket", "num"], ["Time (UTC)"], ["Type"], ["Volume", "num"],
      ["Open price", "num"], ["S / L", "num"], ["T / P", "num"], ["Price", "num"], ["Profit", "num"], ["Robot"],
      ["Terminal"], [""]]);
    for (const position of desk.model.positions) {
      const info = desk.spec(position.symbol, position.terminal);
      const row = element("tr");
      const price = cell("", "num");
      const profit = cell("", "num");
      row.append(cell(position.symbol, "symbol"), cell(String(position.ticket || position.id), "num muted"),
        cell(stamp(position.time)),
        sideCell(position.side), cell(position.volume.toFixed(2), "num"), cell(priceText(info, position.price), "num"),
        cell(priceText(info, position.stop), "num"), cell(priceText(info, position.take), "num"), price, profit,
        robotCell(position.robot), cell(terminalName(position.terminal)),
        actionCell("close", "Close Position", () => desk.closePosition(position.id)));
      row.addEventListener("dblclick", () => openSymbol("chart", { kind: "live", provider: position.terminal,
        symbol: position.symbol }));
      body.append(row);
      this.live.set(position.id, { position, info, price, profit });
    }
    this.wrap.replaceChildren(table);
    this.total = element("span", "number");
    const state = desk.summary();
    this.equity = element("span", "number");
    this.footer.replaceChildren(element("span", "trade-fact", "Balance"),
      element("span", "number", money(state.balance)), element("span", "trade-fact", "Equity"), this.equity,
      element("span", "trade-fact", "Positions"), element("span", "number", String(state.positions)),
      element("span", "toolbar-spacer"), element("span", "trade-fact", "Floating profit, USD"), this.total);
    this.update();
  }

  update() {
    if (this.name !== "positions" && this.name !== "orders") {
      return;
    }
    for (const entry of this.live.values()) {
      const quote = desk.quote(entry.position.terminal, entry.position.symbol);
      if (!quote) {
        continue;
      }
      if (this.name === "orders") {
        entry.price.textContent = priceText(entry.info, entry.position.side === "buy" ? quote.ask : quote.bid);
        continue;
      }
      const profit = desk.positionProfit(entry.position);
      entry.price.textContent = priceText(entry.info, entry.position.side === "buy" ? quote.bid : quote.ask);
      entry.profit.textContent = money(profit, true);
      entry.profit.className = `num ${signClass(profit)}`;
    }
    if (this.name === "positions" && this.total) {
      const state = desk.summary();
      this.total.textContent = money(state.profit, true);
      this.total.className = `number ${signClass(state.profit)}`;
      this.equity.textContent = money(state.equity);
    }
  }

  renderOrders() {
    if (desk.model.orders.length === 0) {
      this.empty("No pending orders.", "New Order…", "trade.newOrder");
      return;
    }
    const { table, body } = tableOf([["Symbol"], ["Ticket", "num"], ["Time (UTC)"], ["Type"], ["Volume", "num"],
      ["Price", "num"], ["S / L", "num"], ["T / P", "num"], ["Market", "num"], ["Robot"], ["Terminal"], [""]]);
    for (const order of desk.model.orders) {
      const info = desk.spec(order.symbol, order.terminal);
      const price = cell("", "num");
      const row = element("tr");
      row.append(cell(order.symbol, "symbol"), cell(String(order.ticket || order.id), "num muted"),
        cell(stamp(order.time)),
        sideCell(order.type), cell(order.volume.toFixed(2), "num"), cell(priceText(info, order.price), "num"),
        cell(priceText(info, order.stop), "num"), cell(priceText(info, order.take), "num"), price,
        robotCell(order.robot), cell(terminalName(order.terminal)),
        actionCell("close", "Cancel Order", () => desk.cancelOrder(order.id)));
      body.append(row);
      this.live.set(order.id, { position: order, info, price });
    }
    this.wrap.replaceChildren(table);
    this.footer.replaceChildren(element("span", "trade-fact", "Pending orders"),
      element("span", "number", String(desk.model.orders.length)));
    this.update();
  }

  renderHistory() {
    if (desk.model.deals.length === 0) {
      this.empty("No deals yet.");
      return;
    }
    const { table, body } = tableOf([["Time (UTC)"], ["Deal", "num"], ["Symbol"], ["Type"], ["Entry"],
      ["Volume", "num"], ["Price", "num"], ["Profit", "num"], ["Robot"], ["Terminal"], [""]]);
    let total = 0;
    for (const deal of [...desk.model.deals].reverse()) {
      const info = desk.spec(deal.symbol, deal.terminal);
      const row = element("tr");
      total += deal.profit;
      row.append(cell(stamp(deal.time)), cell(String(deal.ticket || deal.id), "num muted"),
        cell(deal.symbol, "symbol"),
        sideCell(deal.side), cell(deal.entry, "muted"), cell(deal.volume.toFixed(2), "num"),
        cell(priceText(info, deal.price), "num"),
        cell(deal.entry === "out" ? money(deal.profit, true) : "", `num ${signClass(deal.profit)}`),
        robotCell(deal.robot), cell(terminalName(deal.terminal)), cell(""));
      body.append(row);
    }
    this.wrap.replaceChildren(table);
    this.footer.replaceChildren(element("span", "trade-fact", "Deals"),
      element("span", "number", String(desk.model.deals.length)), element("span", "toolbar-spacer"),
      element("span", "trade-fact", "Closed profit, USD"),
      element("span", `number ${signClass(total)}`, money(total, true)));
  }

  journalToolbar() {
    const bar = element("div", "view-toolbar journal-toolbar");
    this.query = element("input", "input compact");
    this.query.type = "search";
    this.query.placeholder = "Filter by source or text";
    this.query.setAttribute("aria-label", "Filter the journal");
    this.query.addEventListener("input", () => this.render());
    this.level = "all";
    this.levels = element("div", "segmented compact");
    for (const [key, label] of JOURNAL_LEVELS) {
      const button = element("button", "segment", label);
      button.type = "button";
      button.dataset.level = key;
      button.addEventListener("click", () => {
        this.level = key;
        this.render();
      });
      this.levels.append(button);
    }
    this.shown = element("span", "view-caption");
    bar.append(this.query, this.levels, element("span", "toolbar-spacer"), this.shown);
    return bar;
  }

  renderJournal() {
    const query = this.query.value.trim().toLowerCase();
    const lines = desk.model.journal.filter((line) => (this.level === "all" || line.level === this.level ||
      (this.level === "warning" && line.level === "error")) &&
      (!query || `${line.source} ${line.text}`.toLowerCase().includes(query)));
    for (const button of this.levels.children) {
      button.classList.toggle("active", button.dataset.level === this.level);
    }
    this.shown.textContent = `${lines.length} of ${desk.model.journal.length} entries`;
    const list = element("div", "output-list journal-list");
    let focused = null;
    for (const line of lines) {
      const row = element("div", `output-line ${line.level}${line.id === this.focused ? " focus" : ""}`);
      row.dataset.id = line.id;
      row.append(element("span", "output-time", stamp(line.time)), element("span", "journal-source", line.source),
        element("span", "", line.text));
      list.append(row);
      focused = line.id === this.focused ? row : focused;
    }
    this.footer.replaceChildren();
    this.wrap.replaceChildren(list);
    if (focused) {
      focused.scrollIntoView({ block: "center" });
    } else {
      this.wrap.scrollTop = this.wrap.scrollHeight;
    }
  }

  // NOTE: A chart mark jumps here: filters are dropped so that the entry is surely on the list.
  focus(id) {
    this.focused = id;
    this.query.value = "";
    this.level = "all";
    this.render();
  }

  dispose() {
    this.stop.forEach((stop) => stop());
    views.delete(this.id);
  }
}

function tile(label, value, note, className) {
  const box = element("div", "tile");
  const number = element("div", `tile-value ${className || ""}`, value);
  box.append(element("div", "tile-label", label), number, element("div", "tile-note", note || ""));
  box.value = number;
  box.note = box.lastChild;
  return box;
}

function pageHeader(glyph, title, subtitle) {
  const header = element("header", "page-header");
  const mark = element("div", "page-mark");
  mark.append(icon(glyph));
  const text = element("div", "page-heading");
  const line = element("div", "page-title-line");
  const heading = element("h1", "page-title", title);
  line.append(heading);
  const sub = element("p", "page-subtitle", subtitle);
  text.append(line, sub);
  const actions = element("div", "page-actions");
  header.append(mark, text, actions);
  return { header, line, sub, actions, heading };
}

function actionButton(label, glyph, action, className) {
  const button = element("button", `button ${className || ""}`);
  button.type = "button";
  if (glyph) {
    button.append(icon(glyph));
  }
  button.append(element("span", "", label));
  button.addEventListener("click", action);
  return button;
}

function section(title, action) {
  const box = element("section", "card");
  const head = element("div", "card-head");
  head.append(element("h2", "card-title", title));
  if (action) {
    const link = element("button", "link-button", action[0]);
    link.type = "button";
    link.addEventListener("click", action[1]);
    head.append(link);
  }
  const body = element("div", "card-body");
  box.append(head, body);
  box.body = body;
  return box;
}

function chartColors(target) {
  const style = getComputedStyle(target);
  const value = (name, fallback) => style.getPropertyValue(name).trim() || fallback;
  return { text: value("--muted", "#8b8b8b"), grid: value("--grid", "rgba(128,128,128,0.15)"),
    up: value("--up", "#26a69a"), down: value("--down", "#ef5350"), accent: value("--mb-accent", "#0078d4"),
    background: value("--mb-card", "#252526"), border: value("--border-strong", "#444"),
    font: value("--font", "system-ui, sans-serif"), mono: value("--mono", "monospace") };
}

class EquityChart {
  constructor(host) {
    this.host = host;
    this.chart = null;
    this.values = [];
    this.label = "";
    // NOTE: The page is built before it is shown: the chart is drawn when its host gets a size.
    this.observer = new ResizeObserver(() => {
      if (this.chart) {
        this.chart.resize();
      } else {
        this.draw();
      }
    });
    this.observer.observe(host);
  }

  draw(values, label) {
    this.values = values || this.values;
    this.label = label || this.label;
    if (!this.host.isConnected || this.host.clientHeight === 0 || typeof echarts === "undefined") {
      return;
    }
    if (!this.chart) {
      this.chart = echarts.init(this.host, null, { renderer: "canvas" });
    }
    const colors = chartColors(this.host);
    const last = this.values[this.values.length - 1] || 0;
    const color = last >= this.values[0] ? colors.up : colors.down;
    this.chart.setOption({
      backgroundColor: "transparent", animation: false,
      textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
      grid: { left: 8, right: 12, top: 12, bottom: 8, containLabel: true },
      tooltip: { trigger: "axis", backgroundColor: colors.background, borderColor: colors.border,
        textStyle: { color: colors.text, fontFamily: colors.mono, fontSize: 12 },
        formatter: (items) => `${this.label} ${money(items[0].value)}` },
      xAxis: { type: "category", data: this.values.map((value, index) => index), boundaryGap: false,
        axisLabel: { show: false }, axisTick: { show: false }, axisLine: { lineStyle: { color: colors.grid } } },
      yAxis: { type: "value", scale: true, position: "right", splitLine: { lineStyle: { color: colors.grid } },
        axisLabel: { color: colors.text, fontFamily: colors.mono, formatter: (value) => money(value) } },
      series: [{ type: "line", data: this.values, showSymbol: false, lineStyle: { width: 1.5, color },
        itemStyle: { color }, areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: alphaColor(color, 0.28) }, { offset: 1, color: alphaColor(color, 0) }]) } }],
    }, { notMerge: true });
  }

  dispose() {
    this.observer.disconnect();
    if (this.chart) {
      this.chart.dispose();
      this.chart = null;
    }
  }
}

// NOTE: Balance and equity of an emulated account over the model time of the replay: the balance moves
// at every closed deal, the equity follows the open positions between them.
class AccountChart {
  constructor(host) {
    this.host = host;
    this.chart = null;
    this.points = [];
    this.observer = new ResizeObserver(() => {
      if (this.chart) {
        this.chart.resize();
      } else {
        this.draw();
      }
    });
    this.observer.observe(host);
  }

  draw(points) {
    this.points = points || this.points;
    if (!this.host.isConnected || this.host.clientHeight === 0 || typeof echarts === "undefined") {
      return;
    }
    const fresh = !this.chart;
    if (fresh) {
      this.chart = echarts.init(this.host, null, { renderer: "canvas" });
    }
    const colors = chartColors(this.host);
    const first = this.points.length ? this.points[0].balance : 0;
    const last = this.points.length ? this.points[this.points.length - 1].equity : 0;
    const color = last >= first ? colors.up : colors.down;
    const series = [
      { name: "Equity", type: "line", data: this.points.map((point) => [point.time, point.equity]), showSymbol: false,
        lineStyle: { width: 1.5, color }, itemStyle: { color }, areaStyle: { color: new echarts.graphic.LinearGradient(
          0, 0, 0, 1, [{ offset: 0, color: alphaColor(color, 0.24) }, { offset: 1, color: alphaColor(color, 0) }]) } },
      { name: "Balance", type: "line", step: "end", data: this.points.map((point) => [point.time, point.balance]),
        showSymbol: false, lineStyle: { width: 1.5, color: colors.accent }, itemStyle: { color: colors.accent } }];
    this.chart.setOption({
      backgroundColor: "transparent", animation: false,
      textStyle: { fontFamily: colors.font, color: colors.text, fontSize: 11 },
      legend: { top: 0, right: 8, textStyle: { color: colors.text }, itemWidth: 14, itemHeight: 8 },
      grid: { left: 8, right: 12, top: 24, bottom: 8, containLabel: true },
      tooltip: { trigger: "axis", backgroundColor: colors.background, borderColor: colors.border,
        textStyle: { color: colors.text, fontFamily: colors.mono, fontSize: 12 },
        formatter: (items) => [stamp(items[0].value[0]), ...items.map((item) =>
          `${item.seriesName} ${money(item.value[1])}`)].join("<br>") },
      xAxis: { type: "time", axisLabel: { color: colors.text, hideOverlap: true }, axisTick: { show: false },
        axisLine: { lineStyle: { color: colors.grid } }, splitLine: { show: false } },
      yAxis: { type: "value", scale: true, position: "right", splitLine: { lineStyle: { color: colors.grid } },
        axisLabel: { color: colors.text, fontFamily: colors.mono, formatter: (value) => money(value) } },
      series,
    }, { notMerge: fresh, lazyUpdate: true });
  }

  dispose() {
    this.observer.disconnect();
    if (this.chart) {
      this.chart.dispose();
      this.chart = null;
    }
  }
}

const STRIP_INPUTS = 12;
const STRIP_SPARK = [72, 18];
const STEP_MANY = 10;
const BREAK_REACH = 0.01;
const REPLAY_STATES = { running: ["ok", "Playing"], paused: ["idle", "Paused"], finished: ["accent", "Finished"],
  restoring: ["warn", "Restoring"], error: ["bad", "Error"] };

function sparkline(values, width, height) {
  const box = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  box.setAttribute("class", "sparkline");
  box.setAttribute("viewBox", `0 0 ${width} ${height}`);
  box.setAttribute("width", width);
  box.setAttribute("height", height);
  const line = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
  box.append(line);
  box.draw = (list) => {
    const low = Math.min(...list);
    const span = Math.max(...list) - low || 1;
    line.setAttribute("points", list.map((value, index) => `${(index / Math.max(1, list.length - 1) * width)
      .toFixed(1)},${(height - 1 - (value - low) / span * (height - 2)).toFixed(1)}`).join(" "));
    box.classList.toggle("down", list.length > 1 && list[list.length - 1] < list[0]);
  };
  box.draw(values);
  return box;
}

// NOTE: The robots of a chart, in a strip under its toolbar. A chart of a terminal shows the robots that
// trade its symbol there. A chart of test data shows its bench: the terminal emulator that replays this
// symbol alone, with the controls of the replay and the choice of the moment it starts from.
class RobotStrip {
  constructor(view) {
    this.view = view;
    this.element = element("div", "robot-strip");
    this.element.hidden = true;
    this.shape = "";
    this.parts = null;
    this.picking = "";
  }

  get terminal() {
    const params = this.view.params;
    return !params ? null : params.kind === "live" ? desk.terminal(params.provider) || null : desk.bench(params);
  }

  get symbol() {
    const item = this.terminal;
    return this.view.params.kind === "live" ? this.view.params.symbol : item && item.symbols.length ?
      item.symbols[0] : "";
  }

  get workers() {
    const item = this.terminal;
    const symbol = this.symbol;
    return item ? desk.model.instances.filter((worker) => worker.terminal === item.id && worker.symbol === symbol) :
      [];
  }

  // NOTE: The dialog stays on the chart: the new robot shows up in the strip.
  attach() {
    const view = this.view;
    const frame = view.candles ? String(view.timeframe).toUpperCase() : "M1";
    const open = (item, symbol) => openAttachDialog({ terminal: item.id, symbol, timeframe: frame, stay: true });
    if (view.params.kind === "live") {
      open(desk.terminal(view.params.provider), view.params.symbol);
      return;
    }
    desk.openBench(view.params).then((item) => {
      this.update();
      open(item, item.symbols[0]);
    }).catch((error) => log(`${view.params.symbol}: ${error.message}`, "error"));
  }

  // NOTE: Two things are picked by a click on the chart: the start of the replay (one click ends the
  // mode) and the breakpoints (the mode stays, so many are set in a row; a click on one takes it away).
  setPicking(mode) {
    this.picking = mode;
    this.view.study.pick(mode ? (time) => {
      const item = this.terminal;
      if (mode === "start") {
        this.setPicking("");
      }
      if (item && mode === "start") {
        desk.setReplayStart(item.id, time);
      } else if (item) {
        desk.toggleBreak(item.id, time, this.reach());
      }
    } : null);
    this.update();
  }

  // NOTE: How near a click must be to a breakpoint to mean it: a share of the time on the screen.
  reach() {
    const study = this.view.study;
    const frame = study.frame();
    const source = study.source;
    return frame && source ? Math.max(1, (source.time[frame[1]] - source.time[frame[0]]) * BREAK_REACH) : 1;
  }

  inputsText(worker) {
    const program = desk.robot(worker.robot);
    const choices = (typeof INPUT_CHOICES !== "undefined" && INPUT_CHOICES[worker.robot]) || {};
    return (program ? program.inputs : []).slice(0, STRIP_INPUTS).map(([key, label, fallback]) => {
      const value = worker.inputs[key] === undefined ? fallback : worker.inputs[key];
      return `${label}: ${choices[key] && choices[key][value] !== undefined ? choices[key][value] : value}`;
    }).join("\n");
  }

  replayMenu(item) {
    const keys = (id) => keybindings.label(id);
    return [
      { label: "Start From the Beginning of the Data", shortcut: keys("debug.fromBeginning"),
        disabled: !item.settings.start, action: () => desk.setReplayStart(item.id, 0) },
      { label: "Restart Replay", shortcut: keys("debug.restart"), action: () => desk.restartTerminal(item.id) },
      { label: `Remove All Breakpoints${item.breaks.length ? ` (${item.breaks.length})` : ""}`,
        shortcut: keys("debug.removeBreakpoints"), disabled: item.breaks.length === 0,
        action: () => desk.setBreaks(item.id, []) },
      "-",
      { label: "Attach Robot…", shortcut: keys("debug.attachRobot"), action: () => this.attach() },
      { label: "Edit Terminal…", shortcut: keys("debug.editTerminal"), action: () => openTerminalDialog(item.id) },
      "-",
      { label: "Remove Terminal…", shortcut: keys("debug.removeTerminal"),
        action: () => confirmRemoveTerminal(item.id) },
    ];
  }

  // NOTE: The keys of the replay (F5, F10, F11) do what the buttons do, and not more: nothing while the
  // terminal restores its state or has failed, no step after the end of the data.
  togglePlay() {
    const item = this.terminal;
    if (!item || item.state === "restoring" || item.state === "error") {
      return;
    } else if (item.state === "finished") {
      desk.restartTerminal(item.id);
    } else {
      desk.setTerminalStatus(item.id, item.status === "connected" ? "disconnected" : "connected");
    }
  }

  step(count) {
    const item = this.terminal;
    if (item && item.state !== "restoring" && item.state !== "error" && item.state !== "finished") {
      desk.stepTerminal(item.id, count);
    }
  }

  build(item, workers) {
    const parts = { robots: [] };
    const nodes = [];
    const funds = element("div", "strip-group strip-account");
    parts.balance = element("span", "strip-number");
    parts.equity = element("span", "strip-number");
    parts.spark = sparkline([0, 0], STRIP_SPARK[0], STRIP_SPARK[1]);
    parts.spark.setAttribute("aria-hidden", "true");
    funds.title = `Account of ${item.name}`;
    funds.append(element("span", "strip-caption", "Balance"), parts.balance, element("span", "strip-caption",
      "Equity"), parts.equity, parts.spark);
    let placed = false;
    if (item.remote && this.view.params.kind === "test") {
      const replay = element("div", "strip-group strip-replay");
      // NOTE: The buttons of the replay are made once and change in place (see update): a strip built anew
      // between the press and the release of a button loses the click.
      const play = actionButton("Start", "debug-start", () => this.togglePlay(), "text-button strip-play");
      play.classList.remove("button");
      const speed = selectOf(desk.SPEEDS.map(([value, label]) => [String(value), label]),
        String(item.settings.speed));
      speed.classList.add("strip-speed");
      speed.title = "Speed of the replay";
      speed.addEventListener("change", () => desk.setTerminalSpeed(item.id, Number(speed.value)));
      const toggle = (mode, glyph, name, id, hint) => {
        const button = keybindings.tip(iconButton(glyph, name, () => this.setPicking(this.picking === mode ? "" :
          mode)), name, id, hint);
        button.classList.add("strip-pick", `strip-pick-${mode}`);
        return button;
      };
      const pick = toggle("start", "milestone", "Start From Here", "debug.startFromHere", "Press, then click a " +
        "moment on the chart: the replay will start from it. The account starts anew. The Start mark on the " +
        "chart can be dragged.");
      const stop = toggle("break", "circle-large", "Breakpoints", "debug.breakpoints", "Press, then click moments " +
        "on the chart: the replay stops at each of them, so you can look around and go on. A breakpoint on the " +
        "chart can be dragged, its hint has a button that takes it away. Press again to finish.");
      const step = keybindings.tip(iconButton("debug-step-over", "Step", (event) => this.step(event.shiftKey ?
        STEP_MANY : 1)), "Step", "debug.step", `Plays one tick of the test data and pauses: watch what the robot ` +
        `does tick by tick. With Shift it plays ${STEP_MANY} ticks.`);
      step.classList.add("strip-step");
      Object.assign(parts, { play, speed, step, picks: { start: pick, break: stop }, face: "" });
      const more = iconButton("ellipsis", "Replay and terminal", () => menus.dropdown(more,
        () => this.replayMenu(item)));
      parts.state = pill("", "");
      parts.place = element("span", "strip-note");
      replay.append(play, step, speed, pick, stop, more, parts.state, parts.place);
      // NOTE: The account stands in the line of the replay: the money is watched while the replay is driven.
      const row = element("div", "strip-row");
      row.append(replay, element("span", "toolbar-spacer"), funds);
      nodes.push(row);
      placed = true;
    }
    for (const worker of workers) {
      const running = worker.status === "running";
      const chip = element("div", "strip-group robot-chip");
      const name = element("button", "link-button robot-chip-name");
      name.type = "button";
      name.title = "Open the page of the robot";
      name.append(icon("robot"), element("span", "", desk.instanceTitle(worker)));
      name.addEventListener("click", () => openRobot(worker.id));
      const state = pill("", "");
      const record = { id: worker.id, state, profit: element("span", "strip-number"),
        trades: element("span", "strip-note") };
      const toggle = iconButton(running ? "debug-stop" : "debug-start", running ? "Stop the robot" :
        "Start the robot", () => desk.setRobotStatus(worker.id, running ? "stopped" : "running"));
      toggle.classList.add(running ? "stop" : "start");
      const more = iconButton("ellipsis", "Robot", () => menus.dropdown(more, () => robotMenu(worker)));
      // NOTE: The inputs are not written in the strip: they are in the hint of the button and in its dialog.
      const inputs = this.inputsText(worker);
      const tune = iconButton("settings", `Inputs of the robot…${inputs ? `\n${inputs}` : ""}`,
        () => openInputsDialog(worker.id));
      const remove = iconButton("trash", "Remove the robot…", () => confirmRemoveRobot(worker.id));
      chip.append(toggle, tune, remove, more, name, state, element("span", "strip-caption", "Profit"), record.profit,
        record.trades);
      parts.robots.push(record);
      nodes.push(chip);
    }
    if (workers.length === 0) {
      const empty = element("div", "strip-group");
      const add = actionButton("Attach Robot…", "robot", () => this.attach(), "text-button");
      add.classList.remove("button");
      empty.append(element("span", "strip-note", "No robot trades this symbol yet."), add);
      nodes.push(empty);
    }
    if (!placed) {
      nodes.push(element("span", "toolbar-spacer"), funds);
    }
    this.element.replaceChildren(...nodes);
    this.parts = parts;
  }

  update() {
    const item = this.terminal;
    const workers = this.workers;
    const test = !!item && this.view.params.kind === "test";
    this.element.hidden = !item || (!test && workers.length === 0);
    if (this.element.hidden) {
      this.shape = "";
      return;
    }
    const shape = [item.id, test && !!item.remote,
      ...workers.map((worker) => [worker.id, worker.status, worker.error].join("/"))].join("|");
    if (shape !== this.shape) {
      this.shape = shape;
      this.build(item, workers);
    }
    const parts = this.parts;
    const funds = desk.account(item.id);
    parts.balance.textContent = money(funds.balance);
    parts.equity.textContent = `${money(funds.equity)} ${funds.currency || ""}`.trim();
    parts.equity.className = `strip-number ${signClass(funds.equity - funds.balance)}`;
    const history = (item.history || []).map((point) => point.equity);
    const curve = history.length > 1 ? history : workers.length ? workers[0].equity : [];
    parts.spark.style.visibility = curve.length > 1 ? "" : "hidden";
    if (curve.length > 1) {
      parts.spark.draw(curve);
    }
    workers.forEach((worker, index) => {
      const record = parts.robots[index];
      // NOTE: A robot that runs and has not traded yet tells what it waits for (see robot.Status).
      const waits = worker.status === "running" && worker.wait ? worker.wait : "";
      const [kind, label] = waits ? ["warn", `Waits for ${waits}`] : ROBOT_STATUS[worker.status] ||
        ROBOT_STATUS.stopped;
      record.state.className = kind ? `pill ${kind}` : "pill";
      record.state.textContent = label;
      record.state.title = worker.error || (waits ? `The robot runs and has not traded yet: it waits for ${waits}.` :
        "");
      record.profit.textContent = money(worker.profit, true);
      record.profit.className = `strip-number ${signClass(worker.profit)}`;
      record.trades.textContent = `${worker.trades} ${worker.trades === 1 ? "trade" : "trades"}`;
    });
    if (parts.play) {
      const finished = item.state === "finished";
      const playing = item.status === "connected" && !finished;
      const stuck = item.state === "restoring" || item.state === "error";
      const face = finished ? "Restart" : playing ? "Pause" : "Start";
      if (parts.face !== face) {
        parts.face = face;
        parts.play.replaceChildren(icon(finished ? "debug-restart" : playing ? "debug-pause" : "debug-start"),
          element("span", "", face));
      }
      parts.play.title = keybindings.title(finished ? "The test data is over: play it again from the chosen start" :
        playing ? "Pause the replay: the account and the robots keep their state" : item.stop ?
          "Play on from the breakpoint to the next one" :
          "Feed the ticks of the test data to the robots from the chosen moment", "debug.startPause");
      parts.play.disabled = stuck;
      parts.step.disabled = stuck || finished;
      if (document.activeElement !== parts.speed) {
        parts.speed.value = String(item.settings.speed);
      }
      for (const [mode, button] of Object.entries(parts.picks)) {
        button.classList.toggle("active", this.picking === mode);
        button.setAttribute("aria-pressed", String(this.picking === mode));
        button.disabled = item.state === "restoring";
      }
    }
    if (parts.state) {
      const [kind, label] = item.halt ? ["bad", "No money"] : item.stop ? ["warn", "Breakpoint"] :
        REPLAY_STATES[item.state] || ["", item.state];
      parts.state.className = kind ? `pill ${kind}` : "pill";
      parts.state.textContent = item.state === "restoring" && item.resume > 0 ?
        `${label} ${Math.floor(item.ticks / item.resume * 100)}%` : label;
      parts.state.title = item.error || (item.halt ? `The replay is paused: ${item.halt}. Start plays on.` :
        item.stop ? `The replay stopped at the breakpoint of ${stamp(item.stop)}. Start plays on, Step plays one tick.` :
          "");
      const start = item.settings.start > 0 ? stamp(item.settings.start) : "the beginning of the data";
      parts.place.textContent = this.picking === "start" ? "Click on the chart to set the start of the replay" :
        this.picking ? `Click on the chart to add or remove breakpoints (${item.breaks.length} set)` :
        item.ticks > 0 ? `at ${stamp(item.clock)} · ${item.ticks.toLocaleString("en-US")} ticks` : `starts from ${start}`;
      parts.place.title = `The replay starts from ${start}`;
    }
  }

  dispose() {
    if (this.picking && this.view.study) {
      this.view.study.pick(null);
    }
  }
}

class HomeView {
  constructor() {
    this.name = "home";
    this.element = element("div", "view page home");
    this.box = element("div", "page-box");
    this.element.append(this.box);
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () =>
      panelLayoutItems(dock.getPanel(this.id))));
  }

  init(parameters) {
    this.id = parameters.api.id;
    views.set(this.id, this);
    this.stop = ["trade", "robots", "runs", "terminals"].map((name) => desk.on(name, () => this.render()));
    this.stop.push(desk.on("quotes", () => this.update()));
    this.render();
  }

  render() {
    const { header, actions } = pageHeader("home", "Trading desk", desk.demo ?
      "Robots, terminals and test runs in one place. Terminal emulators trade on test data or on generated " +
      "ticks, the rest is a demo." :
      "Robots and terminals in one place. The demo mode is off: only terminal emulators on test data, " +
      "MetaTrader 5 terminals and their robots are shown.");
    actions.append(actionButton("New Order", "arrow-swap", () => runCommand("trade.newOrder"), "primary"),
      actionButton("Attach Robot", "robot", () => runCommand("robots.attach")),
      ...demoOnly(actionButton("New Test Run", "beaker", () => runCommand("tester.newRun"))),
      actionButton("Import Test Data", "desktop-download", () => runCommand("file.importDisk")));
    const state = desk.summary();
    this.tiles = {
      equity: tile("Equity, USD", "", `balance ${money(state.balance)}`),
      profit: tile("Floating profit", "", `${state.positions} open positions`),
      day: tile("Today", "", "closed and floating"),
      robots: tile("Robots running", `${state.running} / ${state.robots}`,
        desk.model.instances.some((worker) => worker.status === "error") ? "one robot needs attention" :
          state.robots === 0 ? "no robots attached" : "all robots are fine"),
      terminals: tile("Terminals online", `${state.connected} / ${state.terminals}`,
        `${state.orders} pending orders`),
    };
    const tiles = element("div", "tiles");
    tiles.append(...Object.values(this.tiles));
    const robots = section("Robots", ["Show all", () => showSide("robots")]);
    const robotTable = tableOf([[""], ["Robot"], ["Symbol"], ["Terminal"], ["Trades", "num"], ["Win rate", "num"],
      ["Profit", "num"], [""]], "flat");
    for (const worker of desk.model.instances) {
      const [kind, title] = ROBOT_STATUS[worker.status];
      const active = worker.status === "running";
      const mark = element("td", "cell-mark");
      mark.append(statusDot(kind, title));
      const name = cell(desk.robot(worker.robot).name, "cell-link strong");
      name.addEventListener("click", () => openRobot(worker.id));
      const row = element("tr");
      row.append(mark, name, cell(`${worker.symbol} · ${worker.timeframe}`, "symbol"),
        cell(terminalName(worker.terminal)), cell(String(worker.trades), "num"),
        cell(worker.trades ? `${Math.round(worker.wins / worker.trades * 100)}%` : DASH, "num"),
        cell(money(worker.profit, true), `num ${signClass(worker.profit)}`),
        actionCell(active ? "debug-stop" : "play", active ? "Stop" : "Start", () =>
          desk.setRobotStatus(worker.id, active ? "stopped" : "running")));
      robotTable.body.append(row);
    }
    robots.body.append(state.robots === 0 ? emptyState("No robots are attached.") : robotTable.table);
    const terminals = section("Terminals", ["Manage", () => showSide("terminals")]);
    for (const item of desk.model.terminals) {
      const [kind, title] = TERMINAL_STATUS[item.status];
      const connected = item.status === "connected";
      const account = desk.account(item.id);
      terminals.body.append(listRow({ mark: statusDot(kind, title), title: item.name,
        pills: [terminalPill(item)],
        value: connected ? `${money(account.equity)} ${item.currency}` : "",
        sub: `${item.server} · ${item.account}`, note: terminalNote(item),
        open: () => openTerminalDialog(item.id) }));
    }
    if (state.terminals === 0) {
      terminals.body.append(emptyState("No terminals. A terminal emulator trades on test data, Import from " +
        "System finds MetaTrader 5 terminals of this computer."));
    }
    const runs = section("Recent test runs", ["Show all", () => showSide("tester")]);
    for (const run of desk.model.runs.slice(0, 4)) {
      const done = run.status === "done";
      runs.body.append(listRow({ mark: icon(run.status === "failed" ? "error" : "beaker",
        run.status === "failed" ? "down" : ""), title: runTitle(run),
      value: done ? money(run.result.profit, true) : "", valueClass: done ? signClass(run.result.profit) : "",
      sub: `${desk.providerName(run.provider)} · ${run.symbol} · ${run.timeframe}`,
      note: run.status === "running" ? `${Math.round(run.progress * 100)}%` : RUN_STATUS[run.status][1],
      open: () => openRun(run.id) }));
    }
    const keys = section("Keyboard", ["All shortcuts", () => openSettings("keyboard")]);
    const table = element("table", "keys");
    for (const id of ["view.palette", "trade.newOrder", "robots.attach", ...demoOnly("tester.newRun"),
      "file.importDisk", "view.sidebar", "view.panel"]) {
      const item = command(id);
      const row = element("tr");
      row.append(element("td", "", item.label.replace("…", "")), keybindings.keyLabel(id, "", "td"));
      table.append(row);
    }
    keys.body.append(table);
    const columns = element("div", "page-columns");
    const side = element("div", "page-stack");
    side.append(terminals, ...demoOnly(runs), keys);
    columns.append(robots, side);
    this.box.replaceChildren(header, tiles, columns);
    this.update();
  }

  update() {
    if (!this.tiles) {
      return;
    }
    const state = desk.summary();
    this.tiles.equity.value.textContent = money(state.equity);
    this.tiles.profit.value.textContent = money(state.profit, true);
    this.tiles.profit.value.className = `tile-value ${signClass(state.profit)}`;
    this.tiles.day.value.textContent = money(state.day, true);
    this.tiles.day.value.className = `tile-value ${signClass(state.day)}`;
  }

  dispose() {
    this.stop.forEach((stop) => stop());
    views.delete(this.id);
  }
}

class RobotView {
  constructor() {
    this.name = "robot";
    this.element = element("div", "view page robot-page");
    this.box = element("div", "page-box");
    this.element.append(this.box);
    this.equity = null;
    this.account = null;
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () =>
      panelLayoutItems(dock.getPanel(this.id))));
  }

  init(parameters) {
    this.id = parameters.api.id;
    this.params = parameters.params;
    views.set(this.id, this);
    this.stop = [desk.on("robots", () => this.render()), desk.on("trade", () => this.render()),
      desk.on("quotes", () => this.update())];
    this.render();
  }

  render() {
    const worker = desk.instance(this.params.instance);
    if (this.equity) {
      this.equity.dispose();
      this.equity = null;
    }
    if (this.account) {
      this.account.dispose();
      this.account = null;
    }
    if (!worker) {
      this.box.replaceChildren(emptyState("This robot was removed.", [["Show Robots", () => showSide("robots")]]));
      return;
    }
    const program = desk.robot(worker.robot);
    const owner = desk.terminal(worker.terminal);
    const [kind, title] = ROBOT_STATUS[worker.status];
    const active = worker.status === "running";
    const { header, line, actions } = pageHeader("robot", `${program.name} · ${worker.symbol}`,
      `${worker.timeframe} · ${owner ? owner.name : "no terminal"} · magic ${worker.magic} · v${program.version}`);
    line.append(pill(title, kind === "idle" ? "" : kind));
    actions.append(
      active ? actionButton("Stop", "debug-stop", () => desk.setRobotStatus(worker.id, "stopped"), "danger") :
        actionButton("Start", "play", () => desk.setRobotStatus(worker.id, "running"), "primary"),
      actionButton("Chart", "graph-line", () => openSymbol("chart", { kind: "live", provider: worker.terminal,
        symbol: worker.symbol })),
      actionButton("Inputs", "settings", () => openInputsDialog(worker.id)),
      ...demoOnly(actionButton("Run in Tester", "beaker", () => openRunDialog({ robot: worker.robot,
        inputs: worker.inputs }))),
      actionButton("Remove", "trash", () => confirmRemoveRobot(worker.id), "ghost"));
    const parts = [header];
    if (worker.error) {
      const alert = element("div", "alert bad");
      alert.append(icon("error"), element("span", "", worker.error));
      parts.push(alert);
    }
    const positions = desk.model.positions.filter((position) => position.robot === worker.id);
    this.floating = tile("Floating profit", "", `${positions.length} open positions`);
    const tiles = element("div", "tiles");
    tiles.append(tile("Closed profit", money(worker.profit, true), owner ? owner.currency : "",
      signClass(worker.profit)), this.floating,
    tile("Trades", String(worker.trades), worker.trades ?
      `${Math.round(worker.wins / worker.trades * 100)}% profitable` : "no trades yet"),
    tile("Max drawdown", `${worker.drawdown.toFixed(1)}%`, "of the balance"),
    tile("Uptime", active ? duration(desk.now(worker.terminal) - worker.started) : DASH,
      active ? `since ${stamp(worker.started)}` : title.toLowerCase()));
    const curve = section("Closed profit");
    const host = element("div", "equity-chart");
    curve.body.append(host);
    // NOTE: An emulator samples its account while the test data plays: the page shows how the balance
    // and the equity of the test account change during the run.
    const history = owner && owner.remote ? section("Balance and equity", ["Chart to the Side", () =>
      openSymbol("chart", { kind: "live", provider: worker.terminal, symbol: worker.symbol },
        { fresh: true, side: "right" })]) : null;
    const accountHost = element("div", "equity-chart");
    if (history) {
      history.body.append(accountHost);
    }
    const inputs = section("Inputs", desk.demo ? ["Run in Tester", () => openRunDialog({ robot: worker.robot,
      inputs: worker.inputs })] : null);
    const facts = element("dl", "facts");
    for (const [key, label] of program.inputs) {
      facts.append(element("dt", "", label), element("dd", "number", String(worker.inputs[key])));
    }
    inputs.body.append(element("p", "hint", program.description), facts);
    const log = section("Log");
    const lines = element("div", "output-list page-log");
    for (const entry of worker.log) {
      const row = element("div", `output-line ${entry.level}`);
      row.append(element("span", "output-time", stamp(entry.time)), element("span", "", entry.text));
      lines.append(row);
    }
    log.body.append(lines);
    const columns = element("div", "page-columns even");
    columns.append(inputs, log);
    parts.push(tiles, ...(history ? [history] : []), curve, columns);
    if (positions.length !== 0) {
      const open = section("Open positions", ["Show all", () => showBottom("positions")]);
      const { table, body } = tableOf([["Ticket", "num"], ["Type"], ["Volume", "num"], ["Open price", "num"],
        ["Time (UTC)"], [""]], "flat");
      for (const position of positions) {
        const row = element("tr");
        row.append(cell(String(position.ticket || position.id), "num muted"), sideCell(position.side),
          cell(position.volume.toFixed(2), "num"),
          cell(priceText(desk.spec(position.symbol, position.terminal), position.price), "num"),
          cell(stamp(position.time)),
          actionCell("close", "Close Position", () => desk.closePosition(position.id)));
        body.append(row);
      }
      open.body.append(table);
      parts.push(open);
    }
    this.box.replaceChildren(...parts);
    lines.scrollTop = lines.scrollHeight;
    this.equity = new EquityChart(host);
    this.equity.draw(worker.equity, "Profit");
    if (history) {
      this.account = new AccountChart(accountHost);
      this.account.draw(owner.history || []);
    }
    this.update();
  }

  update() {
    const worker = desk.instance(this.params.instance);
    if (!worker || !this.floating) {
      return;
    }
    const owner = desk.terminal(worker.terminal);
    if (this.account && owner && owner.history !== this.account.points) {
      this.account.draw(owner.history || []);
    }
    const profit = desk.model.positions.filter((position) => position.robot === worker.id)
      .reduce((sum, position) => sum + desk.positionProfit(position), 0);
    this.floating.value.textContent = money(profit, true);
    this.floating.value.className = `tile-value ${signClass(profit)}`;
  }

  recolor() {
    if (this.equity) {
      this.equity.draw();
    }
    if (this.account) {
      this.account.draw();
    }
  }

  dispose() {
    this.stop.forEach((stop) => stop());
    if (this.equity) {
      this.equity.dispose();
    }
    if (this.account) {
      this.account.dispose();
    }
    views.delete(this.id);
  }
}

class RunView {
  constructor() {
    this.name = "run";
    this.element = element("div", "view page run-page");
    this.box = element("div", "page-box");
    this.element.append(this.box);
    this.equity = null;
    this.status = "";
    this.element.addEventListener("contextmenu", (event) => menus.context(event, () =>
      panelLayoutItems(dock.getPanel(this.id))));
  }

  init(parameters) {
    this.id = parameters.api.id;
    this.params = parameters.params;
    views.set(this.id, this);
    this.stop = [desk.on("runs", () => this.refresh())];
    this.render();
  }

  run() {
    return desk.model.runs.find((item) => item.id === this.params.run);
  }

  refresh() {
    const run = this.run();
    if (run && run.status === this.status && run.status === "running" && this.progress) {
      this.progress.value = run.progress;
      this.percent.textContent = `${Math.round(run.progress * 100)}% · ${Math.round(run.seconds)} s`;
      return;
    }
    this.render();
  }

  render() {
    const run = this.run();
    if (this.equity) {
      this.equity.dispose();
      this.equity = null;
    }
    this.progress = null;
    if (!run) {
      this.box.replaceChildren(emptyState("This test run was removed.", [["Show Tester", () => showSide("tester")]]));
      return;
    }
    this.status = run.status;
    const program = desk.robot(run.robot);
    const [kind, title] = RUN_STATUS[run.status];
    const { header, line, actions } = pageHeader("beaker", `Run #${run.id} · ${program.name}`,
      `${desk.providerName(run.provider)} · ${run.symbol} · ${run.timeframe} · ${runPeriod(run)} · ` +
      `${run.model} · deposit ${money(run.deposit)}`);
    line.append(pill(title, kind));
    if (run.status === "running") {
      actions.append(actionButton("Stop", "debug-stop", () => desk.stopRun(run.id), "danger"));
    }
    actions.append(actionButton("Run Again", "debug-restart", () => openRunDialog(run),
      run.status === "running" ? "" : "primary"),
    actionButton("Attach to Terminal", "robot", () => openAttachDialog({ robot: run.robot, inputs: run.inputs })),
    actionButton("Remove", "trash", () => desk.removeRun(run.id), "ghost"));
    const parts = [header];
    if (run.status === "running" || run.status === "queued") {
      const box = element("div", "alert");
      this.progress = element("progress", "run-progress");
      this.progress.max = 1;
      this.progress.value = run.progress;
      this.percent = element("span", "number", `${Math.round(run.progress * 100)}% · ${Math.round(run.seconds)} s`);
      box.append(icon("sync"), element("span", "", run.status === "queued" ? "Waiting for the running test" :
        "The test is running"), this.progress, this.percent);
      parts.push(box);
    } else if (run.status === "failed") {
      const alert = element("div", "alert bad");
      alert.append(icon("error"), element("span", "", run.error));
      parts.push(alert);
    }
    if (run.status === "done" || run.status === "stopped") {
      const result = run.result;
      const tiles = element("div", "tiles");
      tiles.append(tile("Net profit", money(result.profit, true), `${(result.profit / run.deposit * 100).toFixed(1)}%` +
        " of the deposit", signClass(result.profit)),
      tile("Profit factor", result.factor.toFixed(2), "gross profit / gross loss"),
      tile("Trades", String(result.trades), `${result.winRate.toFixed(1)}% profitable`),
      tile("Max drawdown", `${result.drawdown.toFixed(1)}%`, "of the equity"),
      tile("Sharpe ratio", result.sharpe.toFixed(2), `payoff ${money(result.payoff, true)} per trade`));
      const curve = section("Equity");
      const host = element("div", "equity-chart");
      curve.body.append(host);
      const trades = section("Trades", [`${run.seconds} s of testing`, () => {}]);
      const { table, body } = tableOf([["#", "num"], ["Time (UTC)"], ["Type"], ["Volume", "num"],
        ["Open price", "num"], ["Close price", "num"], ["Profit", "num"], [""]], "flat");
      const info = desk.spec(run.symbol.split(".")[0].toUpperCase());
      for (const trade of desk.runTrades(run)) {
        const row = element("tr");
        row.append(cell(String(trade.id), "num muted"), cell(stamp(trade.time)), sideCell(trade.side),
          cell(trade.volume.toFixed(2), "num"), cell(priceText(info, trade.open), "num"),
          cell(priceText(info, trade.close), "num"),
          cell(money(trade.profit, true), `num ${signClass(trade.profit)}`), cell(""));
        body.append(row);
      }
      trades.body.append(table);
      parts.push(tiles, curve, trades);
      this.box.replaceChildren(...parts);
      this.equity = new EquityChart(host);
      this.equity.draw(result.equity, "Equity");
      return;
    }
    const inputs = section("Inputs");
    const facts = element("dl", "facts");
    for (const [key, label] of program.inputs) {
      facts.append(element("dt", "", label), element("dd", "number", String(run.inputs[key] ?? "")));
    }
    inputs.body.append(facts);
    parts.push(inputs);
    this.box.replaceChildren(...parts);
  }

  recolor() {
    if (this.equity) {
      this.equity.draw();
    }
  }

  dispose() {
    this.stop.forEach((stop) => stop());
    if (this.equity) {
      this.equity.dispose();
    }
    views.delete(this.id);
  }
}
