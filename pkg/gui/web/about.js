"use strict";

// NOTE: Help → About metabox. Versions of the program and of the Go modules come from
// GET /api/about (the build information of the binary); versions of the desktop window come from
// the Electron preload (window.metaboxGui.versions). Everything else about the libraries is
// written here: when a library is added to go.mod or web/vendor, add it to the lists below.

const ABOUT_TAGLINE = "Trading robots desk and quotes database";
const ABOUT_COPYRIGHT = `Copyright © 2026 ${APP_NAME} authors. All rights reserved.`;
const ABOUT_LICENSE = "This software and its documentation are proprietary and confidential. No permission " +
  "is granted to use, copy, modify, merge, publish, distribute, sublicense or sell copies of this software, in " +
  "whole or in part, without the prior written consent of the copyright holders.\n\nTHE SOFTWARE IS PROVIDED " +
  "\"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED.";

const ABOUT_FEATURES = [
  { icon: "database", text: "Tick and candle database" },
  { icon: "graph-line", text: "Charts and indicators" },
  { icon: "robot", text: "Robots and terminal emulators" },
  { icon: "beaker", text: "Strategy tester" },
  { icon: "cloud-download", text: "Import from disk and web" },
];

// NOTE: Go modules linked into the binary, by module path. A module that is not listed here is
// still shown (the build information knows it), only without license and purpose.
const ABOUT_MODULES = {
  "github.com/ferrobit/go-series": { name: "go-series", license: "MIT", owner: "© 2026 The go-series Authors",
    role: "Time series database of quotes", url: "https://github.com/ferrobit/go-series" },
  "github.com/ferrobit/go-setjmp": { name: "go-setjmp", license: "MIT", owner: "© 2026 The go-setjmp Authors",
    role: "setjmp and longjmp for cgo calls", url: "https://github.com/ferrobit/go-setjmp" },
  "github.com/BurntSushi/toml": { name: "TOML", license: "MIT", owner: "© 2013 TOML authors",
    role: "Settings and the symbol dictionary", url: "https://github.com/BurntSushi/toml" },
  "github.com/bodgit/sevenzip": { name: "sevenzip", license: "BSD-3-Clause", owner: "© 2020 Matt Dainty",
    role: "7-Zip archives of quotes", url: "https://github.com/bodgit/sevenzip" },
  "github.com/bodgit/plumbing": { name: "plumbing", license: "BSD-3-Clause", owner: "© 2019 Matt Dainty",
    role: "I/O helpers of the 7-Zip reader", url: "https://github.com/bodgit/plumbing" },
  "github.com/bodgit/windows": { name: "windows", license: "BSD-3-Clause", owner: "© 2020 Matt Dainty",
    role: "Windows file times in 7-Zip archives", url: "https://github.com/bodgit/windows" },
  "github.com/klauspost/compress": { name: "compress", license: "BSD-3-Clause, Apache-2.0",
    owner: "© 2012 The Go Authors, © 2019 Klaus Post", role: "zstd, gzip and zip decompression",
    url: "https://github.com/klauspost/compress" },
  "github.com/ulikunitz/xz": { name: "xz", license: "BSD-3-Clause", owner: "© 2014–2022 Ulrich Kunitz",
    role: "xz and LZMA archives", url: "https://github.com/ulikunitz/xz" },
  "github.com/andybalholm/brotli": { name: "brotli", license: "MIT", owner: "© 2009–2016 The Brotli Authors",
    role: "Brotli decompression", url: "https://github.com/andybalholm/brotli" },
  "github.com/pierrec/lz4/v4": { name: "lz4", license: "BSD-3-Clause", owner: "© 2015 Pierre Curto",
    role: "LZ4 decompression", url: "https://github.com/pierrec/lz4" },
  "github.com/stangelandcl/ppmd": { name: "ppmd", license: "MIT",
    owner: "© 2022 Clayton Stangeland, © 2014 Adam Hathcock", role: "PPMd decompression",
    url: "https://github.com/stangelandcl/ppmd" },
  "github.com/hashicorp/golang-lru/v2": { name: "golang-lru", license: "MPL-2.0", owner: "© 2014 HashiCorp, Inc.",
    role: "Cache of the 7-Zip reader", url: "https://github.com/hashicorp/golang-lru" },
  "github.com/spf13/afero": { name: "afero", license: "Apache-2.0", owner: "© Steve Francia and contributors",
    role: "File system layer of the 7-Zip reader", url: "https://github.com/spf13/afero" },
  "go4.org": { name: "go4", license: "Apache-2.0", owner: "© The go4 Authors", role: "Helpers of the 7-Zip reader",
    url: "https://github.com/go4org/go4" },
  "golang.org/x/text": { name: "x/text", license: "BSD-3-Clause", owner: "© 2009 The Go Authors",
    role: "Text encodings of imported files", url: "https://pkg.go.dev/golang.org/x/text" },
  "go.yaml.in/yaml/v3": { name: "yaml", license: "MIT, Apache-2.0", owner: "© 2011–2019 Canonical Ltd",
    role: "YAML", url: "https://github.com/yaml/go-yaml" },
};

