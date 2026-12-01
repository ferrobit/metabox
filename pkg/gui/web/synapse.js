"use strict";

// NOTE: The scheme editor of synapse, the engine of function blocks (FBD) in pkg/synapse. The side view
// Blocks shows the catalog of the server (GET /api/synapse/blocks) as a palette and the saved schemes; a
// scheme is a page drawn with AntV X6 (vendor/x6.min.js) and arranged with dagre (vendor/dagre.min.js).
// The server keeps every scheme in ~/.config/metabox/synapse/schemes/<name>.json, a change is saved at once.
// The standard schemes come with the program (GET /api/synapse/standard): they open read-only and are copied
// to the user's schemes to be changed. Every scheme is also a robot of the trading desk.

const SYNAPSE_GROUPS = {
  market: { title: "Market", icon: "graph-line", tone: "var(--bid)" },
  generic: { title: "Generic", icon: "symbol-misc", tone: "var(--csv-4)" },
  series: { title: "Series", icon: "symbol-array", tone: "var(--csv-0)" },
  average: { title: "Average", icon: "graph-scatter", tone: "var(--csv-3)" },
  transform: { title: "Transform", icon: "pulse", tone: "var(--csv-1)" },
  logic: { title: "Logic", icon: "symbol-operator", tone: "var(--csv-5)" },
  trade: { title: "Trade", icon: "arrow-swap", tone: "var(--up)" },
  chart: { title: "Chart", icon: "graph", tone: "var(--csv-2)" },
};
const SYNAPSE_TONES = ["var(--csv-0)", "var(--csv-2)", "var(--csv-3)", "var(--csv-5)", "var(--csv-1)", "var(--csv-4)",
  "var(--up)", "var(--ask)", "var(--link)", "var(--warning-color)"];
const SCHEME_ICON = "type-hierarchy-sub";
const STANDARD_ICON = "library";
const SCHEME_WIDTH = 188;
const SCHEME_HEAD = 38;
const SCHEME_ROW = 22;
const SCHEME_LINE = 14;
const SCHEME_LETTERS = 30;
const SCHEME_GAP = 8;
const SCHEME_SAVE_DELAY = 400;
const SCHEME_ZOOM = { min: 0.25, max: 2, step: 1.25 };
const SCHEME_FIT = { padding: 48, maxScale: 1, minScale: SCHEME_ZOOM.min };
const SCHEME_THUMB = 24;
const SCHEME_BARS_HIDE = 1000;
const SCHEME_MAP_HIDE = 300;
const SCHEME_MAP_KEY = "metabox.scheme.minimap";
const SCHEME_LOCKED = { nodeMovable: false, magnetConnectable: false, edgeMovable: false, edgeLabelMovable: false,
  arrowheadMovable: false, vertexMovable: false, vertexAddable: false, vertexDeletable: false };
const SCHEME_NAME = /^(?![. ])[A-Za-z0-9 ._-]{0,63}[A-Za-z0-9._-]$/;
const SCHEME_PERIOD = /^(\d+(\.\d+)?(ns|us|µs|ms|s|m|h))+$/;
const SCHEME_INTEGER = /^(int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|uintptr)$/;

const synapse = {
  catalog: [],
  schemes: [],
  standard: [],
  tones: null,
  error: "",
  loaded: false,
  loading: null,
  listeners: new Set(),

  on(listener) {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  },

  emit() {
    this.tones = null;
    for (const listener of this.listeners) {
      listener();
    }
  },

  load() {
    if (!this.loading) {
      this.loading = Promise.all([api("GET", "/api/synapse/blocks"), api("GET", "/api/synapse/schemes"),
        api("GET", "/api/synapse/standard")]).then(([catalog, schemes, standard]) => {
          this.catalog = catalog;
          this.schemes = schemes;
          this.standard = standard;
          this.error = "";
        }, (error) => {
          this.error = error.message;
        }).then(() => {
          this.loaded = true;
          this.loading = null;
          this.emit();
        });
    }
    return this.loading;
  },

  // NOTE: A scheme is a robot of the trading desk too: the desk takes the new list of robots.
  async reloadSchemes() {
    this.schemes = await api("GET", "/api/synapse/schemes");
    this.emit();
    desk.reloadPrograms();
  },

  setCatalog(catalog) {
    this.catalog = catalog;
    this.emit();
  },

  block(base) {
    return this.catalog.find((block) => synapseBase(block) === base) || null;
  },

  variant(block, type) {
    return block.variants.find((variant) => variant.type === type) || null;
  },
};

function synapseBase(block) {
  return `${block.group}.${block.name}`;
}

function synapseShort(type) {
  return type.replace(/^\*/, "").replace(/\b[a-z][a-z0-9]*\./g, "");
}

function synapseGroup(group) {
  return SYNAPSE_GROUPS[group] || { title: group.charAt(0).toUpperCase() + group.slice(1), icon: "symbol-misc",
    tone: "var(--muted)" };
}

// NOTE: Every type of a port gets its own color in the order the catalog names the types, outputs first:
// an output and the input that takes it have the same color.
function synapseTone(type) {
  const short = synapseShort(type);
  if (/\bT\b/.test(short)) {
    return "var(--muted)";
  }
  if (!synapse.tones) {
    synapse.tones = new Map();
    for (const block of synapse.catalog) {
      for (const variant of block.variants) {
        for (const item of [...variant.out, ...variant.in]) {
          const name = synapseShort(item.type);
          if (!synapse.tones.has(name)) {
            synapse.tones.set(name, SYNAPSE_TONES[synapse.tones.size % SYNAPSE_TONES.length]);
          }
        }
      }
    }
  }
  return synapse.tones.get(short) || "var(--text)";
}

function synapseGeneric(block) {
  return block.variants.length > 1;
}

// NOTE: An open generic block shows its ports with the parameter of its type as T: the parameter is the
// part of the variant type in brackets (quote.Point of generic.Accum[quote.Point]).
function synapseOpenType(variant, type) {
  const match = /\[(.+)\]$/.exec(variant.type);
  return match ? type.split(match[1]).join("T") : type;
}

function synapseTitle(block, type) {
  return type ? synapseShort(type) : synapseGeneric(block) ? `${block.name}[T]` : block.name;
}

function synapsePorts(variant, open) {
  const ports = (fields) => fields.map((field) => synapseShort(open ? synapseOpenType(variant, field.type) :
    field.type)).join(", ");
  const input = ports(variant.in);
  const output = ports(variant.out);
  return input && output ? `${input} → ${output}` : input ? `${input} →` : output ? `→ ${output}` : "";
}

function synapseDefaults(variant) {
  const result = {};
  for (const field of variant.conf) {
    result[field.name] = field.default;
  }
  return result;
}

// NOTE: The configuration is written under the ports of a block, a few values a line; a value left at zero
// and an empty text are not shown (zero by default means "not set").
function synapseSummary(variant, conf) {
  const result = [];
  for (const field of variant.conf) {
    const value = conf[field.name] !== undefined ? conf[field.name] : field.default;
    if (value === "" || value === 0 && field.default === 0) {
      continue;
    }
    const part = `${field.name} ${value}`;
    if (result.length && result[result.length - 1].length + part.length + 3 <= SCHEME_LETTERS) {
      result[result.length - 1] += ` · ${part}`;
    } else {
      result.push(part);
    }
  }
  return result;
}

