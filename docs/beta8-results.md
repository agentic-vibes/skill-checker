# Rust beta.8 verification

The reference was the in-progress Go beta.8 with levels and shell rules. The published Homebrew beta.7 was a separate baseline. Install instructions continue to use beta.7 until a new release is published.

## AI Olympus

Use a clean checkout of [AI Olympus at 4db640e](https://github.com/pekral/ai-olympus/tree/4db640e4f7afd666c1c70cc5598cd564c4014833). Copy [pilot.yaml](pilot.yaml) to its root as `policy.yaml` and run the release binary from that directory.

```sh
skill-checker check --config policy.yaml --profile claude-code --format json skills
skill-checker check --config policy.yaml --profile claude-code --level 1 skills
skill-checker explain --config policy.yaml --profile claude-code 79d50f08 skills
```

| Build and level | Skills | Errors | Warnings | Info | Suppressed |
| --- | ---: | ---: | ---: | ---: | ---: |
| Go beta.7 | 83 | 1 | 118 | 133 | 1 |
| Go and Rust beta.8, default | 83 | 1 | 147 | 104 | 1 |
| Both beta.8, level 1 | 83 | 36 | 112 | 104 | 1 |
| Both beta.8, level 2 | 83 | 127 | 21 | 104 | 1 |
| Both beta.8, level 3 | 83 | 148 | 0 | 104 | 1 |

All 13 Go and Rust beta.8 comparisons matched byte for byte on stdout and stderr with equal exit codes. They covered an unconfigured scan, standard and Codex policies, the [extended graph](beta7-results.md), JSON, agent, verbose agent, text, GitHub annotations, three elevated levels and explain. All checks returned 1 and explain returned 0. The [100 pinned public examples](popular-skills.md) also matched. These are sample comparisons, not a proof for arbitrary inputs.

The error is a broken reference in `skills/code-review-github/SKILL.md:16`. The script lives under `commands/_shared/code-review-github/`. Correcting just that path in an isolated copy changed the default pilot exit to 0 in all three builds.

The 29 extra warnings reflect reclassification. Of 34 trap warnings across 23 files, 31 were previously informational and three were already warnings. Two earlier warnings became informational examples. An apostrophe in a temporary directory path reproduced a cleanup failure in `commands/_shared/feedback-loop.sh:186`. In a separate contention test `commands/_shared/audit-trail.sh:114` removed a lock while its owner was still active. Other warnings need individual review.

## Local verification

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
cargo test --locked --manifest-path xtask/Cargo.toml
cargo build --locked --release
FUZZ_SECONDS=20 cargo test --locked --release fuzz_document_and_path
cargo test --locked --release benchmark -- --ignored --nocapture --test-threads=1
```

The CLI suite replays 160 synthetic Go cases from [compatibility.jsonl](../tests/compatibility.jsonl). Each case pins the inputs, expected exit, stderr, rule IDs and a SHA-256 digest of stdout. Only the reported version is normalized for future releases. Separate tests check red and green fixtures, shell contexts, output, policy and filesystem boundaries.

On an Apple M4 Pro, three local runs of the pilot JSON command gave median wall times of 3.149 s for beta.7, 3.166 s for Go beta.8 and 2.133 s for Rust beta.8. Representative release microbenchmarks follow. Filesystem caches, toolchains and machine load affect timings. CI does not enforce a speed threshold.

| Workload | Go beta.8 | Rust beta.8 |
| --- | ---: | ---: |
| 1,000 skills | 105.15 ms | 71.07 ms |
| Shell, 10 | 159 µs | 127 µs |
| Shell, 500 | 8.20 ms | 6.15 ms |
