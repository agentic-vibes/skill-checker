# Skill Checker

[![MIT Licensed](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE)
![CI](https://github.com/agentic-vibes/skill-checker/workflows/CI/badge.svg)

Skill Checker is a read-only static analyzer for Agent Skills. It checks catalog structure, validates `SKILL.md` metadata, follows local references and flags duplicate names. Checks run offline without executing scripts or calling a model.

## Install with a package manager

On Debian and Ubuntu, install the standalone package below. The project also maintains its own [Homebrew formula](Formula/skill-checker.rb) and [Scoop manifest](bucket/skill-checker.json). Both currently install **v0.1.0-beta.4** from GitHub Releases and verify the archive against a pinned SHA-256 checksum. Review the project source before adding it. These packages are outside Homebrew Core and Scoop Main.

### Debian and Ubuntu with apt-get

Run these commands in an empty directory with `curl` installed. They select [AMD64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_linux_amd64.deb) or [ARM64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_linux_arm64.deb) and check the package against [SHA256SUMS.deb](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/SHA256SUMS.deb) before installation.

```sh
(
  set -eu
  tag=v0.1.0-beta.4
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

```sh
brew tap agentic-vibes/skill-checker https://github.com/agentic-vibes/skill-checker.git
brew install agentic-vibes/skill-checker/skill-checker
skill-checker --version
```

To upgrade an existing installation, run `brew update` followed by `brew upgrade agentic-vibes/skill-checker/skill-checker`.

### Scoop on Windows

```powershell
scoop bucket add agentic-vibes https://github.com/agentic-vibes/skill-checker.git
scoop install agentic-vibes/skill-checker
skill-checker --version
```

To upgrade an existing installation, run `scoop update` followed by `scoop update skill-checker`.

## Install from GitHub Releases

The [v0.1.0-beta.4 pre-release](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.4) includes standalone binaries. You can run them without Go.

Download [SHA256SUMS](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/SHA256SUMS) and **one archive** into an empty directory. Choose ARM64 for Apple Silicon and x86-64 for Intel Macs. The binaries are unsigned and the macOS builds are not notarized.

| Platform | x86-64 (AMD64) | ARM64 |
| --- | --- | --- |
| macOS | [darwin_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_darwin_amd64.tar.gz) | [darwin_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_darwin_arm64.tar.gz) |
| Linux | [linux_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_linux_amd64.tar.gz) | [linux_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_linux_arm64.tar.gz) |
| Windows | [windows_amd64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_windows_amd64.zip) | [windows_arm64](https://github.com/agentic-vibes/skill-checker/releases/download/v0.1.0-beta.4/skill-checker_v0.1.0-beta.4_windows_arm64.zip) |

### macOS and Linux

Open a terminal in the download directory. This example uses Apple Silicon. For another platform, set `file` to the exact archive name you downloaded. The commands verify the checksum before installing to `~/.local/bin`.

```sh
(
  set -eu
  file=skill-checker_v0.1.0-beta.4_darwin_arm64.tar.gz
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
$file = 'skill-checker_v0.1.0-beta.4_windows_amd64.zip'
$entry = @(Get-Content SHA256SUMS | Where-Object { ($_ -split '\s+')[1] -eq $file })
if ($entry.Count -ne 1 -or (Get-FileHash $file -Algorithm SHA256).Hash -ne ($entry[0] -split '\s+')[0]) {
    throw 'Missing or mismatched SHA-256 checksum'
}
$bin = Join-Path $env:LOCALAPPDATA 'SkillChecker\v0.1.0-beta.4'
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

In **v0.1.0-beta.4**, `check` prints compact JSON by default. If your scripts parse the previous output, pass `--format text`. From a repository checkout, try the sample skill with the installed CLI.

```sh
skill-checker check --format agent testdata/good
```

```json
{"complete":true,"summary":{"skills":1,"errors":0,"warnings":0,"info":0,"suppressed":0}}
```

Check `complete` first. An incomplete report includes a `reason`. The compact report groups findings by rule and status, with errors first. Each message maps file paths to rows of `[line, column, fingerprint]`. Zero means an unknown position. Suppressed findings include the reason as a fourth value.

### Explain a finding

Start with the compact report. Pass a fingerprint from a row to `explain` for one diagnosis. Use the same input paths, profile, mode and configuration. If you omit the paths, `explain` scans the current directory. These examples assume a catalog under `skills/` and use an illustrative fingerprint.

```sh
skill-checker check skills/
skill-checker explain 79d50f08 skills/
skill-checker check --format agent --verbose skills/
```

The explanation includes the observed and expected state, candidate files, related test locations, a suggested fix, confidence, a verification step and the full fingerprint. Review the evidence before editing. Rerun the same check and the relevant project tests after the change. The CLI never applies fixes.

Use `--verbose` for detailed findings across the entire scan, `--format json` for the full metrics report, `--format text` for the previous display or `--format github` for annotations. The composite action retains GitHub annotations by default. See [diagnostic fields and search limits](docs/rules.md#agent-diagnostics).

## Configuration

**Upgrading from beta 2?** Existing suppressions require a [finding fingerprint](docs/configuration.md#migrating-exceptions-from-beta-2).

No configuration file is required. The default `standard` profile checks the six portable frontmatter fields. Use `--config` to load a local YAML policy for shared resources, custom rules or exceptions.

## Quick start

For the GitHub release, confirm that `skill-checker --version` prints `skill-checker 0.1.0-beta.4`. From your project root, check a catalog by pointing the CLI at its directory.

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

A nested `SKILL.md` triggers a layout warning and stays outside the independent skill count. Each additional input path starts a separate scope.

## What it does

The `claude-code` profile recognizes invocation flags, fork context, hooks and tool lists. The `codex` profile checks optional `agents/openai.yaml` metadata, icon paths and tool declarations.

Use `--format github` for workflow annotations or `--format json` for a machine-readable report on stdout. In JSON, check `complete` before interpreting `summary` and `findings`. Process diagnostics go to stderr.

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

The [offline regression fixtures](testdata/regressions/README.md) include failing and corrected skills from seven catalog scenarios.

```sh
go test ./...
go test -race ./...
```

## License

Skill Checker is available under the [MIT license](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES) for dependency licenses.
