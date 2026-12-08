# UI guidelines

The rules of the metabox interface (`pkg/gui/web/`). They describe the product as it is built now,
not a wish list: every value below is a token in `pkg/gui/web/workbench.css` or
`pkg/gui/web/dialogs.css`, or a class in the style sheets. A value that is not listed here is a bug.
When a rule and the code disagree, fix one of them in the same change. How to add things in code is
told in `docs/ui-development.md`.

The interface is a trading desk in the style of an IDE (VS Code is the reference): dense, flat,
quiet. Color means something (direction of the price, state, the primary action) and is never
decoration.

## 1. What the window is made of

```
title bar     brand · menus · command center · side bar and panel toggles · window buttons   36 px
activity bar  one icon per side view, settings at the bottom; the icons are dragged         48 px
side bar      views as panels: Market Watch, Robots, Tester, Test Data, Terminals           304 px
editor area   tabs: Home, charts, quotes tables, robot pages, test run pages
panel         tabs: Positions, Orders, History, Journal, Output                             232 px
status bar    terminals · robots · equity · last message · demo mark · theme                 22 px
```

- The activity bar only shows and hides side views. A click on the icon of the view in front puts
  it away: a view alone in its side bar is hidden with it and keeps its place, a view among other
  tabs is closed. The icons are dragged into any order, also under the spacer; the order is kept
  in `metabox.activity.order`. An icon of a side view dropped on the dock puts its view there
  (`placeSide`): on the middle or the tab strip of a group among its tabs, on an edge of a group
  next to it, on an edge of the window as a new column or row. A mark shows the place.
- A side view is a panel of the dock like Output: its tab is dragged to another group, to an edge
  (a second side bar, a split of the column) or out into a floating window. Views in one side bar
  are tabs: up to three, the one in front has a caption and the others are icons; from four on
  every tab is an icon. The buttons of the view in front sit in the header of its group. Ctrl+B
  hides and shows every side bar without closing its views.
- The side bar shows lists and trees: what exists and what state it is in. It never holds forms.
- The editor area shows one thing in detail: a chart, a robot, a test run. A page is opened from
  a list row and gets a tab.
- The editor area never collapses. When its last tab is closed, dragged into another group or
  moved to a floating window, the area keeps its place and its size, hides its empty tab strip and
  shows the watermark: the sign of the program pressed into the background (`--watermark-size`,
  `--watermark-opacity`) and the commands to start with, each a row that runs its command, with
  its shortcut. A small area drops the sign first, then the commands. The next page opens there.
  Other groups that lose their last tab close as before.
- The panel shows what changes all the time: trades and logs.
- A panel that is brought up shows where it is. When a command or a link puts a side view, a tab
  of the panel or a page that is open already in front, a wave runs over it once: a crest in the
  accent color from the side that faces what was pressed, and a frame that fades (`panelWave` in
  `pkg/gui/web/workbench.js`). A panel that was in front already would show no change at all
  without it. No wave: a page that is opened anew (it shows itself), a panel in the group of the
  press (the eye is there), a click on a tab, Ctrl+B and Ctrl+J. Settings → Interface has three
  switches, all on: Animate on Panel Activation (a command: a menu, a key, the activity bar),
  Animate on Navigation to a Panel (a link: a page, the status bar, a popover of a chart) and
  Animate Only When Nothing Switches (a wave only over a panel that was in front already; one
  that comes to the front shows itself and gets none). With reduced motion only the
  frame shows. The wave runs once after an action of the user and never by itself.
- The status bar is the summary of the desk. The first item has the accent background and tells
  how many terminals are connected. An error replaces the message with a red item.
- Every action has one command (`commands` in `pkg/gui/web/app.js`). Menus, the palette, shortcuts
  and buttons run commands, they do not own logic. A new action starts with a command.
- Keys belong to commands (`keybindings`), the user changes them in Settings → Keyboard. A menu or
  a tooltip shows the keys the user has now, never a typed text.
- Ten menus in this order: File, Edit, View, Chart, Trade, Robots, Tester, Tools, Window, Help
  (File, Edit, View first and Tools, Window, Help last, as in desktop programs; the menus of the
  desk stand between them). What goes where:
  - File: scheme files, import of test data. Edit: Undo, Redo, Delete, Rename, Select All, Arrange.
  - View: the palette, the side bar and the panel, every side view and every panel tab, the layout.
  - Chart: indicators, the candle style and the switches of the charts.
  - Trade: orders, positions and terminals. Robots: attach, start, stop.
  - Tester: a new test run and the replay (start, step, breakpoints, the replay terminal).
  - Tools: dictionaries and catalogs, Demo Mode, then Theme, Keyboard Shortcuts and Settings last.
  - Window: splits, floating, color and closing of the pages. Help: Home, references, About.
