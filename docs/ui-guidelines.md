# UI guidelines

Rules for the metabox web UI (`web/`). The look follows VS Code. Every new or changed
element must use the tokens below; a value that is not in this file is a bug.

Sources: VS Code design philosophy and CSS layout skills (microsoft/vscode), Fluent 2
layout, GNOME HIG layout, Visual Studio control patterns, Atlassian spacing. Values marked
*(project)* are our own choice where the sources give no number.

## 1. Spacing

- Base unit: 4px. Allowed values for padding, margin and gap:
  `0 2 4 6 8 12 16 20 24 32 40`. Snap anything else (3, 5, 7, 10, 14) to the nearest step.
- 2 and 6 are only for icon padding and optical alignment.
- Use by role, not by eye:

| Role | Value |
|---|---|
| Icon to its text, items inside a toolbar | 4 |
| Label to its control (horizontal), related controls in a row | 8 |
| Control padding (horizontal), list row padding | 8 |
| Between fields of a form (vertical) | 12 |
| Dialog and panel padding | 16 |
| Between groups / sections | 24 |
| Dialog buttons from the content above | 16 |

- Group with whitespace, not with frames. Indent subordinate controls by 16.
- Keep the number of alignment lines low: in a form all labels share one left edge and
  all controls share one left edge.

## 2. Sizes

| Element | Height | Notes |
|---|---|---|
| Button, text input, select, date input | 26 | one height for all form controls *(project)* |
| Compact control (toolbar input, inline select) | 22 | *(project)* |
| Icon button | 22 x 22 | icon 16 |
| List / tree / table row | 22 | *(project, VS Code lists)* |
| Tab bar / part title | 35 | VS Code part title |
| Title bar | 32 | |
| Status bar | 22 | |
| Activity bar button | 48 x 48 | icon 24 |

- A button and an input that stand in one row have the same height, always.
- Button width: at least 72 in a dialog button row, otherwise text + 2 x 12 padding.
- Inputs size to the expected content, not to the window. Full width only for paths.
- Border: 1px everywhere. Focus ring: 1px accent outline, `:focus-visible` only.

## 3. Corner radius

| Tier | Radius | Where |
|---|---|---|
| Control | 4 | buttons, inputs, selects, list rows, tabs, badges |
| Inner | 6 | cards and containers inside a surface; context menus and dropdowns |
| Outer | 8 | dialogs, command palette, panels (dock groups) |
| Pill | height / 2 | counters, chips |

Never mix tiers inside one component and never use other radii.

## 4. Typography

- Font: system UI 13px for everything by default; monospace 12px for numbers, prices,
  times, paths and code.
- Ramp: 26 (page title), 13 semibold (dialog title, section heading), 13 (body),
  12 (secondary, hints, table header), 11 (badges, captions).
- Weights: 400 and 600 only.
- Line height 1.4. Numbers in tables use `font-variant-numeric: tabular-nums` and are
  right-aligned.
- Casing: Title Case for commands, menu items and buttons; sentence case for labels,
  hints and messages. Labels of fields end without a colon when they sit above the field.

## 5. Icons

- 16px for actions and list items, 12px only inside dense rows, 24px only in the
  activity bar. 14px is a bug.
- One stroke style (1.5px line icons). Color from text color, never hard-coded, except
  semantic accents (provider, symbol).
- Prefer a text label to a lone icon. Every icon-only button has a tooltip with its name
  and shortcut.

## 6. Buttons and dialogs

- Dialog layout: title bar, content, then the button row at the bottom right.
- The dialog title bar looks like the window title bar: height 32, title-bar background
  (`--mb-chrome`), bottom border, title 13 semibold, a close icon button (X) at the right.
  `web/workbench.js` adds the X to every dialog, also to dialogs created later; it presses
  the Cancel or Close button of the dialog, so the dialog's own logic runs.
- Order in the button row (left to right): secondary actions, then Cancel, then the
  primary action last (rightmost). Exactly one primary button per dialog.
- The primary button is filled with the accent color; all others are neutral.
- Destructive primary actions use the error color and a verb ("Delete Provider").
- Button text is a verb or verb phrase, at most two words: "Import", "Create", "Close".
- Enter triggers the primary button, Escape triggers Cancel/Close.
- Dialog width from a fixed set: 440 (simple form), 620 (wide), 960 (huge).
- Disabled controls keep their size and use opacity 0.45.

## 7. Forms

