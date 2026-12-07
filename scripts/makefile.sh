# Shell functions of scripts/makefile.mk. Every recipe line sources this file first.
#
# On a terminal a step is one line: `begin` writes `▶ <label> …` in blue and `finish` puts
# `✔ <label> · <time>` in its place, the label white, the time blue, the rest gray: `⚠` and the
# label in yellow when the command wrote remarks to its standard error, `✘` in red when it failed.
# Elsewhere, and with `make V=1`, they are two lines.
# `run [--file <path>] <label> <command...>` keeps the output of the command: one or two lines of
# the standard output (or the built file) go gray after the time, `✔ <label> · <time> · <result>`;
# longer output goes gray under the step, the remarks yellow, everything red after a failure.
# `stream` lets the output of a long command through at once.
#
# The makefile passes: MAKE_VERBOSE (1 prints the commands), MAKE_COLOR (1 for colors),
# MAKE_LIVE (1 to rewrite the step line), MAKE_BUILD_NAME (the build folder as shown).

if [ "${MAKE_COLOR:-}" = 1 ]; then
	color_step=$'\033[34m'
	color_ok=$'\033[97m'
	color_time=$'\033[34m'
	color_error=$'\033[1;31m'
	color_warning=$'\033[33m'
	color_info=$'\033[0m'
	color_dim=$'\033[90m'
	color_off=$'\033[0m'
else
	color_step="" color_ok="" color_time="" color_error="" color_warning="" color_info=""
	color_dim="" color_off=""
fi

begin() {
	if [ "${MAKE_LIVE:-}" = 1 ]; then
		printf '%s▶ %s …%s' "$color_step" "$*" "$color_off"
	else
		printf '%s▶ %s …%s\n' "$color_step" "$*" "$color_off"
	fi
}

# finish <color> <mark> <text> [<seconds> [<result>]]
finish() {
	if [ "${MAKE_LIVE:-}" = 1 ]; then
		printf '\r\033[K'
	fi
	printf '%s%s %s' "$1" "$2" "$3"
	if [ -n "${4:-}" ]; then
		printf '%s · %s%ss' "$color_dim" "$color_time" "$4"
	fi
	if [ -n "${5:-}" ]; then
		printf '%s · %s' "$color_dim" "$5"
	fi
	printf '%s\n' "$color_off"
}

ok() {
	printf '%s✔ %s%s\n' "$color_ok" "$*" "$color_off"
}

# skip <label> <result> [<seconds>]: a step that has nothing to do, `✔ <label> · <result>`, or
# `✔ <label> · <seconds>s · <result>` with the time.
skip() {
	finish "$color_ok" ✔ "$1" "${3:-}" "$2"
}

info() {
	printf '%s  %s%s\n' "$color_info" "$*" "$color_off"
}

fail() {
	printf '%s✘ %s%s\n' "$color_error" "$*" "$color_off" >&2
}

size() {
	du -h "$1" | cut -f1 | sed 's/[KMG]$/ &B/'
}

# show <color> <file>: the lines of the file, indented.
show() {
	if [ -s "$2" ]; then
		printf '%s' "$1"
		sed 's/^/  /' "$2"
		printf '%s' "$color_off"
	fi
}

verbose() {
	if [ "${MAKE_VERBOSE:-}" = 1 ]; then
		printf '%s  %s%s\n' "$color_dim" "$*" "$color_off"
	fi
}

