# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
[![CI](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml)

Skill Checker is a read-only static analyzer for Agent Skills. It checks catalog structure, validates `SKILL.md` metadata, follows local references and flags duplicate names. Checks run offline without executing scripts or calling a model.

## Requirements

Prebuilt binaries support macOS, Linux and Windows on AMD64 and ARM64. Building from source requires stable Rust, Cargo and a C compiler for the Bash parser.

## Installation

Save [install-skill-checker.sh](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.10/install-skill-checker.sh) from the release assets in your project root. Review and commit the script so developers, AI agents and CI use the same release. It pins [v0.1.0-beta.10](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.10) and the SHA-256 digest for each platform.

```sh
sh install-skill-checker.sh
./.tools/skill-checker --version
./.tools/skill-checker check skills/
```

Installation needs curl, a SHA-256 utility and tar on macOS and Linux. On Windows run the commands in Git Bash with PowerShell available. From PowerShell use `./.tools/skill-checker.exe` after installation. No PHP, Node.js or system-wide installation is required.

The installer creates `.tools/.gitignore` when creating the directory. If you already have `.tools/`, ignore the binaries and temporary `.install-*/` directories yourself. Keep the executable out of Git. To upgrade, review the updated installer and run `sh install-skill-checker.sh --replace`. To uninstall, delete the project binary.

## Configuration

Use `--level 0` through `--level 3` to [promote warnings to errors](docs/configuration.md#analysis-levels-in-beta8). The default is 0. See the [Go and Rust comparison](docs/beta8-results.md) for examples.

The CLI uses the `standard` profile and fails on errors by default. Pass `--config` to load a [local YAML policy](docs/configuration.md) for shared resources, severity levels or exceptions. When upgrading from beta 2, [add fingerprints to existing suppressions](docs/configuration.md#migrating-exceptions-from-beta-2).

The checker follows links to shared `.inc` instructions. If a dispatcher selects a file at runtime, use [`instruction-links`](docs/configuration.md#shared-instruction-files-beta-7) to connect the skill, shared instructions and agent documents explicitly.

## Quick start

From a repository with a `skills/` catalog, run `./.tools/skill-checker check skills/`. Without a policy, each input directory establishes its own scan boundary. To try the [sample skill](testdata/good/SKILL.md) from a checkout of Skill Checker, run the following command at the repository root.

```sh
./.tools/skill-checker check testdata/good
```

```json
{"complete":true,"summary":{"skills":1,"errors":0,"warnings":0,"info":0,"suppressed":0}}
```

## Distribution review

Use the [distribution review guide](docs/distribution-review.md) to choose a host profile, configure estimated token budgets and interpret script findings. Export the graph as JSON, Mermaid or DOT, or list the skills affected by a changed file.

```sh
./.tools/skill-checker check --profile claude-code --format json skills/
./.tools/skill-checker graph --format mermaid skills/
./.tools/skill-checker graph --changed shared/guide.md skills/
```

See the [labeled public benchmark](docs/popular-skills.md#labeled-package-runner-benchmark) for measurement scope and limitations.

## What it does

The checker validates frontmatter, detects nested skills and follows local references. A nested `SKILL.md` triggers a layout warning and stays outside the independent skill count. The `claude-code` profile recognizes invocation flags, fork context, hooks and tool lists. The `codex` profile checks optional `agents/openai.yaml` metadata, icon paths and tool declarations.

### Output for AI agents

`check` writes compact JSON to stdout by default and diagnostics to stderr. Check `complete` first. An incomplete report includes a `reason`. The compact report groups findings by rule and status, with errors first. Each message maps file paths to rows of `[line, column, fingerprint]`. Zero means an unknown position. Suppressed findings include the reason as a fourth value.

Pass a fingerprint from a row to `explain` with the same paths, profile, mode and configuration. It rescans the input and returns the observed and expected state, candidate files, related tests and a suggested fix. Review that evidence, edit the files and rerun the original check. The CLI never applies fixes.

For example, from the [pinned agent-browser checkout](https://github.com/vercel-labs/agent-browser/tree/335ab46ba904ae5f899f7024edbcd93d2464e705), the standard profile flags the extra `hidden` field on line 5. Options precede the fingerprint.

```sh
./.tools/skill-checker check --mode skill skills/agent-browser
./.tools/skill-checker explain --mode skill b2e86d50 skills/agent-browser
```

Use `--verbose` for detailed findings, `--format json` for full metrics, `--format text` for the previous display or `--format github` for annotations. See [diagnostic fields and search limits](docs/rules.md#agent-diagnostics).

### Exit codes

| Exit code | Meaning |
| --- | --- |
| `0` | The scan completed below the failure threshold or `explain` found one match. |
| `1` | The scan found an error. With `--fail-on warning`, warnings also trigger this exit code. |
| `2` | The input or configuration was invalid, the scan was incomplete, the fingerprint was missing or ambiguous, or an internal error occurred. |

Token counts are estimates. Review security warnings in context, since documented examples can trigger them. Static checks cannot predict whether an agent will activate a skill or use it safely.

```sh
./.tools/skill-checker rules explain SPEC_NAME
./.tools/skill-checker --help
```

## Documentation

- [Configuration, aliases and scan limits](docs/configuration.md)
- [Rule catalog, host profiles and specification sources](docs/rules.md)
- [Archive builds, checksum verification and GitHub Actions](docs/distribution.md)
- [Pilot results, benchmarks and reference comparisons](docs/verification.md)
- [Architecture and development guidelines](AGENTS.md)

## Testing

The [100-skill comparison](docs/popular-skills.md) lists pinned GitHub revisions, per-skill results and the limits of isolated scans. All 100 scans completed across 15 repositories.

The [offline regression fixtures](testdata/regressions/README.md) include failing and corrected skills from seven catalog scenarios.

```sh
cargo test --locked
cargo test --locked --manifest-path xtask/Cargo.toml
cargo test --locked --release benchmark -- --ignored --nocapture --test-threads=1
```

## License

Skill Checker is available under the [MIT license](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES) for dependency licenses.
