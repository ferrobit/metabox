# UI development guide

How to change the metabox interface (`pkg/gui/web/`). The rules of how it must look are in
`docs/ui-guidelines.md`; this file tells where things live and how to add a new one. Read both
before the first change.

## 1. Ground rules

- **No build step.** Plain JavaScript, plain CSS, one `index.html`. Files are loaded with
  `<script>` tags in a fixed order and share the global scope. No frameworks, no bundler, no
  packages from the network: everything third party is vendored in `pkg/gui/web/vendor`.
- **Every new file is named in three places:** `pkg/gui/web/index.html` (the tag),
  `pkg/gui/web/web.go` (the `//go:embed` list, lines up to 100 characters) and section 2 of this
  guide.
- **File and folder names are lowercase.**
- **A view never talks to the server or to another view directly.** It runs a command, calls
  `api(...)` for test data, or reads the desk through `desk.*` and its events.
- **Text is English**, sentence case for sentences, Title Case for commands and buttons.
- **Look at the result.** A change is not done until its scenes are shot and looked at
  (section 10).

## 2. Files and load order

Style sheets, in this order (a later file may refine an earlier one, never the other way):

- `vendor/codicon.css`: the icon font
- `workbench.css`: tokens, themes, window chrome, buttons, inputs, pills, menus, palette
- `dialogs.css`: the dialog kit: title bar, lead, groups, option cards, split pane, footer
- `style.css`: side bar, trees, tables, import and dictionary parts
- `desk.css`: lists, pages, tiles, cards of the trading desk, the order dialog
- `chart.css`: chart overlay, legend, popovers, switches, indicator picker
- `synapse.css`: the scheme editor: blocks, ports and links drawn by X6, the Blocks view (the
  palette), the Schemes view, the card of hints
- `settings.css`: settings pages
- `messages.css`: server messages

Scripts, in this order:

- `menu.js`: menu engine: `menus.context`, `menus.dropdown`; the menu of text (fields and text
  that is only read) for every window given to `menus.watch`
- `keybindings.js`: `keybindings`: the keys of the commands, the rules of the user, the contexts of
  `when`, the dispatcher of key presses
- `workbench.js`: own dockview themes, activity bar, window buttons of the desktop window,
  `interfaceOptions` and `panelWave`: the wave over a panel that is brought up
- `themes.js`: `themes`: the list of color themes, the loader of VS Code theme files
- `desk.js`: `desk`: the model of the trading desk (a demo plus the terminal emulators of the
  server) and its events
- `deskviews.js`: helpers (`icon`, `pill`, `money`, `listRow`, `emptyState`), side views, bottom
  tables, pages
- `fields.js`: `fields`: the history of every text field and its list of values, the values a
  dialog opens with
- `dialogs.js`: the dialog kit: `dialogs`, `formDialog`, `confirmDialog`, `group`, `field`,
  `optionCards`, …
- `deskdialogs.js`: dialogs of the desk: order, robot, test run, terminal, provider
- `chart.js`: `ChartStudy`, indicators, popovers, `switchControl`, chart options
- `series.js`: `seriesCache` (answers of the server kept in the browser), `TimeGaps`: the time axis
  without the pauses of the market, `TickDetail`: the level of detail of a tick chart
- `synapse.js`: `synapse` (the catalog of blocks and the list of schemes of the server), the side
  views `BlocksSide` (the palette of blocks) and `SchemesSide` (the schemes), the card of hints
  `hintCard`, the look of a block `schemeLook`, the page `SchemeView` (an AntV X6 graph), dialogs of
  schemes and of the configuration of a block
- `app.js`: `element`, `api`, `state`, dock layout, `SymbolView`, commands, menus, import,
  dictionary
- `settings.js`: the Settings dialog and its pages
- `messages.js`: long poll of server messages

The folder `themes/` holds the VS Code color themes shipped with the program (`*.json`) and
their license; it is embedded as a whole.

A function may use anything from a file loaded later, as long as it is called after the page is
loaded. Code that runs while the file is loaded may use only what is above it.

## 3. A command

Every action starts here. Add one entry to `commands` in `pkg/gui/web/app.js`:

```js
{ id: "robots.pauseAll", category: "Robots", label: "Pause All Robots", shortcut: "Ctrl+Alt+P",
  run: () => desk.setAllRobots("paused") },
```

- The id is `<menu>.<verb><Object>`; it stays when the command moves to another menu (the key rules
  of the user name it). The label ends with `…` when a dialog follows. The category gives the icon
  of the command (`COMMAND_ICONS`); a new category gets one there, or the command sets its own
  `icon`.
- The palette shows the command at once. Put it into a menu with `commandItem("robots.pauseAll")`
  in `menubarEntries()`; context menus and buttons call `runCommand(id)` or the same function.
  One menu only, by the list of `docs/ui-guidelines.md` section 1; a command that needs a scheme, a
  chart or a replay goes through `unless(usable, id…)` there, which disables it.

### Keys