- A command stands in one menu only. A command that cannot run now is disabled, not hidden. At most
  25 items in a menu, groups of up to seven between separators, a submenu only for a list of
  choices. The scene `menu-rules` of the stand checks the order, the repeats and that a command with
  keys is in a menu.

## 2. Tokens

### Spacing

Only these steps: `2, 4, 6, 8, 12, 16, 20, 24, 32, 40` (`--space-N`).

| Use | Step |
| --- | --- |
| icon to its label, pill to pill | 4–6 |
| controls in one row | 8 |
| fields of one form, cards in a list | 12 |
| padding of a dialog, a card, a page section | 16 |
| sections of a page | 16–24 |

### Sizes

| Token | Value | Use |
| --- | --- | --- |
| `--control-height` | 26 | buttons, fields, selects in dialogs and pages |
| `--control-height-compact` | 22 | the same in toolbars and popovers |
| `--control-height-large` | 36 | the two order buttons, nothing else |
| `--row-height` | 22 | rows of trees and lists |
| `--table-row-height` | 24 | rows of tables |
| `--tab-height`, `--side-header-height` | 35 | tabs and the header of the side bar |
| `--icon-size` / `--icon-button-size` | 16 / 22 | an icon and its hit area |
| `--dialog-width`, `-wide`, `-huge` | 440 / 620 / 960 | the only dialog widths |
| `--dialog-title-height` | 36 | the title bar of a dialog, equal to the window title bar |
| `--icon-tile-size` | 40 | the picture of a lead, a confirmation, a provider card |
| `--split-size` | 190 | the default width of the left pane of a split dialog |
| `--watermark-size` | 128 | the sign of the program in the empty editor area |

### Radius

`--radius-control` 4 for controls and rows, `--radius-inner` 6 for cards, menus and popovers,
`--radius-outer` 8 for dialogs, `--radius-pill` for pills. Panels of the dock have no radius.

### Motion

The wave over a panel that is brought up (section 1). It changes only `transform` and `opacity`
of a layer of its own.

| Token | Value | Use |
| --- | --- | --- |
| `--wave-time` | 0.7 s | the crest crosses the panel and leaves it |
| `--wave-stay` | 1.2 s | the frame comes, stays and fades |
| `--wave-length` | 55% | the tail behind the crest, a share of the panel |
| `--wave-tint` / `--wave-crest` | 20% / 70% | the accent color in the tail and in the crest |

### Type

- UI font Inter (`--font`), numbers and paths JetBrains Mono (`--mono`). Both are vendored in
  `pkg/gui/web/vendor/fonts`, nothing is loaded from the network.
- Sizes: 13 base, 12 small (toolbars, tables, popovers), 11 caption (table heads, hints),
  15 title of a section, 20 title of a page, 22 the number of a tile.
- Weights: 400 text, 600 titles and the active item. No other weight, no italics.
- Every number that can be compared with another one is mono with `tabular-nums` and is aligned
  to the right in a table.
- Sentence case for texts, Title Case for commands, menu items and buttons
  (`Attach Robot…`). An ellipsis means "a dialog follows". Captions of table heads and of side
  bar sections are upper case 11 px.
- The interface language is English. Prices never get a thousands separator, money always
  gets two decimals and a sign when it is a result (`+1,843.20`, `−412.60`).

### Color

Colors come from the theme: use the derived tokens of `body` (`--background`, `--mb-chrome`,
`--mb-sidebar`, `--mb-card`, `--mb-input`, `--text`, `--text-strong`, `--text-secondary`,
`--muted`, `--border`, `--border-strong`, `--mb-accent`, `--row-hover`, `--mb-menu`). A hex value
in a component style is a bug; the palette of indicator lines in `pkg/gui/web/chart.js` is the only
exception.

- `--up` (`--up-soft` as a background): price went up, buy, profit; in quotes, candles,
  order buttons, results.
- `--down` (`--down-soft`): price went down, sell, loss; in the same places.
- `--mb-accent`: primary action, selection, focus; one primary button per view, active tab
  line, focus ring.
