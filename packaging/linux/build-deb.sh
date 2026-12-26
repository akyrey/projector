#!/bin/sh
# Builds the Ubuntu/Debian package of the desktop app:
#   build-deb.sh VERSION BINARY OUTPUT_DIR
# VERSION may be a tag (v1.2.3, v1.2.3-rc1). BINARY is built with
# -tags 'embedui desktop' on the oldest release to support, since the package
# depends on the libraries found there. Needs dpkg-dev. Prints the .deb's path.
set -eu

if [ $# -ne 3 ]; then
	echo "usage: $0 VERSION BINARY OUTPUT_DIR" >&2
	exit 2
fi
here=$(cd "$(dirname "$0")" && pwd)
binary=$(realpath "$2")
mkdir -p "$3"
out=$(realpath "$3")

# "~" sorts before the final release: 1.2.3~rc1 < 1.2.3.
version=$(echo "${1#v}" | sed 's/-/~/')
case $version in
[0-9]*) ;;
*) version="0.0.0~$version" ;;
esac
arch=$(dpkg --print-architecture)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/root

install -Dm755 "$binary" "$root/usr/bin/projector"
# Named after the application id, which is how the desktop finds the icon of an
# open window.
install -Dm644 "$here/io.github.akyrey.projector.desktop" "$root/usr/share/applications/io.github.akyrey.projector.desktop"
install -Dm644 "$here/../icon/projector.svg" "$root/usr/share/icons/hicolor/scalable/apps/projector.svg"
install -Dm644 "$here/../../internal/desktop/appicon.png" "$root/usr/share/icons/hicolor/512x512/apps/projector.png"
install -Dm644 "$here/apparmor" "$root/etc/apparmor.d/projector-app"
install -Dm644 "$here/copyright" "$root/usr/share/doc/projector-app/copyright"
install -Dm755 "$here/postinst" "$root/DEBIAN/postinst"
install -Dm755 "$here/postrm" "$root/DEBIAN/postrm"
echo /etc/apparmor.d/projector-app >"$root/DEBIAN/conffiles"

# dpkg-shlibdeps finds the packages of the linked libraries; it insists on a
# source package's debian/control.
mkdir "$work/debian"
printf 'Source: projector-app\n\nPackage: projector-app\nArchitecture: any\n' >"$work/debian/control"
depends=$(cd "$work" && dpkg-shlibdeps -O "$root/usr/bin/projector" | sed -n 's/^shlibs:Depends=//p')

cat >"$root/DEBIAN/control" <<EOF
Package: projector-app
Version: $version
Architecture: $arch
Maintainer: akyrey <akyrey@users.noreply.github.com>
Installed-Size: $(du -sk --exclude=DEBIAN "$root" | cut -f1)
Depends: $depends
Section: devel
Priority: optional
Homepage: https://github.com/akyrey/projector
Description: Run your projects' commands from a window
 Lists your projects with the commands their teams share, runs them with live
 output and shows their git and container status. Includes the projector
 command for the terminal.
EOF

deb=$out/projector-app_${version}_$arch.deb
dpkg-deb --root-owner-group --build "$root" "$deb" >&2
echo "$deb"