`shortcut` is the default key of the command: one key or a list (`["F1", "Ctrl+Shift+P"]`). A
key is modifiers in the order `Ctrl+Shift+Alt+Meta` and one key name: `A`–`Z`, `0`–`9`, `F1`–`F24`,
`` ` - = [ ] \ ; ' , . / ``, `Space`, `Enter`, `Escape`, `Tab`, `Backspace`, `Delete`, `Insert`,
`Home`, `End`, `PageUp`, `PageDown`, `Up`, `Down`, `Left`, `Right`, `Num0`–`Num9`. Two keys with a
space are a chord: `"Ctrl+K Ctrl+S"`. Keys are matched by the place of the key on the keyboard
(`event.code`), so they work with any layout, the Russian one too.

- `when` limits the key to a context: `"schemeFocus && !inputFocus"`. A context is a test of the
  key press, given with `keybindings.context(name, (event) => …)` next to the view it belongs to.
  `inputFocus` (a text field has the focus) is built in. `&&`, `||` and `!` are understood.
- Plain keys (no Ctrl, Alt or Meta, not F1–F24) do not reach the commands while a text field has
  the focus; the field keeps them.
- The user changes the keys in Settings → Keyboard. The rules of the user are kept as in
  keybindings.json of VS Code (`metabox.keybindings`: `{ key, command, when }`, the command `-<id>`
  takes a key away), the last rule that fits wins, and every change applies at once.
- Never type a key into a menu, a tooltip or a page: `keybindings.label(id)` for a menu item,
  `keybindings.keyLabel(id, className, tag)` for an element of a page, `keybindings.tip(button,
  text, id, more)` for a tooltip (`more` is the sentence after the name and the keys). The last
  two follow a change of the keys by themselves.
- A button of a view gets a command too, even without a key: the user can give it one. The debug
  toolbar of a test data chart is the example: commands `debug.*` (F5 Start or Pause, F10 Step,
  F11 ten ticks, F2 Restart Replay, the rest without keys) with `when: "replayChart"`; they drive
  the active chart, else the first chart with a replay (`replayStrip()` in app.js).
- A key must be free: Settings → Keyboard → Conflicts lists the keys that two commands share.

### The menu of text

`menu.js` gives text its menu by itself; a view writes nothing for it.

- A text field (`input` of a text type, `textarea`, an editable element) gets Undo, Redo, Cut,
  Copy, Paste, Delete and Select All with their keys; what cannot run now is disabled. A field
  that cannot be changed gets Copy and Select All; a password is never cut or copied.
- The page draws the menu of a field only in the Electron window, which gives a page no menu.
  WebKitGTK, WebView2 and a browser keep their own menu there: it pastes without asking the user
  for the clipboard. `menus.fields(true)` draws ours anywhere (the scenes do).
- Text that is only read and worth copying is a `pre` or an element of the class `text-block`
  (`workbench.css`): it gets Copy and Select All of that text, the outermost such element. This
  menu is drawn in every window. Selected text anywhere else gets Copy under the pointer.
- A menu of a view (`menus.context`) wins over the menu of read text, never over a field. Over
  selected text it gets Copy as its first row by itself, unless the view has a row "Copy" of its
  own (Output).
- A menu opened inside a modal dialog becomes a child of that dialog (the rest of the page is
  dead there), so `menus.context` and `menus.dropdown` work in dialogs and in their windows. A new
  window of the program is given to `menus.watch(window)` once.
- Paste tries the command of the editor, then reads the clipboard and types the text in as one
  step of Undo; a field of one line takes the lines in one line. Where the window allows neither,
  the Output tells to paste with the keys.
- Checks: the scenes `menu-text-*` (each keeps a clipboard of its own, the scenes run side by
  side) and `scripts/stands/textmenucheck.js`: the Electron window, the window of a dialog, the
  window of a dock group, the clipboard of the system.

### The history of fields

`fields.js` gives every text field its history by itself; a view writes nothing for it.

- A field of a text type (`text`, `search`, `number`, `url`, `email`, `tel`) of any window keeps
  the values committed in it (`change`, Enter, Tab, the focus leaving a changed field), the last
  first, as many as Settings → Interface → Field History (`DEFAULTS.interface.fieldHistory`).
- A click in the field lists them, typing keeps the values that hold the typed text (those that
  start with it first), Alt+Down opens the list from the keys, arrows pick, Enter, Tab or a click
  takes a value, Escape closes only the list, Shift+Delete or the cross forgets a value. A field
  with a `datalist` shows that list under its history (the list of the browser is not used).
- The history of a field is named by where it stands: the dialog (its id or title), the page of
  Settings, the group, the popover, then the label of the field (its id in `index.html`).
  `data-history="name"` names it outright: fields that mean the same share one history (the name
  of a scheme, a value of a block in place and in Configure Block). `data-history-scope` names the
  history of the fields inside an element (the inputs of a robot in every dialog).
  `data-history="off"` keeps none; the palette and the indicator picker have lists of their own.
- The list of a field of a modal dialog is a child of that dialog. A new window of the program
  is given to `fields.watch(window)` once, as to `menus.watch`.
- Stored in `localStorage`: `metabox.field.history` (field → values) and `metabox.dialog.memory`
  (dialog → control → the value built and the value left). Settings → Interface → Clear History
  forgets both.

## 4. A dialog

A dialog is a small window (guidelines, section 4). Build it with `formDialog`. The example is
made up: `openPauseDialog` and `desk.pauseRobot` do not exist.

```js
function openPauseDialog(id) {
  const worker = desk.instance(id);
  formDialog({
    title: "Pause Robot", icon: "debug-pause", className: "wide",
    lead: { icon: "robot", title: desk.instanceTitle(worker),
      text: "The robot stops opening positions." },
    submit: "Pause", submitIcon: "debug-pause",
    build: (context) => {
      const minutes = inputOf("text", "30", { inputMode: "decimal" });
      const mode = optionCards([
        { key: "keep", icon: "lock", title: "Keep positions",
          text: "Open positions stay as they are." },
        { key: "close", icon: "close-all", title: "Close positions",
          text: "Everything is closed at market.", tone: "warning" },
      ], "keep");
      context.body.append(
        group("clock", "Duration", fieldRow(field("Minutes", minutes))),
        group("shield", "Open positions", mode));
      context.side.append(menuNote("beaker", "Demo: only the demo desk changes."));
      context.read = () => ({ minutes: numberValue(minutes, "Minutes", 1), mode: mode.value });
    },
    onSubmit: (context) => desk.pauseRobot(id, context.read()),
  });
}
```

What the builders give:

- `formDialog(options)`: the window: title bar, lead, body, error band, footer. `onSubmit` may
  throw: the text of the error is shown in the band and the dialog stays open. It may return a
  promise (a request to the server): the dialog waits with a disabled button, closes when the
  promise resolves and shows the reason when it rejects. `remember: false`: the dialog edits
  something and opens with its values; `memory`: the name its values are kept under (the title)
- `confirmDialog({ title, icon, tone, question, text, label, danger, action })`: one question with
  an icon tile
- `dialogLead({ icon, title, text, tone, aside })`: the lead; `lead.set({...})` changes it later
- `group(icon, title, note?, ...nodes)`: a caption with an icon and the nodes under it;
  `{ collapsed }` instead of the note makes it foldable
- `field(label, control, hint?)`, `fieldRow(...fields)`: a labeled control; two or three of them in
  a row
- `periodInput(value, { auto, min, max })`: the field of a period (a span of time: "10m", "2d",
  "1w 3d"); every field where a period is typed is one. It reads by `checkPeriod` of `app.js`
  (`parsePeriod`, `formatPeriodText`, the same rules as `quote.Period` in Go, see `synapse.md`).
- `inputOf(type, value, attributes)`, `selectOf(options, value)`, `inputWithIcon(icon, input)`:
  controls with the shared classes
- `optionCards(options, value, onChange)`: a choice of cards; `.value`, `.select(key)`,
  `.enable(key, on)`
- `stepList(labels)`: the steps of a dialog; `.set(index)`
- `splitPane(first, second, key)`: two panes with a dragged line; the width is stored under `key`
- `sideNavItem(icon, label, count?)`: an item of the navigation of a split dialog
- `alertBox(tone, text)`, `menuNote(icon, text)`, `buttonIcon(button, icon)`,
  `iconTile(icon, tone)`: small parts

Rules of the code:

- The dialog gets its title bar, close button, moving and focus by itself (`dialogs.decorate`
  runs in `showModal`). Do not add a close button and do not style `h2`.
- A static dialog in `pkg/gui/web/index.html` has the same skeleton: `dialog[data-icon] > form > h2,
  .dialog-lead, .dialog-body, p.error, menu`. Add the class `resizable` and an `id` to a dialog
  that may be resized.
- Left part of the footer: `context.side`. Never put a secondary button between Cancel and the
  primary button.
- Validation: read the fields in `context.read`, throw `new Error("Field: what to enter.")`.
- A dialog that opens another dialog closes itself first (`context.dialog.close("cancel")`).
- A dialog that listens to the desk unsubscribes in `context.onClose(desk.on(...))`.
- A dialog opens with the values its controls had when it was closed (`fields.restore` in
  `showModal`, `fields.keep` on close): a control gets its last value back only when the dialog
  built the same value as the last time, so a value taken from what the dialog is opened for (a
  terminal, a symbol, a robot of a chart) stays. Controls in a table, passwords, files and
  searches are left alone. A value put back fires `input` and `change`. Mark with
  `data-remember="off"` a control whose value must not come back by itself (a price of an order, a
  name that must be new, a symbol found in a file); a dialog that edits something gets
  `remember: false` (Settings has `data-remember="off"`). The field put back is selected.

## 5. A side view, a page, a bottom tab

- **Side view** (a list or a tree): a class with `element`, `actions` (icon buttons of the
  header) and `dispose()`, registered in `SIDE_VIEWS` of `pkg/gui/web/deskviews.js` with a title and
  an icon. Add the icon to `items` in `pkg/gui/web/workbench.js` and a command `view.<name>`. Rows
  are built with `listRow`; an empty list with `emptyState`.
- **Page** (one thing in detail): a class like `RobotView` in `pkg/gui/web/deskviews.js`, registered
  in `createComponent` of `pkg/gui/web/app.js`, opened with `openPage(id, component, title,
  params)`. The page id is `<kind>:<id>`, so that the same thing is never opened twice.
- **Bottom tab**: a mode of `TradeView`; add its id to `BOTTOM_IDS`.
- **A panel is brought up with its function**, never with `panel.api.setActive()`:
  `showSide(view)`, `showBottom(id)`, `openPage(...)`, `openSymbol(...)`, `showInspector(robot)`.
  They run the wave (`panelWave.play(panel, before)` in `pkg/gui/web/workbench.js`) that tells
  where the panel is; a link that only calls `setActive` leaves the user guessing when the panel
  was in front already. `before` is `panelWave.front()` taken before the panel is raised: with
  the option `waveStill` only a panel that was in front then gets a wave. Nothing else is passed:
  the last press (a click, a context menu, a key) tells whether
  it was a link or a command and at which side the wave starts. `raiseSide` and `raiseBottom` put
  a panel in its place without a wave (Ctrl+B, Ctrl+J). A new window of the program is given to
  `panelWave.watch(window)` once, next to `menus.watch`.
- **Groups of the dock.** Dockview keeps every group that lost its last tab (`closeEmptyGroups:
  false` in `createDock`); `sweepGroups` (`pkg/gui/web/app.js`) removes the empty ones after each
  change of the layout (`onDidMutateLayout`, before the next frame), except the last group of
  editors: it stays as the empty editor area with the `Watermark` and the class `empty-group`. So
  `dock.panels.length === 0` does not mean an empty dock any more: ask `dock.groups.length`, and
  find the editor area with `editorGroup(null)`, which returns the empty group too.
- A view subscribes with `desk.on(name, handler)`, keeps the returned function and calls it in
  `dispose()`. A view that is not disposed leaks a subscription and repaints a dead element.
- **Facts of stored data are asked lazily.** The Test Data view (`NavigatorView` in
  `pkg/gui/web/app.js`) shows the number of records of a symbol: it calls
  `requestSymbolInfo(params)` when the row comes into view (an `IntersectionObserver`), at most four
  requests at a time; the answers live in `state.infos` until the providers are loaded again. Never
  ask every symbol of a provider at once: a provider may hold thousands of them.
- A number of the summary of a view may be a filter (the Ticks and Candles cells of Test Data):
  then it is a `button` with `aria-pressed` and a tooltip that tells what the click does.

## 6. The desk model

`pkg/gui/web/desk.js` is the stand-in for the server API of trading. Views use only what it exports.

- Read: `desk.model.*`, `desk.quote(terminal, symbol)`, `desk.instance(id)`, `desk.provider(id)`,
  `desk.summary()`, `desk.chartMarks(params, source, digits)`.
- Change: `desk.placeOrder`, `desk.attachRobot`, `desk.startRun`, `desk.saveTerminal`, … Every
  change ends with `emit(name)`; views repaint from the event, never from the return value.
- Events: `quotes`, `trade`, `robots`, `terminals`, `runs`, `journal`, `providers`, `demo`.
- When the server gets the real API, the functions of `desk` keep their names and start to call
  it. A view must not notice.
- Terminal emulators are the first real part. They live on the server (`pkg/desk`, `/api/desk`);
  `desk` asks for them once a second and mirrors them into the same model. A terminal, a quote, a
  position, an order, a deal and a robot of an emulator carry `remote: true`, a journal line
  carries its `terminal`. The demo generator never touches them.
- The demo can be switched off: `desk.demo`, `desk.setDemo(value)` (kept in localStorage under
  `metabox.demo`). Without it the model holds only the `remote` records, `desk.robots` gives only
  the robots of the server and `desk.chartMarks` invents nothing. `setDemo` sends `demo` and then
  the events of everything that changed; `syncDemo` (pkg/gui/web/app.js) closes the panels whose
  terminal, robot or test run is gone. What works in the demo only is left out without it: wrap a
  button or a menu item in `...demoOnly(item)` (pkg/gui/web/deskviews.js), give a command `demo:
  true` (it is disabled in the menus and missing in the palette), guard the entry function
  (`openRunDialog`). A new demo part gets a line in `DEMO_PARTS` (pkg/gui/web/settings.js), a new
  real one in `REAL_PARTS`.
- An action on a remote record is a request: `desk.saveTerminal`, `desk.attachRobot` and
  `desk.placeOrder` then return a promise (give it to `formDialog` or show its error), the
  actions of buttons (`closePosition`, `cancelOrder`, `setTerminalStatus`, `setRobotStatus`,
  `removeRobot`, `removeTerminal`, `restartTerminal`) write a failure to the journal.
- Ask for the properties of a symbol with its terminal: `desk.spec(symbol, terminal)`; show the
  ticket of a record as `record.ticket || record.id` (the id of a remote record is
  `<terminal>:<ticket>`); take the time of a terminal from `desk.now(terminal)`: an emulator
  lives in the time of its test data.
- The chart of an emulator symbol reads the test data itself, cut at the clock of the terminal
  (`remoteSeries` in `desk.js`), and grows by the new records after every answer of the server
  (`SymbolView.extend`).
- Test data is real already: `api("GET", "/api/...")` in `pkg/gui/web/app.js`. A new endpoint gets a
  mock in `scripts/stands/uishots/mock.js` in the same change.

## 7. The chart

- A new indicator is one entry of `INDICATORS` in `pkg/gui/web/chart.js`: `key`, `short`, `title`,
  `group` (`price` or `pane`), `format`, `about`, `inputs` (`[name, label, default, min, max,
  step]`) and `compute(source, inputs)` that returns `{ parts }`. A part is a `line`, `bars` or
  a `band`; `colored: true` paints it by direction. Nothing else has to change: the picker, the
  legend chip, the settings popover and the storage read the registry.
- An indicator of the visible window sets `windowed: true` and gets the third argument of
  `compute(source, inputs, frame)`: `[first, last]` bar of the window. A zoom or a drag fits it
  again through `ChartStudy.scheduleRefit()` (at most once per `REFIT_GAP` ms plus once at the
  end) and changes only its own series. Example: `spectrum`, the Fourier spectrum of the window.
- An interactive indicator adds `click(point, state, inputs, result)` and `atop(source, inputs,
  frame, state, result)`. A click in its own pane (not a drag) calls `click` with `{ index, value,
  time, frame }` of the point; the returned state is stored with the indicator (plain JSON, `null`
  is off) and reaches `compute` as its fourth argument. While the state is not `null`, the lines
  of `atop` are drawn over the prices and follow the window. A result may also carry `labels`
  (`[x, 0, text, marked]`, drawn at the bottom of the pane) and `note(index)` (text after the
  values in the legend). Example: `spectrum` draws the amplitude spectrum of the window in dB over
  a log scale of frequencies; a click on a frequency puts a low-pass filter (`lowPass`: Bessel,
  Butterworth or Chebyshev, order 1-8, forward and backward) on the price.
- An input with a seventh element, a list of names, is a choice: the settings show a select and
  the legend shows the name (`["family", "Filter", 0, 0, 2, 1, FILTER_FAMILIES]`).
- An input with a string default is a text field: `[name, label, fallback, { parse, when, replaces,
  hint }]`. `parse(text)` returns 0 for a wrong value (the field turns red and keeps the old one),
  `when(inputs)` shows the field only for some values of the other inputs, `replaces` puts its text
  in the legend instead of the named input, `hint` is the placeholder. Example: the window of
  `spectrum` (`Visible area`, a timeframe or `Custom` with `custom`: `2m`, `1h30m`, `3d`, see
  `parseDuration`); the window ends at the right edge of the screen and counts trading time only.
- **A redraw costs a whole canvas.** `ChartStudy.draw` builds every series again. A redraw that the
  user did not ask for (a new tick, a deal of a robot) goes through `SymbolView.schedule()`: the
  events are collected and drawn at most once per `LIVE_REDRAW` (500 ms), without animation
  (`draw(false, true)`), and not at all while the window is hidden. Never call `draw` from a
  handler of `desk.on(...)` directly. A live table gets only the new rows (`appendRows`).
- **The value scales are ours.** Every value axis takes `min` and `max` from
  `ChartStudy.glide(axis, side, extent, rest)`: the exact extent of the visible data plus
  `SCALE_PAD`. The round numbers of ECharts jump by 15–30% of the height when a high enters or
  leaves the window. While the user moves the chart (`touch`, `SCALE_HOLD`) an edge follows its
  target like a damped spring (`SCALE_TIME`); a new tick and a fresh chart are scaled at once.
  `settle()` repaints only until the edges have arrived, once per painted frame, and waits while
  the drag repaints the chart itself. A new value axis goes through `glide`; bars pass `rest`,
  the value they stand on.
- **A drag owns the frame.** `ZOOM_THROTTLE` lets the window shift on every frame (ECharts
  allows 10 shifts a second by default). `pan()` turns the crosshair, the tooltip and the update
  animation of the lines off while the chart is dragged: they cost more than the shift itself.
  Measure a drag with a real mouse in WebKitGTK (`xdotool` under Xvfb). Read the zoom with
  `study.range()`; `chart.getOption()` copies the whole option and has no place in a handler of
  a move.
- **The drag is ours.** The `inside` zoom of ECharts does not move the window
  (`moveOnMouseMove: false`); `dragWindow(chart, plots)` in `chart.js` does: by the way of the
  mouse times "Drag Multiplier" of Settings → Charts (`chartOptions.dragMultiplier`, 1 to
  `DRAG_MOST`, 3 by default; 1 is the way of the mouse, as the drag of ECharts was). It starts
  with the left button inside a plot, keeps the width of the window and stops at an end of the
  axis; the window is set in percent, one shift per frame. The preview of Settings uses it too.
  The scenes `chart-drag`, `chart-drag-default`, `chart-drag-multiplier`, `chart-drag-ticks`
  and `settings-charts-drag` drag with the mouse and fail when the window moved otherwise.
- **The wheel zoom is ours.** `ChartStudy.zoomAround` keeps the record under the pointer under
  the pointer: the zoom of ECharts slides the window as soon as it is at an edge of the records
  or as narrow as `minValueSpan` (70 px per notch on candles), so the zoom of the `inside`
  component is locked (`zoomLock`) and it only drags. At an edge of the records the time axis
  gets an empty margin (`study.margin`, in `option()` and `bounds()`) instead of a shift; a
  pointer over the margin holds the edge of the records; at a limit the wheel does nothing. The
  window is set in percent, so "Follow the Latest Price" keeps working. A change of the zoom is
  measured with real wheel events: the pixel of the value under the pointer before and after
  (below half a pixel), in Chromium (`page.mouse.wheel`) and in WebKitGTK (`xdotool click 4/5`).
- **The server thins the ticks, the browser keeps what it got** (`pkg/gui/web/series.js`). A tick
  chart of a database never holds all ticks of its window. `TickDetail` asks for buckets of about
  one pixel: `GET .../quotes?from&to&step` (microseconds, `step` is a power of two) answers with the
  first, the last, the lowest and the highest tick of every bucket (`catalog.ReduceQuotes`), so
  the line is the one all ticks would draw; an average would cut the spikes off. The time axis
  covers the whole history (`GET .../range`, `view.span`), the ticks cover the window and one
  more window on each side, in tiles of 512 buckets aligned to the clock. `study.zoomed()` calls
  `view.refine()`; new tiles are asked for when the window rests (120 ms) and replace the data
  without a change of the axis. Everything that is read from a database (tiles, pages of the
  table, candles) goes through `seriesCache`: 64 MB, the least recently used entry leaves first,
  the key holds the version of the database (`seriesVersion`: records, UUID, time of change). A
  live series is never cached. A new reader of quotes uses `cachedSeries(path, version)`, not
  `apiSeries`.
- **The time axis of a tick chart is packed** (`TimeGaps` in `pkg/gui/web/series.js`). Every pause
  of the market that lasts an hour or more (`GAP_LEAST`) is cut out: the axis is a value axis and a
  value of it is a place, not a time. `gaps.pack(time)` gives the place, `study.timeAt(place)` the
  time; `source.x` holds places, `source.time` times. The window of the zoom, `view.span` and
  everything in `TickDetail` are places, only the requests to the server name times. The pauses
  of a database come from `GET .../gaps?least=` (`catalog.QuoteGaps`: it searches one cell of
  half an hour at a time and does not read the ticks), a live chart finds them in its own ticks.
  ECharts cannot label such an axis, so the labels are ours: `timeTicks()` puts them at round
  times between the pauses, `study.retick()` renews them when the window leaves the stretch they
  cover or the step changes. The axis breaks of ECharts 6 were tried and dropped: its zoom window
  stays a span of time, so a drag across a weekend changes the scale and a narrow window falls
  into the pause.
- **A pause is a notch on the time scale** with its length (`pauseRenderer`, the series
  `pauses` on a hidden value axis of its own): on a tick chart at the place of the cut, on a
  candle chart between two candles that are more than an hour and three candles apart. Notches
  closer than 6 px to each other are not drawn.
- **Spikes do not set the price scale** (`ChartStudy.calm`). A run of a few prices far outside
  the band of the other prices of the window (2% to 98% of the middle prices, widened by its own
  height) that comes back is left out of the extent, so it runs out of the plot instead of
  squeezing the chart. A run that touches an edge of the window or is long is a move of the
  market and stays in.
- **A chart opens with the last month**, not with the first records: `TickDetail.open` for
  ticks, `SymbolView.latestKey` for candles (one page of them, so short candles reach less far
  back). "Go" and "Next Page" move from there.
- A new mark on the chart comes from `desk.chartMarks`: `{ type, time, price, level, title, text,
  source, facts }`. Its popover is built in `openMarkPopover`.
- A popover: `popover.open({ anchor | x, y, icon, level, title, subtitle, build(body) })` with
  `popoverFacts`, `switchControl` and `popoverActions` inside.
- A chart option: a field of `CHART_OPTION_DEFAULTS`, an item in `chartOptionItems` and, when it
  is worth a row, in the Charts page of Settings. Change it only with `setChartOption`.

## 8. Settings

A page of Settings is `{ id, label, icon, build }` in `SETTINGS_SECTIONS` of
`pkg/gui/web/settings.js`.

- A row is `settingsRow(title, description, control)`: text on the left, control on the right.
- A caption of a section is `settingsCaption(icon, title)`.
- A setting applies at once and is stored at once. There is no Save button and no "saved" text;
  only an error is shown.
- The switches of the page Interface are `INTERFACE_SWITCHES` of `pkg/gui/web/workbench.js`: the
  option (`interfaceOptions`, changed with `setInterfaceOption`, kept in
  `metabox.interface.options`), the label, the description and how the small window of the page
  plays it (`panelWave.run(element, side)`). A switch without a part of that window has no play
  button (`waveStill`: it only tells when a wave runs). A new switch is a line there.
- A subscription or a timer of a page goes into `settings.watch`, so that it stops when the page
  or the dialog is left.

## 9. Color themes

`themes` (`pkg/gui/web/themes.js`) knows three kinds of themes; `themes.list()` returns them in this
order.

- `builtin`: a dockview theme object and CSS classes (`pkg/gui/web/workbench.css`, the vendor file);
  key `themeModernDark`, …
- `bundled`: a VS Code color theme in `pkg/gui/web/themes/*.json`, named in `BUNDLED_FILES`; key
  `vscode:bundled/<id>`
- `user`: a VS Code color theme added in Settings → Appearance, kept in the storage of the browser
  (`metabox.themes.user`); key `vscode:user/<id>`

- A VS Code theme is JSON with `name`, `type` (`dark` or `light`) and `colors`; comments and
  trailing commas are allowed. `tokenColors` (syntax colors) are not used. The id is made from
  the name: a theme added again under the same name replaces the old one.
- `compile(record)` maps `colors` to the tokens: it starts from Dark Modern or Light Modern (by
  `type`) and overrides what the file sets. The main pairs (a token: its VS Code colors,
  the first found wins):

  - content (`--dv-group-view-background-color`): `editor.background`
  - tab strip (`--bar`): `editorGroupHeader.tabsBackground`, `tab.inactiveBackground`,
    `sideBar.background`
  - `--mb-sidebar`, `--mb-chrome`, `--mb-panel`: `sideBar.background`; `titleBar.activeBackground`,
    `activityBar.background`; `panel.background`
  - `--text`: `foreground`, `sideBar.foreground`, else a softened `editor.foreground`
  - `--border`: `editorGroup.border`, `panel.border`, `sideBar.border`, `tab.border`, else derived
    from the text
  - `--mb-accent`: the first saturated one of `focusBorder`, `textLink.foreground`,
    `button.background`, `tab.activeBorderTop`, `progressBar.background`, `statusBar.background`
  - `--mb-input`, `--mb-card`, `--dialog-background`, `--mb-menu`: `input.background`;
    `editorWidget.background`; `quickInput.background`; `menu.background`, `dropdown.background`
  - `--hover`, `--selected`: `list.hoverBackground`; `list.activeSelectionBackground`,
    `list.focusBackground`, `editor.selectionBackground` (the first one that is seen on the side
    bar)
  - `--status-background`, `--status-text`: `statusBar.background`, `statusBar.foreground`
  - `--up`, `--down`, `--bid`, `--ask`: `charts.green`, `charts.red`, `charts.blue`,
    `charts.orange`, else the `terminal.ansi*` colors, else the base theme

  A color that would not be seen (a border equal to the surface, a gray "accent") is skipped and
  derived instead. A new token of `workbench.css` that depends on the theme gets a line in
  `compile`.
- The result is one `<style id="theme-custom">` rule for `body.theme-custom`; the dock keeps the
  class of the base theme. `applyTheme(key)` in `pkg/gui/web/app.js` is the only way to switch; a
  view that draws on a canvas has `recolor()`.
- To ship one more theme: put the file into `pkg/gui/web/themes`, add its name to `BUNDLED_FILES`,
  keep the license of its author next to it (`<name>.license.md`) and add a scene with
  `theme: 'vscode:bundled/<id>'`.
- Settings → Appearance shows every theme as a card with a swatch (`themes.preview(entry)`) and,
  under the cards, a small window drawn with the tokens of the page: it shows the applied theme.
- System Default: until the user picks a theme, `state.themeChoice` is `SYSTEM_THEME` and the window
  follows `prefers-color-scheme` (Dark Modern or Light Modern), at start and live. The choice is
  kept in `metabox.theme.choice`; no key means System Default. The old key `metabox.theme` is
  read once: its old default `themeModernDark` counts as System Default. `applyTheme` posts
  `theme:system|dark|light` to the window; Electron sets `nativeTheme.themeSource` from it, so the
  border of the Windows window matches the theme. `onTheme(listener)` reports every switch.
  Stand scenes set the system mode with `scheme: 'light'` (dark by default).

## 10. Check

```
node --check pkg/gui/web/<file>.js                 syntax of the changed script
go build ./web                             the embed list is complete
make shots SHOTS="dialog settings"         shoot the scenes whose name has one of the words
make shots SHOTS="keys"                    the keyboard: the editor of keys and the keys at work
make shots                                 shoot everything
node scripts/stands/uiaudit.js             heights, paddings, radii, font sizes of the controls
```

- The stand serves `pkg/gui/web/` with a mocked API and a frozen demo desk, so the screenshots
  repeat. Output: `/tmp/metabox-ui/shots/<tag>/*.png`, the gallery
  `/tmp/metabox-ui/shots/index.html`.
- Shoot `--tag before` first, then the default tag; keys 1–9 of the gallery switch the sets.
- A new dialog, page, popover or state gets a scene in `scripts/stands/uishots/scenes.js`:

  ```js
  { group: 'Dialogs', name: 'dialog-pause', title: 'Pause a robot', run: (page) =>
    page.evaluate(() => openPauseDialog(desk.model.instances[0].id)) },
  ```

  Helpers there: `command(id)`, `settings(section)`, `steps(...)`, `drag(selector, x, y)`,
  `chart(...)`, `clickMark(type, level)`, `closeTab(id)` and `dragTab(id, x, y)` (with the mouse),
  `keepsCenter(...)` and `fillsCenter(...)` (the scene fails when the editor area moves or changes
  its size), `waveHold`, `waveOver(panel, side)` and `waveNone(text)` (the wave over a panel:
  stopped as it starts, so that the screenshot shows it; the scene fails when it runs over
  another panel, from another side or where none must run). A scene may set `theme`, `size`,
  `storage`, `mock`.
- The run must end with `0 with problems`: a problem is an error in the console, a failed
  request, a scene that threw, a box that scrolls by a few pixels only (`overflow: ...` in the
  report: the content is 1 to 6 px larger than its scroll container, so scroll bars are shown
  for nothing) or an item of the title bar or of the status bar whose text leaves its bar
  (`bar: ...`).
- Look at the dark and the light theme and at 1000×640. Then go through the review checklist of
  `docs/ui-guidelines.md`.

## 11. Mistakes that were made here already

- A value typed into CSS instead of a token: the next dialog gets a different height. Add a
  token to `:root` and to the guidelines, or use an existing one.
- A grid cell with an input and no `minmax(0, 1fr)`: the input pushes the row out of the dialog.
- A chart or a canvas drawn before its host has a size: draw from a `ResizeObserver`.
- A chart left to the defaults of ECharts while it is dragged: the window shifted 10 times a
  second and the price scale jumped to round numbers. See "The value scales are ours".
- The wheel zoom left to ECharts: the chart slid sideways under the pointer at the right edge of
  the records and at the closest zoom. See "The wheel zoom is ours".
- All ticks of a window sent to the browser and thinned there (`sampling` of ECharts), and the same
  page asked for again with every change of the mode: a chart could show 200 000 ticks at most and
  each of them travelled as 24 bytes. See "The server thins the ticks".
- An object returned from `page.evaluate` in a scene: return nothing or plain data.
- Text for the menu of text found by the computed `user-select: text`: a browser gives that style
  to every modal dialog, so the whole dialog became one text. The mark is the class `text-block`.
- A menu drawn under the command palette (`z-index`): a menu is above everything but a dialog
  shade.
- A handler left on `desk` after the view is closed.
- A color of the page used inside the status bar (`--up`, `--text-secondary`): unreadable when a
  theme paints the status bar blue. The status bar has its own tokens.
- A fading CSS animation of a painted property (the background of a Market Watch row) on rows
  that change with every tick: some row was always fading, so WebKit painted the window 60 times a
  second and one core stayed busy. Something that repeats with the ticks animates only `opacity`
  or `transform` of its own layer (the flash is a `::before` under the text; the video card blends
  it) and can be made one step for a machine without a video card: the sliders "Quote Highlight"
  (stays lit, fades; 0 s of fade is one step). Measured without a video card: a fade of 0.5 s keeps
  25 % of a core busy on the home page, one step 10 %. An animation is started again by its second
  name, not by reading `offsetWidth`.
- A decoration of a chart without its own switch. Everything a chart draws beyond the price (a
  fill, a gradient, a band, the grid, the crosshair, the zoom bar) is one line in
  `CHART_DECORATIONS` (pkg/gui/web/chart.js): the option, the label and the description. Settings
  and the menu "Draw" of a chart are built from that list; the default goes to
  `CHART_OPTION_DEFAULTS`.
- A file added to `pkg/gui/web/` and not to `pkg/gui/web/web.go`: it works on the stand and is
  missing in the program.
- `overflow: auto` on a box that is sized by script or by its own content. The views of the dock
  (`.dv-view`, sized by dockview) had it from the library: once the content was larger for a
  moment, WebKit kept both scroll bars forever, because each bar takes 10 px from the box and so
  keeps the other one needed. The whole window could be scrolled by 10 px in both directions;
  Chromium (the stand) drops such bars, so only the program showed it. A box sized by script is
  `overflow: hidden`; a box as tall as its content (`.card-body`) scrolls sideways only
  (`overflow-x: auto; overflow-y: hidden`). A layout change of the window frame is looked at in
  WebKitGTK too: MiniBrowser of `libwebkit2gtk-4.1-0` under Xvfb with
  `node scripts/stands/uishots.js --serve`.
- An example of a file typed by hand into the UI. The examples of Help → Supported Import Formats
  are the files of `docs/tick_samples` and `docs/candle_samples`, the same ones the importers are
  tested with. `make samples` (`node scripts/websamples.js`) packs them into
  `pkg/gui/web/samples.js` (`FORMAT_SAMPLES`, file name → lines); an importer names its file in
  `Info.Sample`, and `sampleBlock` (pkg/gui/web/app.js) colors the columns (`--csv-0` … `--csv-5`,
  one color per column, the header in bold). A new or changed sample: run `make samples` again,
  never edit `pkg/gui/web/samples.js`.
- A state class with a common name on an element that has a layout of its own. The message of the
  status bar got the class `error`, and the shared rule `.error` (the red line under a form) gave
  it 8 px of margin above: the red message hung below the other items and the bar cut it off. A
  rule for such a state sets every property the shared class sets (`.status-main.error` sets the
  whole `margin`). The text of a full-height item is centered with `align-content: center`, not
  with a `line-height` equal to the height of the bar: the bar has a border, so its content is one
  pixel shorter.
- A label of an X6 edge left at the middle of its path: the types lay on the lines of a scheme.
  `SchemeView.relabel` finds a free place beside the link (`schemeLabelSpots`, `schemeLabelFree`)
  and gives it to X6 as an offset from the start of the path. The link has its own `defaultLabel`:
  the one of X6 sizes a box by a text named `label`.
- The pointer over a chart read the records of the view (`view.record`, `view.candles`) and took
  its place from the records the chart was drawn of. A view empties its records when it reads
  them again (another timeframe or mode, Reload, pauses switched), and the chart is drawn again
  only after the answer of the server: the pointer over the old chart threw `Cannot read
  properties of undefined (reading 'toFixed')`. Whatever the pointer, the tooltip or a label of
  the time axis reads comes from `study.source` (`study.record`, `study.formatKey`,
  `study.timeLabel`). Scene `chart-hover-reload`.
- A redraw of a chart while its view read its records again (the chart changed size, a theme)
  drew the emptied records: the legend under the pointer went blank until the answer of the
  server. A view that reloads keeps its old picture: `ChartStudy.draw` waits while
  `view.reloading` (set by `reload`, cleared by `render`). Scene `chart-hover-reload` redraws the
  chart while the request is held.
