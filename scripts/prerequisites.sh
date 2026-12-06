#!/usr/bin/env bash
# Installs the programs that the build and the stands of metabox need (docs/prerequisites.md) on
# Manjaro or Arch; the packages of every group are listed in docs/prerequisites.txt. A missing
# program is installed, one that is there is updated to the newest version of its source; nothing
# is installed again. `make prerequisites` runs it.
#
#   scripts/prerequisites.sh              every group
#   scripts/prerequisites.sh build lint   only the named groups
#
# Groups: base (tools of the scripts, always installed), build (plain make), push
# (git-credential-libsecret of make push), lint (make lint), dist (make dist), stands (make shots,
# make deskcheck, dragcheck.js, windowcheck.js), desktop (make run: Electron, WebKitGTK), mt5
# (make ex5, make mt5: Wine, MetaTrader 5 and MetaEditor in the Wine prefix ~/.wine or
# WINEPREFIX). Without a screen the install runs in the background on the virtual screen of Xvfb
# (XVFB=auto; yes always, no never).
# NOTE: Manjaro and Arch support no partial upgrades, so the packages come with a system upgrade
# (pacman -Syu).

set -u

GROUPS_ALL=(base build push lint dist stands desktop mt5)
GOLANGCI_LINT_MODULE=github.com/golangci/golangci-lint/v2
MT5_SETUP=https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe
PACMAN_LOCK=/var/lib/pacman/db.lck
PACKAGES=docs/prerequisites.txt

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

# packages <group>: prints the packages of the group in $PACKAGES, one a line.
packages() {
	awk -v group="$1" '$1 == group { print $2 }' "$root/$PACKAGES"
}

