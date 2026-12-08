# AGENTS

Rules for agents. How things work: `docs/`.

## Text

- No `*.md` line over 100 characters (not bytes), ever. Wrap; split a wide table row or make the
  table a list; a long link becomes `[text][label]`. `make textwidth` checks.

## Go

- Hot paths (read, write, search, parse, `OnTick`) don't allocate: reuse buffers, no strings, no
  boxing into interfaces, no capturing closures, `fmt.Errorf` only on errors. Keep files and mmaps
  open. Allocate only in rare operations (open, create, rotation), with a comment. Check:
  `go build -gcflags=-m`, `testing.AllocsPerRun` = 0.
- Receiver: `self`.
- Every built-in default (settings, keys, charts, robots, blocks, dialogs) lives only in
  `pkg/defaults/defaults.json`: Go reads it through `defaults.Decode`, the web through the
  generated `pkg/gui/web/defaults.js` (`make defaults`, never edit it by hand); tests compare
  with the file, not with copies of its values.
- An interface implementer gets `var _ I = &T{}` before the first function of its file (generic:
  one per type argument).
- `pkg/market/providers/mt5`: only `API`, `Handler` and stubs; generated types: `mt5/types`.
- MT5 interface `X` has `XStub` that panics `<package>.X.Method is not implemented`; `APIStub`
  embeds all. Embed a stub, override what you implement.

## MQL5 bridge

- Shared with MQL5 (ids, wire structs, constants): Go in `pkg/market/providers/mt5/proxy`, then
  `make mql5`.
- Never edit generated files (their first line says so): change `cmd/mql5gen/`, run `make mql5`.
- Not "arguments in, values out": list in `manual` of `cmd/mql5gen/mql5gen.go`, write both sides.
- After editing MQL5: `make format`.
- After changing `pkg/ports/mql5/dll/` or `remote.mqh`: `make udpcheck` (Wine).

## UI (`pkg/gui/web/`)

- Follow `docs/ui-guidelines.md`; read `docs/ui-development.md` first.
- Dialogs: only the builders of `dialogs.js`, no own styles.
- Text fields get history and values by themselves (`fields.js`): a dialog that edits something
  gets `remember: false`; a control whose value must not come back, `data-remember="off"`.
- Every action is a command (`commands` of `app.js`); menus, palette, keys and buttons only run
  commands. Key names come from `keybindings`, never typed.
- Desk model only through `desk.*` and its events; charts through `ChartStudy`.
- Panel to the front: `showSide`, `showBottom`, `openPage`, `openSymbol` (they run the wave),
  never `setActive`.
- Files and folders: system dialog only (`metaboxGui.chooseFile`, `chooseFolder`).
- A period (span of time) typed by the user: `periodInput` (`dialogs.js`), read by `checkPeriod`;
  Go: `quote.Period` (`ParsePeriod`). Units up to `d` and `w`, no months; never own parsing.
- Panel DOM: `element.ownerDocument`, not `document`.
- Before reporting: `make shots`. New screen, dialog or state: a scene in
  `scripts/stands/uishots/scenes.js`; new endpoint: a mock in `scripts/stands/uishots/mock.js`.
- Shown name `MetaBox`: `app.Name`, `APP_NAME`, never a literal. Files, ids, binary: `metabox`.

## Database

- `lib/go-series` (`github.com/ferrobit/go-series`), own repository: imports nothing of metabox;
  callers import only `series`.
- Change only `series/latest`. Freeze only when the user says: copy to `series/v<N>`, add
  `case N` to `series.New`, raise `CurrentVersion`. Frozen: bug fixes only.
- After changing packing or filters: `make dbfilter DBFILTER="<tick and candle files>"`.
- After changing the C codecs, the import or the memory settings: `make importmem`.
- `lib/go-series/internal/misa77/upstream` is misa77 0.9.0 as released: never edit or update it
  (its format changes between versions); build changes go into the files around it.
- `lib/go-series` is published (pkg.go.dev): every package and every exported name gets a doc
  comment for users (purpose, defaults, limits), English. Code-explaining comments stay out.

## Robots

- `mt5.Handler` in `pkg/robots` against `mt5.API`; no `virtual`, no `desk`; listed in `registry`.
- Every number is an input of its `Program`, with a `robot.Input.Group`.
- Draws at least the line it trades on.
- After changing a robot, `pkg/desk`, `/api/desk` or robot lines: `make deskcheck`, look at shots.

## Build and commit

- Output only in `../metabox-build`. New target or generator: into `all`. Rules:
  `scripts/makefile.mk`; shell: `scripts/makefile.sh`.
- Done: commit without asking. Message in `scripts/commit.txt` (overwrite) and in the reply,
  then `make` on the user's computer (commits, pushes). Failed: say so in one line.
- Message, English: subject up to 65 characters, empty line, short body wrapped at 74.
- Library of `lib/`: its own `scripts/commit.<library>.txt`.
- rm, mv you can't run: append to `scripts/commit.run`, one idempotent command a line.
- Clean up after yourself; `make prune` (last step of `all`) removes old `.claude/worktrees` and
  merged `claude/*` branches.

## Stands

- A check needed twice becomes a stand in `scripts/stands/` (scene, option or script) in the
  same change; look for one first. It prints `ok`/`FAIL`, exits non-zero on a failure, writes
  outside the tree. Tell the user how to run it. List: `docs/stands.md`.

## User

- New task: rename the thread first (or ask the coordinator); never ask the user.
- Look up terms and facts yourself; ask only about unclear intent: numbered, with defaults.
- Text is dictated: read by meaning.
- Own mistake: one line at once, with the fix.
- Temporary output: `/tmp`.
- Time every operation (`time`, clock); report each with its duration.
