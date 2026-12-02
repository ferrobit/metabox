"use strict";

// NOTE: The scheme editor of synapse, the engine of function blocks (FBD) in pkg/synapse. The side view
// Blocks shows the catalog of the server (GET /api/synapse/blocks) as a palette and the saved schemes; a
// scheme is a page drawn with AntV X6 (vendor/x6.min.js) and arranged with dagre (vendor/dagre.min.js).
// The server keeps every scheme in ~/.config/metabox/synapse/schemes/<name>.json, a change is saved at once.
// The standard schemes come with the program (GET /api/synapse/standard): they open read-only and are copied
// to the user's schemes to be changed. Every scheme is also a robot of the trading desk. A scheme file (.msh) is the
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
const SCHEME_PERIOD = /^(\d+(\.\d+)?(ns|us|µs|ms|s|m|h))+$/;
const SCHEME_INTEGER = /^(int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|uintptr)$/;
const SCHEME_AUTO = { "synapse.AutoCount": "count", "synapse.AutoPeriod": "period" };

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

// NOTE: The title of a block with several parameters names each one without its own parameters (Sub[Array,
// Array] for two series of points): the whole type does not fit the head, the ports tell it by their colors.
function synapseTitle(block, type) {
  const parameters = type ? synapseParameters(type) : [];
  if (parameters.length > 1) {
    return `${block.name}[${parameters.map((parameter) => synapseShort(parameter).replace(/\[.*$/, ""))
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
  return openPage(`standard:${name}`, "scheme", `${name} · Standard`, { name, standard: true });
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
  const list = element("ul", "scheme-problems");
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

function schemeMenu(name) {
  return [
    { label: "Open", action: () => openScheme(name) },
    "-",
    { label: "Rename…", action: () => openRenameSchemeDialog(name) },
    { label: "Delete…", action: () => openDeleteSchemeDialog(name) },
  ];
}

// NOTE: A value of the configuration is checked here like the server checks it: integers, numbers in their
// limits, periods of Go ("1m30s"), one of the choices. A count or a period that may be auto (SCHEME_AUTO) takes
// "auto": the block takes it from its input then.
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
  } else if (auto === "period" || item.type === "quote.Period") {
    if (!SCHEME_PERIOD.test(value)) {
      throw new Error(`${item.name}: a period like 30s, 10m or 1h30m${auto ? ", or auto" : ""}.`);
    }
    return value;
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
    submit: editable ? "Apply" : "", cancel: editable ? "Cancel" : "Close",
    lead: { icon: family.icon, title: `${record.id} · ${synapseTitle(block, record.type)}`,
      text: [element("div", "scheme-conf-about", block.description || ""),
        element("div", "scheme-conf-ports", synapsePorts(variant, !record.type) || family.title)] },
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
      iconButton("folder-opened", "Open Scheme File… (.msh)", () => runCommand("robots.openScheme")),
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
        [["New Scheme…", () => runCommand("robots.newScheme"), true],
          ["Open Scheme File…", () => runCommand("robots.openScheme")]]));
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
    const types = block.variants.map(synapseVariantName);
    const kinds = [...new Set(block.variants.flatMap((variant) => synapseParameters(variant.type)))]
      .map(synapseShort);
    const row = listRow({
      mark, title: block.name, pills: generic ? [pill(`${block.variants.length} types`)] : [],
      sub: synapsePorts(block.variants[0], generic) || "No ports",
      note: generic ? kinds.join(", ") : "",
      open: () => this.add(block),
      menu: () => [{ label: "Add to Scheme", action: () => this.add(block) }],
    });
    row.classList.add("block-row");
    row.dataset.block = synapseBase(block);
    if (block.description) {
      row.querySelector(".list-main").append(element("div", "list-line block-about", block.description));
    }
    row.title = [block.description, generic ? `The type comes from the links (${types.join(", ")}).` : "",
      "Drag it onto a scheme."].filter(Boolean).join("\n");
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
      title: { refX: 10, refY: SCHEME_HEAD / 2, textAnchor: "start", textVerticalAnchor: "middle" },
      name: { refX: 10, refY: SCHEME_HEAD / 2, textAnchor: "start", textVerticalAnchor: "middle" },
      summary: { refX: 10, textAnchor: "start", textVerticalAnchor: "top", lineHeight: SCHEME_LINE },
    },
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
      line: { connection: true, strokeWidth: 1.6, strokeLinejoin: "round", fill: "none", pointerEvents: "none",
        targetMarker: { name: "block", width: 7, height: 6 } },
    },
  }, true);
}

// NOTE: The name of a block stands right after its title on one line. SVG text does not flow, so the title is
// measured on a canvas with the fonts of the page, and a long name is cut with an ellipsis.
const schemeMeasure = { context: null, fonts: null };

function schemeTextWidth(text, bold) {
  if (!schemeMeasure.context) {
    const style = getComputedStyle(document.body);
    const token = (name, fallback) => style.getPropertyValue(name).trim() || fallback;
    schemeMeasure.context = document.createElement("canvas").getContext("2d");
    schemeMeasure.fonts = [`400 ${token("--font-size-caption", "11px")} ${token("--mono", "monospace")}`,
      `600 ${token("--font-size-small", "12px")} ${token("--font", "sans-serif")}`];
  }
  schemeMeasure.context.font = schemeMeasure.fonts[bold ? 1 : 0];
  return schemeMeasure.context.measureText(text).width;
}

function schemeHead(title, name) {
  const x = Math.round(10 + schemeTextWidth(title, true) + 6);
  let text = name;
  while (text.length > 1 && schemeTextWidth(text, false) > SCHEME_WIDTH - 10 - x) {
    text = `${text.slice(0, -2)}…`;
  }
  return { x, text };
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
  const top = Math.min(...[...items.values()].map((item) => item.y));
  return new Map([...items.values()].map((item) => [item.id, { x: item.rank * (SCHEME_WIDTH + SCHEME_COLUMN_GAP),
    y: item.y - top }]));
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
    const toolbar = element("div", "view-toolbar");
    this.undoButton = keybindings.tip(iconButton("discard", "Undo", () => this.history.undo()), "Undo", "scheme.undo");
    this.redoButton = keybindings.tip(iconButton("redo", "Redo", () => this.history.redo()), "Redo", "scheme.redo");
    this.deleteButton = keybindings.tip(iconButton("trash", "Delete Selected", () => this.removeSelected()),
      "Delete Selected", "scheme.delete");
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
    this.copyButton = element("button", "text-button");
    this.copyButton.type = "button";
    this.copyButton.title = "Copy the scheme to your schemes to change it";
    this.copyButton.append(icon("copy"), "Copy to My Schemes");
    this.copyButton.hidden = true;
    this.copyButton.addEventListener("click", () => openCopySchemeDialog(this.params.name));
    this.saveButton = element("button", "text-button");
    this.saveButton.type = "button";
    this.saveButton.title = `Save the scheme to a file (${SCHEME_FILE_EXTENSION})`;
    this.saveButton.append(icon("save"), "Save");
    this.saveButton.addEventListener("click", () => this.saveFile());
    this.loadButton = element("button", "text-button");
    this.loadButton.type = "button";
    this.loadButton.title = `Load a scheme file (${SCHEME_FILE_EXTENSION}) in place of these blocks: Undo brings ` +
      "them back";
    this.loadButton.append(icon("folder-opened"), "Load");
    this.loadButton.addEventListener("click", () => this.loadFile());
    this.notice = "";
    this.noticeTimer = 0;
    this.replacing = false;
    toolbar.append(blocks, arrange, iconButton("screen-full", "Fit to Window", () => this.fit()), this.copyButton,
      element("span", "toolbar-separator"), this.saveButton, this.loadButton, element("span", "toolbar-separator"),
      this.undoButton, this.redoButton, this.configButton, this.deleteButton, element("span", "toolbar-spacer"),
      this.watch, this.status);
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
      for (const button of [this.undoButton, this.redoButton, this.deleteButton, this.loadButton]) {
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
    const entry = synapse.standard.find((item) => item.name === this.params.name);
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
          node.setPortProp(port.id, "attrs/value", { text, title });
        }
      }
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
    this.graph.on("edge:connected", ({ edge }) => this.narrow(edge));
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
    const title = block ? synapseTitle(block, record.type) : record.block;
    const head = schemeHead(title, record.id);
    return this.graph.createNode({
      shape: "scheme-block", x: record.x || 0, y: record.y || 0, width: SCHEME_WIDTH, height,
      attrs: {
        head: { style: { fill: tone } },
        title: { text: title },
        name: { text: head.text, refX: head.x },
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
    const record = Object.assign({}, node.getData(), { type });
    const fresh = this.createNode(Object.assign({}, record, node.getPosition()));
    this.graph.startBatch("retype");
    node.setData({ type }, { overwrite: false });
    node.attr("title/text", fresh.attr("title/text"));
    node.attr("name/text", fresh.attr("name/text"));
    node.attr("name/refX", fresh.attr("name/refX"));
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
    for (const [cell, on] of [[this.hovered, false], [edge, true]]) {
      const view = cell && this.graph.hasCell(cell) ? this.graph.findViewByCell(cell) : null;
      if (view) {
        view.container.classList.toggle("scheme-link-hover", on);
        cell.attr("line/targetMarker", Object.assign({ name: "block", width: 7, height: 6 },
          on ? { class: "scheme-marker-hover" } : {}), { scheme: "hover" });
      }
    }
    this.hovered = edge;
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
    clearInterval(this.watchTimer);
    clearTimeout(this.noticeTimer);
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
    this.graph.dispose();
  }
}

SchemeView.last = null;
