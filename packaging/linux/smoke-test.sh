#!/bin/sh
# Opens the installed app on a virtual screen and checks that its page loads:
#   smoke-test.sh SCREENSHOT
# Needs xvfb, dbus and imagemagick.
set -eu

screenshot=$(realpath "$1")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/config/projector" "$work/demo"
printf 'projects:\n  demo:\n    path: %s\n' "$work/demo" >"$work/config/projector/config.yaml"
printf 'commands:\n  hello:\n    description: Say hello\n    cmd: echo hello\n' >"$work/demo/.projector.yaml"
export XDG_CONFIG_HOME="$work/config" XDG_STATE_HOME="$work/state" XDG_CACHE_HOME="$work/cache" SCREENSHOT="$screenshot"
export GDK_BACKEND=x11 LIBGL_ALWAYS_SOFTWARE=1 SHELL=/bin/bash

# shellcheck disable=SC2016 # expanded by the inner shell
xvfb-run -a -s '-screen 0 1280x900x24' dbus-run-session -- sh -c '
	log=$XDG_CACHE_HOME/projector/projector.log
	/usr/bin/projector desktop &
	app=$!
	tries=0
	until grep -q "page ready" "$log" 2>/dev/null; do
		tries=$((tries + 1))
		if [ "$tries" -gt 40 ] || ! kill -0 "$app" 2>/dev/null; then
			echo "the page did not load" >&2
			import -window root "$SCREENSHOT" || true
			kill "$app" 2>/dev/null || true
			exit 1
		fi
		sleep 1
	done
	sleep 3 # let it draw
	import -window root "$SCREENSHOT"
	kill "$app"
	wait "$app" || true
'

# An empty window has only a few colours.
colours=$(identify -format %k "$screenshot")
echo "colours on screen: $colours"
[ "$colours" -gt 100 ]
