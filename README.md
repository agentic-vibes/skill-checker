# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
![CI](https://github.com/agentic-vibes/skill-checker/workflows/CI/badge.svg)

Skill Checker is a read-only CLI for developers who maintain Agent Skills. It checks `SKILL.md` metadata, follows local references and flags duplicate skill names before you share a catalog or run it in CI. Checks run offline without executing scripts or calling a model.

## Install with a package manager

The project maintains its own [Homebrew formula](Formula/skill-checker.rb) and [Scoop manifest](bucket/skill-checker.json). Both currently install **v0.1.0-beta.3** from GitHub Releases and verify the archive against a pinned SHA-256 checksum. Review the project source before adding it. These packages are outside Homebrew Core and Scoop Main.

### Homebrew on macOS and Linux

```sh
brew tap agentic-vibes/skill-checker https://github.com/agentic-vibes/skill-checker.git
brew install agentic-vibes/skill-checker/skill-checker
skill-checker --version
```

### Scoop on Windows

```powershell
scoop bucket add agentic-vibes https://github.com/agentic-vibes/skill-checker.git
scoop install agentic-vibes/skill-checker
skill-checker --version
```

## Install from GitHub Releases

The [v0.1.0-beta.3 pre-release](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.3) includes standalone binaries. You can run them without Go.

Download [SHA256SUMS](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/SHA256SUMS) and **one archive** into an empty directory. Choose ARM64 for Apple Silicon and x86-64 for Intel Macs. The binaries are unsigned and the macOS builds are not notarized.

| Platform | x86-64 (AMD64) | ARM64 |
| --- | --- | --- |
| macOS | [darwin_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_darwin_amd64.tar.gz) | [darwin_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_darwin_arm64.tar.gz) |
| Linux | [linux_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_linux_amd64.tar.gz) | [linux_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_linux_arm64.tar.gz) |
| Windows | [windows_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_windows_amd64.zip) | [windows_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.3/skill-checker_v0.1.0-beta.3_windows_arm64.zip) |

### macOS and Linux

Open a terminal in the download directory. This example uses Apple Silicon. For another platform, set `file` to the exact archive name you downloaded. The commands verify the checksum before installing to `~/.local/bin`.

```sh
(
  set -eu
  file=skill-checker_v0.1.0-beta.3_darwin_arm64.tar.gz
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

### Windows (PowerShell)

Open PowerShell in the download directory. For ARM64, change `windows_amd64` to `windows_arm64`.

```powershell
$file = 'skill-checker_v0.1.0-beta.3_windows_amd64.zip'
$entry = @(Get-Content SHA256SUMS | Where-Object { ($_ -split '\s+')[1] -eq $file })
if ($entry.Count -ne 1 -or (Get-FileHash $file -Algorithm SHA256).Hash -ne ($entry[0] -split '\s+')[0]) {
    throw 'Missing or mismatched SHA-256 checksum'
}
$bin = Join-Path $env:LOCALAPPDATA 'SkillChecker\v0.1.0-beta.3'
Expand-Archive -LiteralPath $file -DestinationPath $bin -ErrorAction Stop
$env:Path = "$bin;$env:Path"
skill-checker --version
```

Add the directory printed by `$bin` to your user `Path` for future sessions.

### Build from source

With Go 1.27.5, run these commands from the repository root. Use `./skill-checker` in the examples below when running the local build.

```sh
go build -o skill-checker ./cmd/skill-checker
./skill-checker --version
```

## Output for AI agents

Build from `main` for the **0.1.0-beta.4-dev** CLI. Its default `check` output is compact JSON. The published beta 3 packages still default to text.

```sh
./skill-checker check --format agent testdata/good
```

```json
{"complete":true,"summary":{"skills":1,"errors":0,"warnings":0,"info":0,"suppressed":0}}
```

Check `complete` first. An incomplete report includes a `reason`. When findings exist, `groups` lists errors first, then warnings and info. Each group gives the rule, status and suggested fix once. Each entry in `matches` maps a message to `files`, where each path has rows of `[line, column]`. Zero means unknown. A third value gives the suppression reason when present. Repeated rows represent separate findings.

Use `--verbose` for categories and sources, `--format json` for fingerprints and token metrics, `--format text` for the previous display or `--format github` for annotations. The composite action retains GitHub annotations by default.

## Configuration

**Upgrading from beta 2?** Existing suppressions require a [finding fingerprint](docs/configuration.md#migrating-exceptions-from-beta-2).

No configuration file is required. The default `standard` profile checks the six portable frontmatter fields. Use `--config` to load a local YAML policy for shared resources, custom rules or exceptions.

## Quick start

For the GitHub release, confirm that `skill-checker --version` prints `skill-checker 0.1.0-beta.3`. From your project root, check a catalog by pointing the CLI at its directory.

```sh
skill-checker check skills/
```

To try the [sample skill](testdata/good/SKILL.md) from a checkout of this repository, run the following command from the repository root.

```sh
skill-checker check testdata/good
```

Expect one skill, zero findings and an exit code of `0`. To inspect the structured report for the same skill, pass the file directly.

```sh
skill-checker check --format json testdata/good/SKILL.md
```

Discovery stops at each skill boundary. Each additional path starts a separate scope.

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

The [offline regression fixtures](testdata/regressions/README.md) include failing and corrected skills from seven catalog scenarios.

```sh
go test ./...
go test -race ./...
```

## License

Skill Checker is available under the [MIT license](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES) for dependency licenses.
