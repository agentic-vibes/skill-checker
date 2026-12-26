#!/usr/bin/env bash
# Exercise the installer against local artifacts, including a corrupt download.
set -euo pipefail
export VERSION=0.1.0 TARGET=testdata/good CONFIG='' PROFILE='' FAIL_ON='' FORMAT=github
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export ARCHIVES="$work/artifacts"
cargo run --locked --manifest-path xtask/Cargo.toml -- --native --out "$ARCHIVES"
cat > "$work/curl" <<'MOCK'
#!/usr/bin/env bash
set -eu
file=${!#}
file=${file##*/}
[[ "$*" == *"https://github.com/agentic-vibes/skill-checker/releases/download/$VERSION/$file"* ]]
cp "$ARCHIVES/$file" "$file"
if [[ "${CORRUPT:-}" && "$file" != SHA256SUMS ]]; then echo damaged >> "$file"; fi
MOCK
chmod +x "$work/curl"
export PATH="$work:$PATH"
bash scripts/action.sh
bash scripts/test-project-install.sh
# Previously published archives keep the exact tag in both the URL and filename.
(
  cd "$ARCHIVES"
  for archive in "skill-checker_${VERSION}_"*; do
    cp "$archive" "skill-checker_v${archive#skill-checker_}"
  done
  sed 's/  skill-checker_/  skill-checker_v/' SHA256SUMS > legacy
  cat legacy >> SHA256SUMS
)
VERSION="v$VERSION" bash scripts/action.sh
if CORRUPT=yes bash scripts/action.sh; then echo "Accepted corrupt archive"; exit 1; fi
if VERSION=latest bash scripts/action.sh; then echo "Accepted floating version"; exit 1; fi

# Git Bash prepends its own curl to PATH on startup. Scope a Bash fixture
# to the composite test step and install the local transport after startup.
if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  fixture="$RUNNER_TEMP/skill-checker-fixture"
  if [[ "$RUNNER_OS" == Windows ]]; then fixture=$(cygpath -u "$fixture"); fi
  mkdir -p "$fixture"
  cp "$work/curl" "$fixture/curl"
  cp -R "$ARCHIVES" "$fixture/artifacts"
  printf 'export ARCHIVES=%q\ncurl() { bash %q "$@"; }\n' "$fixture/artifacts" "$fixture/curl" > "$fixture/env.sh"
  echo "shell_env=$fixture/env.sh" >> "$GITHUB_OUTPUT"
fi
