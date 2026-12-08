# Build and commits

How `make` builds, checks, commits and pushes the project. The rules for agents are in
`AGENTS.md`; the programs the build needs are in `docs/prerequisites.md`.

## Targets

- `make` (`all`) builds everything, so one run shows whether the whole project builds: `prepare`,
  `mql5` (generators and `format`), `mql5dll`, `samples`, `metabox`, `metabox.exe`, `mt5expert`,
  `ex5`, `textwidth`, `commit`, `prune`. A new generator or build target goes into `all` too.
- `make up` stops the running metabox (`stop`), runs `make` (everything of `all`: build, commit,
  push, `prune`) and starts metabox again like `make run` (`start`: in the background, so make
  returns; the output goes to `../metabox-build/metabox.out`). When a step of `make` fails,
  metabox stays stopped.
- `mql5dll` builds `metabox_udp.dll` from `pkg/ports/mql5/dll/udp.c` into
  `pkg/ports/mql5/experts/metabox`: metabox embeds it, so it lies in the tree and is committed,
  like the generated MQL5 files. It has no timestamp: the same compiler builds the same bytes.
- Checks (`test`, `shots`, `deskcheck`, `udpcheck`, `lint`, `textwidth`) and long runs (`stress`,
  `profile`) are targets of their own; `textwidth` also runs in `all`, before `commit`.
- `make prerequisites` runs `scripts/prerequisites.sh`: installs the missing packages of
  `docs/prerequisites.txt` and updates the others (Manjaro, Arch); `PREREQUISITES` names groups.
- `make sysconfig` sets up pacman in `/etc/pacman.conf`: `ParallelDownloads = 8` and `Color`
  (`pacmanoption` in `scripts/makefile.sh`); a line already there is not touched. On Manjaro it
  keeps the `MIRRORS` (5) fastest mirrors with fresh databases (`pacman-mirrors --fasttrack`) and
  downloads the package databases from them anew (`pacman -Syy`); a measure takes about a minute.