# system <group...>: installs the missing packages of the group base and of the groups and
# updates the others.
system() {
	local list
	mapfile -t list < <(for group in base "$@"; do packages "$group"; done | sort -u)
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
		fail "No package wine in the databases of pacman (repository [extra]): update them" \
			"(make sysconfig)"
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
# NOTE: npm 12 blocks the install scripts of the other global packages and warns about them on
# every update; --ignore-scripts runs none, and playwright needs none (its Chromium comes later).
npmglobal() {
	local package=$1 prefix
	local -a as=()
	prefix=$(npm prefix -g)
	if [ ! -w "$prefix/lib/node_modules" ]; then
		as=(asroot)
	fi
	if npm ls -g --depth=0 "$package" > /dev/null 2>&1; then
		run "Update npm $package" "${as[@]}" npm update -g --ignore-scripts "$package"
	else
		run "Install npm $package" "${as[@]}" npm install -g --ignore-scripts "$package"
	fi
}

stands() {
	npmglobal playwright || return 1
	run "Install Chromium of Playwright (skipped when it is there)" \
		"$(npm prefix -g)/bin/playwright" install chromium
}

# mt5wine <seconds> <command...>: Wine in the prefix of MetaTrader 5, stopped after <seconds>; its
# standard error shows only on a failure.
# NOTE: A program that waits for an answer in a window nobody sees on Xvfb (a proxy dialog of the
# installer) would wait forever; on a failure the screen goes to a picture and every program of
# the prefix is stopped.
mt5wine() {
	local seconds=$1 status remarks
	shift
	remarks=$(mktemp)
	timeout "$seconds" env WINEPREFIX="$prefix" WINEDEBUG=-all wine "$@" 2> "$remarks"
	status=$?
	# NOTE: Wine and Mesa warn on every start; their remarks show only when the step fails.
	[ "$status" != 0 ] && cat "$remarks" >&2
	rm -f "$remarks"
	if [ "$status" != 0 ]; then
		[ "$status" = 124 ] && echo "No end in $seconds seconds"
		xvfbshot "${TMPDIR:-/tmp}/mt5-screen-$(basename "$1" .exe).png"
		WINEPREFIX="$prefix" wineserver -k 2> /dev/null
	fi
	return $status
}

# mt5proxy: gives the proxy of the environment (https_proxy, http_proxy, all_proxy) to the Windows
# programs of the prefix (Internet Settings); without it the installer asks for one in a window.
mt5proxy() {
	local proxy=${https_proxy:-${HTTPS_PROXY:-${http_proxy:-${HTTP_PROXY:-${all_proxy:-}}}}}
	local key='HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings' server
	proxy=${proxy:-${ALL_PROXY:-}}
	if [ -z "$proxy" ]; then
		echo "no proxy in the environment"
		return 0
	fi
	server=${proxy#*://}
	server=${server%%/*}
	server=${server##*@}
	case $proxy in
	socks*) server="socks=$server" ;;
	esac
	mt5wine 120 reg add "$key" /v ProxyServer /t REG_SZ /d "$server" /f > /dev/null &&
		mt5wine 120 reg add "$key" /v ProxyEnable /t REG_DWORD /d 1 /f > /dev/null &&
		echo "$server"
}

# mt5install <setup>: installs MetaTrader 5 by its key /auto.
# NOTE: mt5setup.exe may end with 1 after a full install, so MetaEditor64.exe tells the result.
mt5install() {
	local status output
	output=$(mt5wine 1800 "$1" /auto 2>&1)
	status=$?
	if [ -f "$folder/MetaEditor64.exe" ]; then
		[ "$status" = 0 ] || echo "mt5setup.exe ended with $status, MetaEditor64.exe is there"
		return 0
	fi
	[ -n "$output" ] && echo "$output" >&2
	return $status
}

# mt5stop: stops every program of the prefix, as the terminal that mt5setup.exe starts after the
# install: only MetaEditor is needed, and the terminal is not run without a screen.
mt5stop() {
	WINEPREFIX="$prefix" wineserver -k 2> /dev/null
	return 0
}

# download <url> <file>: downloads the file once: a file that is there is kept, an interrupted
# download goes on from where it stopped (<file>.part) when the server can.
download() {
	local url=$1 file=$2 status
	if [ -s "$file" ]; then
		echo "$file, downloaded before"
		return 0
	fi
	mkdir -p "$(dirname "$file")" || return 1
	curl -fsSL --retry 5 --retry-all-errors -C - -o "$file.part" "$url"
	status=$?
	if [ "$status" = 33 ]; then
		rm -f "$file.part"
		curl -fsSL --retry 5 --retry-all-errors -o "$file.part" "$url"
		status=$?
	fi
	[ "$status" = 0 ] && mv "$file.part" "$file" && echo "$file, $(du -h "$file" | cut -f1)"
}

# mt5cache <from> <to>: copies the files that mt5setup.exe downloads (WebInstall) between the
# prefix and the cache, only the missing ones.
mt5cache() {
	if [ -d "$1" ]; then
		mkdir -p "$2" && cp -r --update=none "$1/." "$2" && echo "$(du -sh "$2" | cut -f1) in $2"
	else
		echo "nothing in $1"
	fi
}

# NOTE: The downloads wait in the cache ~/.cache/metabox/downloads (XDG_CACHE_HOME) for the next
# install: mt5setup.exe and the files that it downloads itself (WebInstall, about 120 MB).
mt5() {
	local prefix=${WINEPREFIX:-$HOME/.wine} folder cache web status=0
	folder="$prefix/drive_c/Program Files/MetaTrader 5"
	cache=${XDG_CACHE_HOME:-$HOME/.cache}/metabox/downloads
	web="$prefix/drive_c/users/$(id -un)/AppData/Roaming/MetaQuotes/WebInstall"
	if [ -f "$folder/MetaEditor64.exe" ]; then
		skip "MetaTrader 5" "$folder, it updates itself at start"
		run "Keep the downloads of the installer in the cache" \
			mt5cache "$web" "$cache/mt5-webinstall"
		return 0
	fi
	if ! command -v wine > /dev/null; then
		fail "No wine: the packages of the group mt5 are not installed"
		return 1
	fi
	if ! run "Start the virtual screen (Xvfb)" xvfbstart; then
		return 1
	fi
	# NOTE: A prefix that Wine could not finish has no kernel32.dll, but its .update-timestamp
	# tells Wine that it is up to date; without the file wineboot makes the prefix again.
	if [ ! -f "$prefix/drive_c/windows/system32/kernel32.dll" ]; then
		rm -f "$prefix/.update-timestamp"
		WINEDLLOVERRIDES="mscoree,mshtml=" run "Create the Wine prefix $prefix" \
			mt5wine 600 wineboot --init || status=1
	fi
	if [ "$status" = 0 ]; then
		run "Set Windows 10 in the Wine prefix" mt5wine 300 winecfg -v=win10 || status=1
	fi
	if [ "$status" = 0 ]; then
		run "Give the proxy of the environment to Wine" mt5proxy || status=1
	fi
	if [ "$status" = 0 ]; then
		run "Download the installer of MetaTrader 5" download "$MT5_SETUP" "$cache/mt5setup.exe" &&
			run "Take the downloads of the installer from the cache" \
				mt5cache "$cache/mt5-webinstall" "$web" || status=1
	fi
	if [ "$status" = 0 ]; then
		run "Install MetaTrader 5 into $folder" mt5install "$cache/mt5setup.exe"
		run "Stop the terminal that the installer started" mt5stop
		run "Keep the downloads of the installer in the cache" \
			mt5cache "$web" "$cache/mt5-webinstall"
	fi
	xvfbstop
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
	if [ ! -f "$root/$PACKAGES" ]; then
		fail "No $PACKAGES, the list of the packages"
		return 1
	fi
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
