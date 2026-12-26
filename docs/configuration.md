# Local policy v1

The CLI reads only an explicit `--config FILE`. The directory containing FILE is the authorized root for all inputs and aliases. Input arguments themselves resolve from the working directory. Without a config, each explicit directory (or the parent of an explicit SKILL.md) is its own boundary. Output paths then include the root basename. With config they are relative to its directory. Run from the repository root with a config there for repository-relative annotations.

```yaml
version: 1
profile: standard
fail-on: error
follow-skills: true
limits:
  depth: 32
  files: 20000
  bytes: 2097152
exclude: ['**/.git/**', '**/node_modules/**', '**/vendor/**']
reference-aliases:
  '@handbook/': docs/
rules:
  QUALITY_BODY_LINES: {severity: warning, max: 500}
  QUALITY_BODY_TOKENS: {severity: warning, max: 5000}
  REF_DEPTH: {max: 3}
  RESOURCE_ORPHAN: {severity: info}
custom-rules:
  - id: TEAM_WORKFLOW
    target: body
    match: required
    pattern: '## Workflow'
    severity: warning
    message: Include the workflow heading.
suppress:
  - id: REF_MISSING
    path: skills/repository-maintenance/templates/maintenance-agent.md
    line: 3
    fingerprint: 677addfacd657f16b37ebb8fc78c33ac422ad2914322947983bb9cfc65688904
    reason: scripts/package.py generates maintenance.json beside the guide.
```

Only version 1 is supported. All other top-level keys are optional. CLI profile and threshold override YAML, then built-in defaults apply. Configuration errors exit 2. Unknown keys and rule IDs, colliding IDs, invalid levels and downgrading spec rules are errors.

- `profile` selects standard, claude-code, codex, github-copilot, cursor, opencode or antigravity. `fail-on` accepts error or warning. Levels are error, warning or info.
- `reference-aliases` maps up to 64 literal prefixes ending in / to local directories. The longest matching prefix wins. Prefixes such as `'<tools>/': scripts/` resolve before dynamic path checks. Variables or globs in the remaining suffix are still unverifiable. Use forward slashes. Markdown destinations and inline alias tokens such as `@handbook/setup.md` resolve from the config directory. Ordinary Markdown links resolve from the document. Explicit script invocations like `bash scripts/check.sh` resolve from the enclosing skill. Shared paths must stay within the authorized root. No guessed rewrites.
- `follow-skills: false` checks the existence of linked SKILL.md files but leaves their contents for independent discovery. By default they participate in graph traversal.
- `exclude` replaces discovery and orphan-walk defaults. Use up to 128 doublestar globs of at most 512 bytes, without brace expansion. Explicit links are still checked. Hidden skill roots remain discoverable.
- `rules` accepts a severity and/or a positive integer max. See [estimated budgets](distribution-review.md#estimated-budgets) for additional token and character thresholds. Body warnings start at the configured value. Reference chains warn beyond their configured depth. Estimated tokens are advisory by default.
- Up to 128 custom rules use unique IDs matching `^[A-Z][A-Z0-9_]{2,63}$` outside the SPEC_ namespace and all built-in IDs. All six fields shown are required. The target is body. Match is required or forbidden. Patterns are nonempty, case-sensitive substrings after CRLF normalization. No templates, commands or executable callbacks.
- Suppressions require an ID, exact report path, line (0 for an unlocated finding), unique fingerprint and nonblank reason. Matching findings stay visible in JSON with `suppressionReason` and in the suppressed count. Suppressions never clear an incomplete result.

## Shared instruction files (beta 7)

A reachable Markdown link to a `.inc` file is followed automatically. For a runtime dispatcher that selects a document by name, declare the missing edges explicitly in the policy.

```yaml
version: 1
instruction-links:
  skills/review/SKILL.md: [commands/review.inc]
  commands/review.inc: [agents/reviewer.md]
```

Both sides use literal, forward-slash paths relative to the policy directory. The allowed extensions are `.md`, `.markdown` and `.inc`. Use at most 256 edges in total. Aliases, glob patterns, parent traversal and substitutions are unsupported. An edge is followed only when its source is reached. The normal file, symlink, cycle, follow-skills and depth checks apply. Missing targets are reported on the source at line 0. No dispatcher is executed. A reachable file may still be the wrong document for the task.

## Migrating exceptions from beta 2

Remove the `suppress` block from a working copy of the policy in the same directory. Run the same check with `--format json`. Review the target of each exception, then copy its `fingerprint` from `findings` into the corresponding entry. The example uses the pilot's generated file. Missing, malformed or duplicate fingerprints produce exit 2.

A fingerprint is a lowercase SHA-256 digest of the rule, report location, diagnostic detail, reference identity and source digest when available. It distinguishes different targets on one line. An edit anywhere in a scanned source file can invalidate its exceptions, even if the line number stays the same. CRLF and LF are equivalent. A well-formed stale fingerprint leaves the finding active.

## Shared files outside an input

Run `skill-checker check --config policy.yaml skills` with a repository-root policy containing `version: 1` to authorize repository-relative checks. The checker reports an existing file reached by a direct, unaliased relative link from inside `skills/` to elsewhere in that repository as REF_EXTERNAL (info). It still follows supported file types. A missing file within that policy root produces REF_MISSING. A path outside the policy root or through a symlink produces REF_ESCAPE. Without a policy the input remains the boundary and the checker never probes its parent. Aliases intentionally configured for shared files and inferred imports do not produce REF_EXTERNAL.

## Resource and trust boundaries

The example shows the defaults. Depth covers directory and graph recursion (1–128). Files bounds both enumerated entries and file reads separately (1–100000). Bytes limits each text input (1–8388608). Other ceilings include 128 MiB of cumulative reads, two million visited links and 100000 findings. Limit exhaustion yields incomplete output. YAML policy restricts documents to 64 KiB, unique text keys, nesting up to 20 and no custom tags, aliases or anchors. Invalid syntax and unsupported YAML forms in skills are format findings.

The scanner uses `cap-std` directory handles, rejects symlinks under that root, blocks absolute reference paths, traversal outside the boundary, special files and .env-prefixed components. Review immutable local snapshots. Do not mount untrusted devices or sensitive files under a scan root. Hard links, mount boundaries and concurrent filesystem changes are outside the threat model. The scanner follows Markdown and reads linked text in .md, .markdown, .inc, .txt, .py, .js, .ts, .sh, .yaml, .yml, .json, .rb, .go, .php and .jq files. Other linked assets get existence checks. Unreferenced scripts are never executed or imported.

Secret detection covers selected token shapes only. Reports mask those shapes and sanitize control characters. Keep reports private when paths or policy messages are sensitive. Static warnings can describe documentation, negative examples or generated resources. Review them before adopting a stricter threshold.

## Analysis levels in beta.8

Use the top-level YAML field `level: 1` or pass `--level 1` to `check`. The CLI overrides the policy level. Explicit rule severities take precedence over promotion.

| Level | Warnings promoted to errors |
| --- | --- |
| 0 (default) | None |
| 1 | SEC_TRAP_QUOTING and SEC_LOCK_RECLAIM |
| 2 | All security warnings |
| 3 | All warnings |

`--fail-on warning` changes the exit threshold independently. It preserves the reported severities.
