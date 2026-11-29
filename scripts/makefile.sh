# Shell functions of scripts/makefile.mk. Every recipe line sources this file first.
#
# On a terminal a step is one line: `begin` writes `▶ <label> …` in blue and `finish` puts
# `✔ <label> · <time>` in the default color in its place: `⚠` in yellow when the command wrote remarks to
# its standard error, `✘` in red when it failed. Elsewhere, and with `make V=1`, they are two lines.
# `run [--file <path>] <label> <command...>` keeps the output of the command: one or two lines of
# the standard output (or the built file) go gray after the time, `✔ <label> · <time> · <result>`;
# longer output goes gray under the step, the remarks yellow, everything red after a failure.
# `stream` lets the output of a long command through at once.
#
# The makefile passes: MAKE_VERBOSE (1 prints the commands), MAKE_COLOR (1 for colors),
# MAKE_LIVE (1 to rewrite the step line), MAKE_BUILD_NAME (the build folder as shown).

if [ "${MAKE_COLOR:-}" = 1 ]; then
	color_step=$'\033[34m'
	color_ok=$'\033[0m'
	color_error=$'\033[1;31m'
	color_warning=$'\033[33m'
	color_info=$'\033[0m'
	color_dim=$'\033[90m'
	color_off=$'\033[0m'
else
	color_step="" color_ok="" color_error="" color_warning="" color_info="" color_dim=""
	color_off=""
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
		printf ' · %ss' "$4"
	fi
	if [ -n "${5:-}" ]; then
		printf ' · %s%s' "$color_dim" "$5"
	fi
	printf '%s\n' "$color_off"
}

ok() {
	printf '%s✔ %s%s\n' "$color_ok" "$*" "$color_off"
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
# then to every other remote. Git never asks for a password: without stored credentials it fails.
push() {
	local folder=$1 branch remote remotes failed=0 name=""
	if [ "$folder" != . ]; then
		name="$folder "
	fi
	if ! branch=$(git -C "$folder" symbolic-ref -q --short HEAD); then
		info "Detached HEAD${name:+ in $folder}, nothing to push"
		return 0
	fi
	remotes=$(git -C "$folder" remote)
	for remote in $(grep -x origin <<< "$remotes"; grep -vx origin <<< "$remotes"); do
		run "Push $name$branch to $remote" \
			env GIT_TERMINAL_PROMPT=0 git -C "$folder" push -q "$remote" "$branch" || failed=1
	done
	return $failed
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
