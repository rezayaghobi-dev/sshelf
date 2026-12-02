#!/usr/bin/env bash
#
# Builds the sshelf .deb. Linux Mint 22.x is Ubuntu 24.04 based, so this one
# amd64 package installs on both Mint (Cinnamon/MATE/Xfce) and Ubuntu.
#
# Usage:
#   VERSION=1.0.0 ARCH=amd64 BIN_PATH=./sshelf ./packaging/deb.sh
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

version=${VERSION:-$(git -C "$root" describe --tags --always 2>/dev/null || echo 0.0.0)}
version=${version#v}
# "git describe" output like 1.0.0-3-gabc123 contains '-', which Debian
# versions do not allow; map the separator to '~'.
version=${version//-/\~}

arch=${ARCH:-amd64}
bin=${BIN_PATH:-$root/sshelf}
out=${OUT_DIR:-$root/dist}

if [ ! -x "$bin" ]; then
	echo "deb: $bin is missing or not executable; run 'make build' first" >&2
	exit 1
fi

pkg=$(mktemp -d)
trap 'rm -rf "$pkg"' EXIT

install -Dm755 "$bin" "$pkg/usr/bin/sshelf"
install -Dm644 "$root/packaging/sshelf.desktop" "$pkg/usr/share/applications/sshelf.desktop"
install -Dm644 "$root/packaging/sshelf.svg" "$pkg/usr/share/icons/hicolor/scalable/apps/sshelf.svg"
install -Dm644 "$root/README.md" "$pkg/usr/share/doc/sshelf/README.md"
install -Dm644 "$root/LICENSE" "$pkg/usr/share/doc/sshelf/copyright"

size=$(du -sk "$pkg/usr" | cut -f1)

mkdir -p "$pkg/DEBIAN"
cat >"$pkg/DEBIAN/control" <<EOF
Package: sshelf
Version: $version
Architecture: $arch
Maintainer: rezayaghobi-dev <rezayaghobi-dev@users.noreply.github.com>
Section: utils
Priority: optional
Depends: libc6
Recommends: sshpass, xclip
Installed-Size: $size
Homepage: https://github.com/rezayaghobi-dev/sshelf
Description: TUI SSH connection manager
 Save servers in groups and connect with one keypress from the terminal.
 Password auth uses sshpass, and the password is copied to the X11 clipboard
 with xclip so sudo prompts can be answered with a paste.
EOF

# Refresh the icon cache and the menu database only when this is a real
# system install (skip it inside a staging directory).
cat >"$pkg/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if [ -z "${DESTDIR:-}" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; then
	gtk-update-icon-cache -q -t /usr/share/icons/hicolor || true
fi
if [ -z "${DESTDIR:-}" ] && command -v update-desktop-database >/dev/null 2>&1; then
	update-desktop-database -q /usr/share/applications || true
fi
EOF
chmod 755 "$pkg/DEBIAN/postinst"

mkdir -p "$out"
deb="$out/sshelf_${version}_${arch}.deb"
dpkg-deb --root-owner-group --build "$pkg" "$deb" >/dev/null
echo "$deb"
