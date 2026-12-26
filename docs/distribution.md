# Distribution

Use the [project installer](../README.md#installation) from a reviewed checkout. The installer downloads one archive and checks its SHA-256 against the digest committed in the project before extracting it. It verifies the executable version in a temporary directory before moving it into `.tools/`. Scans work offline. The binaries are unsigned and have no macOS notarization.

## Archives

Use `cargo run --locked --manifest-path xtask/Cargo.toml -- --native --out dist` to package the host build. Use `--target TRIPLE` in place of `--native` for a target with its Rust standard library, C compiler and linker installed. The manual CI workflow builds six targets separately, cross-compiles macOS on Linux with cargo-zigbuild, then runs `cargo run --locked --manifest-path xtask/Cargo.toml -- --assemble` over the collected archives in dist. Each archive contains the executable and a LICENSE including dependency notices. The workflow retains dry artifacts only. No job creates tags, releases or external registry entries.

Assembly produces SHA256SUMS and install-skill-checker.sh alongside the six archives. The native test build generates a single-platform installer for testing only. Run `bash scripts/test-action.sh` with the runner OS and architecture set to test both installers against local fixtures.

Use the exact version without a leading `v` for new release tags and archive names. For a new release, update Cargo.toml, lockfiles, examples and test versions. Review the assembled script and compare its pins to the six archives with `cd dist && sha256sum -c SHA256SUMS`. Publish the archives, checksum file and installer together. After release checks pass, compare the published hashes with the build manifest and copy the reviewed installer to scripts/ in a separate commit. Use the installer from the release assets for a specific tag. The script in the tagged source tree is the template from the preceding release. The [current project installer](../scripts/install-skill-checker.sh) in main is updated after publication.

## GitHub Actions

For repositories that commit the installer, run these steps after checkout on a fresh Linux runner:

```yaml
- run: sh install-skill-checker.sh
- run: ./.tools/skill-checker check --format github skills/
```

The [release installation workflow](../.github/workflows/release-install.yml) runs on publication of stable releases and pre-releases. Attach all archives and SHA256SUMS to the draft before publishing. Four native Linux and Windows runners cover AMD64 and ARM64. Each downloads the published assets, verifies the archive, installs the CLI and checks its path, version and sample skill. To repeat the checks, run the workflow manually with a published tag such as `0.1.0`.

Pin the action to the reviewed release commit from the canonical repository. The action commit pins the installer code. The required version pins the archive. No floating latest version is accepted. See [GitHub guidance](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions).

```yaml
- uses: agentic-vibes/skill-checker@58b02810155369368c85cba49faa32a4c1d2a9f0
  with:
    version: 0.1.0
    path: skills/
    config: skill-checker.yaml
    profile: standard
    format: github
    fail-on: error
```

Only version and path are required. The installer uses runner Bash, curl, a SHA-256 utility and tar or PowerShell Expand-Archive. It downloads the manifest and a single canonical artifact, checks the digest and embedded version, then runs the offline checker. The matrix tests the installer script with local downloads, corruption and invalid version cases.

With the reviewed binary already installed in the project, this step needs no downloads.

```yaml
- shell: bash
  run: |
    test "$(./.tools/skill-checker --version)" = "skill-checker 0.1.0"
    ./.tools/skill-checker check --format github --config skill-checker.yaml skills/
```