const ABOUT_WEB = [
  { name: "dockview", version: "8.8.3", license: "MIT", owner: "© 2021 mathuo",
    role: "Panels, tabs and splits of the workbench", url: "https://dockview.dev" },
  { name: "Apache ECharts", version: "6.1.0", license: "Apache-2.0", owner: "© 2017–2026 The Apache Software Foundation",
    role: "Charts, indicators and the benchmark plot", url: "https://echarts.apache.org" },
  { name: "AntV X6", version: "3.1.8", license: "MIT", owner: "© 2021–2025 Alipay.inc",
    role: "Scheme editor of function blocks", url: "https://github.com/antvis/x6" },
  { name: "dagre", version: "3.1.4", license: "MIT", owner: "© 2012–2014 Chris Pettitt",
    role: "Arrangement of the blocks of a scheme", url: "https://github.com/dagrejs/dagre" },
];

const ABOUT_WINDOW = [
  { name: "Electron", key: "electron", license: "MIT", owner: "© Electron contributors, © GitHub Inc.",
    role: "Desktop window (default engine)", url: "https://www.electronjs.org" },
  { name: "Chromium", key: "chrome", license: "BSD-3-Clause", owner: "© The Chromium Authors",
    role: "Web engine of the Electron window", url: "https://www.chromium.org" },
  { name: "Node.js", key: "node", license: "MIT", owner: "© Node.js contributors, © OpenJS Foundation",
    role: "Runtime of the Electron shell", url: "https://nodejs.org" },
  { name: "WebKitGTK", license: "LGPL-2.1, BSD-2-Clause", owner: "© The WebKitGTK Team and contributors",
    role: "Native window on Linux (--engine native), loaded from the system", url: "https://webkitgtk.org" },
  { name: "Microsoft Edge WebView2", license: "Microsoft Software License", owner: "© Microsoft Corporation",
    role: "Native window on Windows (--engine native), loaded from the system",
    url: "https://developer.microsoft.com/microsoft-edge/webview2" },
];

const ABOUT_ART = [
  { name: "Inter", version: "4", license: "OFL-1.1", owner: "© 2016 The Inter Project Authors",
    role: "Interface font", url: "https://rsms.me/inter", sample: "Aa Бб 0123", font: "var(--font)" },
  { name: "JetBrains Mono", version: "2", license: "OFL-1.1", owner: "© 2020 The JetBrains Mono Project Authors",
    role: "Prices, tables and code", url: "https://www.jetbrains.com/lp/mono", sample: "1.08393 {}",
    font: "var(--mono)" },
  { name: "Codicons", license: "CC-BY-4.0, MIT", owner: "© Microsoft Corporation",
    role: "Icons of menus, panels and dialogs", url: "https://github.com/microsoft/vscode-codicons",
    icons: ["graph-line", "robot", "database", "beaker", "plug", "sparkle"] },
  { name: "Arc+", version: "1.0.2", license: "MIT", owner: "© 2020 Phil H",
    role: "Bundled color themes Arc+ and Arc+ Light", url: "https://github.com/phil-harmoniq/arc-plus",
    swatches: ["--mb-accent", "--up", "--down", "--warning-color"] },
];

const ABOUT_NOTICES = [
  "MetaTrader is a trademark of MetaQuotes Ltd. Names of brokers, exchanges and data vendors (Binance, Bybit, " +
    "Dukascopy, Finam, HistData.com, Kraken, MOEX, OKX and others) are trademarks of their owners and are " +
    `used only to name the formats and sources ${APP_NAME} can read.`,
  `Market data downloaded or imported by ${APP_NAME} belongs to its providers and is subject to their terms of use.`,
  "Open source licenses of the libraries are kept next to their files: web/vendor/*.license.md, " +
    "web/themes/*.license.md and the LICENSE files of the Go modules.",
];

let aboutRecord = null;

function aboutVersions() {
  const gui = window.metaboxGui;
  if (gui && gui.versions) {
    return gui.versions;
  }
  const chrome = /Chrome\/([\d.]+)/.exec(navigator.userAgent);
  return chrome ? { chrome: chrome[1] } : {};
}

