"use strict";

// NOTE: Dialogs of the trading desk: manual order, robot on a symbol, test run, terminal,
// provider of the catalog. They change only the demo model of desk.js.

const TIMEFRAME_LABELS = ["M1", "M5", "M15", "M30", "H1", "H4", "D1"];
const RUN_MODELS = ["Real ticks", "Every tick", "1 minute OHLC", "Open prices only"];
const TERMINAL_LINKS = {
  direct: ["DLL inside the terminal", "The expert loads metabox.dll; fastest, the terminal runs on this computer."],
  remote: ["UDP to another computer", "The expert sends datagrams to metabox; host and port of the listener."],
  api: ["Broker or exchange API", "REST and WebSocket with an API key. Not implemented yet, demo only."],
};

function field(label, control, hint) {
  const box = element("label", "field");
  box.append(element("span", "field-label", label), control);
  if (hint) {
    box.append(element("span", "hint", hint));
  }
  return box;
}

function selectOf(options, value) {
  const select = element("select", "select");
  for (const option of options) {
    const [key, label] = Array.isArray(option) ? option : [option, option];
    select.append(new Option(label, key));
  }
  if (value !== undefined && [...select.options].some((option) => option.value === String(value))) {
    select.value = value;
  }
  return select;
}

function inputOf(type, value, attributes) {
  const input = element("input", "input");
  input.type = type;
  input.value = value === undefined ? "" : value;
  input.spellcheck = false;
  input.autocomplete = "off";
  Object.assign(input, attributes || {});
  return input;
}

function formDialog(options) {
  const dialog = element("dialog", options.className || "");
  const form = element("form");
  form.method = "dialog";
  const body = element("div", "dialog-body");
  const error = element("p", "error");
  const menu = element("menu");
  const cancel = element("button", "", options.cancel || "Cancel");
  cancel.value = "cancel";
  cancel.formNoValidate = true;
  menu.append(cancel);
  let submit = null;
  if (options.submit) {
    submit = element("button", "primary", options.submit);
    submit.value = "ok";
    menu.append(submit);
  }
  form.append(element("h2", "", options.title), body, error, menu);
  dialog.append(form);
  const closing = [];
  dialog.addEventListener("close", () => {
    closing.forEach((callback) => callback());
    dialog.remove();
  });
  const context = { dialog, form, body, error, menu, submit, cancel, onClose: (callback) => closing.push(callback),
    close: () => dialog.close("ok"),
    fail: (reason) => {
      error.textContent = reason instanceof Error ? reason.message : String(reason);
    } };
  form.addEventListener("submit", (event) => {
    if (event.submitter && event.submitter.value === "cancel") {
      return;
    }
    event.preventDefault();
    if (!options.onSubmit) {
      return;
    }
    try {
      options.onSubmit(context);
      dialog.close("ok");
    } catch (reason) {
      context.fail(reason);
    }
  });
  document.body.append(dialog);
  options.build(context);
  dialog.showModal();
  return context;
}

function confirmDialog(title, text, label, action) {
  formDialog({ title, submit: label, build: (context) => {
    context.body.append(element("p", "dialog-text", text));
    context.submit.classList.remove("primary");
    context.submit.classList.add("button", "danger");
  }, onSubmit: action });
}

function confirmRemoveRobot(id) {
  const worker = desk.instance(id);
  if (worker) {
    confirmDialog("Remove robot", `Remove “${desk.instanceTitle(worker)}” from ${terminalName(worker.terminal)}? ` +
      "Its open positions stay on the account.", "Remove", () => desk.removeRobot(id));
  }
}

