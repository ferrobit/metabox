# AGENTS

Rules for every agent that changes this project. How things work is told in `docs/`:
`architecture.md`, `build.md`, `desktop.md`, `robots.md`, `stands.md`, `synapse.md`,
`ui-development.md`, `ui-guidelines.md`.

## Text width

- No line of a Markdown file (`*.md`: README.md, AGENTS.md, TODO.md, `docs/`, the libraries of
  `lib/`) is longer than 100 characters, never, under any conditions. Characters are counted, not
  bytes.
- Wrap a paragraph or a list item. A table row that does not fit is shortened without losing its
  meaning or split into two rows; if neither works, the table becomes a list. A long link becomes
  a reference link (`[text][label]`) or a shorter URL of the same page.
- `make textwidth` checks it; `make` runs it before the commit and stops on a longer line.

## Go code

- Hot paths (reading, writing, searching, parsing) do not allocate on the heap: reuse buffers of
  the caller and preallocated slices, build no strings, box nothing into interfaces, capture no
  variables in closures; `fmt.Errorf` only on error paths. Long-lived resources (open files, mmap
  regions) stay open. Allocation only in rare, amortized operations (open, create, rotation), and
  documented. Check with `go build -gcflags=-m` and a `testing.AllocsPerRun` test of zero.
- The method receiver is named `self` in every type.
- Every type that implements an interface gets a compile-time check right before the first
  function of its file (`var _ Decoder = &binanceDecoder{}`; several in one `var ( ... )` block;
  a generic type for each type argument).
- `pkg/market/providers/mt5` (package `mt5`) holds only `API`, `Handler` and their stubs;
  everything generated from the MetaTrader 5 API is in `pkg/market/providers/mt5/types`.
- Every MetaTrader 5 interface `X` has an `XStub` whose methods panic with
  `<package>.X.Method is not implemented`; `APIStub` embeds all group stubs. Embed a stub and
  override only the methods you implement.

## Terminal bridge

- Everything shared with MQL5 (ids, wire structs, constants) is declared in Go in
  `pkg/market/providers/mt5/proxy`; after a change run `make mql5`.
- Never edit generated files: `wire.mqh`, `structs.mqh`, `trading.mqh`, `account.mqh`,
  `environment.mqh`, `symbols.mqh`, `timeseries.mqh`, `functions.mqh`, `events.mqh`,
  `experts/metabox/constants.mq5`, and `functions.go`, `trading.go`, `account.go`,
  `environment.go`, `symbols.go`, `events.go` of `pkg/market/providers/mt5/terminal` (change
  `cmd/mql5gen/terminal.go` and run `make mql5`).
- A function that is not "arguments in, values out" is manual: name it in `manual` of
  `cmd/mql5gen/mql5gen.go` and write both sides by hand (`ticks.mqh` and `terminal/ticks.go`).
- MQL5 files follow `.clang-format` of the project root; run `make format` after editing them.
- The protocol is described in `docs/architecture.md`.

## User interface

- Every change in `pkg/gui/web/` follows `docs/ui-guidelines.md`; read `docs/ui-development.md`
  before the first change.
- A dialog is built with `formDialog`, `group`, `optionCards` and the other builders of
  `pkg/gui/web/dialogs.js`; never style a dialog in place.
- Every action is a command (`commands` in `pkg/gui/web/app.js`); menus, the palette, shortcuts
  and buttons only run commands. Keys come from `keybindings`; never type a key into a menu or a
  tooltip.
- Views read the desk model (`pkg/gui/web/desk.js`) only through `desk.*` and its events. Charts
  are built by `ChartStudy` in `pkg/gui/web/chart.js`.
- Files and folders are chosen with the system dialog (`metaboxGui.chooseFile`, `chooseFolder`);
  never build an own file browser.
- Code that builds DOM for a panel uses `element.ownerDocument`, not `document`: a panel may live
  in another window (`docs/desktop.md`).
- Look at the result before reporting a change: `make shots`. A new screen, dialog or state gets a
  scene in `scripts/uishots/scenes.js`, a new endpoint a mock in `scripts/uishots/mock.js`.
- The user sees the program as `MetaBox`: `app.Name` in `pkg/app`, `APP_NAME` in
  `pkg/gui/web/appname.js`; never write the name as a literal. Files, folders, ids and the binary
  keep `metabox`.

## Database

- The database is the module `github.com/ferrobit/go-series` in `lib/go-series`, its own
  repository; it never imports anything from metabox. Callers import only `series`.
- All format work goes into `series/latest`. Freeze a format only when the user says so: copy
  `latest` to `series/v<N>`, add `case N: return v<N>.New(...)` to `series.New`, then change
  `latest` and raise `CurrentVersion`. A frozen folder gets bug fixes only.

## Robots

- A robot is a `mt5.Handler` of `pkg/robots` written against `mt5.API`; it never imports
  `virtual` or `desk`. Register it in `registry` of `pkg/robots/robots.go`. No allocation in
  `OnTick`.
- No number of a robot is a constant in its code: it is an input of its `Program`, with the
  section of the dialog it stands in (`robot.Input.Group`).
- A robot draws at least the line it trades on (`docs/robots.md`).
- A new endpoint of `/api/desk` gets a mock in `scripts/uishots/mock.js` in the same change.
- After a change of a robot, of `pkg/desk`, of `/api/desk` or of the robot lines run
  `make deskcheck` and look at its shots (`docs/stands.md`).

## Build and commits

- Build output lives in `../metabox-build`, never in the project. A new generator or build target
  goes into `make all`. Make rules are in `scripts/makefile.mk`, their shell code in
  `scripts/makefile.sh`; the root `Makefile` only includes them. Details: `docs/build.md`.
- Commit your changes yourself as soon as the work is done; do not wait and do not ask. Write the
  message to `scripts/commit.txt` (overwrite it), show it in your reply, then run `make` in the
  project root on the user's computer; its step `commit` commits and pushes. `make test` before
  it is optional. If `make` cannot run or fails, say so in one line; the files stay.
- Message: a subject of at most 65 characters, an empty line, a short body wrapped at 74
  characters, in English.
- A change in a library of `lib/` gets its own message in `scripts/commit.<library>.txt`.
- Commands you cannot run yourself (removing, moving) go to `scripts/commit.run`: one command a
  line, safe to run twice, paths from the project root. Append to the file if it exists.
- `scripts/commit.txt`, `scripts/commit.<library>.txt` and `scripts/commit.run` are ignored by
  git; never commit them.

## Stands

- A check, a reproduction or a measurement needed more than once is saved as a stand in
  `scripts/` in the same change: a scene, a check or an option of a stand that exists, or a new
  script. Look for a stand that answers the question before writing a throwaway script.
- A stand writes outside the source tree, prints `ok` / `FAIL` per check and ends with a non-zero
  code on a failure. Tell the user which stand was added and how to run it.
- The list of the stands: `docs/stands.md`.

## Working with the user

- A thread that takes a new task renames itself to it first (or asks the coordinator at once);
  never ask the user to rename a thread.
- Look up unknown terms and facts yourself. Ask only when the intent is truly ambiguous: short
  numbered questions, each with your default. The user dictates by voice: read by meaning.
- Say your own mistake right away, in one line, with the fix.
- Temporary output (benchmarks, logs, profiles) goes to `/tmp`, never into the source tree.
