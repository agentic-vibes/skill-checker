# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
[![CI](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/agentic-vibes/skill-checker/actions/workflows/ci.yml)

Skill Checker is a read-only static analyzer for Agent Skills. It checks catalog structure, validates `SKILL.md` metadata, follows local references and flags duplicate names. Checks run offline without executing scripts or calling a model.

## Requirements

Prebuilt binaries support macOS, Linux and Windows on AMD64 and ARM64. Building from source requires stable Rust, Cargo and a C compiler for the Bash parser.

## Installation

The [v0.1.0-beta.9 pre-release](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.9) includes the Rust CLI for all supported platforms. Run `skill-checker --version` after installation. It should print `skill-checker 0.1.0-beta.9`.

Beta 9 adds dependency graphs, estimated context budgets and checks for unattended scripts, broad permissions and overlapping skills. If you use `QUALITY_SCRIPT_PIN` for prompts, [migrate those policies and suppressions](docs/distribution-review.md#content-and-unattended-execution) to `QUALITY_INTERACTIVE`.

<a id="install-with-a-package-manager"></a>

### Debian and Ubuntu with apt-get

Run these commands in an empty directory with `curl` installed. They select [AMD64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_linux_amd64.deb) or [ARM64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_linux_arm64.deb) and check the package against [SHA256SUMS.deb](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/SHA256SUMS.deb) before installation.

```sh
(
  set -eu
  tag=v0.1.0-beta.9
  base="https://github.com/agentic-vibes/skill-checker/releases/download/$tag"
  file="skill-checker_${tag}_linux_$(dpkg --print-architecture).deb"
  curl -fsSLo "$file" "$base/$file"
  curl -fsSLo SHA256SUMS.deb "$base/SHA256SUMS.deb"
  expected=$(awk -v file="$file" '$2 == file { print $1 }' SHA256SUMS.deb)
  actual=$(sha256sum "$file")
  test "$expected" = "${actual%% *}"
  sudo apt-get install "./$file"
  /usr/bin/skill-checker --version
)
```

This installs a local package without adding an APT source. To upgrade, repeat the steps with a newer release tag. To uninstall, run `sudo apt-get remove skill-checker`.

### Homebrew on macOS and Linux

The project maintains its own [formula](Formula/skill-checker.rb) outside Homebrew Core. Review the tap before adding it.

```sh
brew tap agentic-vibes/skill-checker https://github.com/agentic-vibes/skill-checker.git
brew install agentic-vibes/skill-checker/skill-checker
skill-checker --version
```

To upgrade an existing installation, run `brew update` followed by `brew upgrade agentic-vibes/skill-checker/skill-checker`.

### Scoop on Windows

The project maintains its own [manifest](bucket/skill-checker.json) outside Scoop Main. Review the bucket before adding it.

```powershell
scoop bucket add agentic-vibes https://github.com/agentic-vibes/skill-checker.git
scoop install agentic-vibes/skill-checker
skill-checker --version
```

To upgrade an existing installation, run `scoop update` followed by `scoop update skill-checker`.

### Install from GitHub Releases

Download [SHA256SUMS](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/SHA256SUMS) and **one archive** into an empty directory. Choose ARM64 for Apple Silicon and x86-64 for Intel Macs. The binaries are unsigned and the macOS builds are not notarized.

| Platform | x86-64 (AMD64) | ARM64 |
| --- | --- | --- |
| macOS | [darwin_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_darwin_amd64.tar.gz) | [darwin_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_darwin_arm64.tar.gz) |
| Linux | [linux_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_linux_amd64.tar.gz) | [linux_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_linux_arm64.tar.gz) |
| Windows | [windows_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_windows_amd64.zip) | [windows_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.9/skill-checker_v0.1.0-beta.9_windows_arm64.zip) |

#### macOS and Linux

Open a terminal in the download directory. This example uses Apple Silicon. For another platform, set `file` to the exact archive name you downloaded. The commands verify the checksum before installing to `~/.local/bin`.

```sh
(
  set -eu
  file=skill-checker_v0.1.0-beta.9_darwin_arm64.tar.gz
  expected=$(awk -v file="$file" '$2 == file { print $1 }' SHA256SUMS)
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "$file")
  else
    actual=$(shasum -a 256 "$file")
  fi
  if [ "$expected" != "${actual%% *}" ]; then
    echo "Missing or mismatched SHA-256 checksum" >&2
    exit 1
  fi
  tar -xzf "$file" skill-checker
  mkdir -p "$HOME/.local/bin"
  install -m 755 skill-checker "$HOME/.local/bin/skill-checker"
) && export PATH="$HOME/.local/bin:$PATH" && skill-checker --version
```

Add the `export` line to your shell profile if that directory is missing from `PATH` in new terminals.

#### Windows (PowerShell)

Open PowerShell in the download directory. For ARM64, change `windows_amd64` to `windows_arm64`.

```powershell
$file = 'skill-checker_v0.1.0-beta.9_windows_amd64.zip'
$entry = @(Get-Content SHA256SUMS | Where-Object { ($_ -split '\s+')[1] -eq $file })
if ($entry.Count -ne 1 -or (Get-FileHash $file -Algorithm SHA256).Hash -ne ($entry[0] -split '\s+')[0]) {
    throw 'Missing or mismatched SHA-256 checksum'
}
$bin = Join-Path $env:LOCALAPPDATA 'SkillChecker\v0.1.0-beta.9'
Expand-Archive -LiteralPath $file -DestinationPath $bin -ErrorAction Stop
$env:Path = "$bin;$env:Path"
skill-checker --version
```

Add the directory stored in `$bin` to your user `Path` for future sessions.

### Build from source

Run from the repository root. Use `./target/release/skill-checker` in the examples below when running the local build.

```sh
cargo build --locked --release
./target/release/skill-checker --version
```

## Configuration

Use `--level 0` through `--level 3` to [promote warnings to errors](docs/configuration.md#analysis-levels-in-beta8). The default is 0. See the [Go and Rust comparison](docs/beta8-results.md) for examples.

The CLI uses the `standard` profile and fails on errors by default. Pass `--config` to load a [local YAML policy](docs/configuration.md) for shared resources, severity levels or exceptions. When upgrading from beta 2, [add fingerprints to existing suppressions](docs/configuration.md#migrating-exceptions-from-beta-2).

The checker follows links to shared `.inc` instructions. If a dispatcher selects a file at runtime, use [`instruction-links`](docs/configuration.md#shared-instruction-files-beta-7) to connect the skill, shared instructions and agent documents explicitly.

## Quick start

From a repository with a `skills/` catalog, run `skill-checker check skills/`. Without a policy, each input directory establishes its own scan boundary. To try the [sample skill](testdata/good/SKILL.md) from a checkout of Skill Checker, run the following command at the repository root.

```sh
skill-checker check testdata/good
```

```json
{"complete":true,"summary":{"skills":1,"errors":0,"warnings":0,"info":0,"suppressed":0}}
```

## Distribution review

Use the [distribution review guide](docs/distribution-review.md) to choose a host profile, configure estimated token budgets and interpret script findings. Export the graph as JSON, Mermaid or DOT, or list the skills affected by a changed file.

```sh
skill-checker check --profile claude-code --format json skills/
skill-checker graph --format mermaid skills/
skill-checker graph --changed shared/guide.md skills/
```

See the [labeled public benchmark](docs/popular-skills.md#labeled-package-runner-benchmark) for measurement scope and limitations.

## What it does

The checker validates frontmatter, detects nested skills and follows local references. A nested `SKILL.md` triggers a layout warning and stays outside the independent skill count. The `claude-code` profile recognizes invocation flags, fork context, hooks and tool lists. The `codex` profile checks optional `agents/openai.yaml` metadata, icon paths and tool declarations.

### Output for AI agents

`check` writes compact JSON to stdout by default and diagnostics to stderr. Check `complete` first. An incomplete report includes a `reason`. The compact report groups findings by rule and status, with errors first. Each message maps file paths to rows of `[line, column, fingerprint]`. Zero means an unknown position. Suppressed findings include the reason as a fourth value.

Pass a fingerprint from a row to `explain` with the same paths, profile, mode and configuration. It rescans the input and returns the observed and expected state, candidate files, related tests and a suggested fix. Review that evidence, edit the files and rerun the original check. The CLI never applies fixes.

For example, from the [pinned agent-browser checkout](https://github.com/vercel-labs/agent-browser/tree/335ab46ba904ae5f899f7024edbcd93d2464e705), the standard profile flags the extra `hidden` field on line 5. Options precede the fingerprint.

```sh
skill-checker check --mode skill skills/agent-browser
skill-checker explain --mode skill b2e86d50 skills/agent-browser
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
skill-checker rules explain SPEC_NAME
skill-checker --help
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
