#!/usr/bin/env bash
# Package the verified Linux release archive without rebuilding its executable.
set -euo pipefail
export LC_ALL=C SOURCE_DATE_EPOCH=946684800
umask 022
tag=${1:?expected v-prefixed release tag}
arch=${2:?expected amd64 or arm64}
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$ ]]
[[ "$arch" == amd64 || "$arch" == arm64 ]]
cd "${3:-dist}"
archive="skill-checker_${tag}_linux_${arch}.tar.gz"
expected=$(awk -v file="$archive" '$2 == file { print $1 }' SHA256SUMS)
[[ "$expected" =~ ^[0-9a-f]{64}$ ]]
printf '%s  %s\n' "$expected" "$archive" | sha256sum -c -

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root="$work/package"
install -d "$root/DEBIAN" "$root/usr/bin" "$root/usr/share/doc/skill-checker"
tar -xOzf "$archive" skill-checker > "$root/usr/bin/skill-checker"
chmod 0755 "$root/usr/bin/skill-checker"
tar -xOzf "$archive" LICENSE > "$root/usr/share/doc/skill-checker/copyright"
# Debian sorts a tilde before the corresponding stable version.
version=${tag#v}
deb_version=$(printf '%s' "$version" | sed 's/-/~/')
cat > "$root/DEBIAN/control" <<CONTROL
Package: skill-checker
Version: $deb_version
Architecture: $arch
Section: devel
Priority: optional
Maintainer: Skill Checker maintainers <agentic-vibes@users.noreply.github.com>
Homepage: https://github.com/agentic-vibes/skill-checker
Description: Offline static analyzer for Agent Skills
 Checks skill metadata, directory layout and local references.
CONTROL
dpkg-deb --root-owner-group -Zgzip --build "$root" "${archive%.tar.gz}.deb"
