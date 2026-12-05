#!/usr/bin/env bash
# Installs the programs that the build and the stands of metabox need (docs/prerequisites.md) on
# Manjaro or Arch. A missing program is installed, one that is there is updated to the newest
# version of its source; nothing is installed again. `make prerequisites` runs it.
#
#   scripts/prerequisites.sh              every group
#   scripts/prerequisites.sh build lint   only the named groups
#
# Groups: build (plain make), push (git-credential-libsecret of make push), lint (make lint),
# dist (make dist), stands (make shots, make deskcheck, dragcheck.js, windowcheck.js), desktop
# (make run: Electron, WebKitGTK), mt5 (make ex5, make mt5: Wine, MetaTrader 5 and MetaEditor in
# the Wine prefix ~/.wine or WINEPREFIX).
# NOTE: Manjaro and Arch support no partial upgrades, so the packages come with a system upgrade
# (pacman -Syu).

set -u

GROUPS_ALL=(build push lint dist stands desktop mt5)
GOLANGCI_LINT_MODULE=github.com/golangci/golangci-lint/v2
MT5_SETUP=https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe
WEBVIEW_SETUP='https://go.microsoft.com/fwlink/p/?LinkId=2124703'
PACMAN_LOCK=/var/lib/pacman/db.lck

export npm_config_update_notifier=false

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
if [ -t 1 ] && [ "${TERM:-}" != dumb ] && [ -z "${NO_COLOR:-}" ]; then
	MAKE_COLOR=1 MAKE_LIVE=1
fi
source "$root/scripts/makefile.sh"

# asroot <command...>: runs the command as root, through sudo when needed.
asroot() {
	if [ "$(id -u)" = 0 ]; then
		"$@"
	else
		sudo "$@"
	fi
}

# headless <package>: prints the package when there is no screen (no DISPLAY, no WAYLAND_DISPLAY).
headless() {
	if [ -z "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; then
		echo "$1"
	fi
}

# packages <group>: prints the packages of the group, one a line.
packages() {
	case $1 in
	build) echo go make git bash gcc clang mingw-w64-gcc libarchive pkgconf nodejs npm ;;
	push) echo git libsecret ;;
	lint) echo go ;;
	dist) echo upx ;;
	stands) echo nodejs npm xdotool ;;
	desktop) echo electron webkit2gtk-4.1 ;;
	mt5) echo wine wine-mono wine-gecko curl "$(headless xorg-server-xvfb)" ;;
	esac | tr ' ' '\n' | grep -v '^$'
}

# system <group...>: installs the missing packages of the groups and updates the others.
system() {
	local list
	mapfile -t list < <(for group in "$@"; do packages "$group"; done | sort -u)
	if [ "${#list[@]}" = 0 ]; then
		return 0
	fi
	if [ -e "$PACMAN_LOCK" ]; then
		if pgrep -a 'pacman|pamac' > /dev/null; then
			fail "The pacman database is locked by a running program; wait until it ends:"
			pgrep -a 'pacman|pamac' | while IFS= read -r line; do info "$line"; done
		else
			fail "The pacman database is locked, but no pacman or pamac runs: an interrupted run" \
				"left the lock; remove it with: sudo rm $PACMAN_LOCK"
		fi
		return 1
	fi
	if printf '%s\n' "${list[@]}" | grep -qx wine && ! pacman -Si wine > /dev/null 2>&1; then
		fail "No package wine: enable the repository [multilib] in /etc/pacman.conf"
		return 1
	fi
	# NOTE: pacman draws its download progress only on a terminal; script gives it one, so the
	# progress shows also when the output goes to a pipe (make prerequisites | tee log).
	stream "Install and update ${#list[@]} packages (pacman -Syu)" asroot script -qefc \
		"$(printf '%q ' pacman -Syu --needed --noconfirm "${list[@]}")" /dev/null
}

# gotoolchain: prints the Go toolchain to build with: the local one, or the version of go.mod when
# the local one is older (Go downloads it itself).
gotoolchain() {
	local need have
	need=go$(awk '$1 == "go" { print $2 }' "$root/go.mod")
	have=$(cd / && GOTOOLCHAIN=local go env GOVERSION)
	if [ "$need" != "$have" ] &&
		[ "$(printf '%s\n' "$need" "$have" | sort -V | head -1)" = "$have" ]; then
		echo "$need"
	else
		echo local
	fi
}

checkgo() {
	local version
	if ! version=$(cd / && GOTOOLCHAIN=local go env GOVERSION 2> /dev/null); then
		fail "No go after the packages"
		return 1
	fi
	skip "Go" "$version, builds go.mod with $(gotoolchain)"
}

# gobin: prints the folder where go install puts programs.
gobin() {
	local folder
	folder=$(go env GOBIN)
	echo "${folder:-$(go env GOPATH)/bin}"
}

onpath() {
	case ":$PATH:" in
	*":$1:"*) return 0 ;;
	*) return 1 ;;
	esac
}