- Label above the control (stacked) in dialogs; label left of the control only in
  toolbars. Gap 4 (stacked) or 8 (inline).
- Hint text under the control, 12px muted, gap 4.
- Settings rows are two equal flexible columns: name and description on the left, the
  control on the right, gap 16. Every control fills the right column, so all selects, number
  fields and a path with Browse share one left edge and one width; the column is at least
  `--settings-control-min-width` (240). Never size a control by its text: widths then jump.
  Below 640px the row becomes one column.
- Error text under the control in the error color, replacing the hint.
- A "Browse" button follows its field directly in the same row.
- Check boxes and radio buttons align to the first text line, gap 8 to their label.

### Settings pages

- The page title (`.settings-title`) stays pinned at the top while the page scrolls: sticky,
  dialog background, a 1px `--title-divider` line under it. Every Settings page has it.
- Scroll shadows of a Settings page lie above the content (inputs, selects, charts), not in
  the page background: the top one is `.settings-title::after`, the bottom one is a sticky
  `.settings-page::after`. `workbench.js` sets `.scrolled` (content hidden above) and `.more`
  (content hidden below) on every `.settings-page` on scroll, resize and content change.
- A chart that waits for data (the benchmark) is drawn empty at once: axes, grid and units
  with a placeholder range, never a blank box. Results of an earlier run are not shown when
  the dialog is opened again; a running benchmark is.
- Settings are saved at once on every change (select: on change, number and text field:
  on Enter or leaving the field). There is no Save button and no "saved automatically" text:
  the missing button says it. Only a failed save shows a message (error color) under the form.
- A command that changes settings is a settings row too: name and a clear description of
  what it changes on the left, the button on the right ("Restore Defaults" → Reset).
- Order inside a block: heading, description, result box (if any), option rows, action
  buttons (right-aligned) at the very bottom. Buttons never sit in the heading.
- Each block of a settings page is a `section.settings-section`; blocks are split by one thin
  line (1px `--grid`) with 16 above and below. Nothing else draws lines between blocks.
- A path field stands under its name and description at full width, Browse right after it.
- Output of a command (progress, live text, chart) sits in a result box: rounded (6),
  input background, border; the command's options and buttons go under that box.
- Progress bars are 4px, rounded, accent value on a `--hover` track.
- Browse for a folder opens the system folder dialog in the desktop window
  (`metaboxGui.chooseFolder`, GTK file chooser through the desktop portal, so KDE shows its
  own dialog); in a plain browser it falls back to the built-in folder dialog.

## 8. Lists, trees, tables

- Row height 22, selection spans the full row width, hover uses the hover color.
- Tree indent 16 per level; chevron 16, icon 16, gap 4.
- Tables: sticky header, header 12px semibold muted, cells 22 high with padding 0 x 8,
  numbers right.
- A navigation list inside a dialog (Settings sections) uses the control height 26.
- Truncate long text with `overflow: hidden; white-space: nowrap; text-overflow: ellipsis`
  plus `min-width: 0` on flex children, and show the full text in a tooltip.

## 9. Scrolling

- Scrollbars are always visible when content overflows: 10px, grey thumb, never overlay
  scrollbars that hide while idle (`::-webkit-scrollbar` in `workbench.css`).
- A scroll area inside a dialog also shows a scroll shadow at the edge where content is
  hidden (class `.scroll-shadow`; database options and format lists have it). This shadow is
  the area background, so opaque content covers it; Settings pages use overlay shadows
  (section 7) instead.
  The area needs `--scroll-surface` set to its own background (default `--bar`).

## 10. Color

- Use theme variables only (`--text`, `--muted`, `--border`, `--hover`, `--selected`,
  `--mb-accent`, `--error-color`, ...). No hex values in component CSS.
- Accent is for focus, primary buttons, the active activity-bar item and progress.
  Not for tabs, menus or selection backgrounds (those are neutral grey).
- Menus and popups use the title bar background.

### Dialog colors (Arc+, sampled from VS Code Settings)

| Token | Arc+ | Use |
|---|---|---|
| `--dialog-background` | #262a2f | dialog body, same as the editor |
| `--dialog-border` | #4b4f58 | dialog outline |
| `--title-divider` | #1b1e21 | line under a dialog title bar |
| `--mb-input`, `--input-border` | #232428, #232428 | input, select and number field (no visible border) |
| `--button-background`, `--button-border` | #424955 | neutral buttons |
| `--text-secondary` | #c3c8cf | descriptions and hints: readable, not grey |
| `--row-hover` | #292c32 | settings row and navigation hover |

