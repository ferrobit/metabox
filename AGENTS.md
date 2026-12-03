# AGENTS

## Memory allocation

- Design code so that hot paths (reading, writing, searching, parsing) do
  not allocate memory on the heap. The goal is to avoid extra work for the
  garbage collector.
- Reuse caller-provided buffers and preallocated slices; never return a newly
  allocated slice from a hot-path method.
- Do not build strings (`fmt.Sprintf`, `filepath.Join`, concatenation) or
  box values into interfaces on a hot path. `fmt.Errorf` is allowed only on
  error paths.
- Do not capture variables in closures created on a hot path.
- Keep long-lived resources (open files, mmap regions) open instead of
  reopening them per call.
- Allocation is acceptable only in rare, amortized operations (open, create,
  file rotation) and must be documented.
- Verify with `go build -gcflags=-m` (escape analysis) and cover each hot
  path with a `testing.AllocsPerRun` test that requires zero allocations.

## Code style

- Name the method receiver `self` in every type, for uniformity.
- For every type that implements an interface, add a compile-time check
  right before the first function of its file, for example
  `var _ Decoder = &binanceDecoder{}` (several checks go into one
  `var ( ... )` block). Generic types are checked for each type argument.
- `pkg/market/providers/mt5` is package `mt5`: only `API`, `Handler` and their stubs.
  Everything generated from the MetaTrader 5 API (types, constants, group interfaces) lives in
  `pkg/market/providers/mt5/types` (package `types`).
- Every MetaTrader 5 interface `X` has an `XStub` type whose methods panic with
  `<package>.X.Method is not implemented` (`types.Trading...`, `mt5.Handler...`).
  `APIStub` embeds all group stubs. Embed a stub and override only the
  methods you implement.

## Terminal bridge

- Everything shared with MQL5 (ids, wire structs, constants) is declared in Go in
  `pkg/market/providers/mt5/proxy`. After changing it, run `make mql5`; it checks the
  packing rules and regenerates `proxy/hash.go`, `pkg/ports/mql5/include/metabox` and
  the handlers of `terminal`.
- Do not edit generated MQL5 files: `wire.mqh`, `structs.mqh`, `trading.mqh`, `account.mqh`,
  `environment.mqh`, `symbols.mqh`, `timeseries.mqh`, `functions.mqh`, `events.mqh` (one file
  per `proxy` file) and `experts/metabox/constants.mq5`.
- Do not edit generated Go files of the emulator `pkg/market/providers/mt5/terminal`:
  `functions.go`, `trading.go`, `account.go`, `environment.go`, `symbols.go`, `events.go`. Change
  `cmd/mql5gen/terminal.go` and run `make mql5`. `terminal.go`, `links.go`, `types.go`,
  `ticks.go` and the tests stay hand-written.
- A function that does not fit "arguments in, values out" (an array as a result, an answer in
  several packets) is a manual function: name it in `manual` of `cmd/mql5gen/mql5gen.go` and
  write its code by hand on both sides (`ticks.mqh` and `terminal/ticks.go` are the example).
  Its wire structs, id and dispatch lines are still generated.
- MQL5 files (`.mqh`, `.mql`, `.mq5`) use the C++ style of `.clang-format` in the project
  root (4 spaces, braces on the same line, `return x;`). Run `make format` after editing them;
  `make mql5` formats the generated files itself. `mql5gen` and `mql5consts` run the generated
  text through clang-format (`-clang-format`) and write a file only when it changed, so an
  unchanged file keeps its modification time for `make ex5`.
- Rules and the exchange are described in `docs/architecture.md`.

## User interface

- Follow `docs/ui-guidelines.md` for every change in `pkg/gui/web/`: window anatomy, tokens, control
  classes, dialogs, popovers, charts. Values outside it are bugs.
- `docs/ui-development.md` tells where things live and how to add a command, a dialog, a view,
  an indicator, a settings page and a scene of the stand. Read it before the first change.
- A dialog is a small window: build it with `formDialog`, `group`, `optionCards` and the other
  builders of `pkg/gui/web/dialogs.js`; never style a dialog in place.
- Every action is a command (`commands` in `pkg/gui/web/app.js`); menus, the palette, shortcuts and
  buttons only run commands. Keys are `shortcut` and `when` of a command, read through
  `keybindings` (`pkg/gui/web/keybindings.js`); never type a key into a menu or a tooltip.
