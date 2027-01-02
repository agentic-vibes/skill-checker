# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
[![CI](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml)

Skill Checker is a CLI for developers and AI agents maintaining Agent Skills. It validates `SKILL.md` metadata, follows local references and flags potential problems in scripts and instructions. Scans run offline without executing the code they inspect.

## Requirements

Prebuilt binaries support macOS, Linux and Windows on AMD64 and ARM64. Installation needs curl and either sha256sum or shasum. Use tar on macOS and Linux, or Git Bash with PowerShell on Windows.

## Installation

Save [install-skill-checker.sh](https://github.com/agentic-vibes/skill-checker/releases/download/0.1.0/install-skill-checker.sh) from [release 0.1.0](https://github.com/agentic-vibes/skill-checker/releases/tag/0.1.0) in your project root. Review the script and commit it so developers and CI use the same pinned version and SHA-256 checksums.

```sh
sh install-skill-checker.sh
./.tools/skill-checker --version
```

The installer verifies the archive before extraction and the CLI version before installation. It creates a Git ignore file when it creates `.tools/`. If the directory already exists, ignore the binary and `.install-*/` directories yourself. In PowerShell, invoke `./.tools/skill-checker.exe`.

## Configuration

No configuration file is required. The default `standard` profile fails on errors. Pass `--config skill-checker.yaml` to load a [project policy](docs/configuration.md) explicitly. Without a policy, each input directory sets its own scan boundary.

## Quick start

From a project with a `skills/` directory, check the catalog and inspect the available options.

```sh
./.tools/skill-checker check skills/
./.tools/skill-checker --help
```

In a checkout of this repository, `./.tools/skill-checker check testdata/good` returns the following compact JSON for the [sample skill](testdata/good/SKILL.md).

```json
{"complete":true,"summary":{"skills":1,"errors":0,"warnings":0,"info":0,"suppressed":0}}
```

## What it does

- **Review a finding.** Check `complete` first. Use `explain` with the finding fingerprint and the original scan settings to inspect the evidence. Verify it against the source before editing, then repeat the scan.
- **Trace dependencies.** Use `graph` to list affected skills and shared resources or export a Mermaid or DOT diagram. A nested skill produces a layout warning and stays outside the independent skill count.
- **Enforce a CI policy.** Use `--format github` for annotations and `--fail-on warning` to block warnings. Exit code `0` means the scan passed, `1` means a finding reached the threshold and `2` means the scan failed or was incomplete.

## Documentation

- [Installation, archive verification and GitHub Actions](docs/distribution.md)
- [Profiles, analysis levels and local exceptions](docs/configuration.md)
- [Rules, diagnostic fields and specification sources](docs/rules.md)
- [Reviewing a skill before distribution](docs/distribution-review.md)
- [100-skill benchmark](docs/popular-skills.md) and [verification results](docs/verification.md)

## Testing

Building from source requires stable Rust, Cargo and a C compiler for the Bash parser. The suite includes [regression fixtures](testdata/regressions/README.md) with failing and corrected examples.

```sh
cargo test --locked
cargo test --locked --manifest-path xtask/Cargo.toml
```

## Upgrading

```sh
./.tools/skill-checker update --check
./.tools/skill-checker update
```

Only these commands contact GitHub. `--check` reads release metadata without
changing files. `update` downloads a newer stable release for this platform,
checks SHA-256 and replaces the running executable for its next invocation.
The installation directory must be writable. Both commands exit 0 on success
(including when already current) and 2 on failure. For package-managed installs,
use your package manager. Older binaries without `update` need a one-time
manual upgrade to a build that supports it.

This updates only the local binary. To update the version pinned for the whole team, follow the installer procedure below.

Review the new release's installer and replace your project's copy. The following command replaces the local executable after verification.

```sh
sh install-skill-checker.sh --replace
```

## Contributing

See the [development guidelines](AGENTS.md) for module responsibilities, offline safety requirements and pre-submission checks.

## License

Skill Checker is available under the [MIT license](LICENSE). See the [third-party notices](THIRD_PARTY_NOTICES).

## Optional local CLI profile

The binary reads an explicit user connection from `~/.config/agentic-vibes/components.json` with absolute `profiles` and `logs` directory paths. Use private directories outside the project. Without this file the CLI keeps its original behavior. The entry point applies `skill-checker.json` defaults to `check` ("profile", "level"). Explicit flags take precedence. Invalid profiles are ignored. The CLI writes bounded start and completion events to `skill-checker.events` without arguments or command output. This works with absolute executable paths. Remove the connection file to disconnect. The adapter uses chrono for UTC timestamps and libc for Unix file flags.

For project isolation, the entry point prefers the nearest registered project in `~/.config/agentic-vibes/projects/<sha256>/`. The hash covers the canonical root path and the private `spec.json` must match that root. The project uses separate `profiles` and `logs` directories there.