function schemeId(name) {
  return `scheme:${name}`;
}

function openScheme(name) {
  return openPage(schemeId(name), "scheme", name, { name });
}

function openStandardScheme(name) {
  return openPage(`standard:${name}`, "scheme", `${name} · Standard`, { name, standard: true });
}

// NOTE: A read-only scheme takes no blocks: the palette adds to the last scheme that can be changed.
function activeScheme() {
  const panel = dock && dock.activePanel;
  const view = panel ? views.get(panel.id) : null;
  const last = SchemeView.last;
  return view instanceof SchemeView && !view.readOnly ? view : last && last.alive && !last.readOnly ? last : null;
}

function checkSchemeName(name) {
  if (!SCHEME_NAME.test(name)) {
    throw new Error("Name: letters, digits, spaces, dots, dashes and underscores, up to 64.");
  }
  return name;
}

function openNewSchemeDialog(block) {
  formDialog({
    title: "New Scheme", icon: SCHEME_ICON, submit: "Create", submitIcon: "add",
    lead: { icon: SCHEME_ICON, title: "A scheme of function blocks",
      text: "Blocks are dragged in from the Blocks view and linked output to input." },
    build: (context) => {
      const name = inputOf("text", nextSchemeName());
      context.body.append(field("Name", name, "Letters, digits, spaces, dots, dashes and underscores."));
      context.read = () => checkSchemeName(name.value.trim());
      requestAnimationFrame(() => name.select());
    },
    onSubmit: async (context) => {
      const name = context.read();
      if (synapse.schemes.some((scheme) => scheme.name === name)) {
        throw new Error(`Name: the scheme "${name}" exists already.`);
      }
      await api("PUT", `/api/synapse/schemes/${encodeURIComponent(name)}`, JSON.stringify({ blocks: [], links: [] }));
      await synapse.reloadSchemes();
      const panel = openScheme(name);
      if (block) {
        requestAnimationFrame(() => {
          const view = views.get(panel.id);
          if (view) {
            view.whenReady(() => view.addBlock(block));
          }
        });
      }
    },
  });
}

function nextSchemeName() {
  for (let index = 1; ; index++) {
    const name = `Scheme ${index}`;
    if (!synapse.schemes.some((scheme) => scheme.name === name)) {
      return name;
    }
  }
}

function copySchemeName(name) {
  for (let index = 1; ; index++) {
    const result = index === 1 ? `${name} copy` : `${name} copy ${index}`;
    if (!synapse.schemes.some((scheme) => scheme.name === result)) {
      return result;
    }
  }
}

function openCopySchemeDialog(name) {
  formDialog({
    title: "Copy Scheme", icon: "copy", submit: "Copy", submitIcon: "copy",
    lead: { icon: STANDARD_ICON, title: `Standard scheme "${name}"`,
      text: "The copy is your own scheme: its blocks are moved, linked and configured, and it runs as a robot." },
    build: (context) => {
      const input = inputOf("text", copySchemeName(name));
      context.body.append(field("Name", input, "Letters, digits, spaces, dots, dashes and underscores."));
      context.read = () => checkSchemeName(input.value.trim());
      requestAnimationFrame(() => input.select());
    },
    onSubmit: async (context) => {
      const target = context.read();
      if (synapse.schemes.some((scheme) => scheme.name === target)) {
        throw new Error(`Name: the scheme "${target}" exists already.`);
      }
      const scheme = await api("GET", `/api/synapse/standard/${encodeURIComponent(name)}`);
      await api("PUT", `/api/synapse/schemes/${encodeURIComponent(target)}`, JSON.stringify(scheme));
      await synapse.reloadSchemes();
      openScheme(target);
    },
  });
}

function openRenameSchemeDialog(old) {
  formDialog({
    title: "Rename Scheme", icon: "edit", submit: "Rename",
    build: (context) => {
      const name = inputOf("text", old);
      context.body.append(field("Name", name, "Letters, digits, spaces, dots, dashes and underscores."));
      context.read = () => checkSchemeName(name.value.trim());
      requestAnimationFrame(() => name.select());
    },
    onSubmit: async (context) => {
      const name = context.read();
      if (name === old) {
        return;
      } else if (synapse.schemes.some((scheme) => scheme.name === name)) {
        throw new Error(`Name: the scheme "${name}" exists already.`);
      }
      const page = dock.getPanel(schemeId(old));
      const view = page ? views.get(page.id) : null;
      const scheme = view ? view.serialize() : await api("GET", `/api/synapse/schemes/${encodeURIComponent(old)}`);
      if (view) {
        view.cancelSave();
      }
      await api("PUT", `/api/synapse/schemes/${encodeURIComponent(name)}`, JSON.stringify(scheme));
      await api("DELETE", `/api/synapse/schemes/${encodeURIComponent(old)}`);
      await synapse.reloadSchemes();
      if (page) {
        page.api.close();
        openScheme(name);
      }
    },
  });
}

function openDeleteSchemeDialog(name) {
  confirmDialog({
    title: "Delete Scheme", icon: "trash", tone: "warning", question: `Delete the scheme "${name}"?`,
    text: "Its file is removed from the disk. A deleted scheme cannot be restored.", label: "Delete",
    labelIcon: "trash", danger: true,
    action: async () => {
      const page = dock.getPanel(schemeId(name));
      if (page) {
        views.get(page.id).cancelSave();
        page.api.close();
      }
      await api("DELETE", `/api/synapse/schemes/${encodeURIComponent(name)}`);
      await synapse.reloadSchemes();
    },
  });
}

function standardMenu(name) {
  return [
    { label: "Open", action: () => openStandardScheme(name) },
    "-",
    { label: "Copy to My Schemes…", action: () => openCopySchemeDialog(name) },
  ];
}

function schemeMenu(name) {
  return [
    { label: "Open", action: () => openScheme(name) },
    "-",
    { label: "Rename…", action: () => openRenameSchemeDialog(name) },
    { label: "Delete…", action: () => openDeleteSchemeDialog(name) },
  ];
}

// NOTE: A value of the configuration is checked here like the server checks it: integers, numbers in their
// limits, periods of Go ("1m30s"), one of the choices.
function confValue(item, text) {
  const value = text.trim();
  if (item.choices) {
    if (!item.choices.includes(value)) {
      throw new Error(`${item.name}: one of ${item.choices.join(", ")}.`);
    }
    return value;
  } else if (typeof item.factory === "string") {
    if (item.type === "quote.Period" && !SCHEME_PERIOD.test(value)) {
      throw new Error(`${item.name}: a period like 30s, 10m or 1h30m.`);
    }
    return value;
  } else if (item.kind === "bool") {
    return value === "true";
  }
  const number = Number(value);
  if (value === "" || !Number.isFinite(number) || (SCHEME_INTEGER.test(item.kind) && !Number.isInteger(number))) {
    throw new Error(`${item.name}: ${SCHEME_INTEGER.test(item.kind) ? "a whole number" : "a number"}.`);
  } else if (item.min !== undefined && number < item.min) {
    throw new Error(`${item.name}: at least ${item.min}.`);
  } else if (item.max !== undefined && number > item.max) {
    throw new Error(`${item.name}: at most ${item.max}.`);
  }
  return number;
}