- `pkg/gui/web/desk.js` is the model of the trading desk (terminals, quotes, robots, runs, trades,
  journal, chart marks). Views read it only through `desk.*` and its events. Most of it is a demo
  that the server replaces later. Terminal emulators are real already: they live in `pkg/desk`
  (`/api/desk`), the model mirrors them once a second, their records carry `remote: true` and
  their actions are requests to the server. Test data (providers, symbols, import, database) is
  real and comes from the API.
- Charts are built by `ChartStudy` in `pkg/gui/web/chart.js` (indicators, linked panes, marks,
  popovers); `SymbolView` in `pkg/gui/web/app.js` only loads the data.
- Files and folders are chosen with the system dialog of the desktop window
  (`metaboxGui.chooseFile`, `chooseFolder` in `pkg/gui/gui.c` and `pkg/gui/electron/preload.js`).
  Never build an own file browser.
- Look at the result before reporting a change in `pkg/gui/web/`: `make shots` (or
  `node scripts/uishots.js <filter>`) shoots every screen with a mocked API into
  `/tmp/metabox-ui/shots` and builds a gallery there (`index.html`). Shoot a set before the
  change with `--tag before`; keys 1-9 in the gallery switch between the sets. A new screen,
  dialog or state gets a scene in `scripts/uishots/scenes.js`, a new endpoint a mock in
  `scripts/uishots/mock.js`. `node scripts/uishots.js --serve` opens the UI with mocked data.
  `node scripts/uiaudit.js` prints the heights, paddings, radii and font sizes of the controls.

## Program name

- The user sees the program as `MetaBox`; files, folders, storage keys, identifiers, the binary
  and the command line keep the lower-case id `metabox`. Both live in one place: `app.Name` and
  `app.ID` in `pkg/app` for Go, `APP_NAME` in `pkg/gui/web/appname.js` for the web UI (loaded
  first; elements with `data-app-name` get the name). `pkg/app/app_test.go` checks that the two
  names match. Never write the name as a literal in a user-visible text.

## Build folder

- Everything the build downloads or produces lives in `../metabox-build` (`BUILD_DIR` in
  `scripts/makefile.mk`), next to the project folder, never inside it: the binaries `metabox`,
  `metabox.exe`, `metabox.dll` (with `metabox.h`), `metabox.log` of `make run` and `make serve`,
  the Windows resources `windows/metabox.syso` (linked by the
  external linker because Go takes a `.syso` only from the package folder). The make rules
  create the folder. Generated sources (`mql5`, `samples`) stay in the project.
- `make ex5` (part of `make all`) compiles every `.mq5` of `pkg/ports/mql5` with MetaEditor under
  wine when both are installed (`METAEDITOR`, default
  `~/.wine/drive_c/Program Files/MetaTrader 5/MetaEditor64.exe`); otherwise it only says so. It
  compiles a copy in `../metabox-build/mql5` with `/include` set to that copy, reads the UTF-16 log
  and ignores the exit code of MetaEditor (the number of compiled files). Errors fail the step,
  warnings make it yellow. MetaEditor is not run when every EX5 is in place and the fingerprint
  (MD5 of the name, size and modification time that find prints for each file of the globs of
  `scripts/mql.depends`, plus MetaEditor itself) equals `../metabox-build/mql5/mql.md5` of the
  last successful build. A new kind of file an MQL program reads at compile time (`#resource`,
  an include outside `pkg/ports/mql5`) goes into `scripts/mql.depends`.
- `make dist` (not part of `make all`) builds like `all` without the commit and fills
  `../metabox-build/dist` anew: `metabox`, `metabox.exe` and `metabox.dll` packed by UPX (`UPX`,
  `UPX_FLAGS`, default `--best --lzma`: NRV `--best` takes minutes and packs worse; UPX 5.2.0 fails
  its own test with NRV on metabox, a checksum bug fixed in 5.2.1), each packed file tested with
  `upx -t`, and the EX5 files of `../metabox-build/mql5` copied as they are under `dist/mql5`. UPX
  packs a file in one thread, so the files are packed at once, `UPX_JOBS` at a time (default
  `nproc`). Some antivirus programs on Windows flag files packed by UPX.
