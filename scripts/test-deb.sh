#!/usr/bin/env bash
set -euo pipefail
tag=${1:?expected release tag}
arch=$(dpkg --print-architecture)
file="skill-checker_${tag}_linux_${arch}.deb"
expected=$(awk -v file="$file" '$2 == file { print $1 }' SHA256SUMS.deb)
[[ "$expected" =~ ^[0-9a-f]{64}$ ]]
printf '%s  %s\n' "$expected" "$file" | sha256sum -c -
version=${tag#v}
deb_version=$(printf '%s' "$version" | sed 's/-/~/')
test "$(dpkg-deb -f "$file" Package)" = skill-checker
test "$(dpkg-deb -f "$file" Architecture)" = "$arch"
test "$(dpkg-deb -f "$file" Version)" = "$deb_version"
sudo apt-get install -y "./$file"
test "$(command -v skill-checker)" = /usr/bin/skill-checker
skill-checker --version
test "$(skill-checker --version)" = "skill-checker $version"
skill-checker check "$GITHUB_WORKSPACE/testdata/good"
