# Distribution

The beta is a local dry build. The examples below assume the corresponding reviewed version is available. Replace version pins deliberately and review the diff, manifest and action commit together.

## Archives

Run `go run ./scripts` with Go 1.27.5 to build all six targets. The builder uses CGO_ENABLED=0, trimpath, no VCS metadata, an empty build ID and stable archive headers. Each archive contains the executable and a LICENSE including dependency notices. `go run ./scripts --out another-directory` lets you compare manifests. The workflow_dispatch job retains dry artifacts only. No job creates tags, releases or external registry entries.

On macOS or Linux, obtain SHA256SUMS and the corresponding archive from the same reviewed [release](https://github.com/agentic-vibes/skill-checker/releases). Check the checksum before extracting. Example for Apple Silicon, using an existing user bin directory on PATH:

```sh
set -eu
file=skill-checker_v0.1.0-beta.3_darwin_arm64.tar.gz
awk -v file="$file" '$2 == file { print }' SHA256SUMS | shasum -a 256 -c -
tar xzf "$file" skill-checker
install -m 755 skill-checker "$HOME/.local/bin/skill-checker"
skill-checker --version
```

Use darwin_amd64 for Intel Macs and linux_amd64 or linux_arm64 for Linux. Linux can use `sha256sum -c -`. For Windows PowerShell, select windows_amd64 or windows_arm64.

```powershell
$file = 'skill-checker_v0.1.0-beta.3_windows_amd64.zip'
$entries = @(Get-Content SHA256SUMS | Where-Object { ($_ -split '\s+')[1] -eq $file })
if ($entries.Count -ne 1 -or (Get-FileHash $file -Algorithm SHA256).Hash -ne ($entries[0] -split '\s+')[0]) { throw 'Checksum mismatch' }
Expand-Archive -Path $file -DestinationPath .\verified
.\verified\skill-checker.exe --version
```

Put the verified exe on PATH. The manifest detects corrupt downloads. A compromised distribution account could replace both files. Verify provenance separately before deployment. Dry binaries are unsigned and have no macOS notarization.

The generated `dist/skill-checker.rb` is a cask candidate for an approved agentic-vibes/tap. After a public release and tap review the intended command is `brew install --cask agentic-vibes/tap/skill-checker`. After tagging, Go users can use `go install github.com/agentic-vibes/skill-checker/cmd/skill-checker@v0.1.0-beta.3`. Update the version constant, examples and installer tests together before a new build.

## GitHub Actions

The [release installation workflow](../.github/workflows/release-install.yml) runs on publication of stable releases and pre-releases. Attach all archives and SHA256SUMS to the draft before publishing. Four native Linux and Windows runners cover AMD64 and ARM64. Each downloads the published assets, verifies the archive, installs the CLI and checks its path, version and sample skill. To repeat the checks, run the workflow manually with a published tag such as `v0.1.0-beta.3`.

After publication, replace the placeholder with a reviewed full 40-character commit from the canonical repository. The action commit pins the installer code. The required version pins the archive. No floating latest version is accepted. See [GitHub guidance](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions).

```yaml
- uses: agentic-vibes/skill-checker@<reviewed-40-character-commit-sha>
  with:
    version: v0.1.0-beta.3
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
    test "$(skill-checker --version)" = "skill-checker 0.1.0-beta.3"
    skill-checker check --format github --config skill-checker.yaml skills/
```