- `make` prints one line per step. On a terminal it is the same line: a blue `▶ <step> …` while the
  step runs, then `✔ <step> · <N>s · <result>` in the default color in its place: the result (the
  built file and its size, or the one-line summary a generator prints) is gray. A step that wrote to
  the standard error is a yellow `⚠` with those remarks under it; a failed one is a red `✘` with its
  output. A new target calls the functions of `scripts/makefile.sh` (`run`, `stream`, `start`,
  `stop`) after `$(SAY)`; keep shell code there, not in `scripts/makefile.mk`. `make V=1` also
  prints the commands; colors are off when the output is not a terminal, with `make COLOR=0` or with
  `NO_COLOR` set.

## Desktop window

- Linux: `metabox --engine electron` (the default) shows the UI in the Electron installed in the
  system; `--engine native` uses WebKitGTK (`pkg/gui/gui.c`). Electron is searched in this order:
  the variable `METABOX_ELECTRON`, `electron` on `PATH`, the highest versioned `electron<N>` on
  `PATH` (Arch installs `electron37` and so on). If Electron is missing or fails to start,
  metabox opens the WebKitGTK window and shows one popup that recommends installing Electron.
- Windows: always WebView2 of Edge (`pkg/gui/gui_windows.c`); Electron is not built in there and
  `--engine` is ignored.
- Electron is never embedded or downloaded by the build. The Electron shell (`pkg/gui/electron`:
  `main.js`, `preload.js`, `package.json`) is embedded in the Linux binary and written to
  `<user cache>/metabox/electron/app` at start.
- `window.metaboxGui` (window buttons, maximized state, file dialogs) has one API in `gui.c` and
  `preload.js`; change them together. The WebView2 window has no bridge and keeps the system
  title bar.
- Modal dialogs get a system window of their own in Electron and WebView2 (not in WebKitGTK and
  not in a browser): the patched `showModal` in `dialogs.js` opens `dialog.html`, which calls
  `dialogWindows.attach`; the `<dialog>` element moves into that window and back on close, so its
  listeners keep working. `document.getElementById` / `querySelector(All)` of the main page also
  search these windows. Electron allows `dialog.html` in `setWindowOpenHandler` (modal child);
  WebView2 handles `NewWindowRequested` in `gui_windows.c` (owned window, owner disabled).
- Electron runs under XWayland (`--ozone-platform=x11`) whenever `DISPLAY` is set: there a
  dialog gets `WM_TRANSIENT_FOR` and the window manager keeps it above the main window; native
  Wayland Electron does not bind it. `METABOX_OZONE_PLATFORM` (`wayland`, `auto`) overrides it.
- The own title bar (Electron and WebKitGTK) drags the window from any place, buttons included:
  a press that moves 4 px or more on a button, menu or tool of the title bar moves the window and
  its click is swallowed (`watchHold` in `workbench.js`, region `hold`). Electron moves the window
  in `main.js` (`drag:start:<dx>,<dy>` ... `drag:end`), `gui.c` calls `gtk_window_begin_move_drag`.
  Stand: `scripts/dragcheck.js` (X11, xdotool, Electron).
- Windows of dock groups (`popouts.js`, `popout.html`): a tab or a tab strip dropped outside the
  window opens a dockview popout group; Electron makes it a frameless child of the main window
  (`popoutOptions` in `main.js`, preload set explicitly). The page of the popout runs nothing:
  views stay in the main page, their DOM moves there. The empty part of its tab strip is the
  title bar (`drag:start` / `drag:end`); while it moves, `main.js` sends `metabox:dock`
  (`move`, `drop`, `cancel`) with the window under the cursor, the main page marks the drop
  place and moves all panels there on release. Ctrl keeps the window floating.
- A tab dropped into another window: X11 never delivers that HTML5 `drop`, so `dragend` places
  it itself (the last dockview overlay, else `workbench.dropPlace`); `metaboxGui.cursor()` gives
  the screen point and the window under it.
- Popouts are saved in the layout (`popoutGroups`) and reopened at start; the layout is saved on
  `beforeunload` and then frozen, because dockview closes popouts on unload. Where windows are
  not supported (WebKitGTK, WebView2) `popouts.adapt` turns them into floating groups. In a
  browser the menu item "Move to New Window" works, tear-off by drag may hit the popup blocker.
