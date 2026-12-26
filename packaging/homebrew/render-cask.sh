#!/bin/sh
# Prints the Homebrew cask for a release: render-cask.sh VERSION ZIP
# VERSION is plain (0.5.0, no "v"); ZIP is the app archive attached to it.
set -eu

if [ $# -ne 2 ]; then
	echo "usage: $0 VERSION ZIP" >&2
	exit 2
fi
version=$1
zip=$2
case $version in
'' | *[!0-9.]* | .* | *.)
	echo "render-cask: '$version' is not a plain version like 0.5.0" >&2
	exit 1
	;;
esac
if [ ! -f "$zip" ]; then
	echo "render-cask: $zip not found" >&2
	exit 1
fi
sha=$(shasum -a 256 "$zip" | cut -d ' ' -f 1)
sed -e "s/@VERSION@/$version/g" -e "s/@SHA256@/$sha/g" "$(dirname "$0")/projector-app.rb.tmpl"