lint() {
	local latest current="" toolchain bin
	toolchain=$(gotoolchain)
	if ! latest=$(cd / && GOTOOLCHAIN=$toolchain go list -m -f '{{.Version}}' \
		"$GOLANGCI_LINT_MODULE@latest" 2>&1); then
		fail "Cannot find the newest golangci-lint: $latest"
		return 1
	fi
	bin=$(gobin)
	if [ -x "$bin/golangci-lint" ]; then
		current=v$("$bin/golangci-lint" version --short 2> /dev/null)
	fi
	if [ "$current" = "$latest" ]; then
		skip "golangci-lint" "$latest, the newest"
	else
		(cd / && run "Install golangci-lint $latest${current:+ over $current} into $bin" \
			env GOTOOLCHAIN="$toolchain" go install "$GOLANGCI_LINT_MODULE/cmd/golangci-lint@$latest") ||
			return 1
	fi
	if ! onpath "$bin"; then
		info "Add $bin to PATH: make lint looks for golangci-lint there"
	fi
}

# npmglobal <package>: installs a global npm package or updates it.
npmglobal() {
	local package=$1 prefix
	local -a as=()
	prefix=$(npm prefix -g)
	if [ ! -w "$prefix/lib/node_modules" ]; then
		as=(asroot)
	fi
	if npm ls -g --depth=0 "$package" > /dev/null 2>&1; then
		run "Update npm $package" "${as[@]}" npm update -g "$package"
	else
		run "Install npm $package" "${as[@]}" npm install -g "$package"
	fi
}

stands() {
	npmglobal playwright || return 1
	run "Install Chromium of Playwright (skipped when it is there)" \
		"$(npm prefix -g)/bin/playwright" install chromium
}

# mt5wine <command...>: Wine in the prefix of MetaTrader 5, under a virtual screen without one.
mt5wine() {
	local -a screen=()
	if [ -n "$(headless x)" ]; then
		screen=(xvfb-run -a)
	fi
	"${screen[@]}" env WINEPREFIX="$prefix" WINEDEBUG=-all wine "$@"
}

mt5() {
	local prefix=${WINEPREFIX:-$HOME/.wine} folder webview temp status=0
	folder="$prefix/drive_c/Program Files/MetaTrader 5"
	webview="$prefix/drive_c/Program Files (x86)/Microsoft/EdgeWebView"
	if [ -f "$folder/MetaEditor64.exe" ]; then
		skip "MetaTrader 5" "$folder, it updates itself at start"
		return 0
	fi
	if ! command -v wine > /dev/null; then
		fail "No wine: the packages of the group mt5 are not installed"
		return 1
	fi
	temp=$(mktemp -d)
	if [ ! -f "$prefix/system.reg" ]; then
		WINEDLLOVERRIDES="mscoree,mshtml=" run "Create the Wine prefix $prefix" \
			mt5wine wineboot --init || status=1
	fi
	if [ "$status" = 0 ]; then
		run "Set Windows 10 in the Wine prefix" mt5wine winecfg -v=win10 || status=1
	fi
	if [ "$status" = 0 ] && [ ! -d "$webview" ]; then
		run "Download WebView2" curl -fsSL -o "$temp/webview2.exe" "$WEBVIEW_SETUP" &&
			run "Install WebView2 into the Wine prefix" mt5wine "$temp/webview2.exe" /silent /install ||
			status=1
	fi
	if [ "$status" = 0 ]; then
		run "Download the installer of MetaTrader 5" curl -fsSL -o "$temp/mt5setup.exe" \
			"$MT5_SETUP" &&
			run "Install MetaTrader 5 into $folder" mt5wine "$temp/mt5setup.exe" /auto || status=1
	fi
	rm -rf "$temp"
	if [ "$status" = 0 ] && [ ! -f "$folder/MetaEditor64.exe" ]; then
		fail "The installer ended, but there is no $folder/MetaEditor64.exe"
		status=1
	fi
	return $status
}

main() {
	local group start=$SECONDS
	local -a groups=("$@") failed=()
	if [ "${#groups[@]}" = 0 ]; then
		groups=("${GROUPS_ALL[@]}")
	fi
	for group in "${groups[@]}"; do
		if ! printf '%s\n' "${GROUPS_ALL[@]}" | grep -qx "$group"; then
			fail "Unknown group $group; the groups: ${GROUPS_ALL[*]}"
			return 2
		fi
	done
	if ! command -v pacman > /dev/null; then
		fail "No pacman: this script is for Manjaro and Arch, see docs/prerequisites.md"
		return 1
	fi
	if [ "$(id -u)" != 0 ]; then
		sudo -v || return 1
	fi
	system "${groups[@]}" || failed+=(packages)
	hash -r
	for group in "${groups[@]}"; do
		case $group in
		build) checkgo || failed+=(build) ;;
		lint) lint || failed+=(lint) ;;
		stands) stands || failed+=(stands) ;;
		mt5) mt5 || failed+=(mt5) ;;
		esac
	done
	if [ "${#failed[@]}" != 0 ]; then
		fail "Not done: ${failed[*]} · $((SECONDS - start))s"
		return 1
	fi
	ok "Everything of ${groups[*]} is installed and up to date · $((SECONDS - start))s"
}

main "$@"
