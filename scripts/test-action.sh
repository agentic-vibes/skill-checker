#!/usr/bin/env bash
# Exercise the installer against local artifacts, including a corrupt download.
set -euo pipefail
export VERSION=v0.1.0-beta.1 TARGET=testdata/good CONFIG='' PROFILE='' FAIL_ON='' FORMAT=github
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export ARCHIVES="$work/artifacts"
go run ./scripts --native --out "$ARCHIVES"
cat > "$work/curl" <<'MOCK'
#!/usr/bin/env bash
set -eu
file=${!#}
[[ "$*" == *"https://github.com/agentic-vibes/skill-checker/releases/download/$VERSION/$file"* ]]
cp "$ARCHIVES/$file" "$file"
if [[ "${CORRUPT:-}" && "$file" != SHA256SUMS ]]; then echo damaged >> "$file"; fi
MOCK
chmod +x "$work/curl"
export PATH="$work:$PATH"
bash scripts/action.sh
if CORRUPT=yes bash scripts/action.sh; then echo "Accepted corrupt archive"; exit 1; fi
if VERSION=latest bash scripts/action.sh; then echo "Accepted floating version"; exit 1; fi

# Keep only the test transport and native fixture available for the composite step.
if [[ -n "${GITHUB_PATH:-}" && -n "${GITHUB_ENV:-}" ]]; then
  fixture="$RUNNER_TEMP/skill-checker-fixture"
  mkdir -p "$fixture"
  cp "$work/curl" "$fixture/curl"
  cp -R "$ARCHIVES" "$fixture/artifacts"
  echo "$fixture" >> "$GITHUB_PATH"
  echo "ARCHIVES=$fixture/artifacts" >> "$GITHUB_ENV"
fi
