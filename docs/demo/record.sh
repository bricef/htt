#!/usr/bin/env bash
# Record the demo's terminal clips with VHS, from a freshly seeded HOME.
#
#   docs/demo/record.sh [NAME...]     e.g. record.sh 05-tui-add
#
# Builds htt from this checkout, seeds .work/home with seed.py, and runs
# each tape in tapes/ (or just those named) in order, writing clips/*.mp4
# and stills/tui.png, then captures htt gui's week and month pages
# (stills/gui-*.png; name `gui` to capture just those). The tapes share
# one HOME, as a real session would, so a later tape sees what an earlier
# one added; recording one tape on its own starts it from the plain seed.
#
# Needs vhs, ttyd and ffmpeg on PATH, and uv for Playwright's screenshot
# command (or PLAYWRIGHT set to another way to run it); with mise:
#   mise exec vhs@2.0.0 ttyd@1.7.7 -- docs/demo/record.sh
# VHS and Playwright run headless Chromium: on a machine missing its
# libraries, pass them in LD_LIBRARY_PATH.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
for tool in vhs ttyd ffmpeg go python3; do
	command -v "$tool" >/dev/null || { echo "record.sh: $tool isn't on PATH" >&2; exit 1; }
done

rm -rf .work
mkdir -p .work/bin .work/tapes clips stills
go build -C "$here/../.." -o "$here/.work/bin/htt" ./cmd/htt
# Everything runs in UTC, as the tapes' shell does, so the seeded
# timestamps and the clock htt reads agree on any machine.
export TZ=UTC
python3 -I seed.py .work/home

# Dates that must stay true whenever the demo is recorded.
last_month=$(python3 -I -c 'import datetime as d; t = d.date.today().replace(day=1) - d.timedelta(days=1); print(t.strftime("%Y-%m"))')
last_week=$(python3 -I -c 'import datetime as d; t = d.date.today(); print(t - d.timedelta(days=t.weekday() + 7))')

# The GUI's pages, full length and at twice the pixels, for the script
# to pan down: last week's (Monday to Sunday, all logged) and last month's.
playwright=${PLAYWRIGHT:-uv tool run --from playwright==1.64.0 playwright}
capture_gui() {
	HOME="$here/.work/home" .work/bin/htt gui --no-open > .work/gui.log 2>&1 &
	local pid=$! url=""
	for _ in $(seq 100); do
		url=$(grep -o 'http://127\.0\.0\.1:[0-9]*/' .work/gui.log || true)
		[ -n "$url" ] && break
		sleep 0.1
	done
	if [ -z "$url" ]; then
		echo "record.sh: htt gui didn't start:" >&2
		cat .work/gui.log >&2
		kill "$pid" 2>/dev/null
		exit 1
	fi
	shot() {
		$playwright screenshot --device "Desktop Chrome HiDPI" --full-page --color-scheme dark \
			--wait-for-timeout 3000 "$url#$1" "$2" >/dev/null
	}
	local status=0
	if ! { shot "week/$last_week" stills/gui-week.png && shot "month/$last_month" stills/gui-month.png; }; then
		echo "record.sh: couldn't capture htt gui's pages" >&2
		status=1
	fi
	kill "$pid" 2>/dev/null
	wait "$pid" 2>/dev/null || true
	return $status
}

names=("$@")
if [ ${#names[@]} -eq 0 ]; then
	for tape in tapes/[0-9]*.tape; do names+=("$(basename "$tape" .tape)"); done
	names+=(gui)
fi

# VHS gets a clean environment, so nothing from the caller's shell
# (PROMPT_COMMAND, aliases, a different HOME's config) leaks into a clip.
path="$(dirname "$(command -v vhs)"):$(dirname "$(command -v ttyd)"):$(dirname "$(command -v ffmpeg)"):/usr/bin:/bin"
for name in "${names[@]}"; do
	echo "record.sh: $name" >&2
	if [ "$name" = gui ]; then
		capture_gui
		continue
	fi
	sed "s/{{LAST_MONTH}}/$last_month/g" "tapes/$name.tape" > ".work/tapes/$name.tape"
	env -i HOME="$HOME" PATH="$path" LANG=C.UTF-8 TERM=xterm-256color \
		${LD_LIBRARY_PATH:+LD_LIBRARY_PATH="$LD_LIBRARY_PATH"} \
		vhs -q ".work/tapes/$name.tape"
done