run() {
	local file="" label output remarks status start=$SECONDS note="" lines line
	if [ "$1" = --file ]; then
		file=$2
		shift 2
	fi
	label=$1
	shift
	begin "$label"
	verbose "$@"
	output=$(mktemp)
	remarks=$(mktemp)
	if "$@" > "$output" 2> "$remarks"; then
		if [ -n "$file" ]; then
			note="${MAKE_BUILD_NAME:-.}/$(basename "$file"), $(size "$file")"
		fi
		mapfile -t lines < <(grep -v '^[[:space:]]*$' "$output")
		if [ "${#lines[@]}" -le 2 ]; then
			for line in "${lines[@]}"; do
				note=${note:+$note; }$line
			done
			: > "$output"
		fi
		if [ -s "$remarks" ]; then
			finish "$color_warning" ⚠ "$label" "$((SECONDS - start))" "$note"
		else
			finish "$color_ok" ✔ "$label" "$((SECONDS - start))" "$note"
		fi
		show "$color_dim" "$output"
		show "$color_warning" "$remarks"
		rm -f "$output" "$remarks"
	else
		status=$?
		finish "$color_error" ✘ "$label failed (exit $status)" "$((SECONDS - start))" >&2
		show "$color_error" "$output" >&2
		show "$color_error" "$remarks" >&2
		rm -f "$output" "$remarks"
		return $status
	fi
}

# NOTE: The standard error goes through at once in yellow and is also kept to tell remarks.
stream() {
	local label=$1 remarks status start=$SECONDS line
	shift
	printf '%s▶ %s …%s\n' "$color_step" "$label" "$color_off"
	verbose "$@"
	remarks=$(mktemp)
	{ "$@" 2>&1 1>&3 3>&- | tee "$remarks" | while IFS= read -r line; do
		printf '%s%s%s\n' "$color_warning" "$line" "$color_off"
	done >&2; } 3>&1
	status=${PIPESTATUS[0]}
	if [ "$status" -ne 0 ]; then
		finish "$color_error" ✘ "$label failed (exit $status)" "$((SECONDS - start))" >&2
	elif [ -s "$remarks" ]; then
		finish "$color_warning" ⚠ "$label" "$((SECONDS - start))"
	else
		finish "$color_ok" ✔ "$label" "$((SECONDS - start))"
	fi
	rm -f "$remarks"
	return $status
}

# start <label> <url> <log> <command...>: starts a server in the background and waits until it
# answers with the metabox page.
start() {
	local label=$1 url=$2 log=$3 attempt start=$SECONDS
	shift 3
	begin "$label"
	verbose "$@"
	nohup "$@" > "$log" 2>&1 &
	for attempt in $(seq 50); do
		sleep 0.1
		pgrep -x metabox > /dev/null || break
		if curl -s "$url" | grep -qi '<title>metabox</title>'; then
			finish "$color_ok" ✔ "$label at $url" "$((SECONDS - start))"
			return 0
		fi
	done
	finish "$color_error" ✘ "$label failed, see ${MAKE_BUILD_NAME:-.}/$(basename "$log"):" \
		"$((SECONDS - start))" >&2
	show "$color_error" "$log" >&2
	return 1
}

stop() {
	local attempt
	if pgrep -x metabox > /dev/null; then
		begin "Stop the running metabox"
		pkill -x metabox || true
		for attempt in $(seq 50); do
			pgrep -x metabox > /dev/null || break
			sleep 0.1
		done
		finish "$color_ok" ✔ "Stop the running metabox"
	fi
}

