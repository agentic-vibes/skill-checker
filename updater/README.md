# Agentic Vibes CLI updates

The canonical source is `updater/` in `agentic-vibes/ai-instruction-checker`.
Vendor this directory unchanged in each CLI so a standalone checkout builds
with its own Cargo.lock. Enable the `archives` feature for ZIP or tar.gz releases.
After a change, copy the directory to the other two checkouts, refresh the
lockfiles if necessary and run each project's tests. From the canonical checkout,
verify the copies with `diff -ru updater ../ai-agent-memory/updater` and
`diff -ru updater ../skill-checker/updater`.

Only the explicit update command uses HTTPS. It queries GitHub's latest release
for the compiled package name, requires a stable SemVer tag and compares version
precedence. Release packaging must publish the exact names in `filenames`.
The SHA-256 manifest comes from the same GitHub release. This detects corruption
but trusts the release publisher. The updater never executes an installer.
It stages a verified executable beside the running file, using rename on Unix
and self-replace on Windows. The default tests use offline fixtures.
