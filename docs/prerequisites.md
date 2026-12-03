# Prerequisites

What the build and the stands need on a Linux machine (`make`, `scripts/makefile.mk`). The names
are the packages of Arch and Manjaro (pacman); npm packages are global.

| Program | Package | Needed by |
|---|---|---|
| Go (not older than `go.mod`) | `go` | everything |
| C compiler for cgo | `gcc` or `clang` | `metabox` (the window, `pkg/gui`) |
| MinGW-w64 | `mingw-w64-gcc` | `metabox.exe`, `metabox.dll`, `mt5expert` (`WINCC`, `MT5CC`, `WINDRES`) |
| clang-format | `clang` | `make mql5`, `make format` (`CLANG_FORMAT`) |
| Node.js and npm | `nodejs`, `npm` | the stands `scripts/uishots.js`, `scripts/deskcheck.js`, `scripts/uiaudit.js` |
| Playwright and its Chromium | npm `playwright`, then `npx playwright install chromium` | `make shots`, `make deskcheck` |
| golangci-lint | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest` | `make lint` |
| UPX | `upx` | `make dist` (`UPX`) |
| Wine and MetaEditor | `wine`, MetaTrader 5 | `make ex5` (skipped when missing, `METAEDITOR`) |
| Electron | `electron` or `electron<N>` | the desktop window (`--engine electron`, else WebKitGTK) |

## Installed on the build machine

- 2026-12-03: npm `playwright` (global) and its Chromium (`npx playwright install chromium`), for
  `node scripts/uishots.js` (the scenes of the restored price over the prices and of the mark
  of History).
