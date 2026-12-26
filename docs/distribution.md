# Distribution

The [beta 7 pre-release](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.7) includes six archives with SHA256SUMS and two Debian packages with SHA256SUMS.deb. Replace version pins deliberately and review the diff, manifest and action commit together.

## Archives

Use `cargo run --locked --manifest-path xtask/Cargo.toml -- --native --out dist` to package the host build. Use `--target TRIPLE` in place of `--native` for a target with its Rust standard library, C compiler and linker installed. The manual CI workflow builds six targets separately, cross-compiles macOS on Linux with cargo-zigbuild, then runs `cargo run --locked --manifest-path xtask/Cargo.toml -- --assemble` over the collected archives in dist. Each archive contains the executable and a LICENSE including dependency notices. The workflow retains dry artifacts only. No job creates tags, releases or external registry entries.

On macOS or Linux, obtain SHA256SUMS and the corresponding archive from the same reviewed [release](https://github.com/agentic-vibes/skill-checker/releases). Check the checksum before extracting. Example for Apple Silicon, using an existing user bin directory on PATH:

```sh
set -eu
file=skill-checker_v0.1.0-beta.7_darwin_arm64.tar.gz
awk -v file="$file" '$2 == file { print }' SHA256SUMS | shasum -a 256 -c -
tar xzf "$file" skill-checker
install -m 755 skill-checker "$HOME/.local/bin/skill-checker"
skill-checker --version
```

Use darwin_amd64 for Intel Macs and linux_amd64 or linux_arm64 for Linux. Linux can use `sha256sum -c -`. For Windows PowerShell, select windows_amd64 or windows_arm64.

```powershell
$file = 'skill-checker_v0.1.0-beta.7_windows_amd64.zip'
$entries = @(Get-Content SHA256SUMS | Where-Object { ($_ -split '\s+')[1] -eq $file })
if ($entries.Count -ne 1 -or (Get-FileHash $file -Algorithm SHA256).Hash -ne ($entries[0] -split '\s+')[0]) { throw 'Checksum mismatch' }
Expand-Archive -Path $file -DestinationPath .\verified
.\verified\skill-checker.exe --version
```

Put the verified exe on PATH. The manifest detects corrupt downloads. A compromised distribution account could replace both files. Verify provenance separately before deployment. The beta binaries are unsigned and have no macOS notarization.

## Debian packages

The manual CI archive job builds both .deb files from the verified Linux archives. To reproduce that step on Ubuntu after running the Rust builder, use the following commands.

```sh
bash scripts/build-deb.sh v0.1.0-beta.7 amd64
bash scripts/build-deb.sh v0.1.0-beta.7 arm64
(cd dist && sha256sum -- skill-checker_*.deb > SHA256SUMS.deb)
```

Attach the two .deb files and SHA256SUMS.deb alongside the six archives and SHA256SUMS before publishing. The CLI keeps its original version. Debian uses `0.1.0~beta.7` so a stable version takes precedence. The packages contain the CLI and license notices and install no repository keys or upgrade services.

The [Debian workflow](../.github/workflows/debian.yml) verifies package metadata, checks the checksum, installs with apt-get and checks the sample on native AMD64 and ARM64 runners after publication. A manual run takes a published tag. Enable `build` only to prepare tested package artifacts from an existing release's Linux tarballs. That mode does not change the release.

## Package managers

The repository doubles as a [Homebrew tap](https://docs.brew.sh/Taps) and a [Scoop bucket](https://github.com/ScoopInstaller/Scoop/wiki/Buckets). See the [installation commands](../README.md#install-with-a-package-manager). Homebrew installs a formula on macOS and Linux. Scoop installs the Windows executable. Both select the published archive by CPU and pin its SHA-256 digest.

For a new version, update the version in Cargo.toml, examples and installer tests together. Run the manual CI workflow on the release revision. The two generated manifests stay in dist until the release is available. Once the release installation checks pass, compare the published SHA256SUMS with the build manifest, review the URLs and hashes, then update the package sources in a separate commit.

```sh
cp dist/skill-checker.rb Formula/skill-checker.rb
cp dist/skill-checker.json bucket/skill-checker.json
git diff -- Formula/skill-checker.rb bucket/skill-checker.json
```

To upgrade an existing installation, use `brew update` followed by `brew upgrade agentic-vibes/skill-checker/skill-checker`, or `scoop update` followed by `scoop update skill-checker`.

## GitHub Actions

Changes to the formula or bucket manifest trigger the corresponding [Homebrew](../.github/workflows/homebrew.yml) or [Scoop](../.github/workflows/scoop.yml) installation tests on pull requests and pushes to main. Each workflow also runs when its own YAML changes and supports manual runs. The tests use the checked-out manifest and download the archive it specifies. Homebrew runs on Linux AMD64. Scoop runs on Windows AMD64 and ARM64. Each installation must report the expected version and successfully check testdata/good.

The [release installation workflow](../.github/workflows/release-install.yml) runs on publication of stable releases and pre-releases. Attach all archives and SHA256SUMS to the draft before publishing. Four native Linux and Windows runners cover AMD64 and ARM64. Each downloads the published assets, verifies the archive, installs the CLI and checks its path, version and sample skill. To repeat the checks, run the workflow manually with a published tag such as `v0.1.0-beta.7`.

Pin the action to the reviewed release commit from the canonical repository. The action commit pins the installer code. The required version pins the archive. No floating latest version is accepted. See [GitHub guidance](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions).

```yaml
- uses: agentic-vibes/skill-checker@4be07918c6adbf3b63fefc285323d2278a22771a
  with:
    version: v0.1.0-beta.7
    path: skills/
    config: skill-checker.yaml
    profile: standard
    format: github
    fail-on: error
```

Only version and path are required. The installer uses runner Bash, curl, a SHA-256 utility and tar or PowerShell Expand-Archive. It downloads the manifest and a single canonical artifact, checks the digest and embedded version, then runs the offline checker. The matrix tests the installer script with local downloads, corruption and invalid version cases.

With the reviewed binary already on PATH, this step needs no downloads.

```yaml
- shell: bash
  run: |
    test "$(skill-checker --version)" = "skill-checker 0.1.0-beta.7"
    skill-checker check --format github --config skill-checker.yaml skills/
```
