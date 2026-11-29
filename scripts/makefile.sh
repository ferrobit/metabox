# Shell functions of scripts/makefile.mk. Every recipe line sources this file first.
#
# On a terminal a step is one line: `begin` writes `▶ <label>…` and `finish` puts
# `✔ <label> <time>` (or `✘`) in its place. Elsewhere, and with `make V=1`, they are two lines.
# `run [--file <path>] <label> <command...>` keeps the output of the command and shows it under
# the step: dimmed after a success, red after a failure. `stream` lets the output of a long
# command through at once.
#
# The makefile passes: MAKE_VERBOSE (1 prints the commands), MAKE_COLOR (1 for colors),
# MAKE_LIVE (1 to rewrite the step line), MAKE_BUILD_NAME (the build folder as shown).

if [ "${MAKE_COLOR:-}" = 1 ]; then
	color_step=$'\033[1;36m'
	color_ok=$'\033[1;32m'
	color_error=$'\033[1;31m'
	color_info=$'\033[0;37m'
	color_dim=$'\033[2m'
	color_off=$'\033[0m'
else
	color_step="" color_ok="" color_error="" color_info="" color_dim="" color_off=""
fi

begin() {
	if [ "${MAKE_LIVE:-}" = 1 ]; then
		printf '%s▶ %s…%s' "$color_step" "$*" "$color_off"
	else
		printf '%s▶ %s…%s\n' "$color_step" "$*" "$color_off"
	fi
}

# finish <color> <mark> <text> [<note>]
finish() {
	if [ "${MAKE_LIVE:-}" = 1 ]; then
		printf '\r\033[K'
	fi
	printf '%s%s %s%s' "$1" "$2" "$3" "$color_off"
	if [ -n "${4:-}" ]; then
		printf ' %s%s%s' "$color_dim" "$4" "$color_off"
	fi
	printf '\n'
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
	local file="" label log status start=$SECONDS note
	if [ "$1" = --file ]; then
		file=$2
		shift 2
	fi
	label=$1
	shift
	begin "$label"
	verbose "$@"
	log=$(mktemp)
	if "$@" > "$log" 2>&1; then
		note="$((SECONDS - start))s"
		if [ -n "$file" ]; then
			note="$note (${MAKE_BUILD_NAME:-.}/$(basename "$file"), $(size "$file"))"
		fi
		finish "$color_ok" ✔ "$label" "$note"
		show "$color_dim" "$log"
		rm -f "$log"
	else
		status=$?
		finish "$color_error" ✘ "$label failed (exit $status)" "$((SECONDS - start))s" >&2
		show "$color_error" "$log" >&2
		rm -f "$log"
		return $status
	fi
}

stream() {
	local label=$1 status start=$SECONDS
	shift
	printf '%s▶ %s…%s\n' "$color_step" "$label" "$color_off"
	verbose "$@"
	if "$@"; then
		finish "$color_ok" ✔ "$label" "$((SECONDS - start))s"
	else
		status=$?
		finish "$color_error" ✘ "$label failed (exit $status)" "$((SECONDS - start))s" >&2
		return $status
	fi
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
			finish "$color_ok" ✔ "$label at $url" "$((SECONDS - start))s"
			return 0
		fi
	done
	finish "$color_error" ✘ "$label failed, see ${MAKE_BUILD_NAME:-.}/$(basename "$log"):" \
		"$((SECONDS - start))s" >&2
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
