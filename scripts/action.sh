#!/usr/bin/env bash
set -euo pipefail
[[ "$VERSION" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$ && -n "$TARGET" ]] || exit 2
ext=tar.gz
exe=skill-checker
case "$RUNNER_OS" in
  Linux) platform=linux ;;
  macOS) platform=darwin ;;
  Windows) platform=windows; ext=zip; exe+=.exe ;;
  *) exit 2 ;;
esac
case "$RUNNER_ARCH" in
  X64) arch=amd64 ;;
  ARM64) arch=arm64 ;;
  *) exit 2 ;;
esac
archive="skill-checker_${VERSION}_${platform}_${arch}.$ext"
url="https://github.com/agentic-vibes/skill-checker/releases/download/$VERSION"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(
  cd "$work"
  for file in SHA256SUMS "$archive"; do
    curl -fsSL --proto '=https' --proto-redir '=https' "$url/$file" -o "$file"
  done
  expected=$(awk -v name="$archive" '$2 == name {print $1}' SHA256SUMS)
  [[ "$expected" =~ ^[0-9a-f]{64}$ ]] || exit 2
  if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$archive")
  else
    actual=$(shasum -a 256 "$archive")
  fi
  [[ "${actual%% *}" == "$expected" ]] || exit 2
  if [[ "$ext" == zip ]]; then
    ZIP_FILE="$archive" pwsh -NoLogo -NoProfile -NonInteractive -Command \
      "Expand-Archive -LiteralPath \$env:ZIP_FILE -DestinationPath . -ErrorAction Stop"
  else
    tar xzf "$archive" "$exe"
  fi
)
[[ "$("$work/$exe" --version)" == "skill-checker ${VERSION#v}" ]] || exit 2
args=(check "--format=$FORMAT")
if [[ -n "$PROFILE" ]]; then args+=("--profile=$PROFILE"); fi
if [[ -n "$CONFIG" ]]; then args+=("--config=$CONFIG"); fi
if [[ -n "$FAIL_ON" ]]; then args+=("--fail-on=$FAIL_ON"); fi
"$work/$exe" "${args[@]}" -- "$TARGET"
