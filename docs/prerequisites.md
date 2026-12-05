# Prerequisites

What the build and the stands need on a Linux machine (`make`, `scripts/makefile.mk`). The names
are the packages of Arch and Manjaro (pacman), those of Debian and Ubuntu (apt-get) follow where
they differ; npm packages are global.

- Go (not older than `go.mod`). Package: `go`; Debian: `golang` or go.dev/dl. Needed by:
  everything.
- make, git, bash. Package: `make`, `git`, `bash`. Needed by: everything.
- C compiler for cgo. Package: `gcc` or `clang`. Needed by: `metabox` (the window, `pkg/gui`).
- MinGW-w64. Package: `mingw-w64-gcc` (pulls `mingw-w64-binutils`); Debian:
  `gcc-mingw-w64-x86-64`, `binutils-mingw-w64-x86-64`. Needed by: `metabox.exe`, `metabox.dll`,
  `mt5expert` (`WINCC`, `MT5CC`, `WINDRES`).
- clang-format. Package: `clang`; Debian: `clang-format`. Needed by: `make mql5`, `make format`
  (`CLANG_FORMAT`).
- Node.js and npm. Package: `nodejs`, `npm`. Needed by: the stands `scripts/uishots.js`,
  `scripts/deskcheck.js`, `scripts/uiaudit.js`.
- Playwright and its Chromium. Package: npm `playwright`, then `npx playwright install chromium`.
  Needed by: `make shots`, `make deskcheck`.
- xdotool (X11). Package: `xdotool`. Needed by: the stands `scripts/dragcheck.js`,
  `scripts/windowcheck.js`.
- golangci-lint. Package:
  `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`. Needed by:
  `make lint`.
- UPX. Package: `upx`; Debian: `upx-ucl`. Needed by: `make dist` (`UPX`).
- git-credential-libsecret. Package: `libsecret` (the helper comes with `git`); Debian: `make push`
  builds it into `~/.local/bin`. Needed by: `make push` when git asks for a password.
- Wine and MetaEditor. Package: `wine`, MetaTrader 5. Needed by: `make ex5` (skipped when missing,
  `METAEDITOR`), `make mt5` (`cmd/mt5run`, which finds the terminal itself).
- Electron. Package: `electron` or `electron<N>`; Debian: npm `electron`. Needed by: the desktop
  window (`--engine electron`, the default on Linux).
- WebKitGTK. Package: `webkit2gtk-4.1`; Debian: `libwebkit2gtk-4.1-0`. Needed by:
  `--engine native` and the fallback window.

## Installed on the build machine

- 2026-12-03: `clang` 23.1.5-1 (with `clang-libs`, `llvm`, `llvm-lit`, `compiler-rt`), for
  `clang-format` of `make mql5`.
- 2026-12-03: `mingw-w64-gcc` 16.2.0-2 (with `mingw-w64-binutils` 2.47-1, `mingw-w64-crt`,
  `mingw-w64-headers`, `mingw-w64-winpthreads` 14.0.0-1), for `windres` and `gcc` of
  `metabox.exe`.
- 2026-12-03: npm `playwright` (global) and its Chromium (`npx playwright install chromium`), for
  `node scripts/uishots.js` (the scenes of the restored price over the prices and of the mark
  of History).
- 2026-12-05: `go` 1.27.4, for everything; `clang` 23.1.5 and `mingw-w64-gcc` 16.2.0 with the
  packages named above were missing too and were installed again.