# push <folder>: pushes the current branch of the git repository in <folder> to origin first,
# then to every other remote, to each push URL that `repomarker` does not disable; a failed push
# to an optional URL is only a warning. A remote whose branch already has the HEAD is skipped;
# when all are, one line says `✔ Push <branch> · nothing new`.
# Git does not ask for a password on the first try; when it needs one and make runs on a terminal,
# `signin` sets up libsecret and the push is tried again with prompts.
# NOTE: The branch of a remote is the one git keeps locally (refs/remotes), so the check needs no
# network; a push by the remote name moves it, a push to a single URL does not.
push() {
	local folder=$1 branch remote remotes failed=0 name="" urls url targets target fresh=0 sent=0
	local marker markers optional index
	if [ "$folder" != . ]; then
		name="$folder "
	fi
	if ! branch=$(git -C "$folder" symbolic-ref -q --short HEAD); then
		info "Detached HEAD${name:+ in $folder}, nothing to push"
		return 0
	fi
	remotes=$(git -C "$folder" remote)
	for remote in $(grep -x origin <<< "$remotes"; grep -vx origin <<< "$remotes"); do
		mapfile -t urls < <(git -C "$folder" remote get-url --push --all "$remote")
		targets=() markers=() optional=optional
		for url in "${urls[@]}"; do
			if ! marker=$(repomarker "$url"); then
				failed=1
			elif [ "$marker" = disabled ]; then
				skip "Push $name$branch to $url" "disabled"
			else
				targets+=("$url")
				markers+=("$marker")
				if [ "$marker" != optional ]; then
					optional=""
				fi
			fi
		done
		if [ "${#targets[@]}" = 0 ]; then
			continue
		elif git -C "$folder" merge-base --is-ancestor HEAD "refs/remotes/$remote/$branch" \
			2> /dev/null; then
			fresh=1
		elif [ "${#targets[@]}" = "${#urls[@]}" ]; then
			sent=1
			target=$(printf '%s, ' "${urls[@]}")
			pushto "$folder" "Push $name$branch to ${target%, }" "$branch" "$remote" "${urls[0]}" \
				"$optional" || failed=1
		else
			sent=1
			for index in "${!targets[@]}"; do
				target=${targets[index]}
				pushto "$folder" "Push $name$branch to $target" "$branch" "$target" "$target" \
					"${markers[index]}" || failed=1
			done
		fi
	done
	if [ "$fresh" = 1 ] && [ "$sent" = 0 ]; then
		skip "Push $name$branch" "nothing new"
	fi
	return $failed
}

# repomarker <url>: prints the marker of <url> in the list MAKE_REPO_LIST, `<url> [<marker>]` a
# line: nothing, optional or disabled (`#<url>` too). A URL that is not there yet is added, and the
# list is sorted; an unknown marker fails.
repomarker() {
	local url=$1 list=${MAKE_REPO_LIST:-scripts/repo.list} line entry word rest
	if [ -f "$list" ]; then
		while IFS= read -r line || [ -n "$line" ]; do
			read -r entry word rest <<< "${line#\#}"
			if [ "$entry" != "$url" ]; then
				continue
			elif [ "${line:0:1}" = "#" ]; then
				echo disabled
				return 0
			fi
			case $word:$rest in
			: | optional: | disabled:)
				echo "$word"
				return 0
				;;
			*)
				fail "Unknown marker '$word${rest:+ $rest}' of $url in $(basename "$list")"
				return 1
				;;
			esac
		done < "$list"
	fi
	echo "$url" >> "$list"
	reposort "$list"
	info "Add $url to $(basename "$list")" >&2
}

# reposort <list>: sorts the lines of <list> that start with a URL (a word with `:` or `/`, after
# `#` too) by the URL; the other lines, the comments on top, stay above them in their order.
reposort() {
	local list=$1 sorted program
	program='{ key = $0; sub(/^#[[:space:]]*/, "", key); entry = key ~ /^[^[:space:]]*[:\/]/ }'
	sorted=$(mktemp)
	{
		awk "$program"' !entry' "$list"
		awk "$program"' entry { print key "\t" $0 }' "$list" | LC_ALL=C sort | cut -f 2-
	} > "$sorted"
	cat "$sorted" > "$list"
	rm -f "$sorted"
}

# pushto <folder> <label> <branch> <target> <url> [optional]: pushes <branch> to <target>, a
# remote or <url>; an optional push that fails is only a warning.
pushto() {
	local folder=$1 label=$2 branch=$3 target=$4 url=$5 optional=${6:-} log user status=0
	log=$(mktemp)
	user=$(githubuser "$url")
	if run "$label" pushonce "$folder" "$target" "$branch" "$log" "$optional"; then
		status=0
	elif grep -q 'terminal prompts disabled' "$log" && [ -t 0 ] && signin "$url" &&
		stream "$label after the sign-in" env GIT_TERMINAL_PROMPT=1 \
			git -C "$folder" ${user:+-c credential.username=$user} push -q "$target" "$branch"; then
		status=0
	elif [ -z "$optional" ]; then
		status=1
	fi
	rm -f "$log"
	return $status
}