function confHint(item) {
  const limits = item.min !== undefined && item.max !== undefined ? `${item.min} to ${item.max}` :
    item.min !== undefined ? `at least ${item.min}` : item.max !== undefined ? `at most ${item.max}` : "";
  return [synapseShort(item.type), limits, `factory ${item.factory}`].filter(Boolean).join(" · ");
}

function openConfDialog(view, node) {
  const record = node.getData();
  const block = synapse.block(record.block);
  if (!block) {
    return;
  }
  const variant = synapse.variant(block, record.type) || block.variants[0];
  const family = synapseGroup(block.group);
  const editable = variant.conf.length !== 0 && !view.readOnly;
  formDialog({
    title: editable ? "Configure Block" : "Block", icon: "settings", className: "wide scheme-conf-dialog",
    submit: editable ? "Apply" : "", cancel: editable ? "Cancel" : "Close",
    lead: { icon: family.icon, title: `${record.id} · ${synapseTitle(block, record.type)}`,
      text: synapsePorts(variant, !record.type) || family.title },
    build: (context) => {
      const controls = new Map();
      const fill = (values) => {
        for (const item of variant.conf) {
          const value = values[item.name] !== undefined ? values[item.name] : item.default;
          const control = item.choices ? selectOf(item.choices, value) : item.kind === "bool" ?
            selectOf(["false", "true"], String(value)) : inputOf("text", String(value),
              { inputMode: typeof item.factory === "number" ? "decimal" : "text" });
          control.disabled = !editable;
          controls.set(item.name, control);
        }
      };
      fill(record.conf || {});
      const fields = variant.conf.map((item) => field(item.name, controls.get(item.name), confHint(item)));
      if (fields.length === 0) {
        context.body.append(alertBox("info", "This block has no configuration."));
      } else {
        context.body.append(group("settings", "Configuration", fieldRow(...fields.slice(0, 2)),
          ...fields.slice(2).reduce((rows, item, index) => {
            if (index % 2 === 0) {
              rows.push([item]);
            } else {
              rows[rows.length - 1].push(item);
            }
            return rows;
          }, []).map((row) => fieldRow(...row))));
      }
      context.read = () => {
        const result = {};
        for (const item of variant.conf) {
          result[item.name] = confValue(item, controls.get(item.name).value);
        }
        return result;
      };
      const replace = (values) => {
        for (const item of variant.conf) {
          controls.get(item.name).value = String(values[item.name]);
        }
      };
      const factory = actionButton("Factory Values", "discard", () => {
        const values = {};
        for (const item of variant.conf) {
          values[item.name] = item.factory;
        }
        replace(values);
        remember.disabled = false;
        remember.lastChild.textContent = "Save as Defaults";
      }, "compact ghost");
      const remember = actionButton("Save as Defaults", "pin", async () => {
        try {
          const values = context.read();
          const catalog = await api("PUT", `/api/synapse/blocks/${encodeURIComponent(record.block)}/defaults`,
            JSON.stringify(values));
          synapse.setCatalog(catalog);
          remember.disabled = true;
          remember.lastChild.textContent = "Saved as Defaults";
        } catch (reason) {
          context.fail(reason);
        }
      }, "compact ghost");
      context.form.addEventListener("input", () => {
        remember.disabled = false;
        remember.lastChild.textContent = "Save as Defaults";
      });
      factory.title = "Put the values the block was made with into the fields";
      remember.title = `A new ${block.name} block dropped on a scheme takes these values`;
      if (editable) {
        context.side.append(factory, remember);
      } else if (fields.length !== 0) {
        context.body.prepend(alertBox("info", "A standard scheme is read-only: copy it to change the values."));
      }
    },
    onSubmit: (context) => {
      if (editable) {
        view.setConf(node, context.read());
      }
    },
  });
}

class BlocksSide {
  constructor() {
    this.title = "Blocks";
    this.element = element("div", "side-body blocks-side");
    this.filter = element("input", "input compact");
    this.filter.type = "search";
    this.filter.placeholder = "Filter blocks";
    this.filter.spellcheck = false;
    this.filter.addEventListener("input", () => this.render());
    const filterRow = element("div", "side-filter");
    filterRow.append(this.filter);
    this.list = element("div", "side-scroll");
    this.element.append(filterRow, this.list);
    this.actions = [
      iconButton("add", "New Scheme…", () => runCommand("robots.newScheme")),
      iconButton("refresh", "Reload Blocks and Schemes", () => synapse.load()),
    ];
    this.stop = [synapse.on(() => this.render())];
    this.render();
    if (!synapse.loaded) {
      synapse.load();
    }
  }

  render() {
    if (!synapse.loaded) {
      this.list.replaceChildren(emptyState("Loading blocks…"));
      return;
    } else if (synapse.error) {
      this.list.replaceChildren(emptyState(`The blocks were not loaded: ${synapse.error}`,
        [["Try Again", () => synapse.load(), true]]));
      return;
    }
    const filter = this.filter.value.trim().toLowerCase();
    const parts = [];
    const schemes = element("div", "list");
    const shown = synapse.schemes.filter((scheme) => !filter || scheme.name.toLowerCase().includes(filter));
    for (const scheme of shown) {
      schemes.append(listRow({
        mark: icon(SCHEME_ICON, "scheme-mark"), title: scheme.name,
        value: String(scheme.blocks), valueClass: "muted",
        sub: `${scheme.blocks === 1 ? "1 block" : `${scheme.blocks} blocks`} · ${stamp(scheme.modified).slice(0, 16)}`,
        actions: [iconButton("trash", "Delete Scheme…", () => openDeleteSchemeDialog(scheme.name))],
        open: () => openScheme(scheme.name), menu: () => schemeMenu(scheme.name),
      }));
    }
    if (synapse.schemes.length === 0) {
      schemes.append(emptyState("No schemes yet. A scheme links blocks: market data in, transforms, signals out.",
        [["New Scheme…", () => runCommand("robots.newScheme"), true]]));
    }
    if (!filter || shown.length !== 0) {
      parts.push(sideSection("Schemes", synapse.schemes.length, "blocks.schemes", schemes), schemes);
    }
    const standard = element("div", "list");
    const known = synapse.standard.filter((scheme) => !filter || scheme.name.toLowerCase().includes(filter));
    for (const scheme of known) {
      const row = listRow({
        mark: icon(STANDARD_ICON, "scheme-mark"), title: scheme.name, value: String(scheme.blocks),
        valueClass: "muted", sub: `${scheme.blocks} blocks · read-only`,
        actions: [iconButton("copy", "Copy to My Schemes…", () => openCopySchemeDialog(scheme.name))],
        open: () => openStandardScheme(scheme.name), menu: () => standardMenu(scheme.name),
      });
      row.title = scheme.description;
      standard.append(row);
    }
    if (known.length !== 0) {
      parts.push(sideSection("Standard", known.length, "blocks.standard", standard), standard);
    }
    const groups = new Map();
    for (const block of synapse.catalog) {
      const text = `${block.group} ${block.name}`.toLowerCase();
      if (filter && !text.includes(filter)) {
        continue;
      }
      if (!groups.has(block.group)) {
        groups.set(block.group, []);
      }
      groups.get(block.group).push(block);
    }
    for (const [name, blocks] of groups) {
      const group = synapseGroup(name);
      const list = element("div", "list");
      for (const block of blocks) {
        list.append(this.row(block, group));
      }
      parts.push(sideSection(group.title, blocks.length, `blocks.group.${name}`, list), list);
    }
    if (synapse.catalog.length === 0) {
      parts.push(emptyState("The server has no blocks."));
    } else if (filter && groups.size === 0) {
      parts.push(emptyState(`No block matches "${this.filter.value.trim()}".`));
    }
    this.list.replaceChildren(...parts);
  }

