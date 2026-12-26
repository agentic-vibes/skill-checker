#!/usr/bin/env bash
# Called by test-action.sh with its local curl fixture and a native archive.
set -euo pipefail
: "${ARCHIVES:?missing fixture directory}"
project=$(mktemp -d)
trap 'rm -rf "$project"' EXIT
mkdir "$project/empty project"
cp "$ARCHIVES/install-skill-checker.sh" "$project/empty project/"
cp -R testdata/good "$project/empty project/good"
cd "$project/empty project"
bin=.tools/skill-checker
if [[ $RUNNER_OS == Windows ]]; then bin+=.exe; fi
# Use a function for the offline mock since Git Bash prepends its own curl.
curl() { bash "$ARCHIVES/../curl" "$@"; }
export -f curl
bash install-skill-checker.sh
test "$("$bin" --version)" = "skill-checker ${VERSION#v}"
"$bin" check good
cp "$bin" previous
if bash install-skill-checker.sh; then echo 'Replaced existing file without consent'; exit 1; fi
if CORRUPT=yes bash install-skill-checker.sh --replace; then echo 'Accepted corrupt download'; exit 1; fi
cmp "$bin" previous
bash install-skill-checker.sh --replace
cmp "$bin" previous
test -z "$(find .tools -name '.install-*' -print)"
if [[ $RUNNER_OS != Windows ]]; then
  mv .tools real
  ln -s real .tools
  if bash install-skill-checker.sh --replace; then echo 'Followed .tools symlink'; exit 1; fi
  cmp "$bin" previous
fi