# pushonce <folder> <target> <branch> <log> [optional]: one push without prompts; its errors also
# go to <log>. A failed optional push says so and succeeds, unless git asks for a password on a
# terminal: then `pushto` signs in.
pushonce() {
	local status
	env GIT_TERMINAL_PROMPT=0 git -C "$1" push -q "$2" "$3" 2> "$4"
	status=$?
	cat "$4" >&2
	if [ "$status" != 0 ] && [ -n "${5:-}" ] &&
		! { [ -t 0 ] && grep -q 'terminal prompts disabled' "$4"; }; then
		echo "not pushed, optional"
		return 0
	fi
	return $status
}

# signin <url>: makes git keep passwords in the keyring of the desktop (libsecret): installs the
# helper when it is missing, sets `credential.helper` when none is set, then tells what to type.
# NOTE: Arch and Manjaro ship the helper with git and need only the library; Fedora and openSUSE
# have the package git-credential-libsecret; Debian and Ubuntu ship only its source with git, so it
# is built into ~/.local/bin.
signin() {
	local url=$1 helper user token
	if ! helper=$(libsecrethelper); then
		run "Install libsecret for git" installlibsecret || return 1
		helper=$(libsecrethelper) || { fail "git-credential-libsecret does not work"; return 1; }
	fi
	if [ -z "$(git config --global --get-all credential.helper)" ]; then
		run "Set credential.helper to libsecret" git config --global credential.helper "$helper" ||
			return 1
	fi
	if user=$(githubuser "$url"); then
		info "Sign in to $url as $user with a token as the password; git keeps it in the keyring."
		token="https://github.com/settings/tokens/new?scopes=repo&description=$(basename "$url" .git)"
		info "Make the token (scope repo) at $token"
	else
		info "Sign in to $url; git keeps the password in the keyring"
	fi
}

