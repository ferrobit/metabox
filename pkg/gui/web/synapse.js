"use strict";

// NOTE: The scheme editor of synapse, the engine of function blocks (FBD) in pkg/synapse. The side view
// Blocks shows the catalog of the server (GET /api/synapse/blocks) as a palette and the saved schemes; a
// scheme is a page drawn with AntV X6 (vendor/x6.min.js) and arranged with dagre (vendor/dagre.min.js).
// The server keeps every scheme in ~/.config/metabox/synapse/schemes/<name>.json, a change is saved at once.
// The standard schemes come with the program (GET /api/synapse/standard): they open read-only and are copied
// to the user's schemes to be changed. The test schemes (group "test": the files of docs/scheme_samples) come the
// same way and are shown apart. Every scheme is also a robot of the trading desk. A scheme file (.msh) is the
// same JSON: Save writes it, Load and Open read it, the server checks it (POST /api/synapse/parse).

const SYNAPSE_GROUPS = {
  market: { title: "Market", icon: "graph-line", tone: "var(--bid)" },
  series: { title: "Series", icon: "symbol-array", tone: "var(--csv-0)" },
  average: { title: "Average", icon: "graph-scatter", tone: "var(--csv-3)" },
  transform: { title: "Transform", icon: "pulse", tone: "var(--csv-1)" },
  logic: { title: "Logic", icon: "symbol-operator", tone: "var(--csv-5)" },
  cycles: { title: "Cycles", icon: "sync", tone: "color-mix(in srgb, var(--link) 50%, var(--csv-4))" },
  trade: { title: "Trade", icon: "arrow-swap", tone: "var(--up)" },
  math: { title: "Math", icon: "symbol-numeric", tone: "color-mix(in srgb, var(--csv-3) 50%, var(--csv-5))" },
  chart: { title: "Chart", icon: "graph", tone: "var(--csv-2)" },
};
const SYNAPSE_TONES = ["var(--csv-0)", "var(--csv-2)", "var(--csv-3)", "var(--csv-5)", "var(--csv-1)", "var(--csv-4)",
  "var(--up)", "var(--ask)", "var(--link)", "var(--warning-color)"];
const SCHEME_ICON = "type-hierarchy-sub";
const STANDARD_ICON = "library";
const TEST_ICON = "beaker";
const SCHEME_WIDTH = 188;
const SCHEME_HEAD = 24;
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
const SCHEME_STUB = 16;
const SCHEME_LANE = 12;
const SCHEME_CLEAR = 6;
const SCHEME_WATCH = 1000;
const SCHEME_VALUE_LETTERS = 18;
const SCHEME_TIP_LETTERS = 600;
const SCHEME_FILE_EXTENSION = ".msh";
const SCHEME_FILE_ACCEPT = ".msh,.json";
const SCHEME_FILE_TYPE = "application/json";
const SCHEME_FOLDER_KEY = "metabox.scheme.folder";
const SCHEME_LINK_LIFE = 60000;
const SCHEME_NOTICE = 4000;
const SCHEME_NAME_TRIES = 1000;
const SYNAPSE_LETTERS = ["T", "U", "V", "W"];
const SCHEME_TURNS = 3;
const SCHEME_COLUMN_GAP = 96;
const SCHEME_BLOCK_GAP = 28;
const SCHEME_DUMMY_GAP = 14;
const SCHEME_DUMMY_WEIGHT = 0.3;
const SCHEME_STARTS = 12;
const SCHEME_PASSES = 12;
const SCHEME_DETOUR = { padding: 14, startDirections: ["right"], endDirections: ["left"] };
const SCHEME_LOCKED = { nodeMovable: false, magnetConnectable: false, edgeMovable: false, edgeLabelMovable: false,
  arrowheadMovable: false, vertexMovable: false, vertexAddable: false, vertexDeletable: false };
const SCHEME_NAME = /^(?![. ])[A-Za-z0-9 ._-]{0,63}[A-Za-z0-9._-]$/;
const SCHEME_INTEGER = /^(int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|uintptr)$/;
const SCHEME_AUTO = { "synapse.AutoCount": "count", "synapse.AutoPeriod": "period" };
const SCHEME_BLOCK_NAME = /^[A-Za-z_][A-Za-z0-9_]{0,31}$/;
const SCHEME_RADIUS = 8;
const SCHEME_SINK_RADIUS = 18;
const SCHEME_GLYPH = 16;
const SCHEME_CHIP_GAP = 12;
const SCHEME_OPERATOR = { width: 92, height: 48 };
const SCHEME_SOURCE = { width: 108, height: 32, tip: 14 };
const SCHEME_CONST = { width: 84, height: 28 };
const SCHEME_SHADOW = { name: "dropShadow", args: { dx: 0, dy: 2, blur: 5, color: "#000000", opacity: 0.32 } };
const SCHEME_LINK_WIDTH = { one: 1.6, many: 2.8 };
const SCHEME_LEGEND = 10;
// NOTE: The type of a link is a pill beside the link, `gap` from its middle line; where no room is left beside the
// link it stands off it, one of `reach` away, with a leader. A pill keeps `clear` from links, blocks and other pills.
const SCHEME_LABEL = { height: 20, inset: 6, pad: 6, gap: 6, clear: 2, step: 12, tries: 30,
  reach: [18, 30, 42, 54, 66, 78, 90] };
const SCHEME_LABEL_BLOCK = { card: 6, compact: 12, top: 3 };
const SCHEME_OPTIONS_KEY = "metabox.scheme.options";
const SCHEME_OPTION_DEFAULTS = DEFAULTS.schemes;
// NOTE: The switches of the scheme editor: [option, label, description]. The page Schemes of Settings is built from
// this list, so a new switch is one line here.
const SCHEME_SWITCHES = [
  ["labels", "Types on the Links", "Every output writes the type of its data beside its link. Off: the type shows " +
    "beside the link under the mouse only. The color of a link tells its type either way."],
  ["thick", "Thick Links for Series", "A link that carries a series ([]Point, []Wave) is drawn thicker than a " +
    "link of one value."],
  ["legend", "Legend of Types", "The colors of the types of the scheme in its lower left corner."],
  ["shapes", "Shapes by the Kind of a Block", "Math and logic blocks are compact gates with their sign, sources " +
    "are tags, the rest are cards. Off: every block is a card."],
  ["shadows", "Shadows of Blocks", "Costs a little drawing time on large schemes."],
  ["hints", "Hints under the Mouse", "A card that tells what a block, a port, a link or an item of the palette is."],
];
// NOTE: A change that only paints (colors of links, their labels, the arrow of a hover) is neither saved nor undone.
const SCHEME_PAINT = { scheme: "hover" };
const BLOCKS_VIEW_KEY = "metabox.blocks.view";
const INSPECTOR_VIEW = "inspector";
const INSPECTOR_SCHEME = /^(scheme|standard):/;
const INSPECTOR_FLASH = 900;
const HINT_DELAY = 450;
const SCHEME_SLOW_CLICK = 350;
const HINT_GAP = 8;
// NOTE: The pictogram of a block: a drawing in a box of 16 by 16 (the d of a stroked path) or a few letters. A
// block without one shows the first letter of its name. An operator draws its letters in the middle of its gate.
const SYNAPSE_DIP = "M1.5 4 H5 L8 12.5 L11 4 H14.5";
const SYNAPSE_LOWPASS = "M1.5 4.5 H7 C10 4.5 9.5 11.5 14.5 11.5";
const SYNAPSE_ICONS = {
  "market.Bid": { text: "B" },
  "market.Ask": { text: "A" },
  "market.Tick": { path: "M1.5 10 L4.5 6 L7.5 11 L10.5 4 L14.5 8" },
  "series.Bars": { path: "M4 2 V14 M2.5 5 H5.5 V11 H2.5 Z M11.5 2 V14 M10 4 H13 V9 H10 Z" },
  "series.History": { path: "M5.5 2.5 H3 V13.5 H5.5 M10.5 2.5 H13 V13.5 H10.5 M6.2 8 H6.3 M8 8 H8.1 M9.8 8 H9.9" },
  "average.SMA": { path: "M1.5 10 L4 5 L6.5 9.5 L9 4 L11.5 8 L14.5 3 M1.5 13 C6 11.5 10 9.5 14.5 7" },
  "transform.Fourier": { path: "M1.5 8 C3.5 1 6 1 8 8 S12.5 15 14.5 8" },
  "transform.Wavelet": { path: "M1 8 H3.5 L5 5.5 L6.5 11.5 L8 2.5 L9.5 13 L11 6 L12.5 8 H15" },
  "transform.Filter": { path: SYNAPSE_LOWPASS },
  "transform.Restore": { text: "Σ" },
  "transform.Hann": { path: "M1.5 12.5 C5.5 12.5 5.5 3.5 8 3.5 S10.5 12.5 14.5 12.5" },
  "transform.Dip": { path: SYNAPSE_DIP },
  "transform.Peak": { path: "M1.5 2.5 H14.5 M1.5 13.5 H14.5 M1.5 8 L4 6 L6 10.5 L8 2.5 L10 13.5 L12 6.5 L14.5 9" },
  "logic.Cross": { path: "M1.5 12 C6 12 10 4 14.5 4 M1.5 4 C6 4 10 12 14.5 12" },
  "cycles.Samples": { path: "M1.5 13.5 H14.5 M3.5 13.5 V8 M6.5 13.5 V4.5 M9.5 13.5 V7 M12.5 13.5 V3" },
  "cycles.Dip": { path: SYNAPSE_DIP },
  "cycles.Lowpass": { path: SYNAPSE_LOWPASS },
  "cycles.Noise": { path: "M1.5 5 C5 2.5 9 7.5 14.5 4 M1.5 12 C5 9.5 9 14.5 14.5 11" },
  "trade.Trade": { path: "M5 13.5 V2.5 M2.5 5 L5 2.5 L7.5 5 M11 2.5 V13.5 M8.5 11 L11 13.5 L13.5 11" },
  "trade.Trail": { path: "M1.5 13 H5.5 V9.5 H9.5 V6 H13.5 V2.5" },
  "trade.Swing": { path: "M1.5 11 L5.5 4 L9.5 12 L14.5 4.5" },
  "math.Const": { text: "#" },
  "math.Add": { text: "+" },
  "math.Sub": { text: "−" },
  "math.Mul": { text: "×" },
  "math.Div": { text: "÷" },
  "math.Mod": { text: "%" },
  "math.Pow": { text: "xʸ" },
  "math.Min": { text: "min" },
  "math.Max": { text: "max" },
  "math.Function": { text: "ƒ" },
  "chart.Pane": { path: "M2 3 H14 V13 H2 Z M2 6 H14" },
  "chart.Line": { path: "M2 2.5 V13.5 H14.5 M4.5 8 H13.5" },
  "chart.Curve": { path: "M2 2.5 V13.5 H14.5 M4.5 11 C8 11 8.5 5 13.5 4.5" },
  "chart.Spectrum": { path: "M1.5 13.5 H14.5 M4 13.5 V4 M7 13.5 V7.5 M10 13.5 V10 M13 13.5 V11.5" },
};

const schemeOptions = (() => {
  const values = { ...SCHEME_OPTION_DEFAULTS };
  try {
    Object.assign(values, JSON.parse(localStorage.getItem(SCHEME_OPTIONS_KEY) || "{}"));
  } catch (error) {
    console.warn("metabox: scheme options ignored", error);
  }
  return values;
})();

// NOTE: The class stands on the root element: a theme writes the classes of the body anew.
function applySchemeOptions() {
  document.documentElement.classList.toggle("scheme-flat", !schemeOptions.shadows);
}

applySchemeOptions();

// NOTE: The shape of the blocks is built with a scheme: a page drawn already is built again from its blocks
// (SchemeView.syncOptions); the other switches only paint.
function setSchemeOption(name, value) {
  schemeOptions[name] = value;
  storageSet(SCHEME_OPTIONS_KEY, JSON.stringify(schemeOptions));
  applySchemeOptions();
  if (name === "hints" && !value) {
    hintCard.hide();
  }
  eachView("scheme", (view) => view.syncOptions(name));
}

const synapse = {
  catalog: [],
  schemes: [],
  standard: [],
  tones: null,
  error: "",
  loaded: false,
  loading: null,
  listeners: new Set(),
  shown: new Map(),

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

  // NOTE: The switches of the elements of a robot that runs a scheme of the editor (program "scheme:<name>"):
  // `kept` are the blocks that keep theirs in the scheme (blocks with the setting Shown, chart blocks), `off`
  // those of them that are off. Null for other robots. The scheme is read once; until it comes all is on.
  shownOf(program) {
    if (!program.startsWith("scheme:")) {
      return null;
    }
    const name = program.slice("scheme:".length);
    if (!this.shown.has(name)) {
      this.shown.set(name, { kept: new Set(), off: new Set() });
      Promise.all([api("GET", `/api/synapse/schemes/${encodeURIComponent(name)}`), this.loaded ? null : this.load()])
        .then(([scheme]) => this.keepShown(name, scheme), () => {});
    }
    return this.shown.get(name);
  },

  keepShown(name, scheme) {
    const kept = new Set();
    const off = new Set();
    for (const record of scheme.blocks || []) {
      const block = this.block(record.block);
      if (block && block.variants.some((variant) => variant.conf.some((field) => field.name === "Shown"))) {
        kept.add(record.id);
        if (record.conf && record.conf.Shown === false) {
          off.add(record.id);
        }
      }
    }
    const old = this.shown.get(name);
    const same = (one, two) => one.size === two.size && [...one].every((id) => two.has(id));
    this.shown.set(name, { kept, off });
    if (!old || !same(old.kept, kept) || !same(old.off, off)) {
      eachView("chart", (view) => view.draw(false));
    }
  },

  // NOTE: A switch of the chart writes Shown into the scheme: through its page when the page is open (its
  // undo and its saving go on), else by a fresh read and a write of the file. A failure forgets what was read.
  async setShown(program, id, shown) {
    const name = program.slice("scheme:".length);
    const state = this.shownOf(program);
    const off = new Set(state.off);
    if (shown) {
      off.delete(id);
    } else {
      off.add(id);
    }
    this.shown.set(name, { kept: state.kept, off });
    try {
      const page = dock.getPanel(schemeId(name));
      const view = page ? views.get(page.id) : null;
      const node = view instanceof SchemeView && view.alive && !view.loading ?
        view.graph.getNodes().find((cell) => cell.getData().id === id) : null;
      if (node) {
        view.setConf(node, Object.assign({}, node.getData().conf, { Shown: shown }));
        return;
      }
      const path = `/api/synapse/schemes/${encodeURIComponent(name)}`;
      const scheme = await api("GET", path);
      const block = (scheme.blocks || []).find((record) => record.id === id);
      if (!block) {
        throw new Error(`no block '${id}' in the scheme`);
      }
      block.conf = Object.assign({}, block.conf, { Shown: shown });
      await api("PUT", path, JSON.stringify(scheme));
      this.keepShown(name, scheme);
    } catch (error) {
      this.shown.delete(name);
      eachView("chart", (view) => view.draw(false));
      throw error;
    }
  },
};

function synapseBase(block) {
  return `${block.group}.${block.name}`;
}

// NOTE: A type is written without its packages and a series as in Go: synapse.Array[quote.Point] is []Point,
// a series of series [][]Point. The inner series are rewritten first, with a mark in place of the brackets.
function synapseShort(type) {
  let result = type.replace(/^\*/, "").replace(/\b[a-z][a-z0-9]*\./g, "");
  let before = "";
  while (result !== before) {
    before = result;
    result = result.replace(/\bArray\[([^[\]]*)\]/g, "\u0001$1");
  }
  return result.replace(/\u0001/g, "[]");
}

function synapseGroup(group) {
  return SYNAPSE_GROUPS[group] || { title: group.charAt(0).toUpperCase() + group.slice(1), icon: "symbol-misc",
    tone: "var(--muted)" };
}