- Menus of `menu.js` open in the document of their target (`menus.watch(window)` per window);
  new code that builds DOM for a panel uses `element.ownerDocument`, not `document`.
  Stand: `scripts/windowcheck.js` (X11, xdotool, Electron).

## Database versions

- The database is the module `github.com/ferrobit/go-series` in `lib/go-series` (its own
  repository, like `lib/go-setjmp`; `go.mod` replaces it with the folder). It must not import
  anything from metabox. Its tests: `make -C lib/go-series test`, also run by `make test`.
- `series` (module root) is a facade: callers import only it. `series.New` reads `version`
  from `series.toml` and hands the database to the engine of that format.
- `series/types` holds what every format shares: `Database`, `Batch`, `Config`, `Mode`,
  `Slice`, `Status`, `UUID`, `Logger` (Debug, Error, Info, Warn; `pkg/log` loggers fit it).
  Engines and the facade alias them in their `types.go`.
- `series/latest` is the current format (`CurrentVersion`). All format work goes there.
- Freeze a format only when the user says so: copy `latest` to `series/v<N>` (package `v<N>`,
  N is the version being frozen), add `case N: return v<N>.New(...)` to `series.New`, then
  change the format in `latest` and raise `CurrentVersion`. A frozen folder is never edited
  again except for bug fixes.
- Without a frozen folder an old version is refused: the database is removed and imported
  again.

## Threads

- When a thread accepts a new task, the first thing it does is rename itself so that the title
  names this task (for example "Rename the database to series"). Only then it starts the work.
  The user finds a thread by its title and dictates the next message there: a thread that still
  carries the name of its previous task gets messages meant for another one.
- Who renames: a thread cannot always rename itself (`rename_thread` answers that the name cannot
  be changed by its own session). Then the thread asks the coordinator at once, in the same turn
  and before any work: one request with one title. The coordinator renames the thread right away
  and the thread tells the user the new title in one line.
- Never ask the user to rename a thread by hand, not even as a fallback. Renaming is the job of
  the thread and of the coordinator.

## Questions

- Look up an unknown term, method, formula or fact yourself (the web, the repository, the
  project files) and do not ask the user about it. Do not ask about what the project already
  answers either (which libraries are used, licenses, versions, the language of the UI).
- Ask only when the user's intent is truly ambiguous: the task can be read in more than one
  way and a search does not settle it. A wrong guess costs a rework; one question costs a minute.
- The user dictates by voice: words may be misrecognized. Read by meaning first; ask only if
  the meaning still does not fit.
- Ask in a plain message: short numbered questions, each with your default answer, so the user
  can reply "ok" or correct one number. Do not write to the user's computer until the answers
  are in.
- Examples: "a Fourier indicator of the visible window" is a frequency analysis (the spectrum
  of the window); a web search settles it, a smoothed price line was built instead. "An About
  dialog with all copyrights and libraries" needs no questions: the libraries are in go.mod
  and pkg/gui/web/vendor.

## Mistakes

- When you notice your own mistake (wrong file, stray output, broken command,
  wrong number in a report), say so right away in your next reply, in one
  line: what went wrong and how it is fixed. Never stay silent about it.
- Put temporary output of commands you give the user (benchmark results,
  logs, profiles) in `/tmp`, never into the source tree.

## Commits