# githubuser <url>: prints the owner of a GitHub repository, the account that pushes there.
githubuser() {
	local url=${1#*://}
	url=${url#*@}
	case $url in
	github.com/*/* | github.com:*/*)
		url=${url#github.com?}
		echo "${url%%/*}"
		;;
	*)
		return 1
		;;
	esac
}

# pacmanoption <name> [<value>]: sets an option of the section [options] of /etc/pacman.conf
# (PACMAN_CONF): uncomments or changes its line, or adds it under [options]; a flag like Color has
# no value. Prints what it did; a file that already has the line is not touched.
pacmanoption() {
	local name=$1 line=$1 file=${PACMAN_CONF:-/etc/pacman.conf} root=""
	if [ -n "${2:-}" ]; then
		line="$1 = $2"
	fi
	if grep -qx "$line" "$file"; then
		echo "already set"
		return 0
	fi
	if [ "$(id -u)" != 0 ] && [ ! -w "$file" ]; then
		root=sudo
	fi
	if grep -qE "^#?$name([[:space:]=]|$)" "$file"; then
		$root sed -i -E "s/^#?$name([[:space:]=].*)?$/$line/" "$file"
		echo "changed"
	else
		$root sed -i "/^\[options\]/a $line" "$file"
		echo "added under [options]"
	fi
	grep -qx "$line" "$file"
}

# fastmirrors <count>: on Manjaro keeps the <count> fastest mirrors with fresh databases
# (pacman-mirrors --fasttrack) and downloads the package databases from them anew (pacman -Syy).
fastmirrors() {
	local root=""
	if ! command -v pacman-mirrors > /dev/null; then
		skip "Pick the fastest mirrors" "no pacman-mirrors, not Manjaro"
		return 0
	fi
	if [ "$(id -u)" != 0 ]; then
		root=sudo
	fi
	stream "Pick the $1 fastest mirrors (pacman-mirrors --fasttrack $1)" \
		$root pacman-mirrors --fasttrack "$1" &&
		stream "Download the package databases from them (pacman -Syy)" $root pacman -Syy
}

# libsecrethelper: prints the path of a working git-credential-libsecret.
libsecrethelper() {
	local path name=git-credential-libsecret
	for path in "$(git --exec-path)/$name" "$HOME/.local/bin/$name"; do
		if [ -x "$path" ] && ! ldd "$path" 2> /dev/null | grep -q 'not found'; then
			echo "$path"
			return 0
		fi
	done
	return 1
}

installlibsecret() {
	local root="" source build status
	if [ "$(id -u)" != 0 ]; then
		if command -v sudo > /dev/null; then
			root=sudo
		elif command -v pkexec > /dev/null; then
			root=pkexec
		else
			echo "neither sudo nor pkexec to install packages"
			return 1
		fi
	fi
	if command -v pacman > /dev/null; then
		$root pacman -S --needed --noconfirm libsecret > /dev/null
	elif command -v dnf > /dev/null; then
		$root dnf install -y git-credential-libsecret > /dev/null
	elif command -v zypper > /dev/null; then
		$root zypper --non-interactive install git-credential-libsecret > /dev/null
	elif command -v apt-get > /dev/null; then
		source=/usr/share/doc/git/contrib/credential/libsecret
		$root apt-get install -y git libsecret-1-0 libsecret-1-dev libglib2.0-dev pkg-config gcc \
			make > /dev/null || return 1
		if [ ! -d "$source" ]; then
			echo "no $source, the git package has no contrib sources"
			return 1
		fi
		build=$(mktemp -d)
		cp -r "$source/." "$build" && gunzip -fq "$build"/*.gz 2> /dev/null
		make -C "$build" > /dev/null &&
			install -D -m 755 "$build/git-credential-libsecret" \
				"$HOME/.local/bin/git-credential-libsecret"
		status=$?
		rm -rf "$build"
		return $status
	else
		echo "no known package manager (pacman, dnf, zypper, apt-get)"
		return 1
	fi
}

# fingerprint <masks> [<file>...]: prints the MD5 of the names, sizes and modification times (as
# find prints them) of the files that the bash globs of <masks> find and of the other files.
# <masks> has one glob a line, relative to the project root or to `~/`; `**` goes into subfolders,
# a line that starts with `#` is a comment.
fingerprint() (
	local masks=$1 mask files=() IFS=$'\n'
	shift
	shopt -s globstar nullglob
	while read -r mask || [ -n "$mask" ]; do
		mask=${mask#"${mask%%[![:space:]]*}"}
		mask=${mask%"${mask##*[![:space:]]}"}
		case $mask in
		"" | "#"*)
			continue
			;;
		"~/"*)
			mask=$HOME/${mask:2}
			;;
		esac
		files+=($mask)
	done < "$masks"
	files+=("$@")
	if [ "${#files[@]}" != 0 ]; then
		find "${files[@]}" -maxdepth 0 -printf '%p %s %T@\n' 2> /dev/null
	fi | LC_ALL=C sort -u | md5sum | cut -d ' ' -f 1
)

# upxpack <upx> <flags> <binary> <folder>: packs <binary> into <folder> with UPX, tests the packed
# file and prints its path, its size and how much of the original it takes.
# NOTE: UPX takes its default options from the variable UPX, and make puts `make UPX=...` there.
upxpack() {
	local upx=$1 flags=$2 source=$3 folder=$4 target percent
	target=$folder/$(basename "$source")
	env -u UPX "$upx" -q $flags --no-progress -o "$target" "$source" > /dev/null || return 1
	if ! env -u UPX "$upx" -q -t "$target" > /dev/null; then
		echo "The packed file fails the test of $(env -u UPX "$upx" --version | head -n 1)." \
			"UPX 5.2.0 has a checksum bug with NRV on big Go binaries, 5.2.1 fixed it."
		return 1
	fi
	percent=$(($(stat -c %s "$target") * 100 / $(stat -c %s "$source")))
	echo "${MAKE_BUILD_NAME:-.}/$(basename "$folder")/$(basename "$target"), $(size "$target")," \
		"$percent% of $(size "$source")"
}

# upxparallel <jobs> <upx> <flags> <folder> <binary>...: packs every binary into <folder> with
# `upxpack`, at most <jobs> at a time; each one is a step. Steps that run together print two lines
# each, since they end in any order.
upxparallel() {
	local jobs=$1 upx=$2 flags=$3 folder=$4 binary status index=0 failed=0 live=${MAKE_LIVE:-}
	shift 4
	if [ "$jobs" -gt 1 ] && [ "$#" -gt 1 ]; then
		live=""
	fi
	status=$(mktemp -d)
	for binary in "$@"; do
		while [ "$(jobs -rp | wc -l)" -ge "$jobs" ]; do
			wait -n
		done
		{
			MAKE_LIVE=$live run "Pack $(basename "$binary") with UPX" \
				upxpack "$upx" "$flags" "$binary" "$folder"
			echo $? > "$status/$index"
		} &
		index=$((index + 1))
	done
	wait
	for index in $(seq 0 $(($# - 1))); do
		[ "$(cat "$status/$index" 2> /dev/null)" = 0 ] || failed=1
	done
	rm -f "$status"/*
	rmdir "$status"
	return $failed
}

# ex5copy <build> <folder>: copies the EX5 programs of <build> and the libraries (DLL) they import
# into <folder> with their subfolders and prints how many programs there are.
ex5copy() (
	local folder=$2
	cd "$1" || return 1
	mkdir -p "$folder" && find . -type f \( -name '*.ex5' -o -name '*.dll' \) \
		-exec cp --parents {} "$folder" \; &&
		echo "$(find "$folder" -type f -name '*.ex5' | wc -l) EX5 programs"
)

# mql5compiled <sources> <build>: tells whether every MQL5 program of <sources> has its EX5 in
# <build>.
mql5compiled() (
	local build=$2 source
	cd "$1" || return 1
	while IFS= read -r -d '' source; do
		[ -f "$build/${source%.*}.ex5" ] || return 1
	done < <(find . -type f -name '*.mq5' -print0)
)

# xvfbneeded: tells whether the programs of Wine need the virtual screen of Xvfb: XVFB=auto (the
# default) only without a screen (no DISPLAY, no WAYLAND_DISPLAY), as on a server or in a container
# without a graphics card; XVFB=yes always, XVFB=no never.
xvfbneeded() {
	case ${XVFB:-auto} in
	yes) return 0 ;;
	no) return 1 ;;
	*) [ -z "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] ;;
	esac
}

# xvfbstart: starts Xvfb, a virtual screen, on a free display and points DISPLAY at it, so that the
# programs of Wine run in the background (when xvfbneeded). XVFB_SCREEN is the size of the screen.
# xvfbstop stops it.
# NOTE: One screen serves every step: a program that a step leaves running, as the terminal that
# mt5setup.exe starts, does not lose its screen when the step ends.
xvfbstart() {
	local file number
	if ! xvfbneeded; then
		echo "not needed, the screen ${DISPLAY:-${WAYLAND_DISPLAY:-}} is there"
		return 0
	elif ! command -v Xvfb > /dev/null; then
		echo "No Xvfb and no screen: install xorg-server-xvfb (make prerequisites PREREQUISITES=mt5)"
		return 127
	fi
	file=$(mktemp)
	Xvfb -displayfd 3 -screen 0 "${XVFB_SCREEN:-1280x1024x24}" -nolisten tcp 3> "$file" \
		> /dev/null 2>&1 &
	XVFB_PID=$!
	for _ in $(seq 100); do
		number=$(cat "$file")
		[ -n "$number" ] || ! kill -0 "$XVFB_PID" 2> /dev/null && break
		sleep 0.1
	done
	rm -f "$file"
	if [ -z "$number" ]; then
		xvfbstop
		echo "Xvfb did not start"
		return 1
	fi
	XVFB_SESSION=${DISPLAY-none}
	export DISPLAY=:$number
	unset WAYLAND_DISPLAY
	# NOTE: Xvfb has no GPU: Mesa draws in software at once instead of trying the GPU and warning
	# about DRI2 and DRI3 on every start of a program.
	export LIBGL_ALWAYS_SOFTWARE=1 EGL_LOG_LEVEL=fatal
	echo "display :$number, ${XVFB_SCREEN:-1280x1024x24}"
}

# xvfbshot <file>: saves the virtual screen of xvfbstart as a picture (xwd; PNG by ImageMagick).
xvfbshot() {
	local file=$1
	if [ -z "${XVFB_PID:-}" ] || ! command -v xwd > /dev/null; then
		return 0
	elif command -v magick > /dev/null; then
		xwd -root -silent | magick xwd:- "$file"
	else
		file=${file%.*}.xwd
		xwd -root -silent > "$file"
	fi && echo "Picture of the virtual screen: $file"
}

xvfbstop() {
	if [ -n "${XVFB_PID:-}" ]; then
		kill "$XVFB_PID" 2> /dev/null
		wait "$XVFB_PID" 2> /dev/null
		if [ "${XVFB_SESSION:-none}" = none ]; then
			unset DISPLAY
		else
			export DISPLAY=$XVFB_SESSION
		fi
		unset XVFB_PID XVFB_SESSION LIBGL_ALWAYS_SOFTWARE EGL_LOG_LEVEL
	fi
	return 0
}

# mql5compile <wine> <metaeditor> <root> <source> <origin>: compiles one MQL5 program of the copy
# <root> with MetaEditor. The errors go to the standard output, the warnings to the standard error;
# paths of <root> are shown as <origin>.
# NOTE: MetaEditor writes its log in UTF-16 next to the source, its exit code is the number of
# compiled files, and it puts the EX5 next to the source only on success. /include replaces the
# standard MQL5 folder, so `#include <metabox/...>` is found in <root>/include.
mql5compile() {
	local wine=$1 metaeditor=$2 root=$3 source=$4 origin=$5 log ex5 output status winroot line
	local errors=0 result=""
	log=${source%.*}.log
	ex5=${source%.*}.ex5
	rm -f "$log" "$ex5"
	winroot=$(winepath -w "$root" 2> /dev/null)
	output=$(WINEDEBUG=-all timeout 300 "$wine" "$metaeditor" \
		/compile:"$(winepath -w "$source" 2> /dev/null)" /include:"$winroot" /log 2>&1)
	status=$?
	if [ "$status" = 124 ]; then
		echo "MetaEditor did not finish in 300 seconds"
		return 1
	elif [ ! -s "$log" ]; then
		echo "MetaEditor wrote no log (exit $status)"
		[ -n "$output" ] && echo "$output"
		return 1
	fi
	while IFS= read -r line; do
		line=${line//"$winroot\\"/"$origin/"}
		line=${line//\\//}
		case $line in
		*": error "*)
			errors=$((errors + 1))
			echo "$line"
			;;
		*": warning "*)
			echo "$line" >&2
			;;
		"Result: "*)
			result=$line
			;;
		esac
	done < <(iconv -f UTF-16 -t UTF-8 "$log" | tr -d '\r')
	if [ "$errors" = 0 ] && [ -f "$ex5" ]; then
		return 0
	fi
	echo "${result:-MetaEditor wrote no result}"
	return 1
}

# textwidth <limit> <folder>...: checks the Markdown files that git sees in the repository of each
# <folder> (tracked or new, not ignored). Prints `<file>:<line>: <length> characters` for every
# line longer than <limit> characters and fails then; prints the number of files otherwise.
# NOTE: The locale C.UTF-8 makes grep and ${#text} count characters, not bytes; a CR is not counted.
# NOTE: Fetches lzbench at a commit into a folder of the build and builds it there; a binary of
# that commit is kept. The make flags of metabox must not reach the make of lzbench.
buildlzbench() {
	local folder=$1 commit=$2
	shift 2
	if [ -x "$folder/lzbench" ] &&
		[ "$(git -C "$folder" rev-parse HEAD 2> /dev/null)" = "$commit" ]; then
		echo "lzbench $commit is built"
		return 0
	fi
	mkdir -p "$folder"
	if [ ! -d "$folder/.git" ]; then
		git -C "$folder" init -q
		git -C "$folder" remote add origin https://github.com/inikep/lzbench.git
	fi
	git -C "$folder" fetch -q --depth 1 origin "$commit"
	git -C "$folder" checkout -q --force FETCH_HEAD
	env -u MAKEFLAGS -u MAKELEVEL -u MFLAGS make -C "$folder" -j"$(nproc)" "$@"
}
textwidth() {
	local limit=$1 folder file path number text files=0 found=0
	local -x LC_ALL=C.UTF-8
	shift
	for folder in "$@"; do
		while IFS= read -r file; do
			path=$file
			if [ "$folder" != . ]; then
				path=$folder/$file
			fi
			if [ ! -f "$path" ]; then
				continue
			fi
			files=$((files + 1))
			while IFS=: read -r number text; do
				text=${text%$'\r'}
				printf '%s:%s: %s characters\n' "$path" "$number" "${#text}"
				found=1
			done < <(grep -nE "^[^"$'\r'"]{$((limit + 1))}" "$path")
		done < <(git -C "$folder" ls-files --cached --others --exclude-standard -- '*.md')
	done
	if [ "$found" = 0 ]; then
		echo "$files files, no line over $limit characters"
	fi
	return $found
}

# prune: removes the worktrees of ended Claude sessions, the folders of <repo>/.claude/worktrees
# whose `.git` file is older than 120 minutes, except the one make runs in and those a process
# works in (`inuse`); then the `claude/*` branches merged into HEAD. Prints
# `<N> worktrees, <M> branches removed`.
# NOTE: Nothing is lost: git keeps a worktree with changes and a branch that is checked out or not
# merged, and such an item just stays, so prune never fails the build. Git removes a worktree with
# submodules only with --force; prune forces it only when `holdsnothing` says so.
prune() {
	local common root here path branch worktrees=0 branches=0
	if ! common=$(git rev-parse --path-format=absolute --git-common-dir 2> /dev/null); then
		echo "Not a git repository, nothing to remove"
		return 0
	fi
	root=$(dirname "$common")
	here=$(git rev-parse --show-toplevel)
	for path in "$root"/.claude/worktrees/*/; do
		path=${path%/}
		if [ "$path" = "$here" ] ||
			[ -z "$(find "$path/.git" -maxdepth 0 -mmin +120 2> /dev/null)" ] || inuse "$path"; then
			continue
		fi
		if git worktree remove "$path" > /dev/null 2>&1 ||
			{ holdsnothing "$root" "$path" 2> /dev/null &&
				git worktree remove --force "$path" > /dev/null 2>&1; }; then
			worktrees=$((worktrees + 1))
		fi
	done
	git worktree prune > /dev/null 2>&1
	while IFS= read -r branch; do
		if git branch -q -d "$branch" > /dev/null 2>&1; then
			branches=$((branches + 1))
		fi
	done < <(git for-each-ref --merged HEAD --format='%(refname:short)' refs/heads/claude/)
	echo "$worktrees worktrees, $branches branches removed"
	return 0
}

# holdsnothing <root> <worktree>: tells whether <worktree> holds nothing that is not elsewhere: no
# changed or new file, every submodule clean, its HEAD and branches commits of the same submodule
# of <root>.
holdsnothing() {
	local root=$1 path=$2 status modules module commits commit
	status=$(git -C "$path" status --porcelain --untracked-files=all --ignore-submodules=none) &&
		[ -z "$status" ] || return 1
	modules=$(git -C "$path" submodule --quiet foreach 'echo "$sm_path"') || return 1
	for module in $modules; do
		status=$(git -C "$path/$module" status --porcelain --untracked-files=all) &&
			[ -z "$status" ] || return 1
		commits=$(git -C "$path/$module" rev-parse HEAD &&
			git -C "$path/$module" for-each-ref --format='%(objectname)' refs/heads) || return 1
		for commit in $commits; do
			git -C "$root/$module" cat-file -e "$commit^{commit}" 2> /dev/null || return 1
		done
	done
}

# inuse <folder>: tells whether a process of the user works in <folder>: its current folder is
# <folder> or one inside it, as a running Claude session in its worktree.
inuse() {
	local link folder
	for link in /proc/[0-9]*/cwd; do
		folder=$(readlink "$link" 2> /dev/null) || continue
		case $folder/ in
		"$1"/*)
			return 0
			;;
		esac
	done
	return 1
}
