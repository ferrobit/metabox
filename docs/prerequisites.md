# Prerequisites

What the build and the stands need on a Linux machine (`make`, `scripts/makefile.mk`). The names
are the packages of Arch and Manjaro (pacman); npm packages are global.

- Go (not older than `go.mod`). Package: `go`. Needed by: everything.
- C compiler for cgo. Package: `gcc` or `clang`. Needed by: `metabox` (the window, `pkg/gui`).
- MinGW-w64. Package: `mingw-w64-gcc`. Needed by: `metabox.exe`, `metabox.dll`, `mt5expert`
  (`WINCC`, `MT5CC`, `WINDRES`).
- clang-format. Package: `clang`. Needed by: `make mql5`, `make format` (`CLANG_FORMAT`).
- Node.js and npm. Package: `nodejs`, `npm`. Needed by: the stands `scripts/uishots.js`,
  `scripts/deskcheck.js`, `scripts/uiaudit.js`.
- Playwright and its Chromium. Package: npm `playwright`, then `npx playwright install chromium`.
  Needed by: `make shots`, `make deskcheck`.
- golangci-lint. Package:
  `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`. Needed by:
  `make lint`.
- UPX. Package: `upx`. Needed by: `make dist` (`UPX`).
- Wine and MetaEditor. Package: `wine`, MetaTrader 5. Needed by: `make ex5` (skipped when missing,
  `METAEDITOR`), `make mt5` (`cmd/mt5run`, which finds the terminal itself).
- Electron. Package: `electron` or `electron<N>`. Needed by: the desktop window
  (`--engine electron`, else WebKitGTK).

## Installed on the build machine

- 2026-12-03: npm `playwright` (global) and its Chromium (`npx playwright install chromium`), for
  `node scripts/uishots.js` (the scenes of the restored price over the prices and of the mark
  of History).