// NOTE: Every type of a port gets its own color in the order the catalog names the types, outputs first:
// an output and the input that takes it have the same color.
function synapseTone(type) {
  const short = synapseShort(type);
  if (/\b[TUVW]\b/.test(short)) {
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

function synapseIcon(block) {
  return SYNAPSE_ICONS[synapseBase(block)] || { text: block.name.charAt(0).toUpperCase() };
}

// NOTE: The shape of a block follows from what it is, so a new block of the catalog gets its shape by itself: a
// block of math or logic with up to two inputs, one output and at most one value is an operator (a gate with its
// sign); a block with no input, one output and at most one value is a source (a tag that points to the right), a
// constant of math among them is a pill with its value; a block with no output is a sink (a card with a round
// right side); any other one is a card.
function synapseKind(block) {
  const variant = block.variants[0];
  const small = variant.out.length === 1 && variant.conf.length <= 1 &&
    block.variants.every((item) => item.conf.length === variant.conf.length);
  if (small && variant.in.length === 0) {
    return block.group === "math" ? "const" : "source";
  } else if (small && variant.in.length <= 2 && (block.group === "math" || block.group === "logic")) {
    return "operator";
  }
  return variant.out.length === 0 ? "sink" : "card";
}

function synapseArray(type) {
  return synapseShort(type).startsWith("[]");
}

// NOTE: The pictogram of a block as a small picture of its shape: the palette, the hints and the lists show it.
function blockIcon(block) {
  const mark = element("span", `block-icon ${synapseKind(block)}`);
  mark.style.setProperty("--tone", synapseGroup(block.group).tone);
  const sign = synapseIcon(block);
  if (sign.path) {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    svg.setAttribute("viewBox", `0 0 ${SCHEME_GLYPH} ${SCHEME_GLYPH}`);
    path.setAttribute("d", sign.path);
    svg.append(path);
    mark.append(svg);
  } else {
    mark.append(element("span", sign.text.length > 2 ? "block-icon-text long" : "block-icon-text", sign.text));
  }
  return mark;
}

// NOTE: One card of hints for the whole window: it opens next to what the mouse rests on (a block, a port, a
// link, an item of the palette) after HINT_DELAY and goes away when the mouse leaves, presses or scrolls. It
// never takes the mouse, so it cannot stand in the way. Settings, Schemes switches the hints off.
const hintCard = {
  card: null,
  timer: 0,
  owner: null,

  attach(target, build, side) {
    target.addEventListener("pointerenter", () => this.wait(target, () => target.getBoundingClientRect(), build, side));
    for (const name of ["pointerleave", "pointerdown", "wheel"]) {
      target.addEventListener(name, () => this.hide(target), { passive: true });
    }
  },

  wait(owner, place, build, side) {
    this.hide();
    if (!schemeOptions.hints) {
      return;
    }
    this.owner = owner;
    this.timer = setTimeout(() => {
      this.timer = 0;
      const content = build();
      if (content) {
        this.show(place(), content, side);
      }
    }, HINT_DELAY);
  },

  show(rect, content, side) {
    if (!this.card) {
      this.card = element("div", "hint-card");
      this.card.setAttribute("role", "tooltip");
      document.body.append(this.card);
    }
    this.card.replaceChildren(...content);
    this.card.hidden = false;
    const width = this.card.offsetWidth;
    const height = this.card.offsetHeight;
    let left = rect.left;
    let top = rect.bottom + HINT_GAP;
    if (side === "right") {
      left = rect.right + HINT_GAP;
      top = rect.top;
      if (left + width > window.innerWidth - HINT_GAP) {
        left = rect.left - width - HINT_GAP;
      }
    } else if (top + height > window.innerHeight - HINT_GAP) {
      top = rect.top - height - HINT_GAP;
    }
    this.card.style.left = `${Math.round(Math.max(HINT_GAP, Math.min(left, window.innerWidth - width - HINT_GAP)))}px`;
    this.card.style.top = `${Math.round(Math.max(HINT_GAP, Math.min(top, window.innerHeight - height - HINT_GAP)))}px`;
  },

  // NOTE: A list that is built again takes the hint of its own items away, not the hint of anything else.
  leave(container) {
    if (this.owner instanceof Element && container.contains(this.owner)) {
      this.hide();
    }
  },

  hide(owner) {
    if (owner && owner !== this.owner) {
      return;
    }
    clearTimeout(this.timer);
    this.timer = 0;
    this.owner = null;
    if (this.card) {
      this.card.hidden = true;
    }
  },
};

function hintHead(mark, title, note) {
  const head = element("div", "hint-head");
  const text = element("div", "hint-titles");
  text.append(element("div", "hint-title", title));
  if (note) {
    text.append(element("div", "hint-note", note));
  }
  head.append(mark, text);
  return head;
}

function hintText(text) {
  return element("p", "hint-text", text);
}

// NOTE: A list of a hint: [name, value, tone, note]. A tone draws the dot of a type before the name.
function hintList(caption, rows) {
  const box = element("div", "hint-list");
  box.append(element("div", "hint-caption", caption));
  for (const [name, value, tone, note] of rows) {
    const row = element("div", "hint-row");
    const label = element("span", "hint-name", name);
    if (tone) {
      const dot = element("span", "hint-dot");
      dot.style.background = tone;
      label.prepend(dot);
    }
    row.append(label, element("span", "hint-value", value));
    if (note) {
      row.append(element("span", "hint-more", note));
    }
    box.append(row);
  }
  return box;
}

function hintKeys(text) {
  return element("div", "hint-keys", text);
}

function hintPorts(variant, open, fields) {
  return fields.map((field) => {
    const type = open ? synapseOpenType(variant, field.type) : field.type;
    return [field.name, synapseShort(type), synapseTone(type), field.optional ? "optional" : ""];
  });
}

// NOTE: What a block of the catalog is: its group and name, what it does, its inputs and outputs with their types,
// its values. A generic block names the types its links may give it.
function blockHint(block, footer) {
  const generic = synapseGeneric(block);
  const variant = block.variants[0];
  const parts = [hintHead(blockIcon(block), synapseTitle(block, generic ? "" : variant.type),
    `${synapseGroup(block.group).title} · ${synapseBase(block)}`)];
  if (block.description) {
    parts.push(hintText(block.description));
  }
  if (variant.in.length !== 0) {
    parts.push(hintList("Inputs", hintPorts(variant, generic, variant.in)));
  }
  if (variant.out.length !== 0) {
    parts.push(hintList("Outputs", hintPorts(variant, generic, variant.out)));
  }
  if (variant.conf.length !== 0) {
    parts.push(hintList("Values", variant.conf.map((item) => [item.name, String(item.default), "", confHint(item)])));
  }
  if (generic) {
    parts.push(hintText(`The type comes from the links: ${block.variants.map(synapseVariantName).join(", ")}.`));
  }
  parts.push(hintKeys(footer));
  return parts;
}

// NOTE: The parameters of a generic type are the parts of the type in brackets, split at the commas outside of
// inner brackets: quote.Point of series.History[quote.Point], synapse.Array[quote.Point] and quote.Double of
// math.Add[synapse.Array[quote.Point],quote.Double].
function synapseParameters(type) {
  const open = type.indexOf("[");
  if (open < 0 || !type.endsWith("]")) {
    return [];
  }
  const result = [];
  let depth = 0;
  let start = open + 1;
  for (let index = start; index < type.length - 1; index++) {
    if (type[index] === "[") {
      depth++;
    } else if (type[index] === "]") {
      depth--;
    } else if (type[index] === "," && depth === 0) {
      result.push(type.slice(start, index));
      start = index + 1;
    }
  }
  result.push(type.slice(start, type.length - 1));
  return result;
}

// NOTE: An open generic block shows its ports with the parameters of its type as T, U and so on, in the order
// of the first variant (its parameters differ, so every port tells which one it takes).
function synapseOpenType(variant, type) {
  const letters = synapseParameters(variant.type).map((parameter, index) => [parameter, SYNAPSE_LETTERS[index]])
    .sort((first, second) => second[0].length - first[0].length);
  return letters.reduce((result, [parameter, letter]) => result.split(parameter).join(letter), type);
}

// NOTE: The title of a block with several parameters names each one without its own parameters (Sub[[]Point,
// []Point] for two series of points, Sub[History, Double] for a History[Point]): the whole type does not fit
// the head, the ports tell it by their colors.
function synapseTitle(block, type) {
  const parameters = type ? synapseParameters(type) : [];
  if (parameters.length > 1) {
    return `${block.name}[${parameters.map((parameter) => synapseShort(parameter).replace(/(\w)\[.*$/, "$1"))
      .join(", ")}]`;
  } else if (type) {
    return synapseShort(type);
  }
  const count = synapseParameters(block.variants[0].type).length;
  return synapseGeneric(block) ? `${block.name}[${SYNAPSE_LETTERS.slice(0, count).join(", ")}]` : block.name;
}

function synapseVariantName(variant) {
  const parameters = synapseParameters(variant.type).map(synapseShort);
  return parameters.length > 1 ? `(${parameters.join(", ")})` : parameters[0] || synapseShort(variant.type);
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
  return openPage(`standard:${name}`, "scheme", `${name} · ${builtinKind(name)}`, { name, standard: true });
}

// NOTE: A scheme of the program is a standard or a test one; both are read-only and copied to be changed.
function builtinScheme(name) {
  return synapse.standard.find((item) => item.name === name) || null;
}

function builtinKind(name) {
  const entry = builtinScheme(name);
  return entry && entry.group === "test" ? "Test" : "Standard";
}

function builtinIcon(name) {
  return builtinKind(name) === "Test" ? TEST_ICON : STANDARD_ICON;
}

// NOTE: The scheme of the active page, or of the last scheme page used, read-only or not.
function currentScheme() {
  const panel = dock && dock.activePanel;
  const view = panel ? views.get(panel.id) : null;
  const last = SchemeView.last;
  return view instanceof SchemeView ? view : last && last.alive ? last : null;
}

keybindings.context("schemeFocus", (event) => !!(event.target.closest && event.target.closest(".scheme-surface")));

function withScheme(action) {
  const view = currentScheme();
  if (view) {
    action(view);
  }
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
      Object.assign(name.dataset, { history: "scheme name", remember: "off" });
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

// NOTE: A copy is named "Copy of <name>": in the alphabetical list the copies stand together, apart from the rest.
function copySchemeName(name) {
  for (let index = 1; ; index++) {
    const result = index === 1 ? `Copy of ${name}` : `Copy ${index} of ${name}`;
    if (!synapse.schemes.some((scheme) => scheme.name === result)) {
      return result;
    }
  }
}

function openCopySchemeDialog(name) {
  formDialog({
    title: "Copy Scheme", icon: "copy", submit: "Copy", submitIcon: "copy",
    lead: { icon: builtinIcon(name), title: `${builtinKind(name)} scheme "${name}"`,
      text: "The copy is your own scheme: its blocks are moved, linked and configured, and it runs as a robot." },
    build: (context) => {
      const input = inputOf("text", copySchemeName(name));
      Object.assign(input.dataset, { history: "scheme name", remember: "off" });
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

// NOTE: A scheme is renamed in its row of the Schemes view: the file is written under the new name, the old one is
// removed, and an open page of the scheme is opened again under the new name.
async function renameScheme(old, name) {
  checkSchemeName(name);
  if (name === old) {
    return;
  } else if (synapse.schemes.some((scheme) => scheme.name === name)) {
    throw new Error(`The scheme "${name}" exists already.`);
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

// NOTE: The system asks for the file through an input of type file: the desktop windows (Electron, WebKitGTK,
// WebView2) and the browsers show their own dialog for it. The answer is the file, or null when the user cancels.
function pickSchemeFile() {
  return new Promise((resolve) => {
    const input = element("input", "scheme-file-input");
    input.type = "file";
    input.accept = SCHEME_FILE_ACCEPT;
    input.hidden = true;
    const done = (file) => {
      input.remove();
      resolve(file);
    };
    input.addEventListener("change", () => done(input.files[0] || null));
    input.addEventListener("cancel", () => done(null));
    document.body.append(input);
    input.click();
  });
}

// NOTE: The page reads the file, the server checks it: the answer is { scheme, problems }, scheme is null when the
// file is not a scheme.
async function readSchemeFile(file) {
  try {
    return await api("POST", "/api/synapse/parse", await file.text());
  } catch (error) {
    return { scheme: null, problems: [{ place: "file", text: error.message }] };
  }
}

// NOTE: An opened file becomes a scheme named after it: letters a name cannot hold become dashes, a name that is
// taken gets a number.
function schemeFileName(fileName) {
  const stem = fileName.replace(/\.(msh|json)$/i, "").replace(/[^A-Za-z0-9 ._-]+/g, "-").replace(/^[. ]+/, "")
    .slice(0, 60).trim();
  const base = /[A-Za-z0-9]/.test(stem) ? stem : "Scheme";
  for (let index = 1; index < SCHEME_NAME_TRIES; index++) {
    const name = index === 1 ? base : `${base} ${index}`;
    if (SCHEME_NAME.test(name) && !synapse.schemes.some((scheme) => scheme.name === name)) {
      return name;
    }
  }
  return nextSchemeName();
}

function schemeProblemList(problems) {
  const list = element("ul", "scheme-problems text-block");
  for (const problem of problems) {
    const item = element("li", "scheme-problem");
    item.append(element("span", "scheme-problem-place", problem.place),
      element("span", "scheme-problem-text", problem.text.charAt(0).toUpperCase() + problem.text.slice(1)));
    list.append(item);
  }
  return list;
}

// NOTE: A file that is not a scheme only tells why; a scheme with problems asks whether to take it as the list says:
// what is dropped is lost, the rest stays as the file has it.
function openSchemeProblems(fileName, parsed, label, action) {
  const fatal = !parsed.scheme;
  const tone = fatal ? "error" : "warning";
  const count = parsed.problems.length;
  formDialog({
    title: fatal ? "Scheme Not Loaded" : "Problems in the Scheme File", icon: tone,
    className: "scheme-problems-dialog", cancel: fatal ? "Close" : "Cancel", submit: fatal ? "" : label,
    submitIcon: fatal ? "" : "check",
    build: (context) => {
      context.dialog.classList.add(`tone-${tone}`);
      context.body.append(messageBody(tone, fatal ? `"${fileName}" was not loaded.` :
        `"${fileName}" has ${count === 1 ? "1 problem" : `${count} problems`}.`,
      element("p", "dialog-text", fatal ? "Nothing has changed." :
        "Dropped blocks and links are lost, the rest is loaded as the file has it."),
      schemeProblemList(parsed.problems)));
    },
    onSubmit: fatal ? null : action,
  });
}

function schemeFileError(title, question, text) {
  formDialog({ title, icon: "error", cancel: "Close", build: (context) => {
    context.dialog.classList.add("tone-error");
    context.body.append(messageBody("error", question, element("p", "dialog-text", text)));
  } });
}

// NOTE: An opened file becomes one of the user's schemes, named after the file: the editor keeps every scheme on the
// server, the file itself is not changed.
async function openSchemeFile() {
  const file = await pickSchemeFile();
  if (!file) {
    return;
  }
  const parsed = await readSchemeFile(file);
  await (synapse.loaded ? Promise.resolve() : synapse.load());
  const open = async () => {
    const name = schemeFileName(file.name);
    await api("PUT", `/api/synapse/schemes/${encodeURIComponent(name)}`, JSON.stringify(parsed.scheme));
    await synapse.reloadSchemes();
    openScheme(name);
  };
  if (!parsed.scheme || parsed.problems.length !== 0) {
    openSchemeProblems(file.name, parsed, "Open Anyway", open);
    return;
  }
  try {
    await open();
  } catch (error) {
    schemeFileError("Scheme Not Opened", `"${file.name}" was not opened.`, error.message);
  }
}

// NOTE: The desktop window of Electron asks where with the dialog of the system and writes the file itself
// (metaboxGui.saveFile); a browser that can ask (showSaveFilePicker: Chrome, Edge, WebView2) asks too; any other one
// downloads the file. The answer is where the file went, or null when the user cancels.
async function saveSchemeFile(name, text) {
  const gui = window.metaboxGui;
  const kind = `${APP_NAME} Scheme`;
  if (gui && gui.saveFile) {
    const path = await gui.saveFile(name, text, storageGet(SCHEME_FOLDER_KEY) || "", kind);
    if (path) {
      storageSet(SCHEME_FOLDER_KEY, path.replace(/[\\/][^\\/]*$/, ""));
    }
    return path;
  } else if (window.showSaveFilePicker) {
    let handle = null;
    try {
      handle = await window.showSaveFilePicker({ suggestedName: name,
        types: [{ description: kind, accept: { [SCHEME_FILE_TYPE]: [SCHEME_FILE_EXTENSION] } }] });
    } catch (error) {
      if (error.name === "AbortError") {
        return null;
      }
      throw error;
    }
    const writable = await handle.createWritable();
    await writable.write(text);
    await writable.close();
    return handle.name;
  }
  const link = element("a", "scheme-file-link");
  link.href = URL.createObjectURL(new Blob([text], { type: SCHEME_FILE_TYPE }));
  link.download = name;
  link.hidden = true;
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(link.href), SCHEME_LINK_LIFE);
  return name;
}

function standardMenu(name) {
  return [
    { label: "Open", action: () => openStandardScheme(name) },
    "-",
    { label: "Copy to My Schemes…", action: () => openCopySchemeDialog(name) },
  ];
}

// NOTE: A value of the configuration is checked here like the server checks it: integers, numbers and periods in
// their limits, one of the choices. A period ("1m30s", "2d", "1w 3d", see parsePeriod) is written back as the
// server writes it ("1w3d"). A count or a period that may be auto (SCHEME_AUTO) takes "auto": the block takes it
// from its input then.
function confValue(item, text) {
  const value = text.trim();
  const auto = SCHEME_AUTO[item.type];
  if (item.choices) {
    if (!item.choices.includes(value)) {
      throw new Error(`${item.name}: one of ${item.choices.join(", ")}.`);
    }
    return value;
  } else if (auto && value === "auto") {
    return value;
  } else if (confPeriod(item)) {
    const result = checkPeriod(value, confPeriod(item));
    if (result.problem !== "") {
      throw new Error(`${item.name}: ${result.problem}.`);
    }
    return result.text;
  } else if (typeof item.factory === "string" && !auto) {
    return value;
  } else if (item.kind === "bool") {
    return value === "true";
  }
  const number = Number(value);
  const whole = SCHEME_INTEGER.test(item.kind);
  if (value === "" || !Number.isFinite(number) || (whole && !Number.isInteger(number))) {
    throw new Error(`${item.name}: ${whole ? "a whole number" : "a number"}${auto ? " or auto" : ""}.`);
  } else if (item.min !== undefined && number < item.min) {
    throw new Error(`${item.name}: at least ${item.min}.`);
  } else if (item.max !== undefined && number > item.max) {
    throw new Error(`${item.name}: at most ${item.max}.`);
  }
  return number;
}

// NOTE: The options of checkPeriod for a value of the configuration that is a period, null for other values.
function confPeriod(item) {
  const auto = SCHEME_AUTO[item.type] === "period";
  return auto || item.type === "quote.Period" ? { auto, min: item.min, max: item.max } : null;
}

function confHint(item) {
  const limits = item.min !== undefined && item.max !== undefined ? `${item.min} to ${item.max}` :
    item.min !== undefined ? `at least ${item.min}` : item.max !== undefined ? `at most ${item.max}` : "";
  const type = SCHEME_AUTO[item.type] ? `${SCHEME_AUTO[item.type]} or auto` : synapseShort(item.type);
  return [type, limits, `factory ${item.factory}`].filter(Boolean).join(" · ");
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
    submit: editable ? "Apply" : "", cancel: editable ? "Cancel" : "Close", remember: false,
    lead: { icon: family.icon, title: `${record.id} · ${synapseTitle(block, record.type)}`,
      text: [element("div", "scheme-conf-about", block.description || ""),
        element("div", "scheme-conf-ports", synapsePorts(variant, !record.type) || family.title)] },
    build: (context) => {
      const controls = new Map();
      context.body.dataset.historyScope = `block ${record.block}`;
      const fill = (values) => {
        for (const item of variant.conf) {
          const value = values[item.name] !== undefined ? values[item.name] : item.default;
          const control = item.choices ? selectOf(item.choices, value) : item.kind === "bool" ?
            selectOf(["false", "true"], String(value)) : confPeriod(item) ?
              periodInput(String(value), confPeriod(item)) : inputOf("text", String(value),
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
          controls.get(item.name).dispatchEvent(new Event("input"));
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
        context.body.prepend(alertBox("info", `A ${builtinKind(view.params.name).toLowerCase()} scheme is read-only: ` +
          "copy it to change the values."));
      }
    },
    onSubmit: (context) => {
      if (editable) {
        view.setConf(node, context.read());
      }
    },
  });
}

// NOTE: The side view Schemes lists what is drawn already: the schemes of the user, which are opened, renamed in
// their rows and deleted, the standard schemes of the program, which are read-only and copied to be changed, and
// at the bottom the test schemes (the files of docs/scheme_samples), read-only too.
// The palette of blocks is another view (Blocks): a scheme is not a part to build with.
class SchemesSide {
  constructor() {
    this.title = "Schemes";
    this.element = element("div", "side-body schemes-side");
    this.filter = element("input", "input compact");
    this.filter.type = "search";
    this.filter.placeholder = "Filter schemes";
    this.filter.spellcheck = false;
    this.filter.addEventListener("input", () => this.render());
    const filterRow = element("div", "side-filter");
    filterRow.append(this.filter);
    this.list = element("div", "side-scroll");
    this.element.append(filterRow, this.list);
    this.renaming = "";
    this.actions = [
      iconButton("add", "New Scheme…", () => runCommand("robots.newScheme")),
      iconButton("folder-opened", "Open Scheme File… (.msh)", () => runCommand("robots.openScheme")),
      iconButton("refresh", "Reload Schemes", () => synapse.load()),
    ];
    this.stop = [synapse.on(() => this.render())];
    this.render();
    if (!synapse.loaded) {
      synapse.load();
    }
  }

  render() {
    if (!synapse.loaded) {
      this.list.replaceChildren(emptyState("Loading schemes…"));
      return;
    } else if (synapse.error) {
      this.list.replaceChildren(emptyState(`The schemes were not loaded: ${synapse.error}`,
        [["Try Again", () => synapse.load(), true]]));
      return;
    }
    const filter = this.filter.value.trim().toLowerCase();
    const parts = [];
    const schemes = element("div", "list");
    const shown = sortByName(synapse.schemes).filter((scheme) => !filter ||
      scheme.name.toLowerCase().includes(filter));
    for (const scheme of shown) {
      schemes.append(this.row(scheme));
    }
    if (synapse.schemes.length === 0) {
      schemes.append(emptyState("No schemes yet. A scheme links blocks: market data in, transforms, signals out.",
        [["New Scheme…", () => runCommand("robots.newScheme"), true],
          ["Open Scheme File…", () => runCommand("robots.openScheme")]]));
    }
    if (!filter || shown.length !== 0) {
      parts.push(sideSection("My Schemes", synapse.schemes.length, "schemes.own", schemes), schemes);
    }
    const standard = element("div", "list");
    const tests = element("div", "list");
    const known = sortByName(synapse.standard).filter((scheme) => !filter ||
      scheme.name.toLowerCase().includes(filter));
    for (const scheme of known) {
      (scheme.group === "test" ? tests : standard).append(this.builtinRow(scheme));
    }
    if (standard.childElementCount !== 0) {
      parts.push(sideSection("Standard", standard.childElementCount, "schemes.standard", standard), standard);
    }
    if (tests.childElementCount !== 0) {
      parts.push(sideSection("Test", tests.childElementCount, "schemes.test", tests), tests);
    }
    if (filter && shown.length === 0 && known.length === 0) {
      parts.push(emptyState(`No scheme matches "${this.filter.value.trim()}".`));
    }
    this.list.replaceChildren(...parts);
    const input = this.list.querySelector(".scheme-rename");
    if (input) {
      input.focus();
      input.select();
    }
  }

  builtinRow(scheme) {
    const test = scheme.group === "test";
    const mark = test ? TEST_ICON : STANDARD_ICON;
    const row = listRow({
      mark: icon(mark, "scheme-mark standard"), title: scheme.name, pills: [pill("read-only")],
      value: String(scheme.blocks), valueClass: "muted", sub: scheme.description,
      actions: [iconButton("copy", "Copy to My Schemes…", () => openCopySchemeDialog(scheme.name))],
      open: () => openStandardScheme(scheme.name), menu: () => standardMenu(scheme.name),
    });
    row.classList.add("scheme-row", "standard");
    row.classList.toggle("test", test);
    row.dataset.scheme = scheme.name;
    hintCard.attach(row, () => [hintHead(icon(mark, "hint-icon"), scheme.name,
      `${test ? "Test" : "Standard"} scheme · ${scheme.blocks} blocks · read-only`), hintText(scheme.description),
    hintKeys("Click opens it. Copy to My Schemes makes a scheme you can change.")], "right");
    return row;
  }

  row(scheme) {
    const count = scheme.blocks === 1 ? "1 block" : `${scheme.blocks} blocks`;
    const row = listRow({
      mark: icon(SCHEME_ICON, "scheme-mark"), title: scheme.name, value: String(scheme.blocks), valueClass: "muted",
      sub: `${count} · ${stamp(scheme.modified).slice(0, 16)}`,
      actions: [iconButton("edit", "Rename (F2)", () => this.rename(scheme.name)),
        iconButton("trash", "Delete Scheme…", () => openDeleteSchemeDialog(scheme.name))],
      open: () => this.renaming === scheme.name ? null : openScheme(scheme.name),
      menu: () => [
        { label: "Open", action: () => openScheme(scheme.name) },
        "-",
        { label: "Rename", shortcut: "F2", action: () => this.rename(scheme.name) },
        { label: "Delete…", action: () => openDeleteSchemeDialog(scheme.name) },
      ],
    });
    row.classList.add("scheme-row");
    row.dataset.scheme = scheme.name;
    row.addEventListener("keydown", (event) => {
      if (event.key === "F2" && event.target === row) {
        event.preventDefault();
        this.rename(scheme.name);
      }
    });
    if (this.renaming === scheme.name) {
      row.querySelector(".list-title").replaceWith(this.renameInput(scheme.name));
    } else {
      hintCard.attach(row, () => [hintHead(icon(SCHEME_ICON, "hint-icon"), scheme.name,
        `Your scheme · ${count} · changed ${stamp(scheme.modified).slice(0, 16)} UTC`),
      hintKeys("Click opens it. F2 renames it in place. It runs as the robot of the same name.")], "right");
    }
    return row;
  }

  rename(name) {
    hintCard.hide();
    this.renaming = name;
    this.render();
  }

  // NOTE: Enter or a click elsewhere takes the new name, Escape keeps the old one; a name that cannot be taken
  // stays in the field with the reason in its tooltip and under it.
  renameInput(old) {
    const box = element("span", "scheme-rename-box");
    const input = element("input", "input compact scheme-rename");
    const error = element("span", "scheme-rename-error");
    input.type = "text";
    input.value = old;
    input.spellcheck = false;
    input.dataset.history = "scheme name";
    input.setAttribute("aria-label", `New name of the scheme ${old}`);
    let done = false;
    const finish = async (take) => {
      if (done) {
        return;
      }
      const name = input.value.trim();
      if (!take || name === old) {
        done = true;
        this.renaming = "";
        this.render();
        return;
      }
      try {
        done = true;
        await renameScheme(old, name);
        this.renaming = "";
        this.render();
      } catch (reason) {
        done = false;
        error.textContent = reason.message;
        input.classList.add("invalid");
        input.focus();
      }
    };
    input.addEventListener("click", (event) => event.stopPropagation());
    input.addEventListener("keydown", (event) => {
      event.stopPropagation();
      if (event.key === "Enter") {
        finish(true);
      } else if (event.key === "Escape") {
        finish(false);
      }
    });
    input.addEventListener("input", () => {
      error.textContent = "";
      input.classList.remove("invalid");
    });
    input.addEventListener("blur", () => finish(!input.classList.contains("invalid")));
    box.append(input, error);
    return box;
  }

  dispose() {
    this.stop.forEach((stop) => stop());
  }
}

// NOTE: The side view Blocks is the palette of the scheme editor, made like the stencils of a drawing program: every
// group of the catalog is a stencil of tiles, a tile is the pictogram of a block and its name. A tile is dragged
// onto a scheme (a click adds it too); what the block is, its ports and its values are told by the hint under the
// mouse. The button of the header turns the tiles into a list with the details in the rows.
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
    this.mode = storageGet(BLOCKS_VIEW_KEY) === "list" ? "list" : "tiles";
    this.modeButton = iconButton("list-flat", "", () => this.setMode(this.mode === "tiles" ? "list" : "tiles"));
    this.actions = [
      this.modeButton,
      iconButton("type-hierarchy-sub", "Show Schemes", () => showSide("schemes")),
      iconButton("refresh", "Reload Blocks", () => synapse.load()),
    ];
    this.stop = [synapse.on(() => this.render())];
    this.setMode(this.mode);
    if (!synapse.loaded) {
      synapse.load();
    }
  }

  setMode(mode) {
    this.mode = mode;
    storageSet(BLOCKS_VIEW_KEY, mode === "list" ? "list" : null);
    const title = mode === "tiles" ? "Show as a List with Details" : "Show as Tiles";
    setIcon(this.modeButton, mode === "tiles" ? "list-flat" : "symbol-misc");
    this.modeButton.title = title;
    this.modeButton.setAttribute("aria-label", title);
    // NOTE: Not the class "tiles": desk.css lays out a box of that class as a grid of cards, and the filter and
    // the stencils of a wide side bar stood side by side in its columns.
    this.element.classList.toggle("tiled", mode === "tiles");
    this.render();
  }

  render() {
    hintCard.leave(this.list);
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
    const groups = new Map();
    for (const block of synapse.catalog) {
      const text = `${synapseBase(block)} ${block.description || ""}`.toLowerCase();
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
      const list = element("div", this.mode === "tiles" ? "block-tiles" : "list");
      for (const block of sortByName(blocks)) {
        list.append(this.mode === "tiles" ? this.tile(block) : this.row(block, group));
      }
      const head = sideSection(group.title, blocks.length, `blocks.group.${name}`, list);
      const mark = icon(group.icon, "stencil-mark");
      mark.style.color = group.tone;
      head.classList.add("stencil");
      head.querySelector(".chevron").after(mark);
      parts.push(head, list);
    }
    if (synapse.catalog.length === 0) {
      parts.push(emptyState("The server has no blocks."));
    } else if (filter && groups.size === 0) {
      parts.push(emptyState(`No block matches "${this.filter.value.trim()}".`));
    }
    this.list.replaceChildren(...parts);
  }

  // NOTE: Both a tile and a row are a block of the palette (.block-row): the mouse drags it onto the scheme, a
  // click adds it under the blocks of the scheme, the hint tells what it is.
  arm(item, block) {
    item.classList.add("block-row");
    item.dataset.block = synapseBase(block);
    item.setAttribute("aria-label", [block.name, block.description].filter(Boolean).join(": "));
    hintCard.attach(item, () => blockHint(block, activeScheme() ? "Drag it onto the scheme, or click to add it." :
      "Click to make a new scheme with it."), "right");
    item.addEventListener("mousedown", (event) => {
      const view = activeScheme();
      if (event.button === 0 && view) {
        view.drag(synapseBase(block), event);
      }
    });
    item.addEventListener("contextmenu", (event) => menus.context(event,
      () => [{ label: "Add to Scheme", action: () => this.add(block) }]));
  }

  tile(block) {
    const tile = element("div", "block-tile");
    tile.tabIndex = 0;
    const name = element("span", "block-tile-name", block.name);
    tile.append(blockIcon(block), name);
    if (synapseGeneric(block)) {
      const mark = element("span", "block-tile-types", String(block.variants.length));
      mark.setAttribute("aria-label", `${block.variants.length} types`);
      tile.append(mark);
    }
    tile.addEventListener("click", () => this.add(block));
    tile.addEventListener("keydown", (event) => {
      if (event.key === "Enter" && event.target === tile) {
        this.add(block);
      }
    });
    this.arm(tile, block);
    return tile;
  }

  row(block, group) {
    const generic = synapseGeneric(block);
    const kinds = [...new Set(block.variants.flatMap((variant) => synapseParameters(variant.type)))]
      .map(synapseShort);
    const row = listRow({
      mark: blockIcon(block), title: block.name, pills: generic ? [pill(`${block.variants.length} types`)] : [],
      sub: synapsePorts(block.variants[0], generic) || "No ports",
      note: generic ? kinds.join(", ") : "",
      open: () => this.add(block),
    });
    if (block.description) {
      row.querySelector(".list-main").append(element("div", "list-line block-about", block.description));
    }
    this.arm(row, block);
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

// NOTE: The robots of schemes that work on the symbol of a chart: the ones of its test terminal or, on a live
// chart, of the terminal of its provider.
function chartSchemeRobots(view) {
  const params = view && view.params;
  const stand = params ? desk.bench(params) : null;
  const holder = stand || (params && params.kind === "live" ? desk.terminal(params.provider) : null);
  if (!holder || !holder.remote) {
    return [];
  }
  const symbol = String(stand ? stand.symbols[0] || "" : params.symbol).toLowerCase();
  return desk.model.instances.filter((item) => item.remote && item.terminal === holder.id &&
    String(item.symbol).toLowerCase() === symbol && INSPECTOR_SCHEME.test(item.robot));
}

function inspectorClock(milliseconds) {
  return new Date(milliseconds).toISOString().slice(11, 23);
}

// NOTE: A value in a cell of the inspector: as next to a port of the scheme, a text whole. An array tells after
// its last value what it covers: points and ticks the stretch of time between its first and last value, waves
// their shortest and longest period.
function inspectorValue(value) {
  if (typeof value === "string") {
    return value;
  } else if (!value || typeof value !== "object" || !("capacity" in value) || !value.first || !value.last) {
    return schemeValue(value);
  }
  const text = schemeValue(value);
  if (typeof value.first.Time === "number" && typeof value.last.Time === "number") {
    return `${text} · ${formatPeriodShort((value.last.Time - value.first.Time) * 1000)}`;
  } else if (typeof value.first.Period === "number" && typeof value.last.Period === "number") {
    const periods = [value.first.Period, value.last.Period].sort((first, second) => first - second);
    const [shortest, longest] = periods.map((period) => formatPeriodShort(period * 1000000));
    return `[${value.length}] waves ${shortest}…${longest}`;
  }
  return text;
}

function inspectorTip(name, value) {
  const stretch = value && typeof value === "object" && value.first && value.last &&
    typeof value.first.Time === "number" && typeof value.last.Time === "number" ?
    `\nfrom ${inspectorClock(value.first.Time)} to ${inspectorClock(value.last.Time)} UTC` : "";
  return `${schemeTip(name, value)}${stretch}`;
}

// NOTE: The side view Inspector shows a scheme at work, as the Object Inspector of Delphi shows a form: the scheme
// of a robot of the chart in front, block by block in the order the blocks run, every block a table of names and
// values. The rows of a block are its settings (as the scheme file writes them), its inputs (the output an input
// takes its value from and that value) and its outputs (what they hold after the last tick). The values are read
// once a second (desk.robotState); the list of blocks at the top leaves one block. The view stands at the right
// edge of the window (showSide in app.js).
class InspectorSide {
  constructor() {
    this.title = "Inspector";
    this.element = element("div", "side-body inspector-side");
    this.robots = element("select", "select compact inspector-robots");
    this.robots.title = "The robot of a scheme on the chart in front";
    this.robots.addEventListener("change", () => this.choose(this.robots.value));
    this.blocks = element("select", "select compact inspector-blocks");
    this.blocks.title = "Show one block or all of them";
    this.blocks.addEventListener("change", () => this.setOnly(this.blocks.value));
    this.note = element("div", "inspector-note");
    const top = element("div", "inspector-top");
    top.append(this.robots, this.blocks, this.note);
    this.list = element("div", "side-scroll inspector-list");
    this.element.append(top, this.list);
    this.actions = [
      iconButton(SCHEME_ICON, "Open the Scheme of the Robot", () => this.openScheme()),
      iconButton("collapse-all", "Fold All Blocks", () => this.foldAll(true)),
      iconButton("expand-all", "Unfold All Blocks", () => this.foldAll(false)),
    ];
    this.robot = "";
    this.only = "";
    this.signature = "";
    this.shape = "";
    this.folded = new Set();
    this.cells = new Map();
    this.sections = new Map();
    this.busy = false;
    this.alive = true;
    this.last = null;
    this.stop = [desk.on("robots", () => this.refresh()), desk.on("terminals", () => this.refresh()),
      synapse.on(() => this.reshape())];
    this.timer = setInterval(() => this.refresh(), SCHEME_WATCH);
    if (!synapse.loaded) {
      synapse.load();
    }
    this.first = setTimeout(() => this.refresh(), 0);
  }

  // NOTE: The chart in front names the robots: the active page when it is a chart, else the first chart.
  refresh() {
    if (!this.alive || document.hidden || this.element.offsetParent === null) {
      return;
    }
    const chart = typeof activeChart === "function" && typeof dock !== "undefined" && dock ? activeChart() : null;
    const robots = chartSchemeRobots(chart);
    const signature = `${chart ? chart.id : ""}|${robots.map((item) => `${item.id}/${item.status}`).join("|")}`;
    if (signature !== this.signature) {
      this.signature = signature;
      this.robots.replaceChildren(...robots.map((item) => {
        const option = element("option", "", desk.instanceTitle(item) +
          (item.status === "running" ? "" : ` (${item.status})`));
        option.value = item.id;
        return option;
      }));
      if (!robots.some((item) => item.id === this.robot)) {
        this.robot = (robots.find((item) => item.status === "running") || robots[0] || { id: "" }).id;
        this.only = "";
        this.shape = "";
      }
      this.robots.value = this.robot;
      this.robots.hidden = robots.length < 2;
      if (!this.robot) {
        this.showEmpty(chart);
      }
    }
    if (this.robot) {
      this.read();
    }
  }

  showEmpty(chart) {
    this.shape = "";
    this.last = null;
    this.cells.clear();
    this.sections.clear();
    this.blocks.hidden = true;
    this.note.textContent = "";
    this.list.replaceChildren(emptyState(chart ? "No scheme works on the chart in front. Attach a robot of a " +
      "scheme to its symbol: the inspector shows the blocks of the scheme and what they hold." :
      "Open a chart with a robot of a scheme: the inspector shows the blocks of the scheme and what they hold.",
    [["Attach Robot…", () => runCommand("robots.attach"), true], ["Show Schemes", () => showSide("schemes")]]));
  }

  choose(id) {
    if (id && id !== this.robot && desk.instance(id)) {
      this.robot = id;
      this.only = "";
      this.shape = "";
      this.signature = "";
      this.last = null;
    }
    this.refresh();
  }

  async read() {
    if (this.busy) {
      return;
    }
    const id = this.robot;
    this.busy = true;
    try {
      const state = await desk.robotState(id);
      if (this.alive && id === this.robot) {
        this.show(state, "");
      }
    } catch (error) {
      if (this.alive && id === this.robot) {
        this.show(null, error.message);
      }
    } finally {
      this.busy = false;
    }
  }

  // NOTE: A server without the blocks in the state of a scheme still tells its outputs: the blocks are named
  // by them then.
  blocksOf(state) {
    if (Array.isArray(state.blocks) && state.blocks.length !== 0) {
      return state.blocks;
    }
    const names = [];
    for (const item of state.ports || []) {
      const name = item.port.split(".")[0];
      if (!names.includes(name)) {
        names.push(name);
      }
    }
    return names.map((name) => ({ name, class: "", conf: [], inputs: [] }));
  }

  show(state, failure) {
    const robot = desk.instance(this.robot);
    if (failure || !state) {
      this.note.textContent = `Not read: ${failure}`;
      this.note.classList.add("error");
      return;
    }
    this.last = state;
    this.note.classList.remove("error");
    this.note.textContent = state.ready ? `After the tick at ${inspectorClock(state.time)} UTC` :
      `${robot ? desk.instanceTitle(robot) : "The robot"} is not running`;
    this.note.title = state.ready ? new Date(state.time).toISOString().replace("T", " ").replace("Z", " UTC") : "";
    const blocks = this.blocksOf(state);
    const outputs = new Map();
    for (const item of state.ports || []) {
      const [name, , port] = item.port.split(".");
      outputs.set(name, [...(outputs.get(name) || []), port]);
    }
    const shape = JSON.stringify([this.robot, this.only, blocks, [...outputs]]);
    if (shape !== this.shape) {
      this.shape = shape;
      this.build(blocks, outputs);
    }
    const values = new Map((state.ports || []).map((item) => [item.port, item.value]));
    for (const cell of this.cells.values()) {
      const text = values.has(cell.port) ? inspectorValue(values.get(cell.port)) : "";
      if (cell.text !== text) {
        cell.text = text;
        cell.element.textContent = text;
        cell.element.title = values.has(cell.port) ? inspectorTip(cell.port, values.get(cell.port)) : "";
        cell.element.classList.toggle("none", text === "—");
      }
    }
  }

  // NOTE: The table is built again from the state read last: the next reading is up to a second away.
  reshape() {
    this.shape = "";
    if (this.last && this.robot) {
      this.show(this.last, "");
    }
  }

  variantOf(type) {
    for (const block of synapse.catalog || []) {
      const variant = block.variants.find((item) => item.type === type);
      if (variant) {
        return { block, variant };
      }
    }
    return null;
  }

  build(blocks, outputs) {
    hintCard.leave(this.list);
    this.cells.clear();
    this.sections.clear();
    const all = element("option", "", `All Blocks (${blocks.length})`);
    all.value = "";
    this.blocks.replaceChildren(all, ...blocks.map((block) => {
      const option = element("option", "", block.class ? `${block.name} · ${synapseShort(block.class)}` : block.name);
      option.value = block.name;
      return option;
    }));
    if (this.only && !blocks.some((block) => block.name === this.only)) {
      this.only = "";
    }
    this.blocks.value = this.only;
    this.blocks.hidden = false;
    const parts = [];
    for (const block of blocks) {
      if (this.only && block.name !== this.only) {
        continue;
      }
      parts.push(this.section(block, outputs.get(block.name) || []));
    }
    this.list.replaceChildren(...parts);
  }

  section(block, outputs) {
    const known = this.variantOf(block.class);
    const box = element("div", "inspector-block");
    box.dataset.block = block.name;
    const head = element("button", "inspector-head");
    head.type = "button";
    const chevron = element("span", "chevron");
    chevron.append(icon("chevron-right"));
    head.append(chevron);
    if (known) {
      head.append(blockIcon(known.block));
      hintCard.attach(head, () => blockHint(known.block, "Click folds the block."), "right");
    }
    head.append(element("span", "inspector-title", block.name),
      element("span", "inspector-class", block.class ? synapseShort(block.class) : ""));
    const rows = element("div", "inspector-rows");
    const folded = !this.only && this.folded.has(block.name);
    box.classList.toggle("folded", folded);
    rows.hidden = folded;
    head.addEventListener("click", () => {
      const hidden = !rows.hidden;
      rows.hidden = hidden;
      box.classList.toggle("folded", hidden);
      this.folded[hidden ? "add" : "delete"](block.name);
    });
    const types = (list) => new Map(((known && list) || []).map((item) => [item.name, item.type]));
    for (const item of block.conf || []) {
      rows.append(this.row("conf", item.name, null, inspectorValue(item.value), `${block.name}.Conf.${item.name}: ` +
        JSON.stringify(item.value)));
    }
    const sources = types(known && known.variant.in);
    for (const item of block.inputs || []) {
      const row = this.row("in", item.port, sources.get(item.port), "", "");
      const value = row.lastChild;
      if (item.from) {
        const [name, , port] = item.from.split(".");
        const link = element("button", "inspector-from", `${name}.${port}`);
        link.type = "button";
        link.title = `The input takes the output ${item.from}: click goes to the block ${name}`;
        link.addEventListener("click", () => this.reveal(name));
        const cell = element("span", "inspector-cell");
        value.append(link, cell);
        this.cells.set(`${block.name}.In.${item.port}`, { port: item.from, element: cell, text: null });
      } else {
        value.append(element("span", "inspector-cell none", "not linked"));
      }
      rows.append(row);
    }
    const results = types(known && known.variant.out);
    for (const port of outputs) {
      const row = this.row("out", port, results.get(port), "", "");
      const cell = element("span", "inspector-cell");
      row.lastChild.append(cell);
      this.cells.set(`${block.name}.Out.${port}`, { port: `${block.name}.Out.${port}`, element: cell, text: null });
      rows.append(row);
    }
    if (rows.childElementCount === 0) {
      rows.append(element("div", "inspector-row none", "No settings, inputs or outputs"));
    }
    box.append(head, rows);
    this.sections.set(block.name, box);
    return box;
  }

  // NOTE: A row is a name and a value. An input and an output carry the dot of their port in the color of its
  // type, as on the scheme: a ring for an input, a full dot for an output; a setting has none.
  row(kind, name, type, text, title) {
    const row = element("div", `inspector-row ${kind}`);
    const label = element("span", "inspector-name");
    if (kind !== "conf") {
      const dot = element("span", `inspector-dot ${kind}`);
      dot.style.setProperty("--tone", type ? synapseTone(type) : "var(--muted)");
      label.append(dot);
    }
    label.append(element("span", "inspector-label", name));
    label.title = kind === "conf" ? `Setting ${name}` : `${kind === "in" ? "Input" : "Output"} ${name}` +
      (type ? `: ${synapseShort(type)}` : "");
    const value = element("span", "inspector-value");
    if (kind === "conf") {
      value.textContent = text;
      value.title = title;
    }
    row.append(label, value);
    return row;
  }

  reveal(name) {
    if (this.only && this.only !== name) {
      this.setOnly("");
    }
    const box = this.sections.get(name);
    if (!box) {
      return;
    }
    this.folded.delete(name);
    box.classList.remove("folded");
    box.lastChild.hidden = false;
    box.scrollIntoView({ block: "nearest" });
    box.classList.add("flash");
    setTimeout(() => box.classList.remove("flash"), INSPECTOR_FLASH);
  }

  setOnly(name) {
    this.only = name;
    this.reshape();
  }

  foldAll(folded) {
    for (const [name, box] of this.sections) {
      this.folded[folded ? "add" : "delete"](name);
      box.classList.toggle("folded", folded);
      box.lastChild.hidden = folded;
    }
  }

  openScheme() {
    const robot = desk.instance(this.robot);
    if (!robot) {
      return;
    }
    const cut = robot.robot.indexOf(":");
    const [kind, name] = [robot.robot.slice(0, cut), robot.robot.slice(cut + 1)];
    const builtin = kind === "standard" ? synapse.standard.find((item) => item.key === name) : null;
    if (builtin) {
      openStandardScheme(builtin.name);
    } else if (kind === "scheme") {
      openScheme(name);
    }
  }

  dispose() {
    this.alive = false;
    clearInterval(this.timer);
    clearTimeout(this.first);
    hintCard.leave(this.list);
    this.stop.forEach((stop) => stop());
  }
}

let schemeShapes = false;

// NOTE: One shape of X6 serves every block: its drawing (the markup) and the places of its ports come with the block
// itself (schemeLook), as a gate, a tag, a pill and a card are drawn differently.
function registerSchemeShapes() {
  if (schemeShapes) {
    return;
  }
  schemeShapes = true;
  X6.Graph.registerNode("scheme-block", {
    inherit: "rect",
    markup: [{ tagName: "path", selector: "body", className: "scheme-block-body" }],
    attrs: { body: { refWidth: null, refHeight: null } },
    ports: {
      groups: {
        in: { position: "absolute", markup: [{ tagName: "circle", selector: "circle", className: "scheme-port" }],
          attrs: { circle: { r: 5, magnet: "passive" } },
          label: { position: { name: "right", args: { x: 10, y: 0 } } } },
        out: { position: "absolute", markup: [{ tagName: "circle", selector: "circle", className: "scheme-port" }],
          attrs: { circle: { r: 5, magnet: true }, text: { y: "0.3em" },
            value: { x: 19, y: -6, textAnchor: "start", text: "" } },
          label: { markup: { tagName: "g", children: [{ tagName: "text", selector: "text" },
            { tagName: "text", selector: "value", className: "scheme-port-value" }] },
          position: { name: "left", args: { x: -10, y: 0 } } } },
      },
    },
  }, true);
  X6.Graph.registerRouter("scheme", schemeRoute, true);
  X6.Graph.registerEdge("scheme-link", {
    inherit: "edge",
    markup: [
      { tagName: "path", selector: "wrap", groupSelector: "lines", className: "scheme-link-wrap" },
      { tagName: "path", selector: "line", groupSelector: "lines", className: "scheme-link-line" },
    ],
    attrs: {
      wrap: { connection: true, strokeWidth: 12, strokeLinejoin: "round", fill: "none", stroke: "transparent",
        cursor: "pointer" },
      line: { connection: true, strokeWidth: SCHEME_LINK_WIDTH.one, strokeLinejoin: "round", fill: "none",
        pointerEvents: "none", targetMarker: { name: "block", width: 7, height: 6 } },
    },
    // NOTE: The label of X6 sizes its box by a text named "label"; the pill of a type has its own size.
    defaultLabel: { attrs: {}, position: { distance: 0 } },
  }, true);
}

// NOTE: SVG text does not flow, so the texts of a block are measured on a canvas with the fonts of the page: the
// name after the title of a card, the values under the ports, what is cut with an ellipsis.
const schemeMeasure = { context: null, fonts: null };

function schemeTextWidth(text, font) {
  if (!schemeMeasure.context) {
    const style = getComputedStyle(document.body);
    const token = (name, fallback) => style.getPropertyValue(name).trim() || fallback;
    schemeMeasure.context = document.createElement("canvas").getContext("2d");
    schemeMeasure.fonts = {
      name: `400 ${token("--font-size-caption", "11px")} ${token("--mono", "monospace")}`,
      title: `600 ${token("--font-size-small", "12px")} ${token("--font", "sans-serif")}`,
      chip: `400 ${token("--font-size-caption", "11px")} ${token("--font", "sans-serif")}`,
    };
  }
  schemeMeasure.context.font = schemeMeasure.fonts[font];
  return schemeMeasure.context.measureText(text).width;
}

function schemeCut(text, font, width) {
  let result = text;
  while (result.length > 1 && schemeTextWidth(result, font) > width) {
    result = `${result.slice(0, -2)}…`;
  }
  return result;
}

function schemeHead(title, name, start, width) {
  const x = Math.round(start + schemeTextWidth(title, "title") + 6);
  return { x, text: schemeCut(name, "name", width - 10 - x) };
}

// NOTE: A pictogram is drawn in a box of 16 by 16; on a block it is moved to its place and, in the middle of a
// gate, made larger. Its path has absolute commands only (M, L, H, V, C, S, Z).
function schemeMove(path, dx, dy, scale = 1) {
  const round = (value) => String(Math.round(value * 100) / 100);
  return path.replace(/([MLHVCSZ])([^MLHVCSZ]*)/g, (all, command, text) => command + text.trim().split(/[ ,]+/)
    .filter(Boolean).map((number, index) => round(Number(number) * scale +
      (command === "H" || command !== "V" && index % 2 === 0 ? dx : dy))).join(" "));
}

function schemeCardPath(width, height, left, right) {
  const first = Math.min(left, height / 2);
  const second = Math.min(right, height / 2);
  return `M${first},0 H${width - second} A${second},${second} 0 0 1 ${width},${second} V${height - second} ` +
    `A${second},${second} 0 0 1 ${width - second},${height} H${first} A${first},${first} 0 0 1 0,${height - first} ` +
    `V${first} A${first},${first} 0 0 1 ${first},0 Z`;
}

function schemeHeadPath(width, left, right) {
  return `M1,${SCHEME_HEAD} V${left} A${left - 1},${left - 1} 0 0 1 ${left},1 H${width - right} ` +
    `A${right - 1},${right - 1} 0 0 1 ${width - 1},${right} V${SCHEME_HEAD} Z`;
}

function schemeShown(item, value) {
  return !(value === "" || value === 0 && item.default === 0);
}

// NOTE: The look of a block of a scheme: its kind (synapseKind), its size, its drawing and its ports.
// - A card has a head with the pictogram, the type and the name of the block, a row for every port, and under the
//   ports the values of its configuration, each one a text of its own that is changed in place by a click. A value
//   left at zero and an empty text are not shown (zero by default means "not set"). A sink is a card with a round
//   right side: nothing leaves it.
// - An operator is a gate (flat on the left, round on the right) with its sign in the middle; a source is a tag
//   that points to its output; a constant is a pill with its value. Their name and values stand under the shape.
// The markup of a block is the same for all its variants and values, so a block that changes (its type by a link,
// a value, its name) only takes the new attributes (SchemeView.relook).
function schemeLook(record) {
  const block = synapse.block(record.block);
  const variant = block ? synapse.variant(block, record.type) || block.variants[0] : null;
  const open = !!block && synapseGeneric(block) && !record.type;
  const conf = Object.assign({}, variant ? synapseDefaults(variant) : {}, record.conf || {});
  const inputs = variant ? variant.in : [];
  const outputs = variant ? variant.out : [];
  const kind = block && schemeOptions.shapes ? synapseKind(block) : "card";
  const tone = block ? synapseGroup(block.group).tone : "var(--error-color)";
  const title = block ? synapseTitle(block, record.type) : record.block;
  const sign = block ? synapseIcon(block) : { text: "?" };
  const fields = block ? block.variants.reduce((result, item) => item.conf.length > result.length ? item.conf : result,
    variant.conf) : [];
  const markup = [{ tagName: "path", selector: "body", className: kind === "card" || kind === "sink" ?
    "scheme-block-body" : "scheme-block-body compact" }];
  const attrs = { body: { filter: SCHEME_SHADOW, style: `--tone: ${tone}` } };
  const ports = [];
  const port = (group, item, x, y, label) => {
    const type = open ? synapseOpenType(variant, item.type) : item.type;
    ports.push({ id: `${group}:${item.name}`, group, args: { x, y }, data: { type, optional: !!item.optional },
      attrs: { circle: { style: { fill: synapseTone(type) } }, text: { text: label ? item.name : "" } } });
  };
  const chip = (index, item, text, x, y, anchor) => {
    attrs[`conf${index}`] = { text, refX: x, refY: y, textAnchor: anchor, textVerticalAnchor: "top",
      display: text ? "inline" : "none", "data-conf": item.name };
  };
  const value = (item) => conf[item.name] !== undefined ? conf[item.name] : item.default;
  fields.forEach((item, index) => {
    markup.push({ tagName: "text", selector: `conf${index}`, className: "scheme-block-conf" });
    attrs[`conf${index}`] = { text: "", display: "none", "data-conf": item.name };
  });
  const result = { kind, title, markup, attrs, ports, width: SCHEME_WIDTH, height: 0 };
  if (kind === "card" || kind === "sink") {
    const right = kind === "sink" ? SCHEME_SINK_RADIUS : SCHEME_RADIUS;
    const rows = Math.max(inputs.length, outputs.length, 1);
    const foot = SCHEME_HEAD + rows * SCHEME_ROW;
    let x = 10;
    let line = 0;
    (variant ? variant.conf : []).forEach((item, index) => {
      if (!schemeShown(item, value(item))) {
        return;
      }
      const text = schemeCut(`${item.name} ${value(item)}`, "chip", SCHEME_WIDTH - 20);
      const width = schemeTextWidth(text, "chip");
      if (x !== 10 && x + width > SCHEME_WIDTH - 10) {
        x = 10;
        line++;
      }
      chip(index, item, text, Math.round(x), foot + 2 + line * SCHEME_LINE, "start");
      x += width + SCHEME_CHIP_GAP;
    });
    const lines = !variant ? 1 : x === 10 && line === 0 ? 0 : line + 1;
    const start = SCHEME_GAP + SCHEME_GLYPH + 6;
    const head = schemeHead(title, record.id, start, SCHEME_WIDTH - (right - SCHEME_RADIUS));
    result.height = foot + (lines ? lines * SCHEME_LINE + SCHEME_GAP + 2 : SCHEME_GAP);
    markup.splice(1, 0, { tagName: "path", selector: "head", className: "scheme-block-head" },
      { tagName: "line", selector: "rule", className: "scheme-block-rule" },
      sign.path ? { tagName: "path", selector: "glyph", className: "scheme-block-glyph" } :
        { tagName: "text", selector: "glyph", className: "scheme-block-sign" },
      { tagName: "text", selector: "title", className: "scheme-block-title" },
      { tagName: "text", selector: "name", className: "scheme-block-name" },
      { tagName: "text", selector: "note", className: "scheme-block-conf" });
    attrs.body.d = schemeCardPath(SCHEME_WIDTH, result.height, SCHEME_RADIUS, right);
    attrs.head = { d: schemeHeadPath(SCHEME_WIDTH, SCHEME_RADIUS, right), style: { fill: tone } };
    attrs.rule = { x1: 0, y1: SCHEME_HEAD, x2: SCHEME_WIDTH, y2: SCHEME_HEAD };
    attrs.glyph = sign.path ? { d: schemeMove(sign.path, SCHEME_GAP, (SCHEME_HEAD - SCHEME_GLYPH) / 2) } :
      { text: sign.text, refX: SCHEME_GAP + SCHEME_GLYPH / 2, refY: SCHEME_HEAD / 2, textAnchor: "middle",
        textVerticalAnchor: "middle" };
    attrs.title = { text: title, refX: start, refY: SCHEME_HEAD / 2, textAnchor: "start",
      textVerticalAnchor: "middle" };
    attrs.name = { text: head.text, refX: head.x, refY: SCHEME_HEAD / 2, textAnchor: "start",
      textVerticalAnchor: "middle", "data-edit": "name" };
    attrs.note = { text: variant ? "" : "missing block", refX: 10, refY: foot + 2, textAnchor: "start",
      textVerticalAnchor: "top",
      display: variant ? "none" : "inline" };
    inputs.forEach((item, index) => port("in", item, 0, SCHEME_HEAD + SCHEME_ROW * index + SCHEME_ROW / 2, true));
    outputs.forEach((item, index) => port("out", item, SCHEME_WIDTH,
      SCHEME_HEAD + SCHEME_ROW * index + SCHEME_ROW / 2, true));
    return result;
  }
  const size = kind === "operator" ? SCHEME_OPERATOR : kind === "source" ? SCHEME_SOURCE : SCHEME_CONST;
  const middle = kind === "source" ? (size.width - size.tip) / 2 : size.width / 2;
  const half = size.height / 2;
  let lines = 1;
  result.width = size.width;
  markup.push({ tagName: "text", selector: "title", className: kind === "source" ? "scheme-block-title" :
    "scheme-block-title hidden" }, { tagName: "text", selector: "name", className: "scheme-block-name" });
  attrs.title = { text: title, refX: SCHEME_GAP + SCHEME_GLYPH + 6, refY: half, textAnchor: "start",
    textVerticalAnchor: "middle" };
  attrs.name = { text: schemeCut(record.id, "name", size.width + 24), refX: middle, refY: size.height + 4,
    textAnchor: "middle", textVerticalAnchor: "top", "data-edit": "name" };
  if (kind === "operator") {
    // NOTE: A gate whose only value is a choice (the function of math.Function) shows the choice as its sign.
    const choice = variant.conf.length === 1 && variant.conf[0].choices ? variant.conf[0] : null;
    const center = size.width / 2 + 10;
    attrs.body.d = `M6,0 H${size.width - half} A${half},${half} 0 0 1 ${size.width - half},${size.height} H6 ` +
      `A6,6 0 0 1 0,${size.height - 6} V6 A6,6 0 0 1 6,0 Z`;
    if (choice) {
      markup.find((item) => item.selector === "conf0").className = "scheme-block-symbol long";
      chip(0, choice, String(value(choice)), center, half, "middle");
      attrs.conf0.textVerticalAnchor = "middle";
    } else if (sign.path) {
      markup.push({ tagName: "path", selector: "glyph", className: "scheme-block-glyph large" });
      attrs.glyph = { d: schemeMove(sign.path, center - 12, half - 12, 1.5) };
    } else {
      markup.push({ tagName: "text", selector: "symbol", className: sign.text.length > 2 ?
        "scheme-block-symbol long" : "scheme-block-symbol" });
      attrs.symbol = { text: sign.text, refX: center, refY: half, textAnchor: "middle",
        textVerticalAnchor: "middle" };
    }
    (choice ? [] : variant.conf).forEach((item, index) => {
      if (schemeShown(item, value(item))) {
        chip(index, item, schemeCut(`${item.name} ${value(item)}`, "chip", size.width + 24), middle,
          size.height + 4 + lines * SCHEME_LINE, "middle");
        lines++;
      }
    });
    inputs.forEach((item, index) => port("in", item, 0, inputs.length === 1 ? half :
      Math.round(size.height * (index + 1) / (inputs.length + 1) + (index === 0 ? -2 : 2)), true));
  } else if (kind === "source") {
    attrs.body.d = `M5,0 H${size.width - size.tip} L${size.width},${half} L${size.width - size.tip},${size.height} ` +
      `H5 A5,5 0 0 1 0,${size.height - 5} V5 A5,5 0 0 1 5,0 Z`;
    markup.push(sign.path ? { tagName: "path", selector: "glyph", className: "scheme-block-glyph" } :
      { tagName: "text", selector: "glyph", className: "scheme-block-sign" });
    attrs.glyph = sign.path ? { d: schemeMove(sign.path, SCHEME_GAP, half - SCHEME_GLYPH / 2) } :
      { text: sign.text, refX: SCHEME_GAP + SCHEME_GLYPH / 2, refY: half, textAnchor: "middle",
        textVerticalAnchor: "middle" };
    variant.conf.forEach((item, index) => {
      if (schemeShown(item, value(item))) {
        chip(index, item, schemeCut(`${item.name} ${value(item)}`, "chip", size.width + 24), middle,
          size.height + 4 + lines * SCHEME_LINE, "middle");
        lines++;
      }
    });
  } else {
    attrs.body.d = `M${half},0 H${size.width - half} A${half},${half} 0 0 1 ${size.width - half},${size.height} ` +
      `H${half} A${half},${half} 0 0 1 ${half},0 Z`;
    markup.find((item) => item.selector === "conf0").className = "scheme-block-symbol value";
    chip(0, variant.conf[0], schemeCut(String(value(variant.conf[0])), "title", size.width - 20), middle, half,
      "middle");
    attrs.conf0.textVerticalAnchor = "middle";
  }
  outputs.forEach((item) => port("out", item, size.width, half, false));
  result.height = size.height + 4 + lines * SCHEME_LINE + 2;
  return result;
}

function schemeNumber(value) {
  return Number.isInteger(value) ? String(value) : String(Number(value.toPrecision(6)));
}

// NOTE: A value on an output of a watched robot is cut to a few letters next to the port: a number as it is,
// an array as [its length] and its last value, a tick by its bid and ask, a wave by its amplitude and period,
// a position by its side, volume and price. The tooltip of the value has all of it. null is not a number.
function schemeValue(value) {
  if (value === null || value === undefined) {
    return "—";
  } else if (typeof value === "number") {
    return schemeNumber(value);
  } else if (typeof value === "boolean") {
    return value ? "yes" : "no";
  } else if (typeof value === "string") {
    return value.length > SCHEME_VALUE_LETTERS ? `${value.slice(0, SCHEME_VALUE_LETTERS - 1)}…` : value;
  } else if ("capacity" in value) {
    return value.last === null ? `[${value.length}]` : `[${value.length}] ${schemeValue(value.last)}`;
  } else if ("Ticket" in value && "Side" in value) {
    return value.Side === 0 ? "flat" : `${value.Side > 0 ? "buy" : "sell"} ${schemeNumber(value.Volume)} @ ` +
      schemeNumber(value.Open);
  } else if (value.Price && typeof value.Price === "object") {
    return `${schemeValue(value.Price.Bid)}/${schemeValue(value.Price.Ask)}`;
  } else if ("Price" in value) {
    return schemeValue(value.Price);
  } else if ("Period" in value && "Value" in value) {
    return `${schemeValue(value.Value)} · ${schemeValue(value.Period)} s`;
  } else if ("Above" in value && "Below" in value) {
    return value.On ? `+${schemeValue(value.Above)} −${schemeValue(value.Below)}` : "off";
  } else if ("Samples" in value) {
    return schemeValue(value.Samples);
  } else if ("Title" in value) {
    return schemeValue(value.Title);
  } else if ("length" in value) {
    return `[${value.length}]`;
  }
  const first = Object.entries(value).find(([, item]) => typeof item === "number");
  return first ? `${first[0]} ${schemeNumber(first[1])}` : "{…}";
}

function schemeTip(name, value) {
  const text = JSON.stringify(value);
  return `${name}: ${text.length > SCHEME_TIP_LETTERS ? `${text.slice(0, SCHEME_TIP_LETTERS - 1)}…` : text}`;
}

// NOTE: The router of links. A link leaves its output, turns on a trunk and comes into its input, and the trunk
// stands in the middle of the free gap, so both ends are straight for the same length. A link that has no
// such way (over blocks of other columns, backwards) takes a detour: a trunk in a gap after its output, a
// channel free of blocks, a trunk in a gap before its input. Trunks and channels of different outputs that
// would lie on each other take lanes SCHEME_LANE apart (SchemeView.planRoutes). A link with no detour either
// goes by the router manhattan of X6.
function schemeRoute(vertices, args, view) {
  const source = view.sourceAnchor;
  const target = view.targetAnchor;
  const owner = schemeViews.get(view.graph);
  const route = owner ? owner.route(view.cell) : undefined;
  if (route && typeof route === "object") {
    return [{ x: route.first, y: source.y }, { x: route.first, y: route.y }, { x: route.last, y: route.y },
      { x: route.last, y: target.y }];
  } else if (route === null || route === undefined && target.x - source.x < 2 * SCHEME_CLEAR) {
    return X6.routerRegistry.get("manhattan").call(view, vertices, SCHEME_DETOUR, view);
  } else if (Math.abs(source.y - target.y) < 1) {
    return [];
  }
  const x = route === undefined ? (source.x + target.x) / 2 : route;
  return [{ x, y: source.y }, { x, y: target.y }];
}

// NOTE: The places of a pill beside the run of a link, `reach` from its middle line: on both sides of every straight
// piece, a step apart along it. `at` is the way from the output to the place, `anchor` the point of the link there.
function schemeLabelSpots(points, width, height, reach) {
  const spots = [];
  let passed = 0;
  for (let index = 1; index < points.length; index++) {
    const first = points[index - 1];
    const second = points[index];
    const flat = Math.abs(second.y - first.y) < 1;
    const length = Math.hypot(second.x - first.x, second.y - first.y);
    if (length >= 1 && (flat || Math.abs(second.x - first.x) < 1)) {
      const along = (flat ? width : height) / 2 + SCHEME_LABEL.pad;
      const across = (flat ? height : width) / 2 + reach;
      const count = length > 2 * along ? Math.floor((length - 2 * along) / SCHEME_LABEL.step) + 1 : 1;
      for (let step = 0; step < count; step++) {
        const run = count > 1 || length > 2 * along ? along + step * SCHEME_LABEL.step : length / 2;
        const anchor = { x: first.x + (second.x - first.x) * run / length,
          y: first.y + (second.y - first.y) * run / length };
        for (const side of [-1, 1]) {
          spots.push({ x: anchor.x + (flat ? 0 : side * across), y: anchor.y + (flat ? side * across : 0), anchor,
            at: passed + run });
        }
      }
    }
    passed += length;
  }
  return spots;
}

function schemeLabelMeets(box, left, top, right, bottom) {
  return left < box.right && box.left < right && top < box.bottom && box.top < bottom;
}

// NOTE: A place is free when the pill lies on no link, no block and no other pill, and its leader crosses no block,
// no pill and no link of another output. A block is wider for a pill (`core` is the block itself) than for a leader.
function schemeLabelFree(spot, width, height, net, lines, boxes) {
  const clear = SCHEME_LABEL.clear;
  const pill = { left: spot.x - width / 2 - clear, top: spot.y - height / 2 - clear,
    right: spot.x + width / 2 + clear, bottom: spot.y + height / 2 + clear };
  const tail = { left: Math.min(spot.x, spot.anchor.x) - 1, top: Math.min(spot.y, spot.anchor.y) - 1,
    right: Math.max(spot.x, spot.anchor.x) + 1, bottom: Math.max(spot.y, spot.anchor.y) + 1 };
  return boxes.every((box) => !schemeLabelMeets(box, pill.left, pill.top, pill.right, pill.bottom) &&
    !schemeLabelMeets(box.core || box, tail.left, tail.top, tail.right, tail.bottom)) &&
    lines.every((line) => !schemeLabelMeets(line, pill.left, pill.top, pill.right, pill.bottom) &&
      (line.net === net || !schemeLabelMeets(line, tail.left, tail.top, tail.right, tail.bottom)));
}

// NOTE: The straight ends of a link are SCHEME_STUB long, or half of a narrower gap: an input just right of
// the output still takes one trunk in the middle between them.
function schemeStub(source, target) {
  return Math.min(SCHEME_STUB, (target.x - source.x) / 2);
}

// NOTE: An axis-aligned segment is free when it passes no block nearer than SCHEME_CLEAR; the block of its own
// end is skipped.
function schemeFree(boxes, first, second, skip) {
  const left = Math.min(first.x, second.x);
  const right = Math.max(first.x, second.x);
  const top = Math.min(first.y, second.y);
  const bottom = Math.max(first.y, second.y);
  return boxes.every((box) => box.id === skip || right <= box.x - SCHEME_CLEAR ||
    left >= box.x + box.width + SCHEME_CLEAR || bottom <= box.y - SCHEME_CLEAR ||
    top >= box.y + box.height + SCHEME_CLEAR);
}

function schemeClear(source, target, x, boxes, ends) {
  return schemeFree(boxes, source, { x, y: source.y }, ends.source) &&
    schemeFree(boxes, { x, y: target.y }, target, ends.target) &&
    schemeFree(boxes, { x, y: source.y }, { x, y: target.y });
}

// NOTE: The trunk is the middle of the way when it is clear, else the middle of the nearest free stretch
// between blocks; null when no single trunk leads around the blocks.
function schemeTrunk(source, target, boxes, ends) {
  if (target.x - source.x < 2 * SCHEME_CLEAR) {
    return null;
  }
  const low = source.x + schemeStub(source, target);
  const high = target.x - schemeStub(source, target);
  const middle = (source.x + target.x) / 2;
  const candidates = [middle, low, high];
  const spans = boxes.map((box) => [box.x - SCHEME_CLEAR, box.x + box.width + SCHEME_CLEAR])
    .filter(([left, right]) => right > low && left < high).sort((first, second) => first[0] - second[0]);
  let from = low;
  for (const [left, right] of spans) {
    if (left > from) {
      candidates.push((from + Math.min(left, high)) / 2);
    }
    from = Math.max(from, right);
  }
  if (from < high) {
    candidates.push((from + high) / 2);
  }
  candidates.sort((first, second) => Math.abs(first - middle) - Math.abs(second - middle));
  const found = candidates.find((x) => schemeClear(source, target, x, boxes, ends));
  return found === undefined ? null : found;
}

// NOTE: The free stretches between the spans from low to high, the outer two open to the infinity.
function schemeStretches(spans) {
  const result = [];
  let from = -Infinity;
  for (const [low, high] of [...spans].sort((first, second) => first[0] - second[0])) {
    if (low > from) {
      result.push({ low: from, high: low });
    }
    from = Math.max(from, high);
  }
  result.push({ low: from, high: Infinity });
  return result;
}

// NOTE: The place of a lane in a stretch: its middle, or a lane off its edge when it is open.
function schemeMiddle(stretch, fallback) {
  if (Number.isFinite(stretch.low) && Number.isFinite(stretch.high)) {
    return (stretch.low + stretch.high) / 2;
  } else if (Number.isFinite(stretch.low)) {
    return stretch.low + SCHEME_LANE;
  } else if (Number.isFinite(stretch.high)) {
    return stretch.high - SCHEME_LANE;
  }
  return fallback;
}

// NOTE: The gaps a detour may turn in: gaps between the columns of blocks first, then the sides of every block,
// nearest to the end first; the stub of the end must be free.
function schemeTurns(end, toward, boxes, skip) {
  const gaps = schemeStretches(boxes.map((box) => [box.x - SCHEME_CLEAR, box.x + box.width + SCHEME_CLEAR]))
    .map((stretch) => Object.assign({ x: schemeMiddle(stretch, end.x + toward * SCHEME_COLUMN_GAP / 2) },
      stretch));
  const sides = boxes.flatMap((box) => [box.x - SCHEME_CLEAR - SCHEME_LANE / 2,
    box.x + box.width + SCHEME_CLEAR + SCHEME_LANE / 2]).map((x) => ({ x, low: x, high: x }));
  const distance = (turn) => (turn.x - end.x) * toward;
  return [...gaps, ...sides].filter((turn) => distance(turn) >= SCHEME_STUB &&
    schemeFree(boxes, end, { x: turn.x, y: end.y }, skip))
    .sort((first, second) => (first.low === first.high) - (second.low === second.high) ||
      distance(first) - distance(second)).slice(0, SCHEME_TURNS)
    .map((turn) => Object.assign(turn, toward > 0 ? { low: Math.max(turn.low, end.x + SCHEME_STUB) } :
      { high: Math.min(turn.high, end.x - SCHEME_STUB) }));
}

// NOTE: The shortest detour over the nearest gaps and every channel between the blocks they pass; null when
// no detour is free.
function schemeDetour(source, target, boxes, ends) {
  let best = null;
  for (const first of schemeTurns(source, 1, boxes, ends.source)) {
    for (const last of schemeTurns(target, -1, boxes, ends.target)) {
      const left = Math.min(first.x, last.x);
      const right = Math.max(first.x, last.x);
      const channels = schemeStretches(boxes.filter((box) => box.x - SCHEME_CLEAR < right &&
        box.x + box.width + SCHEME_CLEAR > left).map((box) => [box.y - SCHEME_CLEAR,
        box.y + box.height + SCHEME_CLEAR]));
      for (const channel of channels) {
        const top = Math.min(source.y, target.y);
        const bottom = Math.max(source.y, target.y);
        const margin = Math.min(SCHEME_LANE / 2, (channel.high - channel.low) / 2);
        const y = Math.min(channel.high - margin, Math.max(channel.low + margin,
          Math.min(bottom, Math.max(top, schemeMiddle(channel, (top + bottom) / 2)))));
        const cost = Math.abs(first.x - source.x) + Math.abs(y - source.y) + Math.abs(last.x - first.x) +
          Math.abs(target.y - y) + Math.abs(target.x - last.x) + (first.low === first.high) * SCHEME_LANE +
          (last.low === last.high) * SCHEME_LANE;
        if ((!best || cost < best.cost) && schemeFree(boxes, { x: first.x, y: source.y }, { x: first.x, y }) &&
          schemeFree(boxes, { x: first.x, y }, { x: last.x, y }) &&
          schemeFree(boxes, { x: last.x, y }, { x: last.x, y: target.y })) {
          best = { cost, first, last, y, channel };
        }
      }
    }
  }
  return best;
}

// NOTE: A trunk is a vertical run of one output with stubs: horizontal runs from a fixed end (x, y) to the lane.
// Channels are trunks too, turned by 90 degrees.
function schemeLaneCrossings(trunks, lanes) {
  let count = 0;
  trunks.forEach((first, one) => trunks.forEach((second, other) => {
    const x = lanes[other];
    if (one === other) {
      return;
    }
    for (const stub of first.stubs) {
      if (x > Math.min(stub.x, lanes[one]) && x < Math.max(stub.x, lanes[one]) && stub.y > second.top &&
        stub.y < second.bottom) {
        count++;
      }
    }
  }));
  return count;
}

function schemePermutations(items) {
  if (items.length <= 1) {
    return [items];
  }
  return items.flatMap((item, index) => schemePermutations([...items.slice(0, index), ...items.slice(index + 1)])
    .map((rest) => [item, ...rest]));
}

// NOTE: A run of an output joins the trunk of the same output that would lie on it, else starts a trunk.
function schemeJoin(trunks, net, x, low, high, stubs) {
  let trunk = trunks.find((item) => item.net === net && Math.abs(item.x - x) < SCHEME_LANE);
  if (!trunk) {
    trunk = { net, x, low, high, stubs: [], top: Infinity, bottom: -Infinity, lane: x };
    trunks.push(trunk);
  }
  trunk.low = Math.max(trunk.low, low);
  trunk.high = Math.min(trunk.high, high);
  for (const stub of stubs) {
    if (!trunk.stubs.some((item) => item.x === stub.x && item.y === stub.y)) {
      trunk.stubs.push(stub);
    }
    trunk.top = Math.min(trunk.top, stub.y);
    trunk.bottom = Math.max(trunk.bottom, stub.y);
  }
  return trunk;
}

// NOTE: Trunks that would lie on each other form a cluster; it gets lanes around its middle in the order
// with the fewest crossings (all orders up to 6 trunks, else top to bottom by the outputs).
function schemeLanes(trunks) {
  const groups = trunks.map((trunk, index) => index);
  const root = (index) => groups[index] === index ? index : (groups[index] = root(groups[index]));
  trunks.forEach((first, one) => trunks.forEach((second, other) => {
    if (one < other && Math.abs(first.x - second.x) < SCHEME_LANE && first.top < second.bottom + SCHEME_LANE / 2 &&
      second.top < first.bottom + SCHEME_LANE / 2) {
      groups[root(one)] = root(other);
    }
  }));
  const clusters = new Map();
  trunks.forEach((trunk, index) => {
    const key = root(index);
    clusters.set(key, [...(clusters.get(key) || []), trunk]);
  });
  for (const cluster of clusters.values()) {
    cluster.sort((first, second) => first.stubs[0].y - second.stubs[0].y);
    const count = cluster.length;
    const low = Math.max(...cluster.map((trunk) => trunk.low));
    const high = Math.min(...cluster.map((trunk) => trunk.high));
    const step = count > 1 && high > low ? Math.min(SCHEME_LANE, (high - low) / (count - 1)) : SCHEME_LANE;
    const half = step * (count - 1) / 2;
    const middle = cluster.reduce((sum, trunk) => sum + trunk.x, 0) / count;
    const center = high - low >= 2 * half ? Math.min(high - half, Math.max(low + half, middle)) : middle;
    const lanes = cluster.map((trunk, index) => center + (index - (count - 1) / 2) * step);
    let best = { order: cluster, count: schemeLaneCrossings(cluster, lanes) };
    const orders = count <= 6 ? schemePermutations(cluster) : [];
    for (const order of orders) {
      const crossings = schemeLaneCrossings(order, lanes);
      if (crossings < best.count) {
        best = { order, count: crossings };
      }
    }
    best.order.forEach((trunk, index) => {
      trunk.lane = lanes[index];
    });
  }
}

function schemeMedian(values) {
  const sorted = [...values].sort((first, second) => first - second);
  const middle = sorted.length >> 1;
  return sorted.length % 2 ? sorted[middle] : (sorted[middle - 1] + sorted[middle]) / 2;
}

function schemeRandom(seed) {
  let state = seed;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let value = Math.imul(state ^ (state >>> 15), 1 | state);
    value = (value + Math.imul(value ^ (value >>> 7), 61 | value)) ^ value;
    return ((value ^ (value >>> 14)) >>> 0) / 4294967296;
  };
}

// NOTE: Places the column in its order as near to the wanted tops as it can, keeping the gaps: an isotonic
// regression (pool adjacent violators) of the wanted tops less the room the blocks above take.
function schemeSettle(layer, wanted) {
  const offsets = [];
  layer.forEach((item, index) => {
    const above = layer[index - 1];
    offsets.push(index === 0 ? 0 : offsets[index - 1] + above.height + schemeGap(above, item));
  });
  const pools = [];
  layer.forEach((item, index) => {
    let pool = { value: wanted[index].value - offsets[index], weight: wanted[index].weight, count: 1 };
    while (pools.length && pools[pools.length - 1].value > pool.value) {
      const last = pools.pop();
      const weight = last.weight + pool.weight;
      pool = { value: (last.value * last.weight + pool.value * pool.weight) / weight, weight,
        count: last.count + pool.count };
    }
    pools.push(pool);
  });
  let index = 0;
  for (const pool of pools) {
    for (let count = 0; count < pool.count; count++, index++) {
      layer[index].y = pool.value + offsets[index];
    }
  }
}

function schemeGap(upper, lower) {
  return upper.block && lower.block ? SCHEME_BLOCK_GAP : SCHEME_DUMMY_GAP;
}

// NOTE: Arrange is a layered layout that knows ports. dagre gives the columns; the order of the blocks in a
// column is searched from several starts by barycenters of port positions and swaps of neighbors, and the
// order with the fewest crossings is kept. Then every block moves as near as it can to the ports it is
// linked to. A link over several columns holds a dummy in every column it passes, so the blocks leave it
// a way.
function schemeLayout(blocks, links) {
  const graph = new dagre.graphlib.Graph();
  graph.setGraph({ rankdir: "LR", nodesep: SCHEME_BLOCK_GAP, ranksep: SCHEME_COLUMN_GAP });
  graph.setDefaultEdgeLabel(() => ({}));
  for (const block of blocks) {
    graph.setNode(block.id, { width: block.width, height: block.height });
  }
  for (const link of links) {
    graph.setEdge(link.source, link.target);
  }
  dagre.layout(graph);
  const columns = [...new Set(blocks.map((block) => Math.round(graph.node(block.id).x)))]
    .sort((first, second) => first - second);
  const items = new Map();
  const layers = columns.map(() => []);
  for (const block of blocks) {
    const place = graph.node(block.id);
    const item = { id: block.id, block, rank: columns.indexOf(Math.round(place.x)), height: block.height,
      y: place.y - block.height / 2, weight: 1, ins: [], outs: [], index: 0 };
    items.set(block.id, item);
    layers[item.rank].push(item);
  }
  links.forEach((link, number) => {
    const source = items.get(link.source);
    const target = items.get(link.target);
    if (!source || !target || target.rank <= source.rank) {
      return;
    }
    const start = source.block.outs.get(link.sourcePort) ?? source.height / 2;
    const end = target.block.ins.get(link.targetPort) ?? target.height / 2;
    let from = source;
    let offset = start;
    for (let rank = source.rank + 1; rank <= target.rank; rank++) {
      const share = (rank - source.rank) / (target.rank - source.rank);
      const to = rank === target.rank ? target : { id: `~${number}:${rank}`, block: null, rank, height: 0,
        y: source.y + start + (target.y + end - source.y - start) * share, weight: SCHEME_DUMMY_WEIGHT, ins: [],
        outs: [], index: 0 };
      if (!to.block) {
        layers[rank].push(to);
      }
      const segment = { from, fromOffset: offset, to, toOffset: rank === target.rank ? end : 0 };
      from.outs.push(segment);
      to.ins.push(segment);
      from = to;
      offset = 0;
    }
  });
  const number = (layer) => layer.forEach((item, index) => {
    item.index = index;
  });
  const share = (item, offset) => item.height > 0 ? offset / item.height : 0.5;
  const spot = (item, offset) => item.index + share(item, offset);
  const crossings = (rank) => {
    const segments = layers[rank].flatMap((item) => item.outs);
    let count = 0;
    segments.forEach((first, one) => segments.slice(one + 1).forEach((second) => {
      if ((spot(first.from, first.fromOffset) - spot(second.from, second.fromOffset)) *
        (spot(first.to, first.toOffset) - spot(second.to, second.toOffset)) < 0) {
        count++;
      }
    }));
    return count;
  };
  const near = (rank) => (rank > 0 ? crossings(rank - 1) : 0) + (rank + 1 < layers.length ? crossings(rank) : 0);
  const total = () => layers.slice(0, -1).reduce((sum, layer, rank) => sum + crossings(rank), 0);
  const sweep = (down) => {
    const ranks = layers.map((layer, rank) => rank);
    for (const rank of down ? ranks.slice(1) : ranks.slice(0, -1).reverse()) {
      const layer = layers[rank];
      const keys = new Map(layer.map((item) => {
        const segments = down ? item.ins : item.outs;
        const values = segments.map((segment) => down ? spot(segment.from, segment.fromOffset) -
          share(item, segment.toOffset) : spot(segment.to, segment.toOffset) - share(item, segment.fromOffset));
        return [item, values.length ? values.reduce((sum, value) => sum + value, 0) / values.length : item.index];
      }));
      layer.sort((first, second) => keys.get(first) - keys.get(second) || first.index - second.index);
      number(layer);
    }
  };
  const transpose = () => {
    for (let pass = 0, better = true; better && pass < SCHEME_PASSES; pass++) {
      better = false;
      layers.forEach((layer, rank) => {
        for (let index = 0; index + 1 < layer.length; index++) {
          const before = near(rank);
          [layer[index], layer[index + 1]] = [layer[index + 1], layer[index]];
          number(layer);
          if (near(rank) < before) {
            better = true;
          } else {
            [layer[index], layer[index + 1]] = [layer[index + 1], layer[index]];
            number(layer);
          }
        }
      });
    }
  };
  layers.forEach((layer) => {
    layer.sort((first, second) => first.y - second.y);
    number(layer);
  });
  const first = layers.map((layer) => [...layer]);
  const random = schemeRandom(7);
  let best = null;
  for (let start = 0; start < SCHEME_STARTS && (!best || best.count > 0); start++) {
    layers.forEach((layer, rank) => {
      layer.splice(0, layer.length, ...first[rank]);
      if (start === 2) {
        layer.reverse();
      }
      for (let index = layer.length - 1; start > 2 && index > 0; index--) {
        const other = Math.floor(random() * (index + 1));
        [layer[index], layer[other]] = [layer[other], layer[index]];
      }
      number(layer);
    });
    for (let pass = 0; start > 0 && pass < SCHEME_PASSES / 2; pass++) {
      sweep(true);
      sweep(false);
    }
    transpose();
    const count = total();
    if (!best || count < best.count) {
      best = { count, layers: layers.map((layer) => [...layer]) };
    }
  }
  best.layers.forEach((layer, rank) => {
    layers[rank] = layer;
    number(layer);
  });
  for (const layer of layers) {
    layer.forEach((item, index) => {
      item.y = index === 0 ? 0 : layer[index - 1].y + layer[index - 1].height + schemeGap(layer[index - 1], item);
    });
  }
  const pull = (rank, down, up) => {
    const layer = layers[rank];
    schemeSettle(layer, layer.map((item) => {
      const values = [...(down ? item.ins.map((segment) => segment.from.y + segment.fromOffset - segment.toOffset) :
        []), ...(up ? item.outs.map((segment) => segment.to.y + segment.toOffset - segment.fromOffset) : [])];
      return values.length ? { value: schemeMedian(values), weight: item.weight } : { value: item.y, weight: 0.01 };
    }));
  };
  for (let pass = 0; pass < SCHEME_PASSES; pass++) {
    layers.forEach((layer, rank) => rank > 0 && pull(rank, true, false));
    layers.map((layer, rank) => rank).reverse().forEach((rank) => rank + 1 < layers.length && pull(rank, false, true));
  }
  for (let pass = 0; pass < SCHEME_PASSES / 3; pass++) {
    layers.forEach((layer, rank) => pull(rank, true, true));
  }
  for (const item of items.values()) {
    item.y = Math.round(item.y);
  }
  for (const layer of layers) {
    layer.forEach((item, index) => {
      for (const segment of item.block ? item.ins : []) {
        const shift = segment.from.y + segment.fromOffset - item.y - segment.toOffset;
        const above = layer[index - 1];
        const below = layer[index + 1];
        if (shift !== 0 && Math.abs(shift) <= 3 && segment.from.block &&
          (!above || item.y + shift >= above.y + above.height + schemeGap(above, item) - 3) &&
          (!below || item.y + shift + item.height <= below.y - schemeGap(item, below) + 3)) {
          item.y += shift;
          break;
        }
      }
    });
  }
  // NOTE: A column is as wide as its widest block; a narrower one (a gate, a tag) stands in its middle.
  const top = Math.min(...[...items.values()].map((item) => item.y));
  const widths = columns.map(() => 0);
  for (const item of items.values()) {
    widths[item.rank] = Math.max(widths[item.rank], item.block.width);
  }
  const lefts = widths.map((width, rank) => widths.slice(0, rank).reduce((sum, other) =>
    sum + other + SCHEME_COLUMN_GAP, 0));
  return new Map([...items.values()].map((item) => [item.id, { y: item.y - top,
    x: lefts[item.rank] + Math.round((widths[item.rank] - item.block.width) / 2) }]));
}

const schemeViews = new WeakMap();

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
    const toolbar = element("div", "view-toolbar scheme-toolbar");
    const textButton = (glyph, label, title, action) => {
      const button = element("button", "text-button");
      button.type = "button";
      button.title = title;
      button.append(icon(glyph), label);
      button.addEventListener("click", action);
      return button;
    };
    const group = (title, ...items) => {
      const box = element("div", "toolbar-group");
      box.setAttribute("role", "group");
      box.setAttribute("aria-label", title);
      box.append(...items);
      return box;
    };
    this.undoButton = keybindings.tip(iconButton("discard", "Undo", () => this.history.undo()), "Undo", "scheme.undo");
    this.redoButton = keybindings.tip(iconButton("redo", "Redo", () => this.history.redo()), "Redo", "scheme.redo");
    this.deleteButton = keybindings.tip(iconButton("trash", "Delete Selected", () => this.removeSelected()),
      "Delete Selected", "scheme.delete");
    this.renameButton = keybindings.tip(iconButton("edit", "Rename Block", () => this.renameSelected()),
      "Rename the Block in Place", "scheme.rename");
    this.configButton = iconButton("settings", "Configure Block…", () => this.configureSelected());
    this.typesButton = iconButton("tag", "Types on the Links", () => setSchemeOption("labels", !schemeOptions.labels));
    this.typesButton.title = "Write the type of the data beside every link (off: beside the link under the mouse)";
    this.typesButton.setAttribute("aria-pressed", String(schemeOptions.labels));
    this.status = element("span", "scheme-status");
    this.watch = element("select", "scheme-watch");
    this.watch.title = "Show what the outputs of the blocks of a running robot of this scheme hold";
    this.watch.hidden = true;
    this.watch.addEventListener("change", () => {
      this.watchDeclined = this.watch.value === "";
      this.setWatch(this.watch.value);
    });
    this.watched = "";
    this.watchDeclined = false;
    this.watchSignature = null;
    this.watchTimer = 0;
    this.watchBusy = false;
    this.values = new Map();
    this.copyButton = textButton("copy", "Copy to My Schemes", "Copy the scheme to your schemes to change it",
      () => openCopySchemeDialog(this.params.name));
    this.copyButton.hidden = true;
    this.saveButton = textButton("save", "Save", `Save the scheme to a file (${SCHEME_FILE_EXTENSION})`,
      () => this.saveFile());
    this.loadButton = textButton("folder-opened", "Load", `Load a scheme file (${SCHEME_FILE_EXTENSION}) in place ` +
      "of these blocks: Undo brings them back", () => this.loadFile());
    this.notice = "";
    this.noticeTimer = 0;
    this.replacing = false;
    this.editor = null;
    this.picked = null;
    this.nameTimer = 0;
    this.hinted = "";
    this.legendSignature = "";
    // NOTE: The buttons stand in groups by what they act on, in the order of the work: the palette, the file of the
    // scheme, the last change, the chosen block, the picture.
    this.groups = [
      group("Palette", textButton("circuit-board", "Blocks", "Show the palette of blocks", () => showSide("blocks"))),
      group("File", this.copyButton, this.saveButton, this.loadButton),
      group("Edit", this.undoButton, this.redoButton, this.deleteButton),
      group("Block", this.renameButton, this.configButton),
      group("View", textButton("type-hierarchy", "Arrange", "Arrange the blocks from left to right by their links",
        () => this.arrange()), iconButton("screen-full", "Fit to Window", () => this.fit()), this.typesButton),
    ];
    toolbar.append(...this.groups, element("span", "toolbar-spacer"), this.watch, this.status);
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
    this.routes = { version: 0, planned: -1, lanes: new Map(), frame: 0 };
    this.labelFrame = 0;
    this.labelTries = 0;
    this.hovered = null;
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
    this.legend = element("div", "scheme-legend");
    this.legend.hidden = true;
    this.canvas.append(this.surface, this.empty, this.bars.x.track, this.bars.y.track, this.legend, this.minimap,
      this.controls);
    this.canvas.addEventListener("pointermove", () => this.showBars());
    this.element.append(toolbar, this.canvas);
    this.element.addEventListener("pointerdown", () => {
      SchemeView.last = this;
    }, true);
  }

  init(parameters) {
    this.id = parameters.api.id;
    this.api = parameters.api;
    this.params = parameters.params;
    this.readOnly = !!this.params.standard;
    if (this.readOnly) {
      this.element.classList.add("read-only");
      this.copyButton.hidden = false;
      for (const button of [this.undoButton, this.redoButton, this.deleteButton, this.loadButton,
        this.renameButton]) {
        button.hidden = true;
      }
      for (const box of this.groups) {
        box.hidden = [...box.children].every((item) => item.hidden);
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
    this.stop = [synapse.on(() => this.refreshBlocks()), desk.on("robots", () => this.updateWatch()),
      desk.on("terminals", () => this.updateWatch())];
    registerSchemeShapes();
    this.createGraph();
    this.load();
    this.whenReady(() => this.updateWatch());
  }

  program() {
    if (!this.readOnly) {
      return `scheme:${this.params.name}`;
    }
    const entry = builtinScheme(this.params.name);
    return entry ? `standard:${entry.key}` : "";
  }

  // NOTE: A running robot of the scheme is watched by itself, unless the user chose Not Watched: once a second
  // the view reads what the outputs of its blocks hold (GET /api/desk/terminals/{id}/robots/{robot}/state) and
  // writes it next to the output ports.
  updateWatch() {
    if (!this.alive || this.loading) {
      return;
    }
    const program = this.program();
    const robots = program ? desk.model.instances.filter((item) => item.remote && item.robot === program) : [];
    const signature = robots.map((item) => `${item.id}/${item.status}/${item.symbol}`).join("|");
    if (signature !== this.watchSignature) {
      this.watchSignature = signature;
      const none = element("option", "", "Not Watched");
      none.value = "";
      this.watch.replaceChildren(none, ...robots.map((item) => {
        const option = element("option", "", `Watch: ${desk.instanceTitle(item)}` +
          (item.status === "running" ? "" : ` (${item.status})`));
        option.value = item.id;
        return option;
      }));
    }
    const running = robots.find((item) => item.status === "running");
    if (this.watched && !robots.some((item) => item.id === this.watched)) {
      this.setWatch("");
    } else if (!this.watched && !this.watchDeclined && running) {
      this.setWatch(running.id);
    }
    this.watch.value = this.watched;
    this.watch.hidden = robots.length === 0;
  }

  setWatch(id) {
    this.watched = id;
    this.watch.value = id;
    clearInterval(this.watchTimer);
    this.watchTimer = 0;
    this.showValues(null);
    if (id) {
      this.watchTimer = setInterval(() => this.readState(), SCHEME_WATCH);
      this.readState();
    }
  }

  async readState() {
    if (this.watchBusy || document.hidden) {
      return;
    }
    const id = this.watched;
    this.watchBusy = true;
    try {
      const state = await desk.robotState(id);
      if (this.alive && id === this.watched) {
        this.showValues(state);
      }
    } catch (error) {
      if (this.alive && id === this.watched) {
        this.showValues(null, error.message);
      }
    } finally {
      this.watchBusy = false;
    }
  }

  showValues(state, failure) {
    const values = new Map(((state && state.ports) || []).map((item) => [item.port, item.value]));
    let moved = false;
    this.values = values;
    for (const node of this.graph.getNodes()) {
      const block = node.getData().id;
      for (const port of node.getPorts()) {
        if (port.group !== "out") {
          continue;
        }
        const key = `${block}.Out.${port.id.slice(4)}`;
        const text = values.has(key) ? schemeValue(values.get(key)) : "";
        const title = values.has(key) ? schemeTip(key, values.get(key)) : "";
        const attrs = (port.attrs && port.attrs.value) || {};
        if ((attrs.text || "") !== text || (attrs.title || "") !== title) {
          moved = moved || (attrs.text || "").length !== text.length;
          node.setPortProp(port.id, "attrs/value", { text, title });
        }
      }
    }
    // NOTE: The types of the links stand off the values: a value that got longer or shorter may move them.
    if (moved && !this.loading) {
      this.relabel();
    }
    const robot = desk.instance(this.watched);
    if (failure) {
      this.watch.title = `Not read: ${failure}`;
    } else if (state && state.ready && robot) {
      this.watch.title = `${desk.instanceTitle(robot)}: the outputs after the tick at ` +
        `${new Date(state.time).toISOString().slice(0, 23).replace("T", " ")} UTC`;
    } else if (state && robot) {
      this.watch.title = `${desk.instanceTitle(robot)} is not running`;
    } else {
      this.watch.title = "Show what the outputs of the blocks of a running robot of this scheme hold";
    }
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
        router: { name: "scheme" },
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
    schemeViews.set(this.graph, this);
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
    this.history = new X6.History({ enabled: !this.readOnly, beforeAddCommand: (event, args) => !this.loading &&
      !(args && args.options && args.options.scheme === "hover") });
    // NOTE: A drag over the blank moves the scheme, a drag with Shift draws the rubberband.
    this.selection = new X6.Selection({ enabled: true, rubberband: true, modifiers: "shift", multiple: true,
      movable: !this.readOnly,
      showNodeSelectionBox: false, showEdgeSelectionBox: false, pointerEvents: "none" });
    // NOTE: The keyboard plugin only gives the canvas the focus on a click. The keys of the scheme are
    // commands of the keybindings (scheme.*) that work while the focus is there (schemeFocus).
    this.keyboard = new X6.Keyboard({ enabled: true });
    this.graph.use(this.history);
    this.graph.use(this.selection);
    this.graph.use(new X6.Snapline({ enabled: true, className: "scheme-snapline" }));
    this.graph.use(this.keyboard);
    this.graph.use(new X6.MiniMap({ container: this.minimap, width: 168, height: 104, padding: 8, scalable: false }));
    this.dnd = new X6.Dnd({ target: this.graph, scaled: true, getDropNode: (node) => this.createNode(
      this.newRecord(node.getData().block)), validateNode: () => true });
    this.graph.on("scale", () => this.moved());
    this.graph.on("translate", () => this.moved());
    this.graph.on("history:change", () => this.sync());
    this.graph.on("selection:changed", () => this.sync());
    this.graph.on("edge:connected", ({ edge }) => {
      this.narrow(edge);
      this.paintLink(edge);
    });
    this.graph.on("edge:added", ({ edge }) => this.paintLink(edge));
    this.graph.on("edge:change:source", ({ edge }) => this.paintLink(edge));
    this.graph.on("node:change:position", () => this.calm());
    this.graph.on("edge:removed", ({ edge }) => this.widen(edge));
    this.graph.on("cell:added", () => this.changed());
    this.graph.on("cell:removed", () => this.changed());
    this.graph.on("cell:changed", ({ options }) => options && options.scheme === "hover" ? null : this.changed());
    for (const name of ["node:change:position", "node:change:size", "node:added", "node:removed", "edge:added",
      "edge:removed", "edge:change:source", "edge:change:target"]) {
      this.graph.on(name, () => this.reroute());
    }
    // NOTE: X6 does not tell mouseenter of cells here, so the hover follows mouseover and mouseout.
    this.graph.on("edge:mouseover", ({ edge }) => this.hover(edge));
    this.graph.on("edge:mouseout", ({ e, edge }) => {
      const view = this.graph.findViewByCell(edge);
      if (!view || !e.relatedTarget || !view.container.contains(e.relatedTarget)) {
        this.hover(null);
      }
    });
    // NOTE: A click on a value of a block changes it in place. A click on the name of the block that is selected
    // already renames it in place, as a second slow click does in a file manager: it waits to see that the click
    // is not the half of a double click. A double click anywhere on a block opens Configure Block with all its
    // values.
    this.graph.on("node:click", ({ e, node }) => {
      const chip = e.target.closest ? e.target.closest("[data-conf]") : null;
      clearTimeout(this.nameTimer);
      if (chip) {
        this.editConf(node, chip.getAttribute("data-conf"));
      } else if (this.picked === node && e.target.closest && e.target.closest("[data-edit]")) {
        this.nameTimer = setTimeout(() => this.alive && this.graph.hasCell(node) ? this.editName(node) : null,
          SCHEME_SLOW_CLICK);
      }
    });
    this.graph.on("node:dblclick", ({ node }) => {
      clearTimeout(this.nameTimer);
      if (!this.editor) {
        openConfDialog(this, node);
      }
    });
    this.surface.addEventListener("mouseover", (event) => this.hint(event));
    this.surface.addEventListener("mouseleave", () => {
      this.hinted = "";
      hintCard.hide(this);
    });
    this.surface.addEventListener("mousedown", () => {
      const cells = this.selection.getSelectedCells();
      this.picked = cells.length === 1 ? cells[0] : null;
      hintCard.hide(this);
    }, true);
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
      { label: "Rename", shortcut: keybindings.label("scheme.rename"), disabled: this.readOnly,
        action: () => this.editName(node) },
      "-",
      { label: "Delete", shortcut: keybindings.label("scheme.delete"), disabled: this.readOnly,
        action: () => this.graph.removeCells(this.selection.isSelected(node) ?
          this.selection.getSelectedCells() : [node]) },
    ];
  }

  async load() {
    try {
      const scheme = await api("GET", `/api/synapse/${this.readOnly ? "standard" : "schemes"}/` +
        encodeURIComponent(this.params.name));
      await (synapse.loaded ? Promise.resolve() : synapse.load());
      // NOTE: A page opened before the list of the schemes of the program came is named again: standard or test.
      if (this.readOnly && this.api.setTitle) {
        this.api.setTitle(`${this.params.name} · ${builtinKind(this.params.name)}`);
      }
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

  // NOTE: X6 tells no cell:added for resetCells: the history and the saving do not see it. A scheme put in place of
  // the blocks (replace) removes and adds cells one by one so that both see them.
  build(scheme, replace = false) {
    const nodes = new Map();
    for (const record of scheme.blocks) {
      const node = this.createNode(record);
      if (node) {
        nodes.set(record.id, node);
      }
    }
    if (replace) {
      this.graph.removeCells(this.graph.getCells());
      this.graph.addNodes([...nodes.values()]);
    } else {
      this.graph.resetCells([...nodes.values()]);
    }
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
    const conf = Object.assign({}, variant ? synapseDefaults(variant) : {}, record.conf || {});
    const look = schemeLook(record);
    return this.graph.createNode({
      shape: "scheme-block", x: record.x || 0, y: record.y || 0, width: look.width, height: look.height,
      markup: look.markup, attrs: look.attrs, ports: { items: look.ports },
      data: { id: record.id, block: record.block, type: record.type || "", conf },
    });
  }

  // NOTE: A block that changed (its type by a link, a value, its name) keeps its node and takes the new look: the
  // size, the texts, the types and the colors of the ports.
  relook(node, record) {
    const look = schemeLook(record);
    node.setData({ id: record.id, block: record.block, type: record.type || "", conf: record.conf || {} },
      { overwrite: true });
    node.resize(look.width, look.height);
    node.attr(look.attrs);
    for (const port of look.ports) {
      if (node.hasPort(port.id)) {
        node.setPortProp(port.id, "data", port.data);
        node.setPortProp(port.id, "attrs/circle/style/fill", port.attrs.circle.style.fill);
      }
    }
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
    return this.variantFor(targetCell, targetPort, sourceCell.getPort(sourcePort).data.type, edge) !== null;
  }

  // NOTE: A block takes the variant that fits all its links: the one it has when that fits, else the first one
  // that does. A variant fits when its inputs take the types of the outputs linked to them (the new link to
  // portId too) and its outputs that are linked keep their types. The link being made (skip) is left out.
  variantFor(node, portId, type, skip = null) {
    const record = node.getData();
    const block = synapse.block(record.block);
    if (!block) {
      return null;
    }
    const wanted = new Map([[portId.slice(3), `*${type}`]]);
    const kept = new Map();
    for (const edge of this.graph.getConnectedEdges(node)) {
      if (edge === skip) {
        continue;
      } else if (edge.getTargetCell() === node && edge.getTargetPortId() !== portId) {
        const source = edge.getSourceCell();
        const port = source && source.getPort(edge.getSourcePortId());
        if (port) {
          wanted.set(edge.getTargetPortId().slice(3), `*${port.data.type}`);
        }
      } else if (edge.getSourceCell() === node) {
        const port = node.getPort(edge.getSourcePortId());
        if (port) {
          kept.set(edge.getSourcePortId().slice(4), port.data.type);
        }
      }
    }
    const fits = (variant) => [...wanted].every(([name, wantedType]) => variant.in.some((input) =>
      input.name === name && input.type === wantedType)) && [...kept].every(([name, keptType]) =>
      variant.out.some((output) => output.name === name && output.type === keptType));
    const current = record.type ? block.variants.find((variant) => variant.type === record.type) : null;
    return current && fits(current) ? current : block.variants.find(fits) || null;
  }

  narrow(edge) {
    const source = edge.getSourceCell();
    const target = edge.getTargetCell();
    if (!source || !target) {
      return;
    }
    const type = source.getPort(edge.getSourcePortId()).data.type;
    const record = target.getData();
    const variant = this.variantFor(target, edge.getTargetPortId(), type, edge);
    if (variant && variant.type !== record.type) {
      this.retype(target, variant.type);
    }
  }

  // NOTE: A generic block that lost its last link is open again: any variant may be linked to it.
  widen(edge) {
    if (this.loading || this.replacing) {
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
    this.graph.startBatch("retype");
    this.relook(node, Object.assign({}, node.getData(), { type }));
    this.graph.stopBatch("retype");
    for (const edge of this.graph.getConnectedEdges(node, { outgoing: true })) {
      this.paintLink(edge);
    }
  }

  setConf(node, conf) {
    this.graph.startBatch("conf");
    this.relook(node, Object.assign({}, node.getData(), { conf }));
    this.graph.stopBatch("conf");
  }

  // NOTE: The name of a block is its identity on the scheme: the links, the values of a watched robot and the
  // switches of the chart name the block by it.
  rename(node, id) {
    const record = node.getData();
    if (id === record.id) {
      return;
    } else if (!SCHEME_BLOCK_NAME.test(id)) {
      throw new Error("A letter, then letters, digits and underscores, up to 32.");
    } else if (this.graph.getNodes().some((other) => other !== node && other.getData().id === id)) {
      throw new Error(`The block "${id}" is on the scheme already.`);
    }
    this.graph.startBatch("rename");
    this.relook(node, Object.assign({}, record, { id }));
    this.graph.stopBatch("rename");
  }

  // NOTE: A link has the color of the type it carries, the color of its ports; a link of a series (Array) is
  // thicker than a link of one value. The type itself is written beside the link under the mouse, or beside the
  // links of every output when Settings, Schemes says so (relabel).
  linkPort(edge) {
    const source = edge.getSourceCell();
    const id = edge.getSourcePortId();
    return source && id && source.hasPort(id) ? source.getPort(id) : null;
  }

  paintLink(edge) {
    const port = this.linkPort(edge);
    if (!port || !this.graph.hasCell(edge)) {
      return;
    }
    const tone = synapseTone(port.data.type);
    edge.attr({ line: { style: `stroke: ${tone}`,
      strokeWidth: schemeOptions.thick && synapseArray(port.data.type) ? SCHEME_LINK_WIDTH.many : SCHEME_LINK_WIDTH.one,
      targetMarker: edge === this.hovered ? { name: "block", width: 7, height: 6, class: "scheme-marker-hover" } :
        { name: "block", width: 7, height: 6, style: `fill: ${tone}; stroke: ${tone}` } } }, SCHEME_PAINT);
  }

  // NOTE: What a pill must keep off: the runs of all links, the blocks with the texts under a compact shape, the
  // values a watched robot writes at its outputs.
  labelScene() {
    const links = [];
    const lines = [];
    for (const edge of this.graph.getEdges()) {
      const port = this.linkPort(edge);
      const view = this.graph.findViewByCell(edge);
      if (!port || !edge.getTargetCellId() || !view || !view.sourceAnchor || !view.targetAnchor || !view.path) {
        continue;
      }
      const points = [view.sourceAnchor, ...view.routePoints, view.targetAnchor];
      const net = `${edge.getSourceCellId()}/${edge.getSourcePortId()}`;
      const half = (schemeOptions.thick && synapseArray(port.data.type) ? SCHEME_LINK_WIDTH.many :
        SCHEME_LINK_WIDTH.one) / 2;
      links.push({ edge, port, net, points, start: view.sourcePoint,
        length: points.reduce((sum, point, index) => index === 0 ? 0 : sum +
          Math.hypot(point.x - points[index - 1].x, point.y - points[index - 1].y), 0) });
      for (let index = 1; index < points.length; index++) {
        const first = points[index - 1];
        const second = points[index];
        lines.push({ net, left: Math.min(first.x, second.x) - half, top: Math.min(first.y, second.y) - half,
          right: Math.max(first.x, second.x) + half, bottom: Math.max(first.y, second.y) + half });
      }
    }
    const boxes = [];
    for (const node of this.graph.getNodes()) {
      const box = node.getBBox();
      const side = box.width < SCHEME_WIDTH ? SCHEME_LABEL_BLOCK.compact : SCHEME_LABEL_BLOCK.card;
      boxes.push({ left: box.x - side, top: box.y - SCHEME_LABEL_BLOCK.top, right: box.x + box.width + side,
        bottom: box.y + box.height + SCHEME_LABEL_BLOCK.top,
        core: { left: box.x, top: box.y, right: box.x + box.width, bottom: box.y + box.height } });
      for (const port of node.getPorts()) {
        const text = port.group === "out" && port.attrs && port.attrs.value ? port.attrs.value.text || "" : "";
        if (text) {
          const point = this.portPoint(node, port.id);
          boxes.push({ left: point.x + 7, top: point.y - 19, right: point.x + 13 + schemeTextWidth(text, "chip"),
            bottom: point.y - 3 });
        }
      }
    }
    return { links, lines, boxes };
  }

  // NOTE: The nearest free place beside the links of one output: `rank` orders the places, the nearer reach wins.
  // With no free place at all the pill stands beside the link at the best place, over what is there.
  labelSpot(hosts, width, scene, rank) {
    let fallback = null;
    for (const reach of [SCHEME_LABEL.gap, ...SCHEME_LABEL.reach]) {
      const spots = hosts.flatMap((host) => schemeLabelSpots(host.points, width, SCHEME_LABEL.height, reach)
        .map((spot) => Object.assign(spot, { host, tail: reach > SCHEME_LABEL.gap, rank: rank(spot, host) })))
        .sort((first, second) => first.rank - second.rank);
      const found = spots.find((spot) => schemeLabelFree(spot, width, SCHEME_LABEL.height, spot.host.net, scene.lines,
        scene.boxes));
      if (found) {
        return found;
      }
      fallback = fallback || spots[0] || null;
    }
    return fallback;
  }

  // NOTE: The type stands beside the link, not on it: next to the output when the types of all links are shown,
  // next to the middle of the link under the mouse. A link not drawn yet is labelled with the next frame.
  relabel() {
    const scene = this.labelScene();
    const wanted = new Map();
    const place = (hosts, rank) => {
      const text = synapseShort(hosts[0].port.data.type);
      const width = Math.ceil(schemeTextWidth(text, "chip")) + 2 * SCHEME_LABEL.inset;
      const spot = this.labelSpot(hosts, width, scene, rank) || { host: hosts[0], x: hosts[0].start.x,
        y: hosts[0].start.y, anchor: hosts[0].start, tail: false };
      scene.boxes.push({ left: spot.x - width / 2, top: spot.y - SCHEME_LABEL.height / 2, right: spot.x + width / 2,
        bottom: spot.y + SCHEME_LABEL.height / 2 });
      wanted.set(spot.host.edge.id, { text, width, tone: synapseTone(spot.host.port.data.type),
        x: Math.round(spot.x - spot.host.start.x), y: Math.round(spot.y - spot.host.start.y),
        tail: spot.tail ? { x: Math.round(spot.anchor.x - spot.x), y: Math.round(spot.anchor.y - spot.y) } : null });
    };
    if (schemeOptions.labels) {
      const nets = new Map();
      for (const link of scene.links) {
        nets.set(link.net, [...(nets.get(link.net) || []), link]);
      }
      for (const hosts of nets.values()) {
        place(hosts, (spot) => spot.at);
      }
    }
    const hovered = this.hovered ? scene.links.find((link) => link.edge === this.hovered) : null;
    if (hovered && !wanted.has(hovered.edge.id)) {
      place([hovered], (spot, host) => Math.abs(spot.at - host.length / 2));
    }
    let waiting = false;
    for (const edge of this.graph.getEdges()) {
      const label = wanted.get(edge.id);
      const key = label ? JSON.stringify(label) : "";
      const labels = edge.getLabels();
      waiting = waiting || !!this.linkPort(edge) && !!edge.getTargetCellId() &&
        !scene.links.some((link) => link.edge === edge);
      if (key !== (labels.length ? labels[0].key : "")) {
        const height = SCHEME_LABEL.height;
        edge.setLabels(label ? [{ key, position: { distance: 0, offset: { x: label.x, y: label.y } },
          markup: [{ tagName: "path", selector: "tail", className: "scheme-link-label-tail" },
            { tagName: "rect", selector: "box", className: "scheme-link-label-box" },
            { tagName: "text", selector: "text", className: "scheme-link-label" }],
          attrs: { text: { text: label.text, textAnchor: "middle", textVerticalAnchor: "middle" },
            tail: { d: label.tail ? `M0,0 L${label.tail.x},${label.tail.y}` : "M0,0", style: `stroke: ${label.tone}` },
            box: { x: -label.width / 2, y: -height / 2, width: label.width, height, rx: height / 2, ry: height / 2,
              style: `stroke: ${label.tone}` } } }] : [], SCHEME_PAINT);
      }
    }
    this.labelTries = waiting ? this.labelTries + 1 : 0;
    if (waiting && this.labelTries < SCHEME_LABEL.tries && !this.labelFrame) {
      this.labelFrame = requestAnimationFrame(() => {
        this.labelFrame = 0;
        if (this.alive) {
          this.relabel();
        }
      });
    }
  }

  // NOTE: The legend names the types of the ports of the scheme by their colors, a series with a thick line.
  updateLegend() {
    const types = new Map();
    for (const node of this.graph.getNodes()) {
      for (const port of node.getPorts()) {
        const short = synapseShort(port.data.type);
        if (!/\b[TUVW]\b/.test(short) && !types.has(short)) {
          types.set(short, port.data.type);
        }
      }
    }
    const signature = schemeOptions.legend ? [...types.keys()].join("|") + schemeOptions.thick : "";
    this.legend.hidden = this.loading || !schemeOptions.legend || types.size === 0;
    if (signature === this.legendSignature) {
      return;
    }
    this.legendSignature = signature;
    const items = [...types].slice(0, SCHEME_LEGEND).map(([short, type]) => {
      const item = element("span", "scheme-legend-item");
      const line = element("span", schemeOptions.thick && synapseArray(type) ? "scheme-legend-line many" :
        "scheme-legend-line");
      line.style.background = synapseTone(type);
      item.append(line, short);
      return item;
    });
    if (types.size > SCHEME_LEGEND) {
      items.push(element("span", "scheme-legend-item", `+${types.size - SCHEME_LEGEND} more`));
    }
    this.legend.replaceChildren(...items);
  }

  // NOTE: A switch of Settings, Schemes: the shapes are built with the blocks, so the scheme is built again from
  // what it holds (the steps of Undo are lost); the other switches only paint.
  syncOptions(name) {
    if (this.loading) {
      return;
    }
    this.typesButton.setAttribute("aria-pressed", String(schemeOptions.labels));
    if (name === "shapes") {
      this.closeEditor();
      const scheme = this.serialize();
      this.loading = true;
      this.selection.clean();
      this.hovered = null;
      this.build(scheme);
      this.loading = false;
      this.history.clean();
      this.sync();
      return;
    }
    for (const edge of this.graph.getEdges()) {
      this.paintLink(edge);
    }
    this.relabel();
    this.updateLegend();
  }

  // NOTE: The hint of the scheme: the mouse rests on a port, on a value, on a block or on a link. X6 does not tell
  // mouseenter of cells here, so the target is found from the element under the mouse. A press hides the card and
  // it does not come back until the mouse goes to another target.
  hint(event) {
    const target = event.target instanceof Element ? event.target : null;
    const view = target && event.buttons === 0 && !this.editor ? this.graph.findViewByElem(target) : null;
    let key = "";
    let place = null;
    let build = null;
    if (view && view.cell.isNode()) {
      const node = view.cell;
      const port = target.closest(".x6-port");
      const magnet = port ? port.querySelector("[port]") : null;
      const chip = target.closest("[data-conf]");
      if (magnet) {
        const id = magnet.getAttribute("port");
        key = `${node.id}/${id}`;
        place = () => magnet.getBoundingClientRect();
        build = () => this.portHint(node, id);
      } else if (chip) {
        key = `${node.id}#${chip.getAttribute("data-conf")}`;
        place = () => chip.getBoundingClientRect();
        build = () => this.valueHint(node, chip.getAttribute("data-conf"));
      } else {
        key = node.id;
        place = () => view.container.querySelector(".scheme-block-body").getBoundingClientRect();
        build = () => this.blockHint(node);
      }
    } else if (view && view.cell.isEdge()) {
      const point = { left: event.clientX, right: event.clientX, top: event.clientY, bottom: event.clientY + 12 };
      key = view.cell.id;
      place = () => point;
      build = () => this.linkHint(view.cell);
    }
    if (key !== this.hinted) {
      this.hinted = key;
      if (key) {
        hintCard.wait(this, place, () => this.alive && this.graph.hasCell(view.cell) ? build() : null);
      } else {
        hintCard.hide(this);
      }
    }
  }

  // NOTE: Whatever moves the picture (a drag of a block, the wheel, a pan) takes the hint and the field of an edit
  // in place away: they would stand where the block was.
  calm() {
    hintCard.hide(this);
    this.closeEditor();
  }

  linkedFrom(node, id) {
    const edge = this.graph.getConnectedEdges(node, { incoming: true }).find((item) => item.getTargetPortId() === id);
    const source = edge ? edge.getSourceCell() : null;
    return source ? `${source.getData().id}.${edge.getSourcePortId().slice(4)}` : "";
  }

  linkedTo(node, id) {
    return this.graph.getConnectedEdges(node, { outgoing: true }).filter((item) => item.getSourcePortId() === id &&
      item.getTargetCell()).map((item) => `${item.getTargetCell().getData().id}.${item.getTargetPortId().slice(3)}`);
  }

  held(node, id) {
    const key = `${node.getData().id}.Out.${id.slice(4)}`;
    return this.values.has(key) ? schemeValue(this.values.get(key)) : "";
  }

  blockHint(node) {
    const record = node.getData();
    const block = synapse.block(record.block);
    if (!block) {
      return [hintHead(icon("warning", "hint-icon"), record.block, record.id),
        hintText("The program does not know this block any more. It stays on the scheme as it was saved.")];
    }
    const variant = synapse.variant(block, record.type) || block.variants[0];
    const parts = [hintHead(blockIcon(block), synapseTitle(block, record.type),
      `${record.id} · ${synapseGroup(block.group).title} · ${synapseBase(block)}`)];
    const row = (group) => (port) => {
      const name = port.id.slice(group.length + 1);
      const from = group === "in" ? this.linkedFrom(node, port.id) : "";
      const links = group === "out" ? this.linkedTo(node, port.id) : [];
      const value = group === "out" ? this.held(node, port.id) : "";
      const idle = port.data.optional ? "optional, not linked" : "not linked";
      const goes = links.length === 1 ? `→ ${links[0]}` : links.length ? `→ ${links.length} links` : "not linked";
      const note = group === "in" ? (from ? `← ${from}` : idle) :
        [value ? `= ${value}` : "", goes].filter(Boolean).join(" · ");
      return [name, synapseShort(port.data.type), synapseTone(port.data.type), note];
    };
    const ports = node.getPorts();
    if (block.description) {
      parts.push(hintText(block.description));
    }
    if (ports.some((port) => port.group === "in")) {
      parts.push(hintList("Inputs", ports.filter((port) => port.group === "in").map(row("in"))));
    }
    if (ports.some((port) => port.group === "out")) {
      parts.push(hintList("Outputs", ports.filter((port) => port.group === "out").map(row("out"))));
    }
    if (variant.conf.length !== 0) {
      parts.push(hintList("Values", variant.conf.map((item) => {
        const value = record.conf[item.name] !== undefined ? record.conf[item.name] : item.default;
        return [item.name, String(value) === "" ? "—" : String(value), "",
          value === item.factory ? "" : `factory ${item.factory === "" ? "—" : item.factory}`];
      })));
    }
    if (synapseGeneric(block) && !record.type) {
      parts.push(hintText(`The type comes from the first link: ${block.variants.map(synapseVariantName).join(", ")}.`));
    }
    parts.push(hintKeys(this.readOnly ? `A ${builtinKind(this.params.name).toLowerCase()} scheme is read-only: ` +
      "copy it to change it. A double click shows the values." : "A click on a value changes it in place, F2 " +
      "renames the block. A double click configures it."));
    return parts;
  }

  portHint(node, id) {
    const record = node.getData();
    const block = synapse.block(record.block);
    const port = node.getPort(id);
    const input = port.group === "in";
    const name = id.slice(input ? 3 : 4);
    const dot = element("span", "hint-port");
    dot.style.background = synapseTone(port.data.type);
    const parts = [hintHead(dot, `${record.id}.${name}`, `${input ? "Input" : "Output"} of ` +
      `${block ? synapseTitle(block, record.type) : record.block}`)];
    const rows = [["Type", synapseShort(port.data.type), synapseTone(port.data.type), ""]];
    if (input) {
      const from = this.linkedFrom(node, id);
      rows.push(["Link", from ? `from ${from}` : port.data.optional ? "none (optional)" : "none", "", ""]);
    } else {
      const links = this.linkedTo(node, id);
      rows.push(["Links", links.length ? `to ${links.join(", ")}` : "none", "", ""]);
      if (this.held(node, id)) {
        rows.push(["Holds", this.held(node, id), "", ""]);
      }
    }
    parts.push(hintList(input ? "Input" : "Output", rows));
    if (block && /\b[TUVW]\b/.test(synapseShort(port.data.type))) {
      const takes = [...new Set(block.variants.map((variant) => (input ? variant.in : variant.out)
        .find((item) => item.name === name)).filter(Boolean).map((item) => synapseShort(item.type)))];
      parts.push(hintText(`${input ? "Takes" : "Gives"} ${takes.join(", ")}: the first link sets the type.`));
    }
    if (!this.readOnly) {
      parts.push(hintKeys(input ? "An input takes one link, from an output of its type." :
        "Drag from the output to an input of its type; it feeds any number of inputs."));
    }
    return parts;
  }

  valueHint(node, name) {
    const record = node.getData();
    const block = synapse.block(record.block);
    const variant = block ? synapse.variant(block, record.type) || block.variants[0] : null;
    const item = variant ? variant.conf.find((field) => field.name === name) : null;
    if (!item) {
      return null;
    }
    const value = record.conf[name] !== undefined ? record.conf[name] : item.default;
    const parts = [hintHead(icon("settings", "hint-icon"), `${item.name} = ${String(value) === "" ? "—" : value}`,
      `Value of ${record.id} · ${confHint(item)}`)];
    if (item.choices) {
      parts.push(hintText(`One of ${item.choices.join(", ")}.`));
    }
    if (!this.readOnly) {
      parts.push(hintKeys(item.kind === "bool" && !item.choices ? "A click switches it." :
        "A click changes it in place: Enter takes it, Escape leaves it, Tab goes to the next value."));
    }
    return parts;
  }

  linkHint(edge) {
    const port = this.linkPort(edge);
    const source = edge.getSourceCell();
    const target = edge.getTargetCell();
    if (!port || !source || !target) {
      return null;
    }
    const dot = element("span", "hint-port");
    dot.style.background = synapseTone(port.data.type);
    const rows = [["Type", synapseShort(port.data.type), synapseTone(port.data.type),
      synapseArray(port.data.type) ? "a series" : "one value"]];
    if (this.held(source, edge.getSourcePortId())) {
      rows.push(["Holds", this.held(source, edge.getSourcePortId()), "", ""]);
    }
    const parts = [hintHead(dot, `${source.getData().id}.${edge.getSourcePortId().slice(4)} → ` +
      `${target.getData().id}.${edge.getTargetPortId().slice(3)}`, "Link"), hintList("Data", rows)];
    if (!this.readOnly) {
      parts.push(hintKeys("A click selects the link, Delete removes it."));
    }
    return parts;
  }

  // NOTE: The field of an edit in place stands over the text it changes: a list for a choice, a text field for the
  // rest. Enter (or a choice, or a click elsewhere) takes the value, Escape leaves it, Tab takes it and goes on to
  // the next one. A value that cannot be taken stays in the field with the reason under it.
  edit(options) {
    this.closeEditor();
    hintCard.hide();
    const frame = this.canvas.getBoundingClientRect();
    const box = element("div", "scheme-edit");
    const control = options.choices ? selectOf(options.choices, options.text) : inputOf("text", options.text);
    const error = element("div", "scheme-edit-error");
    if (options.history) {
      control.dataset.history = options.history;
    }
    const width = Math.max(Math.round(options.rect.width) + 32, options.choices ? 112 : 96);
    control.classList.add("compact");
    control.setAttribute("aria-label", options.label);
    box.append(control, error);
    box.style.left = `${Math.round(Math.max(4, Math.min(options.rect.left - frame.left - 8,
      frame.width - width - 4)))}px`;
    box.style.top = `${Math.round(options.rect.top - frame.top + options.rect.height / 2 - 12)}px`;
    box.style.width = `${width}px`;
    this.canvas.append(box);
    let done = false;
    const finish = (take, step, quiet) => {
      if (done) {
        return;
      }
      if (take) {
        try {
          options.apply(control.value);
        } catch (reason) {
          if (!quiet) {
            error.textContent = reason.message;
            control.classList.add("invalid");
            control.focus();
            return;
          }
        }
      }
      // NOTE: The keys of the scheme (Undo, Delete, F2) work while the focus is on it: it goes back there.
      const focused = box.contains(document.activeElement);
      done = true;
      this.editor = null;
      box.remove();
      if (focused) {
        this.graph.container.focus({ preventScroll: true });
      }
      if (take && step && options.next) {
        options.next(step);
      }
    };
    control.addEventListener("keydown", (event) => {
      event.stopPropagation();
      if (event.key === "Enter") {
        event.preventDefault();
        finish(true, 0, false);
      } else if (event.key === "Escape") {
        event.preventDefault();
        finish(false, 0, true);
      } else if (event.key === "Tab") {
        event.preventDefault();
        finish(true, event.shiftKey ? -1 : 1, false);
      }
    });
    control.addEventListener("input", () => {
      error.textContent = "";
      control.classList.remove("invalid");
    });
    if (options.choices) {
      control.addEventListener("change", () => finish(true, 0, false));
    }
    control.addEventListener("blur", () => finish(true, 0, true));
    for (const name of ["mousedown", "dblclick", "wheel", "contextmenu"]) {
      box.addEventListener(name, (event) => event.stopPropagation());
    }
    this.editor = { box, close: () => finish(false, 0, true) };
    control.focus();
    if (control.select) {
      control.select();
    }
  }

  closeEditor() {
    if (this.editor) {
      this.editor.close();
    }
  }

  textOf(node, selector) {
    const view = this.graph.findViewByCell(node);
    return view ? view.container.querySelector(selector) : null;
  }

  editConf(node, name) {
    const record = node.getData();
    const block = synapse.block(record.block);
    const variant = block ? synapse.variant(block, record.type) || block.variants[0] : null;
    const item = variant ? variant.conf.find((field) => field.name === name) : null;
    const chip = this.textOf(node, `[data-conf="${name}"]`);
    if (this.readOnly || this.loading || !item || !chip) {
      return;
    }
    const value = record.conf[name] !== undefined ? record.conf[name] : item.default;
    if (item.kind === "bool" && !item.choices) {
      this.setConf(node, Object.assign({}, record.conf, { [name]: !value }));
      return;
    }
    this.edit({
      rect: chip.getBoundingClientRect(), text: String(value), choices: item.choices || null,
      label: `${item.name} of ${record.id}`, history: `block ${record.block} / ${item.name}`,
      apply: (text) => {
        const next = confValue(item, text);
        if (next !== value) {
          this.setConf(node, Object.assign({}, node.getData().conf, { [name]: next }));
        }
      },
      // NOTE: X6 draws the changed block on the next frame: the next value is there after it.
      next: (step) => requestAnimationFrame(() => requestAnimationFrame(() => {
        const conf = node.getData().conf;
        const names = variant.conf.filter((field) => field.name === name ||
          schemeShown(field, conf[field.name] !== undefined ? conf[field.name] : field.default))
          .map((field) => field.name);
        const other = names[(names.indexOf(name) + step + names.length) % names.length];
        if (this.alive && this.graph.hasCell(node) && other !== name) {
          this.editConf(node, other);
        }
      })),
    });
  }

  editName(node) {
    const name = this.textOf(node, "[data-edit]");
    if (this.readOnly || this.loading || !name) {
      return;
    }
    this.edit({ rect: name.getBoundingClientRect(), text: node.getData().id, choices: null,
      label: `Name of the block ${node.getData().id}`, history: "scheme block name",
      apply: (text) => this.rename(node, text.trim()) });
  }

  renameSelected() {
    const nodes = this.selection.getSelectedCells().filter((cell) => cell.isNode());
    if (nodes.length === 1) {
      this.editName(nodes[0]);
    }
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

  selectAll() {
    this.selection.select(this.graph.getCells());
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
    const blocks = nodes.map((node) => {
      const ins = new Map();
      const outs = new Map();
      for (const port of node.getPorts()) {
        (port.group === "in" ? ins : outs).set(port.id, port.args.y);
      }
      const size = node.getSize();
      return { id: node.id, width: size.width, height: size.height, ins, outs };
    });
    const links = this.graph.getEdges().filter((edge) => edge.getSourceCellId() && edge.getTargetCellId())
      .map((edge) => ({ source: edge.getSourceCellId(), sourcePort: edge.getSourcePortId(),
        target: edge.getTargetCellId(), targetPort: edge.getTargetPortId() }));
    const places = schemeLayout(blocks, links);
    this.graph.startBatch("arrange");
    for (const node of nodes) {
      const place = places.get(node.id);
      node.position(place.x, place.y);
    }
    this.graph.stopBatch("arrange");
    this.fit();
  }

  // NOTE: The lanes of all links are planned at once from the model and kept until a block or a link changes;
  // then every link is drawn again, as a move of one block may move the lanes of links far from it. A route is
  // the x of a trunk, a detour { first, y, last }, or null for the router manhattan.
  route(edge) {
    if (this.routes.planned !== this.routes.version) {
      this.routes.planned = this.routes.version;
      this.planRoutes();
    }
    return this.routes.lanes.get(edge.id);
  }

  reroute() {
    this.routes.version++;
    if (!this.routes.frame) {
      this.routes.frame = requestAnimationFrame(() => {
        this.routes.frame = 0;
        for (const edge of this.graph.getEdges()) {
          const view = this.graph.findViewByCell(edge);
          if (view && view.container.isConnected) {
            view.update();
          }
        }
        this.relabel();
      });
    }
  }

  portPoint(node, port) {
    const position = node.getPosition();
    const args = node.getPort(port).args;
    return { x: position.x + args.x, y: position.y + args.y };
  }

  // NOTE: Trunks get their lanes first; the channels of the detours then get theirs between the lanes of their
  // trunks.
  planRoutes() {
    const lanes = new Map();
    const boxes = this.graph.getNodes().map((node) => Object.assign(node.getBBox(), { id: node.id }));
    const trunks = [];
    const detours = [];
    const plain = [];
    for (const edge of this.graph.getEdges()) {
      const sourceNode = edge.getSourceCell();
      const targetNode = edge.getTargetCell();
      const sourcePort = edge.getSourcePortId();
      const targetPort = edge.getTargetPortId();
      if (!sourceNode || !targetNode || !sourceNode.hasPort(sourcePort) || !targetNode.hasPort(targetPort)) {
        continue;
      }
      const source = this.portPoint(sourceNode, sourcePort);
      const target = this.portPoint(targetNode, targetPort);
      const ends = { source: sourceNode.id, target: targetNode.id };
      const net = `${sourceNode.id}/${sourcePort}`;
      const x = schemeTrunk(source, target, boxes, ends);
      if (x !== null) {
        lanes.set(edge.id, x);
        if (Math.abs(source.y - target.y) >= 1) {
          plain.push({ id: edge.id, trunk: schemeJoin(trunks, net, x, source.x + schemeStub(source, target),
            target.x - schemeStub(source, target), [source, target]) });
        }
      } else {
        const detour = schemeDetour(source, target, boxes, ends);
        lanes.set(edge.id, null);
        if (detour) {
          detours.push({ id: edge.id, net, source, target, channel: detour.channel, y: detour.y,
            first: schemeJoin(trunks, net, detour.first.x, detour.first.low, detour.first.high,
              [source, { x: detour.last.x, y: detour.y }]),
            last: schemeJoin(trunks, net, detour.last.x, detour.last.low, detour.last.high,
              [{ x: detour.first.x, y: detour.y }, target]) });
        }
      }
    }
    schemeLanes(trunks);
    for (const link of plain) {
      lanes.set(link.id, link.trunk.lane);
    }
    const channels = [];
    for (const detour of detours) {
      detour.run = schemeJoin(channels, detour.net, detour.y, detour.channel.low, detour.channel.high,
        [{ x: detour.source.y, y: detour.first.lane }, { x: detour.target.y, y: detour.last.lane }]);
    }
    schemeLanes(channels);
    for (const detour of detours) {
      lanes.set(detour.id, { first: detour.first.lane, y: detour.run.lane, last: detour.last.lane });
    }
    this.routes.lanes = lanes;
  }

  // NOTE: The link under the mouse is drawn in its own color, with its arrow: an arrow is a marker in the defs
  // of the SVG, so it is changed by an attribute that is neither saved nor undone.
  hover(edge) {
    if (edge === this.hovered) {
      return;
    }
    const old = this.hovered;
    this.hovered = edge;
    for (const [cell, on] of [[old, false], [edge, true]]) {
      const view = cell && this.graph.hasCell(cell) ? this.graph.findViewByCell(cell) : null;
      if (view) {
        view.container.classList.toggle("scheme-link-hover", on);
        this.paintLink(cell);
      }
    }
    this.relabel();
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
    this.calm();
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
    this.renameButton.disabled = this.configButton.disabled;
    this.updateLegend();
    this.empty.hidden = this.loading || nodes !== 0;
    this.minimap.hidden = nodes === 0;
    this.controls.hidden = nodes === 0;
    this.saveButton.disabled = this.loading;
    this.loadButton.disabled = this.loading;
    if (!this.status.classList.contains("error")) {
      this.status.textContent = this.loading ? "" : this.notice || `${this.readOnly ? "Read-only · " : ""}` +
        `${nodes === 1 ? "1 block" : `${nodes} blocks`} · ${links === 1 ? "1 link" : `${links} links`}`;
    }
  }

  flash(text) {
    this.notice = text;
    clearTimeout(this.noticeTimer);
    this.noticeTimer = setTimeout(() => {
      this.notice = "";
      this.sync();
    }, SCHEME_NOTICE);
    this.sync();
  }

  async saveFile() {
    if (this.loading) {
      return;
    }
    const name = `${this.params.name}${SCHEME_FILE_EXTENSION}`;
    try {
      const path = await saveSchemeFile(name, `${JSON.stringify(this.serialize(), null, "\t")}\n`);
      if (path && this.alive) {
        this.flash(`Saved to ${path}`);
      }
    } catch (error) {
      schemeFileError("Scheme Not Saved", `"${name}" was not saved.`, error.message);
    }
  }

  async loadFile() {
    if (this.loading || this.readOnly) {
      return;
    }
    const file = await pickSchemeFile();
    if (!file) {
      return;
    }
    const parsed = await readSchemeFile(file);
    const load = () => {
      if (this.alive) {
        this.replace(parsed.scheme);
        this.flash(`Loaded from ${file.name}`);
      }
    };
    if (parsed.scheme && parsed.problems.length === 0) {
      load();
    } else {
      openSchemeProblems(file.name, parsed, "Load Anyway", load);
    }
  }

  // NOTE: The blocks of a file take the place of the blocks of the scheme in one step of the history: Undo brings
  // the old ones back. The scheme keeps its name and is saved as after any change.
  replace(scheme) {
    this.selection.clean();
    this.replacing = true;
    this.graph.startBatch("replace");
    try {
      this.build(scheme, true);
    } finally {
      this.graph.stopBatch("replace");
      this.replacing = false;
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
      if (synapse.shown.has(this.params.name)) {
        synapse.keepShown(this.params.name, JSON.parse(body));
      }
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
    this.closeEditor();
    hintCard.hide(this);
    clearInterval(this.watchTimer);
    clearTimeout(this.noticeTimer);
    clearTimeout(this.nameTimer);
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
    cancelAnimationFrame(this.routes.frame);
    cancelAnimationFrame(this.labelFrame);
    this.graph.dispose();
  }
}

SchemeView.last = null;
