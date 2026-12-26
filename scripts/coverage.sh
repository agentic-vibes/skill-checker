#!/usr/bin/env bash
# Use the LLVM tools distributed with the active Rust compiler.
set -euo pipefail
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
tools="$(rustc --print sysroot)/lib/rustlib/$(rustc -vV | sed -n 's/^host: //p')/bin"
export LLVM_PROFILE_FILE="$out/%m-%p.profraw"
export RUSTFLAGS='-C instrument-coverage'
cargo test --locked --message-format=json > "$out/events"
"$tools/llvm-profdata" merge -sparse "$out"/*.profraw -o "$out/coverage.profdata"
mapfile -t binaries < <(jq -r 'select(.reason=="compiler-artifact" and .target.name=="skill-checker" and .executable!=null)|.executable' "$out/events" | sort -u)
objects=()
for bin in "${binaries[@]}"; do objects+=(-object "$bin"); done
"$tools/llvm-cov" report -instr-profile="$out/coverage.profdata" "${objects[@]}" -ignore-filename-regex='/.cargo/|/rustc/|/tests/|/target/'