function confirmRemoveTerminal(id) {
  const item = desk.terminal(id);
  if (item) {
    confirmDialog("Remove terminal", `Remove “${item.name}” with its robots from metabox? ` +
      "Nothing changes in the terminal itself.", "Remove", () => desk.removeTerminal(id));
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
  formDialog({ title: "New order", className: "order-dialog", cancel: "Close", build: (context) => {
    const owner = selectOf(terminalOptions(terminals), start.terminal);
    const symbol = selectOf([]);
    const type = selectOf([["market", "Market"], ["limit", "Limit"], ["stop", "Stop"]]);
    const volume = inputOf("text", "0.10", { inputMode: "decimal" });
    const price = inputOf("text", "", { inputMode: "decimal" });
    const stop = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
    const take = inputOf("text", "", { inputMode: "decimal", placeholder: "none" });
    const comment = inputOf("text", "", { placeholder: "optional", maxLength: 31 });
    const name = element("strong", "order-symbol");
    const description = element("span", "muted");
    const spread = element("span", "number muted");
    const head = element("div", "order-head");
    head.append(name, description, element("span", "toolbar-spacer"), spread);
    const sell = element("button", "order-side sell");
    const buy = element("button", "order-side buy");
    const sides = element("div", "order-sides");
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
    const paint = () => {
      const quote = desk.quote(owner.value, symbol.value);
      if (!quote) {
        return;
      }
      const pending = type.value !== "market";
      name.textContent = quote.symbol;
      description.textContent = `${quote.info.description} · ${quote.info.category}`;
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
    owner.addEventListener("change", () => {
      fillSymbols();
      paint();
    });
    for (const control of [symbol, type, price]) {
      control.addEventListener("input", paint);
    }
    const top = element("div", "form-grid");
    top.append(field("Terminal", owner), field("Symbol", symbol));
    const middle = element("div", "form-grid");
    middle.append(field("Order type", type), field("Volume, lots", volume));
    const bottom = element("div", "form-grid three");
    bottom.append(field("Price", price), field("Stop loss", stop), field("Take profit", take));
    context.body.append(top, head, sides, middle, bottom, field("Comment", comment),
      element("p", "hint", "Demo: the order changes only the demo account of this window."));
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
  const about = element("p", "hint");
  const holder = element("div", "inputs-holder");
  const state = { program, grid: null };
  const fill = () => {
    const item = desk.robot(program.value);
    about.textContent = `${item.description} Version ${item.version}.`;
    state.grid = inputsGrid(item, item.id === selected ? values : null);
    holder.replaceChildren(state.grid);
  };
  program.addEventListener("change", fill);
  fill();
  return { program, about, holder, read: () => state.grid.read() };
}

function openAttachDialog(preset) {
  const terminals = connectedTerminals();
  if (terminals.length === 0) {
    log("Connect a terminal first: a robot is attached to a symbol of a connected terminal.", "error");
    showSide("terminals");
    return;
  }
  const start = preset || {};
  formDialog({ title: "Attach robot", className: "wide", submit: "Attach", build: (context) => {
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
    const target = element("div", "form-grid three");
    target.append(field("Terminal", owner), field("Symbol", symbol), field("Timeframe", timeframe));
    context.body.append(field("Robot", picker.program), picker.about, target,
      element("h3", "dialog-subtitle", "Inputs"), picker.holder, check);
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
  formDialog({ title: "New test run", className: "wide", submit: "Start Test", build: (context) => {
    const picker = robotPicker(context, start.robot, start.inputs);
    const provider = selectOf(providers.map((item) => item.name), start.provider);
    const symbol = selectOf([]);
    const timeframe = selectOf(TIMEFRAME_LABELS, start.timeframe || "M15");
    const from = inputOf("text", day(start.from || Date.UTC(2025, 0, 1)), { placeholder: "YYYY-MM-DD" });
    const to = inputOf("text", day(start.to || Date.UTC(2026, 0, 1)), { placeholder: "YYYY-MM-DD" });
    const deposit = inputOf("text", String(start.deposit || 10000), { inputMode: "decimal" });
    const model = selectOf(RUN_MODELS, start.model);
    const fillSymbols = () => {
      const item = providers.find((entry) => entry.name === provider.value);
      symbol.replaceChildren(...(item ? item.symbols : []).map((value) => new Option(value)));
      if (start.symbol && item && item.symbols.includes(start.symbol)) {
        symbol.value = start.symbol;
      }
    };
    provider.addEventListener("change", fillSymbols);
    fillSymbols();
    const data = element("div", "form-grid three");
    data.append(field("Test data provider", provider), field("Symbol", symbol), field("Timeframe", timeframe));
    const period = element("div", "form-grid three");
    period.append(field("From (UTC)", from), field("To (UTC)", to), field("Deposit, USD", deposit));
    context.body.append(field("Robot", picker.program), picker.about, data, period,
      field("Price model", model, "Real ticks play the stored ticks; the other models build ticks from candles."),
      element("h3", "dialog-subtitle", "Inputs"), picker.holder);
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
  formDialog({ title: existing ? "Edit terminal" : "Add terminal", className: "wide",
    submit: existing ? "Save" : "Add Terminal", build: (context) => {
      const name = inputOf("text", record.name, { required: true, placeholder: "MT5 Main", maxLength: 40 });
      const provider = selectOf(desk.model.catalog.filter((item) => item.kind !== "vendor")
        .map((item) => [item.id, `${item.name} · ${desk.PROVIDER_KINDS[item.kind] || item.kind}`]), record.provider);
      const link = selectOf(Object.entries(TERMINAL_LINKS).map(([key, [label]]) => [key, label]), record.link);
      const linkHint = element("p", "hint");
      const address = inputOf("text", record.address);
      const server = inputOf("text", record.server, { placeholder: "Broker-Server" });
      const account = inputOf("text", record.account, { placeholder: "login or account id" });
      const key = inputOf("password", "", { placeholder: "stored on the server, never shown" });
      const keyField = field("API key", key);
      const mode = element("div", "segmented");
      let chosen = record.mode;
      for (const [value, label] of [["demo", "Demo account"], ["real", "Real account"]]) {
        const button = element("button", "segment", label);
        button.type = "button";
        button.addEventListener("click", () => {
          chosen = value;
          paint();
        });
        button.dataset.mode = value;
        mode.append(button);
      }
      const about = element("div", "provider-info");
      const result = element("span", "hint");
      const test = element("button", "", "Test Connection");
      test.type = "button";
      test.className = "menu-left";
      test.addEventListener("click", () => {
        result.textContent = "Demo: the connection is not checked yet.";
      });
      const paint = () => {
        const item = desk.provider(provider.value);
        const bridge = item && item.live === "bridge";
        for (const option of link.options) {
          option.disabled = bridge ? option.value === "api" : option.value !== "api";
        }
        if (link.selectedOptions[0].disabled) {
          link.value = bridge ? "direct" : "api";
        }
        linkHint.textContent = TERMINAL_LINKS[link.value][1];
        address.placeholder = link.value === "direct" ? "metabox.dll" : link.value === "remote" ?
          "0.0.0.0:9200" : "api.example.com";
        keyField.hidden = link.value !== "api";
        for (const button of mode.children) {
          button.classList.toggle("active", button.dataset.mode === chosen);
        }
        about.replaceChildren(...providerFacts(item));
      };
      provider.addEventListener("change", paint);
      link.addEventListener("change", paint);
      const top = element("div", "form-grid");
      top.append(field("Name", name), field("Provider", provider));
      const wire = element("div", "form-grid");
      wire.append(field("Connection", link), field("Address", address));
      const login = element("div", "form-grid");
      login.append(field("Server", server), field("Account", account));
      const modeField = element("div", "field");
      modeField.append(element("span", "field-label", "Account kind"), mode);
      context.body.append(top, about, wire, linkHint, login, keyField, modeField, result);
      context.menu.prepend(test);
      if (existing) {
        const remove = element("button", "", "Remove…");
        remove.type = "button";
        remove.addEventListener("click", () => {
          context.dialog.close("cancel");
          confirmRemoveTerminal(existing.id);
        });
        test.after(remove);
      }
      paint();
      context.read = () => ({ id: existing ? existing.id : "", name: name.value.trim(), provider: provider.value,
        link: link.value, address: address.value.trim() || address.placeholder, server: server.value.trim() ||
          "not set", account: account.value.trim() || "not set", mode: chosen });
    }, onSubmit: (context) => {
      const data = context.read();
      if (data.name === "") {
        throw new Error("Enter a name for the terminal.");
      }
      desk.saveTerminal(data);
      showSide("terminals");
    } });
}

function providerFacts(item) {
  if (!item) {
    return [];
  }
  const site = document.createElement("a");
  site.href = item.website;
  site.target = "_blank";
  site.rel = "noopener";
  site.textContent = item.website.replace(/^https?:\/\//, "");
  return [element("strong", "", item.name), pill(desk.PROVIDER_KINDS[item.kind] || item.kind),
    ...item.markets.map((market) => pill(market, "accent")), site,
    element("span", "provider-about", item.description)];
}

function openProviderEditor(id) {
  const existing = id ? desk.provider(id) : null;
  const record = existing || { id: "", name: "", website: "https://", kind: "broker", markets: [], description: "" };
  formDialog({ title: existing ? "Edit provider" : "Add provider", className: "wide",
    submit: existing ? "Save" : "Add Provider", build: (context) => {
      const name = inputOf("text", record.name, { required: true, placeholder: "My Broker" });
      const key = inputOf("text", record.id, { required: true, placeholder: "mybroker", disabled: !!existing,
        pattern: "[a-z0-9][a-z0-9._\\-]{0,63}" });
      const website = inputOf("url", record.website, { placeholder: "https://example.com" });
      const kind = selectOf(Object.entries(desk.PROVIDER_KINDS), record.kind);
      const markets = inputOf("text", record.markets.join(", "), { placeholder: "Forex, CFD, Futures" });
      const description = element("textarea", "input");
      description.rows = 3;
      description.value = record.description;
      name.addEventListener("input", () => {
        if (!existing && !key.dataset.edited) {
          key.value = name.value.toLowerCase().replace(/[^a-z0-9]+/g, "");
        }
      });
      key.addEventListener("input", () => {
        key.dataset.edited = "true";
      });
      const top = element("div", "form-grid");
      top.append(field("Name", name), field("Folder name", key,
        "Lowercase letters, digits, dot, dash. Test data of the provider is stored under this name."));
      const middle = element("div", "form-grid");
      middle.append(field("Kind", kind), field("Website", website));
      context.body.append(top, middle, field("Markets", markets, "What it trades or sells data for, comma separated."),
        field("Description", description),
        element("p", "hint", "Demo: custom providers are kept in this browser until the server stores them."));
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
