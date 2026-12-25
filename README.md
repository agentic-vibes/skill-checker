# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
![CI](https://github.com/agentic-vibes/skill-checker/workflows/CI/badge.svg)

Skill Checker is a read-only CLI for developers who maintain Agent Skills. It checks `SKILL.md` metadata, follows local references and flags duplicate skill names before you share a catalog or run it in CI. Checks run offline without executing scripts or calling a model.

## Requirements

Building **v0.1.0-beta.3** from source requires Go 1.27.5. The compiled binary runs without Go or any other language runtime.

## Installation

Build the beta from the repository root. The command writes the executable to `./skill-checker`.

```sh
go build -o skill-checker ./cmd/skill-checker
./skill-checker --version
```

## Configuration

**Upgrading from beta 2?** Existing suppressions require a [finding fingerprint](docs/configuration.md#migrating-exceptions-from-beta-2).

No configuration file is required. The default `standard` profile checks the six portable frontmatter fields and reports findings as text. Use `--config` to load a local YAML policy for shared resources, custom rules or exceptions.

## Quick start

Check the [sample skill](testdata/good/SKILL.md) that reviews database migrations.

```sh
./skill-checker check testdata/good
```

Expect one skill, zero findings and an exit code of `0`. To inspect the structured report for the same skill, pass the file directly.

```sh
./skill-checker check --format json testdata/good/SKILL.md
```

Replace the sample path with a catalog directory to check all skills below it. Discovery stops at each skill boundary. Each additional path starts a separate scope.

## What it does

The `claude-code` profile recognizes invocation flags, fork context, hooks and tool lists. The `codex` profile checks optional `agents/openai.yaml` metadata, icon paths and tool declarations.

Use `--format github` for workflow annotations or `--format json` for a machine-readable report on stdout. In JSON, check `complete` before interpreting `summary` and `findings`. Process diagnostics go to stderr.

| Exit code | Meaning |
| --- | --- |
| `0` | The scan completed below the failure threshold. |
| `1` | The scan found an error. With `--fail-on warning`, warnings also trigger this exit code. |
| `2` | The input or configuration was invalid, the scan was incomplete, or an internal error occurred. |

Token counts are estimates. Review security warnings in context, since documented examples can trigger them. Static checks cannot predict whether an agent will activate a skill or use it safely.

```sh
./skill-checker rules explain SPEC_NAME
./skill-checker --help
```

## Documentation

- [Configuration, aliases and scan limits](docs/configuration.md)
- [Rule catalog, host profiles and specification sources](docs/rules.md)
- [Archive builds, checksum verification and GitHub Actions](docs/distribution.md)
- [Pilot results, benchmarks and reference comparisons](docs/verification.md)
- [Architecture and development guidelines](AGENTS.md)

## Testing

```sh
go test ./...
go test -race ./...
```

## License

Skill Checker is available under the [MIT license](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES) for dependency licenses.
