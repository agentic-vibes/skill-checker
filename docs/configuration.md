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
  - id: SEC_SECRET_PATTERN
    path: skills/demo/SKILL.md
    line: 12
    reason: Known dummy credential in the public example.
```

Only version 1 is supported. All other top-level keys are optional. CLI profile and threshold override YAML, then built-in defaults apply. Configuration errors exit 2. Unknown keys and rule IDs, colliding IDs, invalid levels and downgrading spec rules are errors.

- `profile` selects standard, claude-code or codex. `fail-on` accepts error or warning. Levels are error, warning or info.
- `reference-aliases` maps up to 64 literal prefixes ending in / to local directories. The longest matching prefix wins. Prefixes such as `'<tools>/': scripts/` resolve before dynamic path checks. Variables or globs in the remaining suffix are still unverifiable. Use forward slashes. Markdown destinations and inline alias tokens such as `@handbook/setup.md` resolve from the config directory. Ordinary Markdown links resolve from the document. Explicit script invocations like `bash scripts/check.sh` resolve from the enclosing skill. Shared paths must stay within the authorized root. No guessed rewrites.
- `follow-skills: false` checks the existence of linked SKILL.md files but leaves their contents for independent discovery. By default they participate in graph traversal.
- `exclude` replaces discovery and orphan-walk defaults. Use up to 128 doublestar globs of at most 512 bytes, without brace expansion. Explicit links are still checked. Hidden skill roots remain discoverable.
- `rules` accepts a severity and/or a positive integer max. Only the three maxima shown above exist. Body warnings start at the configured value. Reference chains warn beyond their configured depth. Estimated tokens are advisory by default.
- Up to 128 custom rules use unique IDs matching `^[A-Z][A-Z0-9_]{2,63}$` outside the SPEC_ namespace and all built-in IDs. All six fields shown are required. The target is body. Match is required or forbidden. Patterns are nonempty, case-sensitive substrings after CRLF normalization. No templates, commands or executable callbacks.
- Suppressions match ID, exact report path and line (0 for an unlocated finding). A nonblank reason is mandatory. Matching findings stay visible in JSON with `suppressionReason` and in the suppressed count. Review exceptions when source lines move. Suppressions never clear an incomplete result.

## Resource and trust boundaries

The example shows the defaults. Depth covers directory and graph recursion (1–128). Files bounds both enumerated entries and file reads separately (1–100000). Bytes limits each text input (1–8388608). Other ceilings include 128 MiB of cumulative reads, two million visited links and 100000 findings. Limit exhaustion yields incomplete output. YAML policy restricts documents to 64 KiB, unique text keys, nesting up to 20 and no custom tags, aliases or anchors. Invalid syntax and unsupported YAML forms in skills are format findings.

The scanner uses Go os.Root, rejects symlinks under that root, blocks absolute reference paths, traversal outside the boundary, special files and .env-prefixed components. Review immutable local snapshots. Do not mount untrusted devices or sensitive files under a scan root. Hard links, mount boundaries and concurrent filesystem changes are outside the threat model. The scanner follows Markdown and reads linked text in .md, .markdown, .txt, .py, .js, .ts, .sh, .yaml, .yml, .json, .rb, .go and .php files. Other linked assets get existence checks. Unreferenced scripts are never executed or imported.

Secret detection covers selected token shapes only. Reports mask those shapes and sanitize control characters. Keep reports private when paths or policy messages are sensitive. Static warnings can describe documentation, negative examples or generated resources. Review them before adopting a stricter threshold.