  row(block, group) {
    const generic = synapseGeneric(block);
    const mark = icon(group.icon, "block-mark");
    mark.style.color = group.tone;
    const types = block.variants.map((variant) => synapseShort(/\[(.+)\]$/.exec(variant.type) ?
      /\[(.+)\]$/.exec(variant.type)[1] : variant.type));
    const row = listRow({
      mark, title: block.name, pills: generic ? [pill(`${block.variants.length} types`)] : [],
      sub: synapsePorts(block.variants[0], generic) || "No ports",
      note: generic ? types.join(", ") : "",
      open: () => this.add(block),
      menu: () => [{ label: "Add to Scheme", action: () => this.add(block) }],
    });
    row.classList.add("block-row");
    row.dataset.block = synapseBase(block);
    row.title = generic ? `${block.name}: the type comes from the first link (${types.join(", ")}). ` +
      "Drag it onto a scheme." : `${block.name}: drag it onto a scheme.`;
    row.addEventListener("mousedown", (event) => {
      const view = activeScheme();
      if (event.button === 0 && view) {
        view.drag(synapseBase(block), event);
      }
    });
    return row;
  }

  add(block) {
    const view = activeScheme();
    if (view) {
      view.addBlock(synapseBase(block));
    } else {
      openNewSchemeDialog(synapseBase(block));
    }
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

let schemeShapes = false;

function registerSchemeShapes() {
  if (schemeShapes) {
    return;
  }
  schemeShapes = true;
  X6.Graph.registerNode("scheme-block", {
    inherit: "rect",
    markup: [
      { tagName: "rect", selector: "body", className: "scheme-block-body" },
      { tagName: "path", selector: "head", className: "scheme-block-head" },
      { tagName: "line", selector: "rule", className: "scheme-block-rule" },
      { tagName: "text", selector: "title", className: "scheme-block-title" },
      { tagName: "text", selector: "name", className: "scheme-block-name" },
      { tagName: "text", selector: "summary", className: "scheme-block-summary" },
    ],
    attrs: {
      body: { refWidth: "100%", refHeight: "100%", rx: 6, ry: 6 },
      head: { d: `M1,${SCHEME_HEAD} V6 A5,5 0 0 1 6,1 H${SCHEME_WIDTH - 6} ` +
        `A5,5 0 0 1 ${SCHEME_WIDTH - 1},6 V${SCHEME_HEAD} Z` },
      rule: { x1: 0, y1: SCHEME_HEAD, refX2: "100%", y2: SCHEME_HEAD },
      title: { refX: 10, refY: 15, textAnchor: "start", textVerticalAnchor: "middle" },
      name: { refX: 10, refY: 29, textAnchor: "start", textVerticalAnchor: "middle" },
      summary: { refX: 10, textAnchor: "start", textVerticalAnchor: "top", lineHeight: SCHEME_LINE },
    },
    ports: {
      groups: {
        in: { position: "absolute", markup: [{ tagName: "circle", selector: "circle", className: "scheme-port" }],
          attrs: { circle: { r: 5, magnet: "passive" } },
          label: { position: { name: "right", args: { x: 10, y: 0 } } } },
        out: { position: "absolute", markup: [{ tagName: "circle", selector: "circle", className: "scheme-port" }],
          attrs: { circle: { r: 5, magnet: true } },
          label: { position: { name: "left", args: { x: -10, y: 0 } } } },
      },
    },
  }, true);
  X6.Graph.registerEdge("scheme-link", {
    inherit: "edge",
    markup: [
      { tagName: "path", selector: "wrap", groupSelector: "lines", className: "scheme-link-wrap" },
      { tagName: "path", selector: "line", groupSelector: "lines", className: "scheme-link-line" },
    ],
    attrs: {
      wrap: { connection: true, strokeWidth: 12, strokeLinejoin: "round", fill: "none", stroke: "transparent",
        cursor: "pointer" },
      line: { connection: true, strokeWidth: 1.6, strokeLinejoin: "round", fill: "none", pointerEvents: "none",
        targetMarker: { name: "block", width: 7, height: 6 } },
    },
  }, true);
}

class SchemeView {
  constructor() {
    this.name = "scheme";
    this.alive = true;
    this.loading = true;
    this.readOnly = false;
    this.ready = [];
    this.saveTimer = 0;
    this.saving = null;
    this.element = element("div", "view scheme-view");
    const toolbar = element("div", "view-toolbar");
    this.undoButton = iconButton("discard", "Undo (Ctrl+Z)", () => this.history.undo());
    this.redoButton = iconButton("redo", "Redo (Ctrl+Shift+Z)", () => this.history.redo());
    this.deleteButton = iconButton("trash", "Delete Selected (Delete)", () => this.removeSelected());
    this.configButton = iconButton("settings", "Configure Block…", () => this.configureSelected());
    const arrange = element("button", "text-button");
    arrange.type = "button";
    arrange.title = "Arrange the blocks from left to right by their links";
    arrange.append(icon("type-hierarchy"), "Arrange");
    arrange.addEventListener("click", () => this.arrange());
    const blocks = element("button", "text-button");
    blocks.type = "button";
    blocks.title = "Show the palette of blocks";
    blocks.append(icon("circuit-board"), "Blocks");
    blocks.addEventListener("click", () => showSide("blocks"));
    this.status = element("span", "scheme-status");
    this.copyButton = element("button", "text-button");
    this.copyButton.type = "button";
    this.copyButton.title = "Copy the scheme to your schemes to change it";
    this.copyButton.append(icon("copy"), "Copy to My Schemes");
    this.copyButton.hidden = true;
    this.copyButton.addEventListener("click", () => openCopySchemeDialog(this.params.name));
    toolbar.append(blocks, arrange, iconButton("screen-full", "Fit to Window", () => this.fit()), this.copyButton,
      element("span", "toolbar-separator"), this.undoButton, this.redoButton, this.configButton, this.deleteButton,
      element("span", "toolbar-spacer"), this.status);
    this.canvas = element("div", "scheme-canvas");
    this.surface = element("div", "scheme-surface");
    this.minimap = element("div", "scheme-minimap");
    this.mapPinned = storageGet(SCHEME_MAP_KEY) === "pinned";
    this.minimap.classList.toggle("open", this.mapPinned);
    this.bars = { x: this.scrollbar("horizontal"), y: this.scrollbar("vertical") };
    this.barsFrame = 0;
    this.barsTimer = 0;
    this.mapTimer = 0;
    this.fitLater = false;
    this.zoomOut = iconButton("zoom-out", "Zoom Out (Wheel)", () => this.zoomBy(1 / SCHEME_ZOOM.step));
    this.zoomIn = iconButton("zoom-in", "Zoom In (Wheel)", () => this.zoomBy(SCHEME_ZOOM.step));
    this.zoomValue = element("button", "scheme-zoom-value", "100%");
    this.zoomValue.type = "button";
    this.zoomValue.title = "Actual Size (100%)";
    this.zoomValue.addEventListener("click", () => this.graph.zoomTo(1));
    this.zoomReset = element("button", "scheme-zoom-value scheme-zoom-reset", "1:1");
    this.zoomReset.type = "button";
    this.zoomReset.title = "Zoom 100%";
    this.zoomReset.setAttribute("aria-label", "Zoom 100%");
    this.zoomReset.addEventListener("click", () => this.graph.zoomTo(1));
    this.mapButton = iconButton("map", "Minimap: shown on hover, a click keeps it open", () => this.pinMap());
    this.mapButton.setAttribute("aria-pressed", String(this.mapPinned));
    for (const item of [this.mapButton, this.minimap]) {
      item.addEventListener("pointerenter", () => this.showMap(true));
      item.addEventListener("pointerleave", () => this.showMap(false));
    }
    this.controls = element("div", "scheme-controls");
    this.controls.append(this.zoomOut, this.zoomValue, this.zoomIn, this.zoomReset,
      element("span", "scheme-controls-separator"), this.mapButton);
    this.empty = element("div", "scheme-empty");
    this.empty.append(icon("circuit-board", "scheme-empty-icon"),
      element("p", "", "Drag blocks here from the Blocks view, then link an output to an input."));
    const show = element("button", "button", "Show Blocks");
    show.type = "button";
    show.addEventListener("click", () => showSide("blocks"));
    this.empty.append(show);
    this.canvas.append(this.surface, this.empty, this.bars.x.track, this.bars.y.track, this.minimap, this.controls);
    this.canvas.addEventListener("pointermove", () => this.showBars());
    this.element.append(toolbar, this.canvas);
    this.element.addEventListener("pointerdown", () => {
      SchemeView.last = this;
    }, true);
  }

  init(parameters) {
    this.id = parameters.api.id;
    this.params = parameters.params;
    this.readOnly = !!this.params.standard;
    if (this.readOnly) {
      this.element.classList.add("read-only");
      this.copyButton.hidden = false;
      for (const button of [this.undoButton, this.redoButton, this.deleteButton]) {
        button.hidden = true;
      }
      this.configButton.title = "Show the Block…";
    }
    views.set(this.id, this);
    SchemeView.last = this;
    this.subscription = parameters.api.onDidActiveChange ? parameters.api.onDidActiveChange((event) => {
      if (event.isActive) {
        SchemeView.last = this;
      }
    }) : null;
    this.stop = [synapse.on(() => this.refreshBlocks())];
    registerSchemeShapes();
    this.createGraph();
    this.load();
  }

  createGraph() {
    const view = this;
    this.graph = new X6.Graph({
      container: this.surface,
      width: Math.max(1, this.canvas.clientWidth),
      height: Math.max(1, this.canvas.clientHeight),
      grid: { size: 10, visible: true, type: "dot", args: { color: this.token("--scheme-grid"), thickness: 1 } },
      background: false,
      scaling: { min: SCHEME_ZOOM.min, max: SCHEME_ZOOM.max },
      interacting: this.readOnly ? SCHEME_LOCKED : { edgeLabelMovable: false },
      panning: { enabled: true, eventTypes: ["leftMouseDown", "mouseWheelDown"] },
      mousewheel: { enabled: true, zoomAtMousePosition: true, minScale: SCHEME_ZOOM.min,
        maxScale: SCHEME_ZOOM.max },
      connecting: {
        snap: { radius: 24 }, allowBlank: false, allowLoop: false, allowNode: false, allowEdge: false,
        allowMulti: true, allowPort: true, highlight: true,
        router: { name: "manhattan", args: { padding: 14 } },
        connector: { name: "rounded", args: { radius: 6 } },
        createEdge() {
          return this.createEdge({ shape: "scheme-link" });
        },
        validateMagnet({ cell, magnet }) {
          const port = cell.getPort(magnet.getAttribute("port"));
          return !!port && port.group === "out" && !/\bT\b/.test(synapseShort(port.data.type));
        },
        validateConnection(args) {
          return view.canLink(args);
        },
      },
      highlighting: {
        magnetAvailable: { name: "className", args: { className: "scheme-port-available" } },
        magnetAdsorbed: { name: "className", args: { className: "scheme-port-adsorbed" } },
      },
    });
    // NOTE: A hidden panel has no size: the graph keeps its last size then, else the minimap divides by zero.
    // A scheme loaded while hidden (a page restored behind another one) is fitted once it gets its size.
    this.resizer = new ResizeObserver(() => {
      const width = this.canvas.clientWidth;
      const height = this.canvas.clientHeight;
      if (width > 0 && height > 0) {
        this.graph.resize(width, height);
        if (this.fitLater) {
          this.fit();
        }
        this.scheduleBars();
      }
    });
    this.resizer.observe(this.canvas);
    this.surface.addEventListener("wheel", (event) => this.wheel(event), { passive: false, capture: true });
    this.history = new X6.History({ enabled: !this.readOnly, beforeAddCommand: () => !this.loading });
    // NOTE: A drag over the blank moves the scheme, a drag with Shift draws the rubberband.
    this.selection = new X6.Selection({ enabled: true, rubberband: true, modifiers: "shift", multiple: true,
      movable: !this.readOnly,
      showNodeSelectionBox: false, showEdgeSelectionBox: false, pointerEvents: "none" });
    this.keyboard = new X6.Keyboard({ enabled: true });
    this.graph.use(this.history);
    this.graph.use(this.selection);
    this.graph.use(new X6.Snapline({ enabled: true, className: "scheme-snapline" }));
    this.graph.use(this.keyboard);
    this.graph.use(new X6.MiniMap({ container: this.minimap, width: 168, height: 104, padding: 8, scalable: false }));
    this.dnd = new X6.Dnd({ target: this.graph, scaled: true, getDropNode: (node) => this.createNode(
      this.newRecord(node.getData().block)), validateNode: () => true });
    this.keyboard.bindKey(["delete", "backspace"], () => this.removeSelected());
    this.keyboard.bindKey(["ctrl+z", "meta+z"], () => this.history.undo());
    this.keyboard.bindKey(["ctrl+shift+z", "meta+shift+z", "ctrl+y"], () => this.history.redo());
    this.keyboard.bindKey(["ctrl+a", "meta+a"], () => {
      this.selection.select(this.graph.getCells());
      return false;
    });
    this.graph.on("scale", () => this.moved());
    this.graph.on("translate", () => this.moved());
    this.graph.on("history:change", () => this.sync());
    this.graph.on("selection:changed", () => this.sync());
    this.graph.on("edge:connected", ({ edge }) => this.narrow(edge));
    this.graph.on("edge:removed", ({ edge }) => this.widen(edge));
    this.graph.on("cell:added", () => this.changed());
    this.graph.on("cell:removed", () => this.changed());
    this.graph.on("cell:changed", () => this.changed());
    this.graph.on("node:dblclick", ({ node }) => openConfDialog(this, node));
    this.graph.on("node:contextmenu", ({ e, node }) => this.menu(e, () => this.nodeMenu(node)));
    this.graph.on("edge:contextmenu", ({ e, edge }) => this.menu(e, () => [
      { label: "Delete Link", disabled: this.readOnly, action: () => this.graph.removeCells([edge]) }]));
    this.graph.on("blank:contextmenu", ({ e }) => this.menu(e, () => [
      { label: "Arrange", action: () => this.arrange() },
      { label: "Fit to Window", action: () => this.fit() },
      "-",
      this.readOnly ? { label: "Copy to My Schemes…", action: () => openCopySchemeDialog(this.params.name) } :
        { label: "Show Blocks", action: () => showSide("blocks") }]));
  }

  // NOTE: X6 paints the grid on a canvas, which knows no CSS variables: the dots take the color of the
  // token itself and are painted again when the theme changes (recolor).
  token(name) {
    return getComputedStyle(document.body).getPropertyValue(name).trim() || "rgba(128, 128, 128, 0.4)";
  }

  recolor() {
    if (this.graph) {
      this.graph.drawGrid({ type: "dot", args: { color: this.token("--scheme-grid"), thickness: 1 } });
    }
  }

  menu(event, items) {
    const source = event.originalEvent || event;
    menus.context({ preventDefault: () => source.preventDefault(), stopPropagation: () => source.stopPropagation(),
      clientX: source.clientX, clientY: source.clientY }, items);
  }

  nodeMenu(node) {
    const record = node.getData();
    const block = synapse.block(record.block);
    const variant = block ? synapse.variant(block, record.type) || block.variants[0] : null;
    return [
      { label: this.readOnly ? "Show Configuration…" : "Configure…",
        disabled: !variant || variant.conf.length === 0, action: () => openConfDialog(this, node) },
      "-",
      { label: "Delete", shortcut: "Delete", disabled: this.readOnly, action: () => this.graph.removeCells(
        this.selection.isSelected(node) ? this.selection.getSelectedCells() : [node]) },
    ];
  }

  async load() {
    try {
      const scheme = await api("GET", `/api/synapse/${this.readOnly ? "standard" : "schemes"}/` +
        encodeURIComponent(this.params.name));
      await (synapse.loaded ? Promise.resolve() : synapse.load());
      this.build(scheme);
    } catch (error) {
      this.status.textContent = `Not loaded: ${error.message}`;
      this.status.classList.add("error");
    }
    this.loading = false;
    this.history.clean();
    this.sync();
    for (const callback of this.ready.splice(0)) {
      callback();
    }
  }

  whenReady(callback) {
    if (this.loading) {
      this.ready.push(callback);
    } else {
      callback();
    }
  }

  build(scheme) {
    const nodes = new Map();
    for (const record of scheme.blocks) {
      const node = this.createNode(record);
      if (node) {
        nodes.set(record.id, node);
      }
    }
    this.graph.resetCells([...nodes.values()]);
    for (const link of scheme.links) {
      const [from, , output] = link.from.split(".");
      const [to, , input] = link.to.split(".");
      const source = nodes.get(from);
      const target = nodes.get(to);
      if (source && target && source.hasPort(`out:${output}`) && target.hasPort(`in:${input}`)) {
        this.graph.addEdge({ shape: "scheme-link", source: { cell: source, port: `out:${output}` },
          target: { cell: target, port: `in:${input}` } });
      }
    }
    requestAnimationFrame(() => this.fit());
  }

  // NOTE: A block the catalog does not know any more (removed from the program) stays on the scheme as it was
  // saved, drawn without ports, so that the scheme is not damaged by a missing block.
  createNode(record) {
    const block = synapse.block(record.block);
    const variant = block ? synapse.variant(block, record.type) || block.variants[0] : null;
    const open = !!block && synapseGeneric(block) && !record.type;
    const conf = Object.assign({}, variant ? synapseDefaults(variant) : {}, record.conf || {});
    const inputs = variant ? variant.in : [];
    const outputs = variant ? variant.out : [];
    const rows = Math.max(inputs.length, outputs.length, 1);
    const summary = variant ? synapseSummary(variant, conf) : ["missing block"];
    const foot = SCHEME_HEAD + rows * SCHEME_ROW;
    const height = foot + (summary.length ? summary.length * SCHEME_LINE + SCHEME_GAP + 2 : SCHEME_GAP);
    const port = (group, item, index) => {
      const type = open ? synapseOpenType(variant, item.type) : item.type;
      return { id: `${group}:${item.name}`, group, args: { x: group === "in" ? 0 : SCHEME_WIDTH,
        y: SCHEME_HEAD + SCHEME_ROW * index + SCHEME_ROW / 2 }, data: { type },
        attrs: { circle: { style: { fill: synapseTone(type) } }, text: { text: item.name } } };
    };
    const tone = block ? synapseGroup(block.group).tone : "var(--error-color)";
    return this.graph.createNode({
      shape: "scheme-block", x: record.x || 0, y: record.y || 0, width: SCHEME_WIDTH, height,
      attrs: {
        head: { style: { fill: tone } },
        title: { text: block ? synapseTitle(block, record.type) : record.block },
        name: { text: record.id },
        summary: { text: summary.join("\n"), refY: foot + 2 },
      },
      ports: { items: [...inputs.map((item, index) => port("in", item, index)),
        ...outputs.map((item, index) => port("out", item, index))] },
      data: { id: record.id, block: record.block, type: record.type || "", conf },
    });
  }

  newRecord(base) {
    const block = synapse.block(base);
    const stem = block.name.toLowerCase();
    const taken = new Set(this.graph.getNodes().map((node) => node.getData().id));
    let index = 1;
    while (taken.has(`${stem}${index}`)) {
      index++;
    }
    return { id: `${stem}${index}`, block: base, type: synapseGeneric(block) ? "" : block.variants[0].type,
      conf: synapseDefaults(block.variants[0]) };
  }

  drag(base, event) {
    const block = synapse.block(base);
    if (block && !this.loading && !this.readOnly) {
      event.preventDefault();
      this.dnd.start(this.createNode({ id: block.name.toLowerCase(), block: base,
        type: synapseGeneric(block) ? "" : block.variants[0].type, conf: synapseDefaults(block.variants[0]) }), event);
    }
  }

  addBlock(base) {
    const block = synapse.block(base);
    if (!block || this.loading || this.readOnly) {
      return;
    }
    const area = this.graph.getGraphArea();
    const nodes = this.graph.getNodes();
    const bottom = nodes.reduce((result, node) => Math.max(result, node.getBBox().bottom), area.y);
    const record = Object.assign(this.newRecord(base), {
      x: nodes.length ? nodes.reduce((result, node) => Math.min(result, node.getBBox().x), Infinity) :
        Math.round(area.center.x - SCHEME_WIDTH / 2),
      y: nodes.length ? bottom + 24 : Math.round(area.y + 48) });
    const node = this.graph.addNode(this.createNode(record));
    this.selection.reset([node]);
    this.graph.centerCell(node);
  }

  canLink({ edge, sourceCell, targetCell, sourcePort, targetPort, targetMagnet }) {
    if (!sourceCell || !targetCell || !sourcePort || !targetPort || !targetMagnet ||
      !sourcePort.startsWith("out:") || !targetPort.startsWith("in:") || sourceCell === targetCell) {
      return false;
    } else if (this.graph.getConnectedEdges(targetCell, { incoming: true }).some((other) =>
      other !== edge && other.getTargetPortId() === targetPort && other.getTargetCell() === targetCell)) {
      return false;
    }
    return this.variantFor(targetCell, targetPort, sourceCell.getPort(sourcePort).data.type) !== null;
  }

  variantFor(node, portId, type) {
    const record = node.getData();
    const block = synapse.block(record.block);
    if (!block) {
      return null;
    }
    const name = portId.slice(3);
    const candidates = record.type ? block.variants.filter((variant) => variant.type === record.type) :
      block.variants;
    return candidates.find((variant) => variant.in.some((input) => input.name === name &&
      input.type === `*${type}`)) || null;
  }

  narrow(edge) {
    const source = edge.getSourceCell();
    const target = edge.getTargetCell();
    if (!source || !target) {
      return;
    }
    const type = source.getPort(edge.getSourcePortId()).data.type;
    const record = target.getData();
    const variant = this.variantFor(target, edge.getTargetPortId(), type);
    if (variant && !record.type) {
      this.retype(target, variant.type);
    }
  }

  // NOTE: A generic block that lost its last link is open again: any variant may be linked to it.
  widen(edge) {
    if (this.loading) {
      return;
    }
    for (const id of [edge.getSourceCellId(), edge.getTargetCellId()]) {
      const node = id ? this.graph.getCellById(id) : null;
      if (!node || !node.isNode()) {
        continue;
      }
      const record = node.getData();
      const block = synapse.block(record.block);
      if (block && synapseGeneric(block) && record.type && this.graph.getConnectedEdges(node).length === 0) {
        this.retype(node, "");
      }
    }
  }

  retype(node, type) {
    const record = Object.assign({}, node.getData(), { type });
    const fresh = this.createNode(Object.assign({}, record, node.getPosition()));
    this.graph.startBatch("retype");
    node.setData({ type }, { overwrite: false });
    node.attr("title/text", fresh.attr("title/text"));
    for (const port of fresh.getPorts()) {
      node.setPortProp(port.id, "data", port.data);
      node.setPortProp(port.id, "attrs/circle/style/fill", port.attrs.circle.style.fill);
    }
    this.graph.stopBatch("retype");
  }

  setConf(node, conf) {
    const record = node.getData();
    const fresh = this.createNode(Object.assign({}, record, { conf }));
    this.graph.startBatch("conf");
    node.setData(Object.assign({}, record, { conf }), { overwrite: true });
    node.resize(SCHEME_WIDTH, fresh.getSize().height);
    node.attr("summary/text", fresh.attr("summary/text"));
    this.graph.stopBatch("conf");
  }

  refreshBlocks() {
    this.sync();
  }

  configureSelected() {
    const nodes = this.selection.getSelectedCells().filter((cell) => cell.isNode());
    if (nodes.length === 1) {
      openConfDialog(this, nodes[0]);
    }
  }

  removeSelected() {
    const cells = this.selection.getSelectedCells();
    if (cells.length && !this.readOnly) {
      this.graph.removeCells(cells);
    }
  }

  arrange() {
    const nodes = this.graph.getNodes();
    if (nodes.length === 0) {
      return;
    }
    const layout = new dagre.graphlib.Graph();
    layout.setGraph({ rankdir: "LR", nodesep: 28, ranksep: 72, marginx: 24, marginy: 24 });
    layout.setDefaultEdgeLabel(() => ({}));
    for (const node of nodes) {
      const size = node.getSize();
      layout.setNode(node.id, { width: size.width, height: size.height });
    }
    for (const edge of this.graph.getEdges()) {
      layout.setEdge(edge.getSourceCellId(), edge.getTargetCellId());
    }
    dagre.layout(layout);
    this.graph.startBatch("arrange");
    for (const node of nodes) {
      const place = layout.node(node.id);
      node.position(Math.round(place.x - place.width / 2), Math.round(place.y - place.height / 2));
    }
    this.graph.stopBatch("arrange");
    this.fit();
  }

  // NOTE: X6 fits into the size it was given last: a fit asked while the canvas has no size waits for it,
  // else the scheme is drawn in a dot (scale 0.01).
  fit() {
    if (this.graph.getNodes().length === 0) {
      return;
    }
    const width = this.canvas.clientWidth;
    const height = this.canvas.clientHeight;
    this.fitLater = width === 0 || height === 0;
    if (!this.fitLater) {
      this.graph.resize(width, height);
      this.graph.zoomToFit(SCHEME_FIT);
    }
  }

  // NOTE: The wheel zooms at the mouse as in Blender; Shift+wheel scrolls up and down, Ctrl+wheel left and
  // right. The browser may turn Shift+wheel into a horizontal delta, so the larger delta is taken.
  wheel(event) {
    if (!event.shiftKey && !event.ctrlKey) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    const delta = Math.abs(event.deltaY) >= Math.abs(event.deltaX) ? event.deltaY : event.deltaX;
    this.graph.translateBy(event.ctrlKey ? -delta : 0, event.ctrlKey ? 0 : -delta);
  }

  zoomBy(factor) {
    const scale = Math.round(this.graph.zoom() * factor * 100) / 100;
    this.graph.zoomTo(Math.min(SCHEME_ZOOM.max, Math.max(SCHEME_ZOOM.min, scale)));
  }

  moved() {
    const scale = this.graph.zoom();
    this.zoomValue.textContent = `${Math.round(scale * 100)}%`;
    this.zoomOut.disabled = scale <= SCHEME_ZOOM.min + 0.001;
    this.zoomIn.disabled = scale >= SCHEME_ZOOM.max - 0.001;
    this.zoomReset.disabled = Math.abs(scale - 1) < 0.001;
    this.scheduleBars();
    this.showBars();
  }

  showMap(hovered) {
    clearTimeout(this.mapTimer);
    if (hovered) {
      this.minimap.classList.add("open");
    } else if (!this.mapPinned) {
      this.mapTimer = setTimeout(() => this.minimap.classList.remove("open"), SCHEME_MAP_HIDE);
    }
  }

  pinMap() {
    this.mapPinned = !this.mapPinned;
    this.mapButton.setAttribute("aria-pressed", String(this.mapPinned));
    this.minimap.classList.toggle("open", this.mapPinned);
    storageSet(SCHEME_MAP_KEY, this.mapPinned ? "pinned" : null);
  }

  // NOTE: X6 draws no scroll bars without its Scroller, so the view draws its own over the canvas. A bar
  // spans the scheme with the margin of a fit and the window; it shows while the scheme moves or the mouse
  // moves over it and fades out a second later.
  scrollbar(direction) {
    const track = element("div", `scheme-scrollbar ${direction}`);
    const thumb = element("div", "scheme-scrollbar-thumb");
    track.append(thumb);
    track.hidden = true;
    const bar = { horizontal: direction === "horizontal", track, thumb, first: 0, total: 0, size: 0, length: 0,
      thumbLength: 0 };
    thumb.addEventListener("pointerdown", (event) => this.dragBar(bar, event));
    track.addEventListener("pointerdown", (event) => {
      if (event.target === track) {
        this.jumpBar(bar, event);
      }
    });
    track.addEventListener("wheel", (event) => {
      event.preventDefault();
      this.graph.translateBy(-event.deltaX, -event.deltaY);
    }, { passive: false });
    return bar;
  }

  scheduleBars() {
    if (!this.barsFrame) {
      this.barsFrame = requestAnimationFrame(() => this.updateBars());
    }
  }

  updateBars() {
    this.barsFrame = 0;
    const width = this.canvas.clientWidth;
    const height = this.canvas.clientHeight;
    if (!this.alive || width === 0 || height === 0) {
      return;
    }
    const scale = this.graph.zoom();
    const origin = this.graph.translate();
    const content = this.graph.getContentArea();
    const margin = SCHEME_FIT.padding / scale;
    const empty = this.graph.getNodes().length === 0;
    this.placeBar(this.bars.x, empty, -origin.tx / scale, width / scale, content.x - margin,
      content.x + content.width + margin);
    this.placeBar(this.bars.y, empty, -origin.ty / scale, height / scale, content.y - margin,
      content.y + content.height + margin);
  }

  placeBar(bar, empty, start, size, low, high) {
    const first = Math.min(start, low);
    const total = Math.max(start + size, high) - first;
    bar.track.hidden = empty || size >= total - 0.5;
    if (bar.track.hidden) {
      return;
    }
    const length = bar.horizontal ? bar.track.clientWidth : bar.track.clientHeight;
    const thumbLength = Math.min(length, Math.max(SCHEME_THUMB, length * size / total));
    const offset = (start - first) / (total - size) * (length - thumbLength);
    Object.assign(bar, { first, total, size, length, thumbLength });
    bar.thumb.style[bar.horizontal ? "width" : "height"] = `${thumbLength}px`;
    bar.thumb.style.transform = bar.horizontal ? `translateX(${offset}px)` : `translateY(${offset}px)`;
  }

  dragBar(bar, event) {
    event.preventDefault();
    event.stopPropagation();
    const from = bar.horizontal ? event.clientX : event.clientY;
    const origin = this.graph.translate();
    const ratio = (bar.total - bar.size) / Math.max(1, bar.length - bar.thumbLength) * this.graph.zoom();
    const move = (moved) => {
      const shift = ((bar.horizontal ? moved.clientX : moved.clientY) - from) * ratio;
      this.graph.translate(bar.horizontal ? origin.tx - shift : origin.tx, bar.horizontal ? origin.ty :
        origin.ty - shift);
    };
    const stop = () => {
      bar.thumb.removeEventListener("pointermove", move);
      bar.thumb.removeEventListener("pointerup", stop);
      bar.thumb.removeEventListener("pointercancel", stop);
      bar.track.classList.remove("dragging");
      this.showBars();
    };
    bar.thumb.setPointerCapture(event.pointerId);
    bar.track.classList.add("dragging");
    bar.thumb.addEventListener("pointermove", move);
    bar.thumb.addEventListener("pointerup", stop);
    bar.thumb.addEventListener("pointercancel", stop);
  }

  jumpBar(bar, event) {
    event.preventDefault();
    const box = bar.track.getBoundingClientRect();
    const point = bar.first + (bar.horizontal ? event.clientX - box.left : event.clientY - box.top) /
      bar.length * bar.total;
    const origin = this.graph.translate();
    const value = (bar.horizontal ? this.canvas.clientWidth : this.canvas.clientHeight) / 2 -
      point * this.graph.zoom();
    this.graph.translate(bar.horizontal ? value : origin.tx, bar.horizontal ? origin.ty : value);
  }

  showBars() {
    this.canvas.classList.add("scrolling");
    clearTimeout(this.barsTimer);
    this.barsTimer = setTimeout(() => this.canvas.classList.remove("scrolling"), SCHEME_BARS_HIDE);
  }

  sync() {
    const nodes = this.graph.getNodes().length;
    const links = this.graph.getEdges().length;
    const selected = this.selection.getSelectedCells();
    this.undoButton.disabled = !this.history.canUndo();
    this.redoButton.disabled = !this.history.canRedo();
    this.deleteButton.disabled = selected.length === 0;
    this.configButton.disabled = selected.filter((cell) => cell.isNode()).length !== 1;
    this.empty.hidden = this.loading || nodes !== 0;
    this.minimap.hidden = nodes === 0;
    this.controls.hidden = nodes === 0;
    if (!this.status.classList.contains("error")) {
      this.status.textContent = this.loading ? "" : `${this.readOnly ? "Read-only · " : ""}` +
        `${nodes === 1 ? "1 block" : `${nodes} blocks`} · ${links === 1 ? "1 link" : `${links} links`}`;
    }
  }

  changed() {
    this.scheduleBars();
    if (this.loading) {
      return;
    }
    this.sync();
    if (this.readOnly) {
      return;
    }
    clearTimeout(this.saveTimer);
    this.saveTimer = setTimeout(() => this.save(), SCHEME_SAVE_DELAY);
  }

  cancelSave() {
    clearTimeout(this.saveTimer);
    this.saveTimer = 0;
    this.alive = false;
  }

  serialize() {
    const blocks = this.graph.getNodes().map((node) => {
      const record = node.getData();
      const position = node.getPosition();
      return { id: record.id, block: record.block, type: record.type || "", conf: record.conf || {},
        x: Math.round(position.x), y: Math.round(position.y) };
    });
    const links = [];
    for (const edge of this.graph.getEdges()) {
      const source = edge.getSourceCell();
      const target = edge.getTargetCell();
      if (source && target && edge.getSourcePortId() && edge.getTargetPortId()) {
        links.push({ from: `${source.getData().id}.Out.${edge.getSourcePortId().slice(4)}`,
          to: `${target.getData().id}.In.${edge.getTargetPortId().slice(3)}` });
      }
    }
    return { blocks, links };
  }

  async save() {
    this.saveTimer = 0;
    if (!this.alive) {
      return;
    }
    const body = JSON.stringify(this.serialize());
    try {
      await api("PUT", `/api/synapse/schemes/${encodeURIComponent(this.params.name)}`, body);
      this.status.classList.remove("error");
      this.sync();
      const entry = synapse.schemes.find((scheme) => scheme.name === this.params.name);
      const count = this.graph.getNodes().length;
      if (entry && entry.blocks !== count) {
        synapse.reloadSchemes().catch(() => {});
      }
    } catch (error) {
      this.status.textContent = `Not saved: ${error.message}`;
      this.status.classList.add("error");
    }
  }

  dispose() {
    if (this.saveTimer) {
      clearTimeout(this.saveTimer);
      this.save();
    }
    this.alive = false;
    this.stop.forEach((stop) => stop());
    if (this.subscription) {
      this.subscription.dispose();
    }
    if (views.get(this.id) === this) {
      views.delete(this.id);
    }
    this.resizer.disconnect();
    clearTimeout(this.barsTimer);
    clearTimeout(this.mapTimer);
    cancelAnimationFrame(this.barsFrame);
    this.graph.dispose();
  }
}

SchemeView.last = null;
