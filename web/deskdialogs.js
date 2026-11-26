"use strict";

// NOTE: Dialogs of the trading desk: manual order, robot on a symbol, test run, terminal,
// provider of the catalog. They change only the demo model of desk.js.

const TIMEFRAME_LABELS = ["M1", "M5", "M15", "M30", "H1", "H4", "D1"];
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
  { key: "remote", icon: "radio-tower", title: "UDP over the network", placeholder: "0.0.0.0:9200",
    text: "The expert sends datagrams to metabox." },
  { key: "api", icon: "cloud", title: "Broker or exchange API", placeholder: "api.example.com",
    text: "REST and WebSocket with an API key." },
];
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
      labelIcon: "trash", question: `Remove “${item.name}” with its robots from metabox?`,
      text: "Nothing changes in the terminal itself: positions, orders and the account stay as they are.",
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
      const volume = inputOf("text", "0.10", { inputMode: "decimal" });
      const price = inputOf("text", "", { inputMode: "decimal" });
      const stop = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
      const take = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
      const comment = inputOf("text", "", { placeholder: "manual", maxLength: 31 });
      const sell = element("button", "order-side sell");
      const buy = element("button", "order-side buy");
      const sides = element("div", "order-sides");
      const paint = () => {
        const quote = desk.quote(owner.value, symbol.value);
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
            desk.placeOrder(order);
            context.close();
            showBottom(order.type === "market" ? "positions" : "orders");
          } catch (reason) {
            context.fail(reason);
          }
        });
        sides.append(button);
      }
      const fillSymbols = () => {
        const item = desk.terminal(owner.value);
        symbol.replaceChildren(...item.symbols.map((value) => new Option(value)));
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
      context.side.append(menuNote("beaker", "Demo: only the demo account of this window changes."));
      context.onClose(desk.on("quotes", paint));
      fillSymbols();
      paint();
      volume.autofocus = true;
    } });
}

function inputsGrid(program, values) {
  const grid = element("div", "form-grid inputs-grid");
  const controls = {};
  for (const [key, label, fallback] of program.inputs) {
    const value = values && values[key] !== undefined ? values[key] : fallback;
    controls[key] = inputOf("text", value, { inputMode: typeof fallback === "number" ? "decimal" : "text" });
    grid.append(field(label, controls[key]));
  }
  grid.read = () => Object.fromEntries(program.inputs.map(([key, , fallback]) => {
    const text = controls[key].value.trim();
    return [key, typeof fallback === "number" && text !== "" && !Number.isNaN(Number(text)) ? Number(text) : text];
  }));
  return grid;
}

function robotPicker(context, selected, values) {
  const program = selectOf(desk.robots.map((item) => [item.id, `${item.name} · ${item.style}`]), selected);
  const holder = element("div", "inputs-holder");
  const inputs = group("symbol-parameter", "Inputs", holder);
  const state = { program, grid: null };
  const fill = () => {
    const item = desk.robot(program.value);
    context.lead.set({ title: item.name, text: item.description });
    context.style.textContent = item.style;
    context.version.textContent = `v${item.version}`;
    state.grid = inputsGrid(item, item.id === selected ? values : null);
    holder.replaceChildren(state.grid);
    inputs.setNote(`${item.inputs.length} parameters`);
  };
  program.addEventListener("change", fill);
  fill();
  return { program, inputs, read: () => state.grid.read() };
}

function robotAside(context) {
  context.style = pill("", "accent");
  context.version = pill("");
  const box = element("span", "pill-row");
  box.append(context.style, context.version);
  return box;
}