Other themes fall back to `--bar`, `--border`, `--muted` and `--hover`.

- Descriptions and hints use `--text-secondary`; `--muted` is only for captions, counters
  and disabled-looking text.
- Settings navigation: active item is bold text, not a filled block; a settings row gets
  the `--row-hover` background under the mouse.
- Native control look is off (`appearance: none`): WebKitGTK otherwise paints selects and
  number fields with the GTK theme, so they get other colors than text fields. Selects draw
  their own chevron in the text color; number fields have no spin buttons.

## 11. Implementation rules

- Put sizes into CSS custom properties in one place (`web/workbench.css`, block `:root`):
  `--space-*`, `--control-height`, `--control-height-compact`, `--radius-control`,
  `--radius-inner`, `--radius-outer`. Components reference the variables, never numbers.
- One shared class per control kind: `.button`, `.button.primary`, `.input`, `.select`,
  `.icon-button`. Do not style controls per dialog. The full list is in section 12.
- Do not add new `!important`.
- Check every change at 100% and 125% zoom and in a light and a dark theme.

## 12. Tokens and templates

All tokens live in `web/workbench.css` (`:root`). Theme files only set colors.

| Token | Value | Use |
|---|---|---|
| `--space-2` ... `--space-40` | 2 4 6 8 12 16 20 24 32 40 | every padding, margin and gap |
| `--control-height` | 26 | buttons, inputs, selects, dialog tabs, dialog nav rows |
| `--control-height-compact` | 22 | toolbar inputs and buttons, menubar items |
| `--row-height` | 22 | tree, list, table and palette rows |
| `--icon-button-size` / `--icon-size` | 22 / 16 | icon buttons and their glyphs |
| `--icon-size-dense` / `--icon-size-large` | 12 / 24 | dense rows / activity bar |
| `--control-padding` / `--button-padding` | 8 / 12 | inside inputs / inside buttons |
| `--button-min-width` | 72 | buttons in a dialog button row |
| `--settings-control-min-width` | 240 | minimum width of the control column in settings rows |
| `--radius-control` / `--radius-inner` / `--radius-outer` / `--radius-pill` | 4 / 6 / 8 / pill | section 3 |
| `--font-size` / `--font-size-small` / `--font-size-caption` | 13 / 12 / 11 | body / secondary / badges |
| `--font-size-page-title` | 26 | welcome `h1` |
| `--scrollbar-size`, `--scrollbar-thumb`, `--scroll-shadow` | 10 / grey / black 45% | scrollbars and scroll shadows |
| `--line-height` | 1.4 | body text |
| `--disabled-opacity` | 0.45 | every disabled control |
| `--dialog-width`, `--dialog-width-wide`, `--dialog-width-huge` | 440 / 620 / 960 | `dialog`, `.wide`, `.huge` |
| `--title-bar-height`, `--status-bar-height`, `--tab-height`, `--activity-size` | 32 / 22 / 35 / 48 | workbench parts |
| `--button-background`, `--mb-input`, `--mb-popup-border` | per theme | neutral button, input field, popup border |

Shared control classes (the legacy selectors in brackets get the same rule, so old markup
needs no change):

| Class | Height | Legacy selectors |
|---|---|---|
| `.button` | 26 | `dialog menu button`, `.disk-bar button`, `.settings-button` |
| `.button.primary` | 26 | `dialog menu button.primary`, `.settings-button.primary`, `.dictionary-update` |
| `.button.danger` | 26 | none yet |
| `.button.compact` | 22 | `.text-button` |
| `.input`, `.select` | 26 | `dialog input`, `dialog select`, `.palette input` |
| `.input.compact`, `.select.compact` | 22 | `.view-toolbar input`, `.series-interval`, `.disk-groups input` |
| `.icon-button` | 22 x 22 | none |
| `.segmented` + `.segment` | 26 (22 in a toolbar) | none |

A `hidden` attribute always wins over the control `display`.

### Template: simple dialog (440)

```html
<dialog id="example-dialog">
  <form method="dialog">
    <h2>Rename Symbol</h2>
    <label>Name <input id="example-name" required></label>
    <p class="hint">Letters, digits, dot, dash and underscore.</p>
    <label>Provider <select id="example-provider"></select></label>
    <p id="example-error" class="error"></p>
    <menu><button value="cancel" formnovalidate>Cancel</button><button value="ok" class="primary">Rename</button></menu>
  </form>
</dialog>
```