function aboutEngine() {
  const gui = window.metaboxGui;
  if (gui && gui.engine === "electron") {
    return "Electron window";
  } else if (gui) {
    return "Native window";
  }
  return "Web browser";
}

function aboutLink(text, url) {
  const link = element("a", "about-link", text);
  link.href = url;
  link.target = "_blank";
  link.rel = "noopener";
  link.title = url;
  return link;
}

function aboutBadge(license) {
  const box = element("span", "about-licenses");
  for (const name of license.split(", ")) {
    const tone = /^(MIT|BSD|Apache|ISC)/.test(name) ? "permissive" : /^(OFL|CC-BY)/.test(name) ? "art" :
      /^(LGPL|MPL)/.test(name) ? "copyleft" : "other";
    box.append(element("span", `about-badge about-badge-${tone}`, name));
  }
  return box;
}

function aboutRow(item) {
  const row = element("div", "about-row");
  const name = element("div", "about-row-name");
  name.append(aboutLink(item.name, item.url));
  if (item.local) {
    name.append(element("span", "about-local", "in-tree"));
  }
  const version = element("span", "about-row-version", item.version || "");
  const text = element("div", "about-row-text");
  text.append(element("span", "about-row-role", item.role || ""), element("span", "about-row-owner", item.owner || ""));
  row.append(name, version, aboutBadge(item.license || "see module"), text);
  return row;
}

function aboutSection(iconName, title, note, rows) {
  return group(iconName, title, note, ...rows);
}

function aboutModules(record) {
  const result = (record ? record.modules : Object.keys(ABOUT_MODULES).map((path) => ({ path, version: "" })))
    .map((module) => {
      const known = ABOUT_MODULES[module.path] || { name: module.path, url: `https://pkg.go.dev/${module.path}` };
      return { ...known, version: module.version, local: module.local };
    });
  result.unshift({ name: "Go standard library", version: record ? record.go : "", license: "BSD-3-Clause",
    owner: "© 2009 The Go Authors", role: "Runtime, HTTP server, archives, JSON", url: "https://go.dev" });
  return result;
}

function aboutLibraries(record) {
  const versions = aboutVersions();
  const engines = ABOUT_WINDOW.map((item) => ({ ...item, version: item.key ? versions[item.key] || "" : "" }));
  const modules = aboutModules(record);
  const box = element("div", "about-page");
  box.append(
    aboutSection("package", "Go modules", `${modules.length} in the binary`, modules.map(aboutRow)),
    aboutSection("browser", "Web interface", `${ABOUT_WEB.length} libraries`, ABOUT_WEB.map(aboutRow)),
    aboutSection("window", "Desktop window", "engines", engines.map(aboutRow)));
  return box;
}

function aboutArt() {
  const box = element("div", "about-page about-art");
  for (const item of ABOUT_ART) {
    const card = element("div", "about-art-card");
    const preview = element("div", "about-art-preview");
    if (item.sample) {
      const sample = element("span", "about-art-sample", item.sample);
      sample.style.fontFamily = item.font;
      preview.append(sample);
    } else if (item.icons) {
      preview.append(...item.icons.map((name) => icon(name)));
    } else if (item.swatches) {
      preview.append(...item.swatches.map((name) => {
        const swatch = element("span", "about-swatch");
        swatch.style.background = `var(${name})`;
        return swatch;
      }));
    }
    const head = element("div", "about-art-head");
    head.append(aboutLink(item.name, item.url), element("span", "about-row-version", item.version || ""));
    card.append(preview, head, element("div", "about-row-role", item.role), element("div", "about-row-owner",
      item.owner), aboutBadge(item.license));
    box.append(card);
  }
  return box;
}

function aboutLegal() {
  const box = element("div", "about-page");
  const license = element("div", "about-license", ABOUT_LICENSE);
  const notices = element("ul", "about-notices");
  notices.append(...ABOUT_NOTICES.map((text) => element("li", "", text)));
  box.append(group("law", `License of ${APP_NAME}`, "proprietary", element("div", "about-owner", ABOUT_COPYRIGHT),
    license), group("shield", "Trademarks and data", "", notices));
  return box;
}

function aboutHero(record) {
  const hero = element("div", "about-hero");
  const logo = element("div", "about-logo");
  const image = element("img");
  image.src = "icon.svg";
  image.alt = "";
  logo.append(image);
  const text = element("div", "about-hero-text");
  const title = element("div", "about-title");
  title.append(element("span", "about-name", APP_NAME), element("span", "about-version",
    `v${record ? record.version : "…"}`));
  const build = [];
  if (record && record.revision) {
    build.push(`rev ${record.revision}${record.modified ? "+" : ""}`);
  }
  if (record && record.built) {
    build.push(record.built.slice(0, 10));
  }
  if (record) {
    build.push(record.system);
  }
  const chips = element("div", "about-chips");
  chips.append(...ABOUT_FEATURES.map((feature) => {
    const chip = element("span", "about-chip");
    chip.append(icon(feature.icon), element("span", "", feature.text));
    return chip;
  }));
  text.append(title, element("div", "about-tagline", ABOUT_TAGLINE), element("div", "about-build", build.join(" · ")),
    chips);
  hero.append(logo, text);
  return hero;
}