- `make lint` runs golangci-lint (built with a Go not older than go.mod's) and shows every issue
  as a yellow remark; `.golangci.yml` turns off staticcheck ST1006, the receivers are named `self`.
- `make textwidth` fails when a line of a Markdown file is longer than 100 characters and prints
  `<file>:<line>: <length> characters` for each; it checks the files of the project and of every
  library of `lib/` that git sees (`textwidth` in `scripts/makefile.sh`).

## Build folder

- Everything the build downloads or produces lives in `../metabox-build` (`BUILD_DIR` in
  `scripts/makefile.mk`), next to the project folder, never inside it: the binaries `metabox`,
  `metabox.exe`, `metabox.dll` (with `metabox.h`), `metabox.out` of `make run`, `make up` and
  `make serve`, the Windows resources `windows/metabox.syso` (linked by the external linker
  because Go takes a `.syso` only from the package folder). The make rules create the folder.
  Generated sources (`mql5`, `samples`) stay in the project.

## MetaEditor (`make ex5`)

- `make ex5` (part of `make all`) compiles every `.mq5` of `pkg/ports/mql5` with MetaEditor under
  wine when both are installed (`METAEDITOR`, default
  `~/.wine/drive_c/Program Files/MetaTrader 5/MetaEditor64.exe`); otherwise it only says so.
- It compiles a copy in `../metabox-build/mql5` with `/include` set to that copy, reads the UTF-16
  log and ignores the exit code of MetaEditor (the number of compiled files). Errors fail the
  step, warnings make it yellow.
- MetaEditor is not run when every EX5 is in place and the fingerprint (MD5 of the name, size and
  modification time that find prints for each file of the globs of `scripts/mql.depends`, plus
  MetaEditor itself) equals `../metabox-build/mql5/mql.md5` of the last successful build. A new
  kind of file an MQL program reads at compile time (`#resource`, an include outside
  `pkg/ports/mql5`) goes into `scripts/mql.depends`.
- Without a screen (no `DISPLAY`, no `WAYLAND_DISPLAY`: a server, a container without a graphics
  card) MetaEditor runs in the background on a virtual screen of Xvfb (`xvfbstart` of
  `scripts/makefile.sh`, 1280x1024x24, `XVFB_SCREEN`); `XVFB=auto` is the default, `XVFB=yes`
  always takes Xvfb, `XVFB=no` never.

## MetaTrader 5 (`make mt5`)

- `cmd/mt5run` (package `pkg/market/providers/mt5/launcher`) finds MetaTrader 5: on Linux in the
  Wine prefixes (`WINEPREFIX`, `~/.wine*`, `~/.mt5` of the installer of MetaQuotes, Bottles,
  PlayOnLinux, CrossOver, `~/Games` of Lutris), on Windows in Program Files, and every terminal
  that an `origin.txt` of a data folder names. `mt5run find` lists them.
- The data folder is `AppData\Roaming\MetaQuotes\Terminal\<id>` whose `origin.txt` names the
  terminal; else `<id>` is the MD5 of the path of the terminal in upper case and UTF-16LE
  (`DataName`); else the folder of the terminal when it has `MQL5` (portable, `-portable`).
- `mt5run compile` copies the folders `*/metabox` of `pkg/ports/mql5` (only the changed files)
  into `MQL5/Experts/metabox` and `MQL5/Include/metabox` of the data folder and compiles every
  `.mq5` with `MetaEditor64.exe /compile /include /log` (under Wine on Linux). It compiles nothing
  when no file changed and every EX5 is there.
- `mt5run start` (`make mt5`, the default command) compiles, writes `config/metabox.ini` of the
  data folder (`[Experts]` allows algo trading and DLL imports, `[StartUp]` names the expert
  `metabox\remote`, `Symbol`, `Period`) and its inputs `MQL5/Presets/metabox-remote.set`
  (UTF-16LE), starts `terminal64.exe /config:<ini>` and answers the expert over UDP: mt5run on
  `127.0.0.1:7400` (`-server`), the expert on `7401` (`-port`). It prints the account at
  `OnInit`, a tick every 5 seconds and `OnDeinit`; Ctrl+C stops it, the terminal stays.
- `mt5run listen` only answers the expert, `-detach` starts the terminal without answering,
  `-expert`, `-input name=value` start another expert, `mt5run -h` tells all flags.
- A running terminal ignores a new config, so mt5run does not start a terminal that already runs
  (it looks into `/proc` on Linux). `make` builds `../metabox-build/mt5run` and `mt5run.exe`.
- In a Wine prefix without a screen MetaEditor compiles in the background on a virtual screen of
  Xvfb (`xvfb-run -a`, 1280x1024x24, flag `-xvfb`, `xvfb-run` by default only without a screen);
  `-xvfb ''` shows its window. The terminal is never started without a screen: it shows on the
  screen of the session.

## Distribution (`make dist`)

- `make dist` (not part of `make all`) builds like `all` without the commit and fills
  `../metabox-build/dist` anew: `metabox`, `metabox.exe` and `metabox.dll` packed by UPX (`UPX`,
  `UPX_FLAGS`, default `--best --lzma`), each packed file tested with `upx -t`, and the EX5 files
  of `../metabox-build/mql5` copied as they are under `dist/mql5`.
- NRV `--best` takes minutes and packs worse; UPX 5.2.0 fails its own test with NRV on metabox, a
  checksum bug fixed in 5.2.1.
- UPX packs a file in one thread, so the files are packed at once, `UPX_JOBS` at a time (default
  `nproc`). Some antivirus programs on Windows flag files packed by UPX.

## Output of make

- `make` prints one line per step. On a terminal it is the same line: a blue `▶ <step> …` while
  the step runs, then `✔ <step> · <N>s · <result>` in its place: the step white, the time blue,
  the rest gray (the result is the built file and its size, or the one-line summary a generator
  prints).
- A step that wrote to the standard error is a yellow `⚠` with those remarks under it; a failed
  one is a red `✘` with its output.
- A new target calls the functions of `scripts/makefile.sh` (`run`, `stream`, `start`, `stop`)
  after `$(SAY)`; keep shell code there, not in `scripts/makefile.mk`.
- `make V=1` also prints the commands; colors are off when the output is not a terminal, with
  `make COLOR=0` or with `NO_COLOR` set.

## Commits

- The phony target `commit`, the step of `all` before `prune`, runs after `metabox`, `metabox.exe`,
  `mt5expert` and `textwidth`. If `scripts/commit.txt` exists, it runs `git add -A`,
  `git commit -F scripts/commit.txt` and deletes the file; otherwise it prints
  `✔ Commit scripts/commit.txt · <N>s · nothing to commit`.
- A change inside a library of `lib/` (`lib/go-series`, `lib/go-setjmp`, each its own git
  repository) has its message in `scripts/commit.<library>.txt`. `commit` commits each library in
  its own repository first (`git -C lib/<library>`), then metabox with `scripts/commit.txt`, which
  also picks up the new library commits. If `lib/<library>` is not a git repository yet, its file
  is kept.
- `scripts/commit.run` is a bash script of commands an agent cannot run itself (removing or moving
  files and folders). The target `prepare`, the first dependency of `all` and of every build,
  generator and `test` target, runs it with `bash -e` from the project root and deletes it; the
  build starts only after that. A failed command stops `make` and keeps the file.
- `make prune`, the last step of `all` (after the commit and push) or alone, cleans up after
  Claude sessions: it removes the worktrees of `.claude/worktrees` older than two hours and the
  `claude/*` branches merged into HEAD. Nothing is lost: a worktree with changes (in a submodule
  too), one a process works in (a running session) and an unmerged branch stay; the step never
  fails.

## Pushes

- After a new commit `commit` runs `make push`; a failed push stays pending in
  `../metabox-build/push.pending` for the next `make commit`. A failed optional push is not
  pending: the next commit pushes there again.
- `make push` goes through every library of `lib/`, then the project. It pushes the current branch
  to `origin`, then to every other remote of `git remote`, with `GIT_TERMINAL_PROMPT=0`, to each
  push URL of a remote (`git remote get-url --push --all`) that `scripts/repo.list` allows (`push`
  in `scripts/makefile.sh`; a detached HEAD is not pushed).
- `scripts/repo.list` has one URL a line, with a marker after it when needed; the comments on top
  describe the markers. A URL alone is pushed, and a failed push fails make. `optional`: a failed
  push is only a yellow `⚠ … · not pushed, optional` (a server that may be off). `disabled` and
  `#<url>`: never pushed. An unknown marker fails make. A new URL is added and pushed, and the
  list is sorted by the URL.
- A remote whose branch, as git keeps it locally in `refs/remotes`, already has the HEAD is not
  pushed (`✔ … · nothing new`).
- When git needs a password and make runs on a terminal, `signin` installs git-credential-libsecret
  (pacman, dnf, zypper, or a build from the git sources with apt-get into `~/.local/bin`, with
  sudo), sets `credential.helper` when none is set and pushes again with the prompts. For GitHub
  the owner of the remote is the user name, so only the token is asked and the link to make it is
  printed.