`dialog > form` is a column with gap 12; a `.hint` right after a `label` moves up to gap 4;
an empty `p.error` is hidden; `menu` adds 4 more, so the buttons stand 16 below the content.

### Template: field with Browse

```html
<label>Database folder
  <div class="settings-inline"><input class="settings-path" type="text"><button type="button" class="button">Browse…</button></div>
</label>
```

### Template: toolbar row (compact)

```html
<div class="view-toolbar">
  <span class="view-caption">From</span>
  <input type="datetime-local">
  <button type="button" class="text-button">Go</button>
  <button type="button" class="icon-button" title="Refresh (Ctrl+Alt+R)"><svg>…</svg></button>
</div>
```

### Template: settings row

```html
<div class="settings-row">
  <div class="settings-text">
    <div class="settings-label">Page Size</div>
    <div class="settings-description">Size of one database file.</div>
  </div>
  <select class="settings-select">…</select>
</div>
```

### Template: list row and table

```html
<div class="disk-list" role="listbox">
  <div class="disk-entry" role="option"><span class="disk-icon">▸</span><span class="disk-name">quotes</span><span class="disk-size"></span><span class="disk-date">10/1/2026</span></div>
</div>
<div class="dictionary-table-wrap"><table class="dictionary-table"><tr><th>Code</th></tr><tr><td>EURUSD</td></tr></table></div>
```

### Recipe for a new component

1. Use a shared control class; add a new one only for a new control kind.
2. Write spacing as `var(--space-N)` by the role table in section 1.
3. Pick the radius tier from section 3, the font size from section 4.
4. Colors only from theme variables.
5. Run the measurement script (section 13) and the review checklist.

## 13. How the restyle was done (November 2026)

What changed:

1. Added the token block to `web/workbench.css` and one rule per control kind (section 12).
2. Replaced raw sizes in `style.css`, `settings.css` and `messages.css` with tokens; removed
   per-dialog button and input styles (`dialog menu button`, `.disk-bar button`,
   `.dictionary-update`, `.settings-button`, `.text-button`, `.series-interval`, ...).
3. Dialogs: padding 16, radius 8, title bar like the window with an X, form gap 12, hint gap 4, buttons 16
   below the content. Disk dialog buttons reordered: Preview, Close, Import.
4. Lists and tables: rows 22, cells padding 0 x 8, numbers in tabular monospace.
5. Activity bar: 48 x 48 buttons, 2px full-height accent indicator, no hover fill (VS Code).
6. Tree: indent 16, chevron 16 (was 14), icon 16, gap 4.
7. Focus: 1px accent outline on `:focus-visible`; the old `!important` focus rule is gone.
8. Accent removed from selection fills: segments, palette rows and Settings sections use
   the neutral selection colors; dictionary tab underline uses the text color.

Measure with `node scripts/uiaudit.js after` (needs Node and Playwright; it serves `web/`
with a mocked `/api`, writes screenshots and `report.json` to `/tmp/metabox-ui/after`, and
prints the control heights per dialog). Measured on every dialog (provider, import, formats, disk, dictionary,
all Settings pages), heights of buttons, inputs and selects:

| | Before | After |
|---|---|---|
| Distinct heights | 11 (17, 20, 21, 22, 24, 26, 27, 28, 30, 32, 33) | 2 (26 controls, 22 compact) |
| Dialog padding | 22 / 24 / 20 | 16 |
| Radii in use | 0, 3, 4, 5, 6, 8, 10 | 4, 6, 8, pill |

Known exceptions left on purpose: the welcome watermark (40px decorative logo), window
control width 46 (Windows/VS Code caption buttons), chart canvases.

Open items for the owners of the code:

- Settings → Database has two primary buttons (Save, Run Benchmark) on one page; make
  Run Benchmark a normal button.
- The candle style arrows `‹` `›` in Settings → Charts should become `.icon-button` with
  tooltips.
- New markup should use `.button`, `.input`, `.select` instead of bare elements.

## Review checklist

1. All controls in a row have the same height.
2. Every spacing value is on the ramp.
3. Radius matches the tier of the element.
4. One primary button, at the right end of the button row.
5. Labels share one alignment line.
6. No icon is 14px; every icon-only button has a tooltip.
7. No hard-coded color in component CSS.
8. Every dialog has the title bar with an X; every overflowing area shows a scrollbar.