- `make` (`all`) builds everything, so one run shows whether the whole project builds: `prepare`,
  `mql5` (generators and `format`), `samples`, `metabox`, `metabox.exe`, `mt5expert`,
  `commit`. A new generator or build target goes into `all` too. Checks (`test`, `shots`,
  `deskcheck`, `lint`) and long runs (`stress`, `profile`) stay separate. `make lint` runs
  golangci-lint (built with a Go not older than go.mod's) and shows every issue as a yellow remark;
  `.golangci.yml` turns off staticcheck ST1006, the receivers are named `self`.
- Commits are made through `make`: the phony target `commit`, the last step of `all`, runs
  after `metabox`, `metabox.exe` and `mt5expert` are built. If `scripts/commit.txt` exists, it runs
  `git add -A`, `git commit -F scripts/commit.txt`, deletes the file; after a new commit it runs
  `make push` (a failed push stays pending in `../metabox-build/push.pending` for the next `make
  commit`). It pushes the current branch to `origin`, then to every other remote of `git remote`,
  with `GIT_TERMINAL_PROMPT=0`; when git needs a password and make runs on a terminal, `signin`
  installs git-credential-libsecret (pacman, dnf, zypper, or a build from the git sources with
  apt-get into `~/.local/bin`, with sudo), sets `credential.helper` when none is set and pushes
  again with the prompts; for GitHub the owner of the remote is the user name, so only the token is
  asked and the link to make it is printed. `make push` goes through every library of `lib/`, then
  the project, and pushes to each push URL of a remote (`git remote get-url --push --all`) that
  `scripts/repo.list` allows: one URL a line, a new URL is added and pushed, `#<url>` is not pushed
  (`push` in `scripts/makefile.sh`; a detached HEAD is not pushed). A remote whose branch, as git
  keeps it locally in `refs/remotes`, already has the HEAD is not pushed (`✔ … · nothing new`).
- After every change, show the commit message in your reply and write the
  same text to `scripts/commit.txt`. Keep a single file: if it already
  exists, overwrite it.
- Commit your changes yourself as soon as the work is done; do not wait for the user and do not
  ask. Write the message to `scripts/commit.txt` (and `scripts/commit.run`,
  `scripts/commit.<library>.txt` when needed), then run `make` in the project root on the user's
  computer (for example, in a Remote Control session); its target `commit` makes the commit.
  Running `make test` before it is not required. If `make` cannot run or stops with an error, say
  so in your reply in one line; the files stay for the next `make`.
- Format: a subject line of at most 65 characters, an empty line, then a
  body wrapped at 74 characters, in English.
- A change inside a library of `lib/` (`lib/go-series`, `lib/go-setjmp`, each its own git
  repository) gets its own message in `scripts/commit.<library>.txt`, for example
  `scripts/commit.go-series.txt`, same format and same overwrite rule. `commit` commits each
  library in its own repository first (`git -C lib/<library>`), then metabox with
  `scripts/commit.txt`, which also picks up the new library commits. A change in metabox and in
  a library gets two files. If `lib/<library>` is not a git repository yet, its file is kept.
- Commands that you cannot run yourself (removing or moving files and
  folders, for example) go to `scripts/commit.run`, a bash script next to
  `scripts/commit.txt`. The target `prepare`, the first dependency of
  `all` and of every build, generator and `test` target, runs it with `bash -ex` from
  the project root and deletes it; the build starts only after that. A
  failed command stops `make` and keeps the file.
- Write one command per line, with paths relative to the project root, and
  only commands that are safe to run twice (`rm -rf`, `mkdir -p`). If the
  file already exists, read it and append your lines; never drop the lines
  of other threads.
- `scripts/commit.txt` and `scripts/commit.run` are ignored by git; never
  commit them.

## Stands

- A check, a reproduction or a measurement that is needed more than once is saved as a stand in
  `scripts/` in the same change: a scene, a stage, a check or an option of a stand that exists,
  or a new script next to them. Never build it anew every time and never leave it in `/tmp`.
- Before writing a throwaway script, look whether a stand already answers the question; if it
  nearly does, give it an option (`--input`, `--robots`, `--file`) instead of a copy.
- The stands: `scripts/uishots.js` (every screen of the UI with a mocked API, scenes in
  `scripts/uishots/scenes.js`, `make shots`), `scripts/deskcheck.js` (robots, replay, chart on
  the real server, `make deskcheck`, see "Check stand of the robots"), `scripts/uiaudit.js` (the
  design rules of the UI), `scripts/dragcheck.js` (title bar drag), `scripts/windowcheck.js`
  (windows of dock groups: tear-off, docking, restore), the Go tests and benchmarks
  (`make test`, `stress`, `profile`).
- A question of the user that came twice ("why does the robot not trade at once", "the pane
  jumps when I zoom") gets a line or a check of a stand, so the next answer is one run.
- A stand writes its output outside the source tree (`/tmp`, `../metabox-build`), prints `ok` /
  `FAIL` per check and ends with a non-zero code on a failure.
- Tell the user in the reply which stand was added or extended and how to run it.

## Robots and terminal emulators

- A robot is a `mt5.Handler` of `pkg/robots` written against `mt5.API`; it never imports
  `virtual` or `desk`. Register it in `registry` of `pkg/robots/robots.go` and describe its inputs
  in its `Program`. A robot does not allocate in `OnTick`.
- `pkg/desk` runs robots on terminal emulators: `virtual.Virtual` plus a replay of test data plus a
  loopback bridge per robot. Design and the HTTP API: `docs/architecture.md`.
- A new endpoint of `/api/desk` gets a mock in `scripts/uishots/mock.js` in the same change.
- No number of a robot is a constant in its code: it is an input of its `Program`, so the window
  can change it (dialog "Robot Inputs" of a working robot, `Emulator.SetRobotInputs`).
- An input names the section of the dialog it stands in (`robot.Input.Group`): inputs of one
  group are shown together, a choice of a mode stands first in its section. An input that only
  one mode reads is hidden with the other modes (`INPUT_WHEN` of `pkg/gui/web/deskdialogs.js`).
- A robot shows what it decides by: it asks `settings.Chart.Line(robot.Plot{...})` for its lines
  when it is created and adds points in `OnTick` (`docs/robots.md`, "Show what the robot looks
  at"). A new robot draws at least the line it trades on.

### Check stand of the robots

`scripts/deskcheck.js` is the repeatable check of robots on the real server; run it after every
change of a robot, of `pkg/desk`, of `/api/desk` or of the robot lines on the chart, before
reporting the change.

- Build first: `go build -o /tmp/metabox ./cmd/metabox` (needs `pkg/gui/icon.png`), then
  `node scripts/deskcheck.js --binary /tmp/metabox`. On the computer of the user `make deskcheck`
  does both. Playwright is found as in `scripts/uishots.js`.
- It starts the server on its own port (8820, `--address` of `metabox --serve`) with its own
  config folder under `/tmp/metabox-deskcheck` (`--work`), so a running metabox and the data of
  the user are not touched. Nothing is written into the source tree.
- It imports synthetic ranging ticks of EURUSD (`--ticks`, or a MetaTrader 5 tick file with
  `--file`, `--symbol`), makes an emulator of that one symbol, attaches every robot of the
  catalog (`--robots minimax,ma-cross`; a name twice gives two instances; `--input
  minimax.lots=0.01`), plays the data at full speed and prints one line per check:
  the replay ended, every tick was played, every robot is still running, no errors in the
  journal, every line has points in the order of time inside the replay, a price line stays
  near the prices and has no jumps, a spectrum has levels, a picked period inside it and the
  time its window covers, the spectra of the start, the middle and the end of the replay are
  of those moments. Then it opens the chart of the test data in headless Chromium and checks
  that every group of lines is on it, that a zoom of the prices leaves the pictures of the
  panes point for point where they were, that the shaded window of the robot ends at its last
  tick, that the switch "Lines of Robots" takes the lines away and brings them back, and that
  the page logs no errors. The pane of a robot shows its last state, not the moment at the
  right edge of the screen.
- It also prints one line `start <robot>: ...` per robot: how long after its first tick the
  robot drew its line, when its first deal came, how many trades it made and what it still
  waits for. This is the answer to "why does the robot not trade at once": run the stand with
  the inputs of the user (`--input minimax.depth=20 --input minimax.history=0`), do not write a
  script for it.
- Read the output: `ok` / `FAIL` per check, exit code 0 / 1 (2: the stand could not run, see
  `server.log` in the work folder). Look at `shots/chart.png`, `shots/chart-zoom.png` and
  `shots/chart-lines-off.png` in the work folder before reporting: the lines must follow the
  prices and end at the place of the replay.
- `--keep` leaves the server running for a look by hand or with Playwright; kill the printed pid
  afterwards. `--no-shots` skips the browser.
- A new robot needs no change of the stand. A new kind of thing a robot gives to the window
  gets its check in `run` or `shoot` of the script in the same change. The static look of the
  lines (two robots on one chart, the switch off) is in the scenes `chart-test-robots-two`,
  `chart-test-robot-lines-off` of `scripts/uishots/scenes.js`.
- `docs/robots.md` tells how to change MA Cross and how to add a robot; keep it short and current.