function aboutCard(iconName, tone, title, value, note) {
  const card = element("div", "about-card");
  const text = element("div", "about-card-text");
  text.append(element("div", "about-card-title", title), element("div", "about-card-value", value),
    element("div", "about-card-note", note));
  card.append(iconTile(iconName, tone), text);
  return card;
}

function aboutCards(record) {
  const versions = aboutVersions();
  const engine = versions.electron ? `Electron ${versions.electron}` : versions.chrome ?
    `Chromium ${versions.chrome}` : "";
  const parts = versions.electron ? [`Chromium ${versions.chrome}`, `Node.js ${versions.node}`] :
    [navigator.platform];
  const box = element("div", "about-cards");
  box.append(
    aboutCard("code", "", "Server", record ? record.go : "Go", record ? `${record.system} · ` +
      `${record.modules.length} modules` : "build information is not available"),
    aboutCard("window", "success", aboutEngine(), engine || "Web page", parts.join(" · ") || navigator.platform),
    aboutCard("sparkle", "warning", "Made with", "Claude by Anthropic", "Designed and written in Claude Code"));
  box.lastChild.classList.add("about-card-claude");
  return box;
}

function aboutText(record) {
  const versions = aboutVersions();
  const lines = [`${APP_NAME} ${record ? record.version : ""}`.trim(), ABOUT_COPYRIGHT];
  if (record) {
    lines.push(`Build: ${[record.revision, record.built, record.system].filter(Boolean).join(", ")}`,
      `Go: ${record.go}`);
  }
  lines.push(`Window: ${aboutEngine()} ${Object.entries(versions).map(([name, value]) => `${name} ${value}`)
    .join(", ")}`.trim(), "", "Go modules:");
  for (const module of aboutModules(record)) {
    lines.push(`  ${module.name} ${module.version || ""} (${module.license || "see module"})`);
  }
  lines.push("", "Web libraries:");
  for (const item of [...ABOUT_WEB, ...ABOUT_ART]) {
    lines.push(`  ${item.name} ${item.version || ""} (${item.license})`);
  }
  lines.push("", "Made with Claude by Anthropic (Claude Code).");
  return lines.join("\n");
}

function aboutTabs(pages) {
  const tabs = element("div", "dialog-tabs about-tabs");
  const buttons = pages.map((page, index) => {
    const button = element("button", "dialog-tab");
    button.type = "button";
    button.append(icon(page.icon), element("span", "", page.title));
    button.addEventListener("click", () => {
      buttons.forEach((other, position) => other.classList.toggle("active", position === index));
      pages.forEach((other, position) => {
        other.node.hidden = position !== index;
      });
    });
    return button;
  });
  tabs.append(...buttons);
  buttons[0].click();
  return tabs;
}

async function openAboutDialog() {
  const context = formDialog({ title: `About ${APP_NAME}`, icon: "info", className: "huge resizable about-dialog",
    cancel: "Close", build: (context) => {
      context.dialog.id = "about-dialog";
    } });
  const copy = element("button", "button");
  copy.type = "button";
  copy.append(icon("copy"), element("span", "", "Copy Info"));
  context.side.append(copy);
  const paint = (record) => {
    const pages = [
      { icon: "library", title: "Libraries", node: aboutLibraries(record) },
      { icon: "symbol-color", title: "Fonts, Icons and Themes", node: aboutArt() },
      { icon: "law", title: "Legal", node: aboutLegal() },
    ];
    context.body.replaceChildren(aboutHero(record), aboutCards(record), aboutTabs(pages),
      ...pages.map((page) => page.node));
  };
  copy.addEventListener("click", () => {
    if (!navigator.clipboard) {
      log("Clipboard is not available.", "error");
      return;
    }
    navigator.clipboard.writeText(aboutText(aboutRecord)).then(() => log(`Copied the information about ${APP_NAME}.`),
      () => log("Clipboard is not available.", "error"));
  });
  paint(aboutRecord);
  if (aboutRecord) {
    return;
  }
  try {
    aboutRecord = await api("GET", "/api/about");
    if (context.dialog.open) {
      paint(aboutRecord);
    }
  } catch (error) {
    context.fail(error);
  }
}