function openAttachDialog(preset) {
  const terminals = connectedTerminals();
  if (terminals.length === 0) {
    log("Connect a terminal first: a robot is attached to a symbol of a connected terminal.", "error");
    showSide("terminals");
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
      const timeframe = selectOf(TIMEFRAME_LABELS, "M15");
      const run = element("input");
      run.type = "checkbox";
      run.checked = true;
      const check = element("label", "check");
      check.append(run, element("span", "", "Start the robot right away"));
      const fillSymbols = () => {
        const item = desk.terminal(owner.value);
        symbol.replaceChildren(...item.symbols.map((value) => new Option(value)));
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
      const worker = desk.attachRobot(context.read());
      showSide("robots");
      openRobot(worker.id);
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
  const start = preset || {};
  const providers = (state.providers || []).filter((item) => item.symbols.length !== 0);
  const aside = {};
  formDialog({ title: "New Test Run", icon: "beaker", className: "wide", submit: "Start Test",
    submitIcon: "play", lead: { icon: "beaker", aside: robotAside(aside) }, build: (context) => {
      Object.assign(context, aside);
      const picker = robotPicker(context, start.robot, start.inputs);
      const provider = selectOf(providers.map((item) => item.name), start.provider);
      const symbol = selectOf([]);
      const timeframe = selectOf(TIMEFRAME_LABELS, start.timeframe || "M15");
      const from = inputOf("text", day(start.from || Date.UTC(2025, 0, 1)), { placeholder: "YYYY-MM-DD" });
      const to = inputOf("text", day(start.to || Date.UTC(2026, 0, 1)), { placeholder: "YYYY-MM-DD" });
      const deposit = inputOf("text", String(start.deposit || 10000), { inputMode: "decimal" });
      const model = optionCards(RUN_MODELS, RUN_MODELS.some((item) => item.key === start.model) ? start.model :
        RUN_MODELS[0].key);
      model.classList.add("two");
      const fillSymbols = () => {
        const item = providers.find((entry) => entry.name === provider.value);
        symbol.replaceChildren(...(item ? item.symbols : []).map((value) => new Option(value)));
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

function openTerminalDialog(id, preset) {
  const existing = id ? desk.terminal(id) : null;
  const record = existing || { name: "", provider: (preset && preset.provider) || "metatrader5", link: "direct",
    address: "", server: "", account: "", mode: "demo" };
  formDialog({ title: existing ? "Edit Terminal" : "Add Terminal", icon: "plug", className: "wide",
    submit: existing ? "Save" : "Add Terminal", submitIcon: existing ? "save" : "add",
    lead: { icon: "plug" }, build: (context) => {
      const name = inputOf("text", record.name, { required: true, placeholder: "MT5 Main", maxLength: 40 });
      const provider = selectOf(desk.model.catalog.filter((item) => item.kind !== "vendor")
        .map((item) => [item.id, `${item.name} · ${desk.PROVIDER_KINDS[item.kind] || item.kind}`]), record.provider);
      const address = inputOf("text", record.address);
      const server = inputOf("text", record.server, { placeholder: "Broker-Server" });
      const account = inputOf("text", record.account, { placeholder: "login or account id" });
      const key = inputOf("password", "", { placeholder: "stored on the server, never shown" });
      const keyField = field("API key", inputWithIcon("key", key));
      const paint = () => {
        const item = desk.provider(provider.value);
        const bridge = item && item.live === "bridge";
        for (const option of TERMINAL_LINKS) {
          link.enable(option.key, bridge ? option.key !== "api" : option.key === "api");
        }
        if (bridge ? link.value === "api" : link.value !== "api") {
          link.select(bridge ? "direct" : "api");
        }
        address.placeholder = TERMINAL_LINKS.find((option) => option.key === link.value).placeholder;
        keyField.hidden = link.value !== "api";
        context.lead.set({ icon: PROVIDER_ICONS[item ? item.kind : "custom"] || "plug",
          title: item ? item.name : "Terminal", text: providerLine(item) });
      };
      const link = optionCards(TERMINAL_LINKS, record.link, paint);
      const mode = optionCards(ACCOUNT_MODES, record.mode);
      const result = menuNote("info", "Demo: the connection is not checked yet.");
      result.hidden = true;
      const test = buttonIcon(element("button", "", "Test Connection"), "debug-disconnect");
      test.type = "button";
      test.addEventListener("click", () => {
        result.hidden = false;
      });
      provider.addEventListener("change", paint);
      context.body.append(
        group("server", "Terminal", fieldRow(field("Name", name), field("Provider", provider))),
        group("link", "Connection", link, fieldRow(field("Address", address), keyField)),
        group("account", "Account", fieldRow(field("Server", server), field("Account", account)), mode));
      context.side.append(test);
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
        link: link.value, address: address.value.trim() || address.placeholder, server: server.value.trim() ||
          "not set", account: account.value.trim() || "not set", mode: mode.value });
    }, onSubmit: (context) => {
      const data = context.read();
      if (data.name === "") {
        throw new Error("Enter a name for the terminal.");
      }
      desk.saveTerminal(data);
      showSide("terminals");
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

function openProviderEditor(id) {
  const existing = id ? desk.provider(id) : null;
  const record = existing || { id: "", name: "", website: "https://", kind: "broker", markets: [], description: "" };
  formDialog({ title: existing ? "Edit Provider" : "Add Provider", icon: "organization", className: "wide",
    submit: existing ? "Save" : "Add Provider", submitIcon: existing ? "save" : "add",
    lead: { icon: "organization", title: existing ? existing.name : "A new provider of the catalog",
      text: "A provider is a broker, an exchange, a trading platform or a data vendor. Test data and terminals " +
        "refer to it by its folder name." }, build: (context) => {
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
      const paint = () => {
        context.lead.set({ icon: PROVIDER_ICONS[kind.value] || "organization" });
      };
      name.addEventListener("input", () => {
        if (!existing && !key.dataset.edited) {
          key.value = name.value.toLowerCase().replace(/[^a-z0-9]+/g, "");
        }
      });
      key.addEventListener("input", () => {
        key.dataset.edited = "true";
      });
      kind.addEventListener("change", paint);
      context.body.append(
        group("tag", "Identity", fieldRow(field("Name", name), field("Folder name", inputWithIcon("folder", key),
          "Lowercase letters, digits, dot, dash. Test data is stored under this name."))),
        group("globe", "Business", fieldRow(field("Kind", kind), field("Website", inputWithIcon("globe", website))),
          field("Markets", markets, "What it trades or sells data for, comma separated.")),
        group("note", "Description", "optional", description));
      context.side.append(menuNote("beaker", "Demo: kept in this browser until the server stores it."));
      paint();
      context.read = () => ({ id: key.value.trim(), name: name.value.trim(), website: website.value.trim(),
        kind: kind.value, description: description.value.trim(),
        markets: markets.value.split(",").map((text) => text.trim()).filter(Boolean) });
    }, onSubmit: (context) => {
      const data = context.read();
      if (!/^[a-z0-9][a-z0-9._-]{0,63}$/.test(data.id)) {
        throw new Error("Folder name: lowercase letters, digits, dot, dash and underscore.");
      } else if (!existing && desk.provider(data.id)) {
        throw new Error(`Provider “${data.id}” already exists.`);
      }
      desk.saveProvider(data);
    } });
}
