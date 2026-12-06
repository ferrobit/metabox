# Prerequisites

What the build and the stands need on Manjaro or Arch (`make`, `scripts/makefile.mk`). Every
package, with its group and what needs it, is in [prerequisites.txt](prerequisites.txt).
`make prerequisites` ([scripts/prerequisites.sh](../scripts/prerequisites.sh)) installs the missing
packages of the group `base` and of the groups of `PREREQUISITES` (every group by default,
`PREREQUISITES="build lint"` only some) and updates the others, never installs one again. The
packages come with a system upgrade (`pacman -Syu`): Arch has no partial upgrades.
`make sysconfig` turns on 8 parallel downloads and colors of pacman and picks the 5 fastest mirrors.

- base: the tools that the scripts call (most come with Arch) and `sudo`.
- build, plain `make`:
  - Go, not older than `go.mod` (an older one downloads that version itself): `go`.
  - C compiler for cgo, `pkg/gui`: `gcc`; libarchive for cgo, `pkg/market/import/walker`.
  - MinGW-w64 for `metabox.exe`, `metabox.dll`, `mt5expert`, `metabox_udp.dll` (`WINCC`,
    `MT5CC`, `WINDRES`): `mingw-w64-gcc`.
  - clang-format for `make mql5`, `make format` (`CLANG_FORMAT`): `clang`.
  - Node.js for `make samples`: `nodejs`.
- push, `make push` when git asks for a password: `libsecret` (the helper comes with `git`).
- lint, `make lint`: golangci-lint built by `go install` with the Go of `go.mod` into
  `$(go env GOPATH)/bin`, which must be on `PATH`.
- dist, `make dist`: `upx`.
- stands: npm `playwright` and its Chromium (the libraries it loads are packages of the group) for
  `make shots`, `make deskcheck`; Electron and `xdotool` for `scripts/stands/dragcheck.js`,
  `scripts/stands/windowcheck.js`, which need X11 (without a screen: Xvfb and `openbox`);
  ImageMagick for the screenshots of `windowcheck.js --shots`.
- desktop, `make run`: `electron` (`--engine electron`, the default), `webkit2gtk-4.1`
  (`--engine native` and the fallback window).
- mt5, `make ex5`, `make mt5`, `make udpcheck`: `wine`, `wine-mono`, `wine-gecko` (the repository
  `[extra]`), `gnutls` for HTTPS in Wine, MetaTrader 5 with MetaEditor installed by
  `mt5setup.exe /auto` into the Wine prefix `~/.wine` (`WINEPREFIX`, `METAEDITOR`), the proxy of
  the environment (`https_proxy`) in the prefix; `xorg-server-xvfb`: without a screen the install
  and MetaEditor run in the background on its virtual screen (`XVFB`); `xorg-xwd` and ImageMagick
  save that screen to `/tmp/mt5-screen-*.png` when a step fails or hangs (timeouts of 5 to 30
  minutes). The terminal that the installer starts is stopped. MetaTrader 5 updates itself at
  start. `mt5setup.exe` and the files it downloads (`WebInstall`, about 120 MB) stay in the cache
  `~/.cache/metabox/downloads` and are not downloaded again.