- `--warning-color`: needs attention; pills, notes on a chart.
- `--error-color`: failed; messages, pills, notes on a chart.
- `--success-color`: done, running; state dots and pills.

- Two own themes: Dark Modern (default) and Light Modern. Eight dockview themes stay as a
  choice; a screen must be readable in all ten.
- A color theme of Visual Studio Code (a `.json` file) is a theme too: Arc+ and Arc+ (Light) are
  shipped in `pkg/gui/web/themes`, the user adds and removes own files in Settings → Appearance.
  Its colors are mapped to the same tokens (`pkg/gui/web/themes.js`), so a component that uses only
  tokens needs nothing to support it. A component with its own hex value breaks in such a theme.
- The status bar may be colored by a theme. Inside it use `--status-text`, `--status-muted`,
  `--status-up`, `--status-down`, `--status-hover`, `--status-remote-background` and
  `--status-remote-text`, never `--text-secondary`, `--up` or `--hover`.
- Never tell two states apart by color alone: add an arrow, an icon, a word or a sign.
- A real account is marked with a `real` pill in the warning tone wherever a terminal is shown.

## 3. Controls

- Classes, not ad hoc styles: `.button` (+ `.primary`, `.danger`, `.buy`, `.sell`, `.ghost`,
  `.compact`, `.large`), `.text-button` (toolbar), `.icon-button`, `.link-button`, `.input`,
  `.select`, `.segmented` + `.segment`, `.switch`, `.pill`, `.dot`, `.field` + `.field-label`,
  `.form-grid`, `.check`, `.group` + `.group-head`, `.option-cards` + `.option-card`, `.icon-tile`,
  `.input-icon`, `.side-nav` + `.side-nav-item`, `.steps`, `.alert`, `.slider`, `.swatch` (a color
  of the user's choice: `input type="color"` with a "Theme Color" button next to it).
- One primary button per dialog or page. Destructive actions are `.danger` and never primary.
- A choice of two to four exclusive options is a segmented control; when every option needs an
  icon and a sentence, it is a row of option cards. More options are a select.
- A setting that applies at once is a switch (`switchControl` in `pkg/gui/web/chart.js`). A checkbox
  lives only inside a form that has a submit button.
- Icons are Codicons (`pkg/gui/web/vendor/codicon.css`), 16 px, the color of the text. An icon-only
  button has a `title` and an `aria-label`. No emoji and no letters instead of icons.
- Disabled controls keep their place and get `--disabled-opacity`. Tell why in a hint or a title.
- Every interactive element is reachable by Tab and shows the focus ring.
- **Every text field remembers what was typed in it** (`pkg/gui/web/fields.js`): a click lists
  the last values under the field like the suggestions of VS Code, typing narrows the list and
  marks the typed text, Enter or a click takes a value. Nothing to build for it. A field with a
  list of its own (the palette, the indicator picker) has none; `data-history="off"` takes it away.

## 4. Dialogs

A dialog is a small window of the same program, not a web form. Its parts, top to bottom:

```
title bar   icon · title · note                                      close button     36 px
tabs        only when the dialog has pages of equal rank (Import | New Database)       30 px
lead        picture (icon tile 40 px) · headline · one or two sentences · aside
body        groups: a caption with an icon and a line, then the fields of the group
error       a red band with an icon, only while there is an error
footer      notes and secondary buttons on the left · Cancel · primary button
```

- **The title bar is the title bar of the main window in small**: the same height, background
  and close button (red on hover), a Codicon of the task on the left, the title in Title Case.
  The note after the title names the current page (`Settings  Database`).
- **A dialog is moved by its title bar** and stays where it was put until it is closed; a double
  click on the title bar puts it back to the center. The title bar never leaves the window.
- **Big dialogs are resized by the corner** (class `resizable`: Settings, Symbol Dictionary,
  Import Test Data, Supported Import Formats). The size is remembered per dialog; a double click
  on the corner restores the default.
- **The lead says what the dialog is about** in the words of the user and shows the thing it
  works on: the symbol with its direction in the order dialog, the robot with its style and
  version, the provider with its markets. A confirmation has no lead: its body is one icon tile,
  one question in bold and one sentence about the consequence.
- **Fields are grouped by meaning, never by layout.** A group is a caption with an icon
  (`group`), at most six fields, and a note at the right end of the caption when something has to
  be said about the whole group (`optional`, `5 parameters`). Two or three short fields share a
  row; a field with a long value takes the whole row. The order of the groups is the order in
  which the user thinks: what → where → how → options.
- **A choice that needs an explanation is a row of option cards** (`optionCards`): an icon, a
  title and a sentence per option, two to four options. A real account, a destructive choice or
  anything costly takes the warning tone.
- **A long list next to its detail is a split pane** (`splitPane`): navigation with icons on the
  left, the page on the right, a line between them that is dragged with the mouse or moved with
  the arrow keys. The width is remembered.
- **Steps replace each other inside one dialog** (the import: Source → Preview → Import). The
  lead shows the steps (`stepList`), the footer keeps Back and the action.
- **Footer:** notes (`menuNote`) and secondary buttons on the left, then Cancel, then the one
  primary button on the right. The primary button names the action (`Attach`, `Start Test`,
  `Import`), never `OK`, and may carry an icon. A destructive action is `.danger`, and the focus
  starts on Cancel.
- The first field or the primary button gets the focus. Escape closes. An error is shown in the
  band above the footer, keeps the dialog open and goes away with the next input.
- **A dialog opens as it was closed**: its fields, lists, check boxes and option cards get back
  the values they had, the field with the focus is selected. What the dialog is opened for wins
  (the symbol of a chart, the terminal of a robot); a dialog that edits something (Settings, a
  terminal, a provider, the inputs of a robot, a block) shows what it edits.
- Tone is told by the icon and the color together: `tone-warning`, `tone-error`,
  `tone-success` on the dialog, the lead, a group or an option card.
- Build dialogs with `formDialog`, `confirmDialog`, `group`, `field`, `fieldRow`, `optionCards`,
  `stepList`, `splitPane` (`pkg/gui/web/dialogs.js`); static dialogs of `pkg/gui/web/index.html` use
  the same classes. Deleting something asks first and says what stays.
- **Files and folders are chosen with the system dialog**, through `window.metaboxGui.chooseFile`
  and `chooseFolder` of the desktop window. In a plain browser the path is typed into a mono
  field with completion; a Browse button is hidden there. Never build an own file browser.
- A dialog does one job. Settings pages follow the same rules: sections with a caption and an
  icon, rows "text on the left, control on the right".

## 5. Popovers and menus

- A menu lists commands. A popover (`popover.open` in `pkg/gui/web/chart.js`) explains one thing and
  lets the user act on it: title with an icon, one line "what and from whom", text, facts, switches,
  buttons. It is 328 px wide, opens next to its anchor and closes on Escape, on a click outside
  and when the chart moves.
- A popover is the answer to "what is this mark?". It always offers the way further: the journal
  entry, the robot page, the dialog of the next action.
- Context menus repeat the actions of the row or of the view, with the same labels as elsewhere.
- Every text field has the menu of text, as in any program: Undo, Redo, Cut, Copy, Paste, Delete,
  Select All, in this order, with the keys. A field that cannot be changed and text that is only
  read (an example of a file, the details of a message, a list of problems) have Copy and Select
  All; selected text has Copy under the pointer, in a dialog and as the first row of the menu of
  a view. `menu.js` does it for every view (`docs/ui-development.md`, "The menu of text").
- A hint card (`hintCard` in `pkg/gui/web/synapse.js`) is the answer to "what is this?" for a thing
  that has more to tell than one line: a block, a port, a link, an item of the palette. It has a
  mark and a title, one line of what it is, the text, lists of facts and a last line that tells
  what a click, a double click and the keys do there. It opens after the mouse rested for 450 ms,
  never takes the mouse, goes away on a press, on the wheel and when the mouse leaves. A thing
  with a hint card has no native `title` (two hints at once), it has an `aria-label`.
- A value that is seen where it is used is changed there: a click puts a field over the text
  (a list for a choice), Enter takes it, Escape leaves it, Tab goes on to the next value, a value
  that cannot be taken stays in the field with the reason under it. The dialog with all the values
  stays for the rest (limits, defaults, values that are not shown).

## 6. Lists, trees, tables, pages

- Side bar lists use `listRow`: a state mark, a title with pills, a value on the right, a
  secondary line under it. Actions appear on hover and are repeated in the context menu.
  A double click or Enter opens the page of the row.
- An empty list tells what to do and gives the button for it (`emptyState`).
- Only a list, a table or a page scrolls, and only along the axis where its content can really
  be longer than the box. A box sized by script or by its content never gets `overflow: auto`:
  scroll bars that move the content by a few pixels are a defect.
- Tables use `.grid-table` / `.quotes-table`: sticky head, 24 px rows, numbers to the right,
  symbols in the strong color, no zebra. Totals live in a footer row under the table.
- Every list of symbols is in alphabetical order, whatever the case of the letters: the tree of
  test data, Market Watch, the lists of the dialogs, the symbols of a site, the import plan. The
  browser sorts with `compareSymbols` / `sortSymbols` (`app.js`), the server with
  `catalog.CompareSymbols`, in the same order. The databases of one symbol stay together: the
  default one, then the separate ones by the date of the import; ticks first, then candles by the
  length of the timeframe. The order of the symbols inside a terminal is kept: its first symbol
  is the symbol of its test run. Imports go in the same order: Import from Web by symbol, the
  import from disk by symbol and the files of one symbol by name; an archive keeps its own order.
- Every other list of names is in alphabetical order too (`sortByName` / `compareNames` of
  `app.js`): providers (by the name people read), the formats of Supported Import Formats (the
  formats of one provider under its name), robots, schemes, terminals, themes, the sources of
  Import from Web. The sections of panels, toolbars and menus keep their own order, and so do the
  blocks of the palette (the order of their meaning). The robot lists are split into groups:
  Robots, My Schemes, Standard Schemes, Test Schemes, Demo (`robots.Catalog` gives them in this
  order). A copy of a scheme or a provider is "Copy of <name>" ("Copy 2 of <name>" for a scheme).
- A page (`.page`) is at most 1180 px wide: a header with an icon, title, subtitle and actions;
  a row of tiles with the key numbers; then cards. A card has a title and at most one link.
- A text never lies on the line it names. The type of a link of a scheme is a pill beside the
  link; with no room beside it the pill stands off the link with a thin leader in the color of
  the link. A pill covers no link, no block and no value.
- Live values flash once when they change (`flash-up`, `flash-down`) and show the direction
  with an arrow. How long the flash stays lit and how long it fades (0 to 1 s each) is set in
  Settings, Charts, "Market Watch". Nothing else animates in a list.

## 7. Charts

One chart is one price plot with linked panes below it. The code is `ChartStudy` in
`pkg/gui/web/chart.js`; `SymbolView` in `pkg/gui/web/app.js` only loads the data.

- **Legend instead of a readout.** The top left corner of every pane names what is drawn and
  shows the values under the cursor (the last visible bar without it). The floating tooltip
  repeats it and can be turned off.
- **Indicators** are added with the picker (type a name, Enter adds the first match). An
  indicator is a chip in the legend: a click opens its settings, hover shows hide, settings and
  remove.
- **A chip is short.** A chip of the legend, over the prices and in a pane alike, is a color, a
  short name and the values: `FT 2h  -41 dB  6.1 min`, `Minimax  -33 dB  1.08825  8 s · filter
  53 s`. The name is the short name of the indicator and its first `brief` inputs (`label(item)`;
  without `brief` all of them: `MACD 12, 26, 9`); the chip of a robot is the name of the robot,
  in a pane with the title of the pane (`Minimax · Fourier spectrum`), and a robot that runs a
  scheme has the mark of the scheme before it (the icon of the scheme in the Schemes view).
  The note after the values (`note` of the result) is a few words without labels. Everything else
  goes into hints: the hint of the name tells the full title, every input and what is drawn
  (`Study.hint`), the hint of the values tells the details (`detail` of the result: the window of
  a robot, why there is no filter).
- **Removing asks first.** The trash button of a chip, "Remove" of its settings and the trash
  button of a robot in the strip open a confirmation (`Study.confirmRemove`,
  `confirmRemoveRobot`): an indicator loses its settings, a robot is taken off its terminal. The
  chip of a robot removes the robot, not only its lines: the switch "Lines of Robots" and the eye
  hide lines.
- **Where an indicator lives.** Averages and channels are drawn on the price. Oscillators open a
  pane below, tied to the same time axis, crosshair and zoom. Any indicator can be moved: an
  oscillator into the price plot (it gets its own hidden scale), an average into its own pane.
  Panes are resized by dragging the line between them and never take more than 58% of the chart.
- **Panes move up and down** (`Study.movePane`): the name of the chip of a pane is dragged (more
  than 4 px; less is a click, the settings): the pane is shaded and a line shows the gap it goes
  to. The arrows of the chip move it by one pane. The order is the order of the indicators of
  the chart; a pane of a robot keeps its place among the panes (`order` of its choices,
  `metabox.chart.robots`) and comes back to it.
- **Direction is color.** A line that can rise and fall is painted in `--up` while it rises and
  in `--down` while it falls; bars grow from zero, bright while growing and pale while fading.
  Parts that have no direction use the indicator palette. The switch "Color by direction" turns
  it off for one indicator.
- **Ticks are steps.** A price stands until the next tick comes, so a tick chart draws steps by
  default and never smooths them. The other shape, lines from tick to tick, is a setting. The
  chart shows the bid and the ask, or the middle price alone (`PRICE_MODES`, `PRICE_SHAPES`).
- **Fine tuning lives in Settings.** The toolbar and the menu of a chart stay short: what a tick
  chart draws, its shape and the colors of the price lines and candles (`PRICE_COLORS`) are rows
  of Settings → Charts only. A color set there stays with every theme.
- **Smoothing** has three levels for every chart: ticks drawn as lines are averaged, candles
  become Heikin-Ashi, lines are rounded. The legend and the tooltip always show the real prices.
- **Fills** carry meaning: the area under the tick line, the band of a channel, the zone of an
  oscillator. One switch turns them all off.
- **Pauses of the market are cut out.** A tick chart has no empty weekends: a pause of an hour
  or more has no width, as on a candle chart. Its place is a small notch that rises from the time
  scale with the length of the pause next to it ("2d 1h") and a faint dotted line; never a
  full line, it would compete with the price. Notches that would touch each other are not drawn.
  Both the cut and the marks are switches.
- **A spike does not own the scale.** A stray price far from the others runs out of the plot,
  the scale fits the rest. One switch gives the plain scale back.
- **A chart opens with the last month** of its history, not with all of it.
- **Animation** is short (450 ms on load, 120 ms on update) and is one switch. Candles are never
  animated.
- **The chart follows the hand.** While it is dragged the window shifts on every frame and the
  scales glide to the new highs and lows in about a third of a second instead of jumping; the
  scale ends where the data ends plus a small margin, not at a round number. The crosshair and
  the tooltip rest until the button is released. A new tick rescales at once. The Animation
  switch turns the glide off too.
- **Marks.** An entry is an arrow that points at its price: a buy from below, a sell from above.
  An exit is a diamond on its price in the color of the result, joined to its entry by a dotted
  line. Both have an outline in the color of the text, so they stand out from the price line,
  which has the same colors. A signal is a small triangle under or over the bar. A robot
  note is a round icon over the bar in the tone of its level: info, warning, error, success.
  Positions and orders are price lines with a label; the last price is a dashed line with a tag
  on the scale.
- **Lines of robots.** A robot attached to the chart draws what it decides by (`desk.chartPlots`):
  its lines over the prices are one chip of the legend named after the robot, every pane of it is
  another. The chart adds and removes them by itself; a chip has an eye, settings and a trash
  button that removes the robot after a question. A single line over the prices is colored by its
  direction. A line ends at the place of the replay and breaks where the robot was stopped. A
  spectrum of a robot is a pane drawn like the indicator FT (dB over a log frequency scale across
  the pane, periods at the bottom); the period the robot picked has a marked label and a dashed
  line. It is the last spectrum of the robot. Two lines of a robot that make a band (`Plot.Fill`)
  are filled between them along the whole chart like the bands of an indicator (switch "Bands"). The
  window the robot works on, from its oldest sample to its last tick (`robot.Area`), is the stretch
  of that band in the warning color (series `<id>/<part>/window`), or a shaded stretch of the prices
  when the robot has no band (series `<id>/zones`); never marks. The History of a scheme tells the
  stretch it keeps (`robot.KindMark`): a lane of the stretches (see below) titled by it
  (`history · 20m`), an element of the lines of the robot with a switch of its own. Under the
  spectrum a thin line shows the prices of the window the spectrum was computed from,
  laid over the whole width of the pane and fitted to its height: the pane is a picture of the data
  of the robot, not of the screen. The legend tells the period under the cursor and the period of
  the filter, in time; the hint of the values tells the window (from, to, length, samples). The
  switch "Lines of Robots" takes all of them away.
- **A pane of a robot holds many elements** (`robotPicture`): spectra in dB below the loudest of
  them on the scale of the first one, curves across the whole width by their times (fitted to the
  height under a spectrum, in prices with the times at the bottom without one). An element that is
  off keeps its color, the series of a part is named by the part (`<id>/<index>/<name>`), so a part
  that takes another's place does not keep its area.
- **A restored price over the prices** (a curve of a robot without a pane, `robotLines`) must not
  be taken for the price: a solid line of 2 px over the price (`RESTORED_STYLE`, z 5) on a pale
  stroke of 9 px under it (`RESTORED_HALO`), no other line has that look. Its color is the color
  of its element moved on while it is within 30 degrees of hue of the bid, the ask or the middle
  (`elementColor`, `colorsNear`): the bid and the ask are colors of the palette too. The swatch of
  the element takes the same color. Dashed and dotted lines broke up over a dense price (shots of
  2026-12-08).
- **Stretches.** A pane of a robot that is a still picture is made from a stretch of the prices,
  and a History of a scheme keeps one: the chart shows which (`Study.stretchRows`, the series
  `stretches`). Each is a lane at the foot of the prices, above the rows of the cursors: a stripe
  4 px high from the start of the stretch to its end in the color of the pane (of the element for
  a History), its title and length on a plate before it (`Spectrum · 8.1 min`), over it when
  there is no room. The pane has the same stripe along its top edge. The lanes of the panes are
  the lowest ones, in the order of the panes. The pointer in the pane, on its chip or on its lane
  links the two (`Study.link`): a dashed frame around the prices of the stretch with the name in
  its corner (under the legend when the corner is there), a funnel from the lane down to the pane
  and an outline of the pane; a History has only the frame. A stretch that begins before the
  window is cut at the edge of the plot. Nothing here takes the mouse: the plot is dragged and
  zoomed through a lane. The switch "Stretches of Robot Panes" takes all of it away.
- **Elements are switched, not removed.** A chip with two elements or more has the button
  Elements (icon layers): a popover with a switch per line, band, spectrum and curve, a swatch of
  its color and a hint of where the switch is kept: in the scheme (`Conf.Shown` of a chart block,
  written through the open scheme page or by a read and a write of the file) or in this browser
  (`off` of the choices of the robot). A pane with every element off stays and says so.
- **Still pictures.** A picture that is not a line over time (the spectrum of FT, the pane of a
  robot) has its own hidden x axis from 0 to 1 in its pane (`still: true` in the result of
  `compute`, `Study.stills`, `stillPlaces`): a zoom or a scroll of the prices does not lay it out
  again, so it does not jerk. The cursor is mapped to a place of the pane by `placeAt`.
- **What a robot waits for.** A running robot that has not traded shows an amber pill "Waits
  for ..." in its strip instead of "Running" (`wait` of the robot record). A robot that is silent
  for a reason must say the reason on the screen.
- **Descriptions are short.** The description of an indicator or of a robot in a header or a
  dialog is three sentences at most: what it shows, how to read it, what a click does. The long
  story lives in `docs/`. A dialog of inputs hides an input that the chosen mode does not use.
- **Inputs of a robot stand in sections.** "Robot Inputs" and "Attach Robot" show the inputs in
  the groups the program names (`Input.Group`, `inputsGrid`): a caption with an icon
  (`INPUT_GROUP_ICONS`) and the number of the inputs in use; a section without inputs in use is
  not shown. A choice between modes (the transform, the filter) is a list at the head of its
  section, and the inputs of the mode follow it.
- **The chip of a robot** has four buttons: hide, settings of the lines, inputs of the robot
  (the same dialog as the button of the strip), remove; in a pane the arrows that move it come
  first, then the button Elements when it has two elements or more.
- **The robots of a chart live in a strip under its toolbar** (`RobotStrip`). Controls come
  first, on the left: stop or start, Inputs, the menu; then the name, the state, profit and
  trades. Settings are not written in a strip: the inputs of a robot are in the hint of its
  Inputs button and in its dialog. On a chart of test data the first line of the strip holds the
  replay (Start or Pause, Step, speed, "Start From Here", "Breakpoints", the menu, the state and
  the place) and, at its right end, balance and equity with a sparkline: the money has no line of
  its own. The buttons of the replay are made once and change in place: a strip built anew
  between the press and the release of a button loses the click. An icon button without a text
  says in its hint what it is and how to use it, in full sentences.
- **Marks of the replay.** The start and the place of the replay are vertical lines with a tag at
  the foot of the plot. Breakpoints are dashed amber lines (the color of the replay cursor) with
  an outline circle, the icon of their button; no red: red is for errors. A mark that is moved
  by hand (a breakpoint, the start) has a handle at the foot of its line (`Study.renderHandles`):
  an element of the page that is dragged along the time axis with a guide line and the time
  under the pointer, and that shows on hover a small bar with its time and a button that takes
  the mark away. What the user does by hand to a replay (a step, a moved mark) is drawn at once
  (`desk` event `urgent`, `SymbolView.hurry`), not with the next turn of the redraw throttle. A
  replay that stands at a new place is brought into the window (`Study.reveal`).
- **Every mark is clickable** and opens a popover: what happened, from which robot, when, the
  facts, switches that act at once (pause the robot, a filter of that robot, hide the marks of
  this source) and buttons that lead further (Show in Journal, Open Robot, New Order…).
- The scale stretches to the lines of positions that are near the visible prices; far lines stay
  out of sight instead of flattening the candles.
- Chart colors are read from the theme in `SymbolView.palette()`. Redraw on a theme change.
- The window must be idle when nothing changes and cheap when ticks arrive. No endless and no
  fading animation on anything that changes with the ticks; a live chart is redrawn at most twice
  a second and without animation; a hidden chart is not redrawn. Measure in WebKitGTK (the engine
  of the desktop window), not only in Chromium: `docs/ui-development.md`, section 7.
- **A chart follows the connection of its terminal** (`desk.link`, `SymbolView.followLink`):
  nothing is reloaded by hand. A chart opened before the terminal told its symbols (a start of
  the program) opens when they come; a chart whose terminal is connected again reads its history
  when it has none, else the records it missed. While the terminal is not connected the chart
  says so in three places: the icon of its tab (a broken connection in the warning color, the
  reason as a hint), the badge of its toolbar (`no connection`) and a pill next to its title.
  The records read before stay, the trade buttons are gone. A chart without records shows what
  it waits for in the middle of the prices (`ChartStudy.renderWaiting`): a picture of the
  terminal and the program with an unplugged wire between them, the reason, and that it loads
  by itself. The plug moves only while the animation of charts is on (and never with reduced
  motion); a low chart has the words alone. An emulator and a demo terminal of the server play
  by themselves and are never marked.

## 8. Demo data and the real server

- `pkg/gui/web/desk.js` is the demo model of the desk (terminals, quotes, robots, runs, trades,
  journal, provider catalog, chart marks). Views read it only through `desk.*` and its events, so
  that the server can replace it without touching the views.
- Everything that is not real yet says so where the user would trust it: the `Demo desk` mark
  in the status bar, the subtitle of the home page, the hint in the order dialog, the alert of
  the download source.
- Test data (providers, symbols, import, database settings) is real and comes from the server
  API. Never mix it with demo values in one list.
- A list that offers real and demo items at once shows them in two groups: the real ones
  first, the demo in a group of its own (the robots of Attach Robot and New Test Run:
  `ROBOT_GROUPS` in `deskdialogs.js`). With the demo off the list has no groups.
- The demo can be switched off: Settings → Miscellaneous → Demo Mode (on by default; the
  `Demo desk` mark of the status bar opens that page). Without the demo the window shows only
  what the server does. So a new part that is a demo must go away with the switch: its records
  leave the model, its buttons and menu items are left out, its view says why it is empty. The
  page of the switch lists what is a demo and what is real: keep the two lists true.

## 9. How to check a change

1. `make shots` (or `node scripts/stands/uishots.js <filter>`) shoots every scene with a mocked API
   into `/tmp/metabox-ui/shots` and builds a gallery. Shoot `--tag before` first; keys 1–9 in the
   gallery switch between the sets. The demo desk is frozen on the stand, screenshots repeat.
2. A new screen, dialog, popover or state gets a scene in `scripts/stands/uishots/scenes.js`; a new
   endpoint gets a mock in `scripts/stands/uishots/mock.js`.
3. Look at the screenshots, not at the code: dark and light theme, 1000×640 and 1920×1080.

### Review checklist

- [ ] Only tokens: no new spacing, size, radius, font size or hex color.
- [ ] Existing control classes and builders are used; nothing is restyled in place.
- [ ] One primary button; the footer order is secondary · Cancel · primary.
- [ ] A dialog has an icon in the title bar, a lead or a message, and fields in groups with icons.
- [ ] Numbers are mono, right aligned, with a sign and a direction mark where they are results.
- [ ] State is told by more than color.
- [ ] Empty, loading, error and offline states exist and say what to do.
- [ ] The action is a command and is in a menu and in the palette.
- [ ] Files and folders go through the system dialog.
- [ ] Demo values are marked as demo.
- [ ] Scenes are added and the stand reports no errors.
