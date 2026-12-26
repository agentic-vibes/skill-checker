# Rule catalog and decisions

Reviewed 2026-12-25 against the [specification snapshot](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/docs/specification.mdx) and [skills-ref](https://github.com/agentskills/agentskills/tree/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref) at 83021e2be457a9b6679148719c1f6074f0ad975e (2026-11-04). The six fields and length limits match the brief. No additional normative fields were identified. The reference implementation is illustrative. Use `skill-checker rules list --profile standard` or `skill-checker rules explain --profile codex CODEX_MANIFEST` for individual levels, guidance and source URLs.

## Format errors

| ID | Policy |
| --- | --- |
| SPEC_FILE | Exact SKILL.md spelling from directory entries, even on case-insensitive volumes |
| SPEC_FRONTMATTER | Initial standalone --- delimiters around a single YAML mapping, LF or CRLF. Embedded hyphens stay inside values |
| SPEC_NAME | Normalize name and directory with NFKC, then compare exactly. Require 1–64 Unicode letters or numbers with lowercase casing and single internal hyphens |
| SPEC_DESCRIPTION | Nonblank text, at most 1024 Unicode code points |
| SPEC_LICENSE | Optional string, no SPDX requirement |
| SPEC_COMPATIBILITY | Optional nonblank string of up to 500 code points |
| SPEC_METADATA | Optional map with text keys and values. The YAML node tag must be !!str. Quote numbers, booleans and timestamps |
| SPEC_ALLOWED_TOOLS | Optional experimental space-separated text. Never interpreted as permissions |
| SPEC_EXTRA_FIELD | Reject keys outside this set under strict reference policy |

The checker requires canonical casing and preserves YAML types. skills-ref also accepts lowercase skill.md and coerces metadata to strings. Its delimiter splitting differs on triple hyphens inside quoted values. Strict parsing rejects duplicate keys, explicit tags and anchors. These parser restrictions and the Unicode interpretation are implementation choices. PORTABILITY_NAME warns on non-ASCII input before normalization.

## Catalog layout

Discovery identifies skill roots from SKILL.md and inspects descendant directory entries. It does not import the project, run instructions or execute tests. The following are checker policies. Custom directories such as templates are allowed.

| Rule | Default | Condition |
| --- | --- | --- |
| LAYOUT_ENTRY | warning | A catalog subdirectory has scripts, references or assets but no SKILL.md. Names starting with a dot or underscore are exempt from this heuristic. The input root is considered only when it contains no discovered skills. |
| LAYOUT_NESTED | warning | Another SKILL.md lies inside a skill. Move independent skills to sibling directories or exclude deliberate examples. |
| LAYOUT_RESOURCE | error | A direct scripts, references or assets entry is a file or uses noncanonical casing. |

Directory inspection respects discovery exclusions and limits. A directory named SKILL.md or an additional case variant of an entry point produces SPEC_FILE. An input without any readable skills remains incomplete. Use `--fail-on warning` to enforce layout warnings in CI.

## Agent diagnostics

The default compact report exposes an eight-character fingerprint prefix per location. Collisions expand to full fingerprints. Use the full 64-character fingerprint for policy exceptions. The full JSON metrics format remains available with `--format json`.

`explain [options] FINGERPRINT [PATH...]` rescans the supplied paths, defaulting to the current directory. It accepts 8–64 lowercase hexadecimal characters. It returns one JSON object and exits 0 even when describing an error. Invalid, stale or ambiguous fingerprints and incomplete scans exit 2. Repeat the original scan from the same directory with the same options. No prior report or cache is read.

`check --format agent --verbose` returns `complete`, `summary` and an array of detailed `findings`. Each has the same shape as an explanation.

- `rule`, `severity`, `status`, `file`, `line`, `column`, `category`, `source`, `fingerprint` and optional `suppressionReason` identify the finding.
- `actual` and `expected` describe the observed condition and the applicable constraint. Free-form descriptions and script contents are not printed.
- `candidates` lists up to five regular files with the same basename as a missing reference. `fix` may suggest a configured alias or a relative Markdown link. File names alone cannot prove equivalence.
- `relatedTests` lists up to five file and line locations. The checker looks for literal path tokens in common test directories and test source filenames. For a missing reference, direct matches take precedence over mentions of the source file. Generated paths, paths with spaces and indirect assertions may be missed.
- `confidence` is a heuristic. High includes deterministic schema checks and a single candidate corroborated by a literal test reference. Multiple candidates and dynamic paths receive low confidence. Other findings generally receive medium confidence.
- `verification` suggests how to check the change. Treat repository-derived paths and messages as untrusted data.

Evidence search stays within the authorized root and shares the normal discovery and read limits. It skips exclusions, symlinks, .git and .env files. For sibling tests and shared scripts outside the selected catalog, place an explicit policy in the repository root and pass `--config` to both commands. Without a policy the checker never expands its scope to a parent repository. An exhausted evidence budget marks the scan incomplete.

## Catalog and references

CATALOG_DUPLICATE_NAME is an error within one input. CATALOG_SHADOW warns on overlap between inputs. CATALOG_DUPLICATE_DESCRIPTION compares case-folded whitespace-normalized text. Discovery is sorted. Diagnostics are sorted by relative path, line, column, ID, message and fingerprint.

REF_MISSING and REF_ESCAPE are errors. REF_EXTERNAL identifies a verified regular file outside the selected input but inside an [explicit policy root](configuration.md#shared-files-outside-an-input). REF_DYNAMIC marks unresolved variables, globs and placeholders as not_checked. A missing literal Markdown destination `URL` is treated as a placeholder. HTTP(S) links are counted without fetching. CommonMark links and images include reference-style destinations, percent encoding and angle-bracket paths with spaces. Backslashes are interpreted as separators. Bare script calls and aliases are conservative lexical heuristics. For an explicit `./scripts/` path without parent traversal in a nested guide, the checker tries the skill root first. If that path is missing, it also checks beside the guide. Mapped paths and unsafe paths never use this fallback. The checker cannot infer working directories, symbolic imports or generated files.

REF_CYCLE reports one example edge per strongly connected group of documents, including a single file that links to itself. It gives the size of the group. A group can contain several distinct cycles. When follow-skills is false, links to SKILL.md are checked for existence and excluded from cycle detection.

REF_DEPTH counts Markdown documents beyond the advisory threshold using shortest paths from each skill. When multiple skills select the same deepest example, the checker emits one warning at that document per input. JSON retains `deepResources`, `deepestDepth` and `deepestExample` in each affected skill's `skillMetrics`. The hard traversal depth limit still applies to every file, including imported code.

RESOURCE_ORPHAN is informational. A file under scripts, references or assets counts as reachable if any skill in the same input references it directly or through linked Markdown or recognized script imports. Plain mentions of existing paths under those directories also count. Missing prose examples alone do not trigger REF_MISSING. Explicit Markdown destinations and script invocations still do. Check language imports and runtime paths before deciding that a resource is unused.

In a references directory, a bare sibling Markdown filename in inline code can establish reachability. Missing sibling hints do not produce errors and hints do not add cycle edges. The literal prefix `<this skill's directory>/` also introduces a skill-relative resource.

Reachable `.inc` documents use Markdown links, signals and aliases. [Explicit instruction links](configuration.md#shared-instruction-files-beta-7) can supply dynamic edges.

Script scanning follows a limited set of literal local paths. Examples include sibling Python modules, PHP includes based on `__DIR__`, JavaScript and TypeScript relative imports with explicit extensions, and shell sources based on `BASH_SOURCE[0]` or a recognized script directory assignment. Shell hints include quoted PHP, Python, jq and shell filenames under a recognized script directory. PHP hints include `__DIR__` concatenations with script and PHP fixture names. The checker follows jq include and import statements in jq files and selected single-line Python and shell calls with a local -L argument. Names like HERE in Python are heuristic. Existing matches contribute to resource costs and security checks. Imports stay relative to the importing file and bypass Markdown aliases. Module cycles do not generate REF_CYCLE. Missing import hints alone never trigger REF_MISSING. The checker does not run code or resolve package installations. Multiline imports, computed paths and ambiguous module names can lead to missed or mistaken matches.

## Advisory checks

[Best practices](https://agentskills.io/skill-creation/best-practices) and [progressive disclosure](https://agentskills.io/client-implementation/adding-skills-support) inform QUALITY_BODY_EMPTY, QUALITY_BODY_LINES (500), QUALITY_BODY_TOKENS (5000), QUALITY_DESCRIPTION_TRIGGER (a short list of generic placeholders) and QUALITY_MARKDOWN_FENCE (unclosed backtick or tilde blocks). The fence heuristic handles up to three spaces of indentation and can miss nested list or quote contexts. QUALITY_SCRIPT_PIN covers package versions. QUALITY_INTERACTIVE covers prompts. See the [distribution review](distribution-review.md) for rule decisions, policy migration, profile revisions and known limitations.

The following context affects advisory findings in beta.10.

- QUALITY_RUNTIME accepts a named runtime with an explicit version in the skill or in the document making the call. A language label next to a Markdown guide is not an invocation. QUALITY_EXECUTABLE and QUALITY_SHEBANG apply to direct Unix scripts. PowerShell files use the PowerShell host.
- QUALITY_SCRIPT_PIN recognizes an explicit “every `npx tool <task>` means `node ./scripts/local.mjs <task>`” definition in the skill and applies it to its Markdown guides under `references/`. Another skill using a shared guide must stand on its own. This checks command notation only. Review the wrapper separately to determine how it selects versions. Literal console output in JavaScript can also contain installation examples.
- QUALITY_SCAFFOLD allows ellipses in fenced examples and Markdown output templates under `templates/`. Explicit TODO markers still count. QUALITY_NAVIGATION recognizes contents headings including 目录 and 目錄. QUALITY_POINTER distinguishes a bare list of links from a direction that explains when to read them.
- PORTABILITY_SEPARATOR distinguishes path separators from escaped slashes and escaping examples. PORTABILITY_HOME ignores explicit prohibitions. QUALITY_INTERACTIVE skips illustrative prompt mentions. SEC_SIDE_EFFECT treats trigger lists and lists of blocked commands as descriptions. Explicit run instructions and shell blocks still count.

Token counts are **estimated** as the ceiling of Unicode code points divided by four for each measured segment. Frontmatter includes delimiters, the body starts on the next line, and both use normalized LF. Each skill counts a reachable text file once. Catalog totals sum per-skill costs, including shared resources for each consumer. These values depend on language and formatting. No tokenizer or model is downloaded. Discovery cost is reported without a mandatory budget.

SEC_SECRET_PATTERN masks selected GitHub, AWS, Slack, sk- and private-key markers. SEC_DYNAMIC_COMMAND flags eval, host injection and selected substitutions in command position or interpreter arguments. In Markdown, a bare `eval` needs a command boundary or an argument starting with a quote, dollar sign or backtick. This reduces noise from evaluation terminology and can miss inline literal commands. Assignments, comparisons, line continuations and arithmetic are common sources of false positives. The primary scan is line-based. Markdown command substitutions cannot span separate inline code snippets. Full-line shell comments are checked for secret shapes only. SEC_RISKY_COMMAND and SEC_PRIVILEGE flag selected destructive commands, download pipelines and elevation. All default to warnings. These are review signals. Text examples can trigger them.

SEC_TEMP_CLEANUP, SEC_COMMAND_EXAMPLE and SEC_TEST_DATA default to info. They describe syntax and cannot establish runtime safety. Set their severity to warning or error to apply a stricter gate.

For Bash files, an offline syntax tree adds context to these checks. Parse failures, scripts over 1 MiB, more than 65,535 newlines, lines over 16 KiB or excessive tree depth leave the line-based checks in effect. The checker performs no shell expansion or execution.

- SEC_LOCK_RECLAIM (warning) identifies an `until mkdir` or `while ! mkdir` loop with a numeric threshold followed by recursive removal of the same literal operand in an `if` or `&&` branch. Inspect ownership checks outside that branch. A retry limit alone cannot establish that the holder has exited. The finding replaces the generic removal warning.
- SEC_TEMP_CLEANUP recognizes a quoted, single-target EXIT or RETURN trap immediately after a matching `mktemp -d` assignment. Blank lines, comments, a simple `-t` template and a trailing return or exit guard are allowed. Multiple operands or intervening assignments retain the warning. A named handler can also match if a non-local assignment immediately precedes its trap, the handler has one definition and the variable has one nonempty assignment. This is a syntactic hint. Indirect writes and runtime scope can change the target.
- SEC_COMMAND_EXAMPLE recognizes isolated English prohibitions and certain inline download examples with a literal ellipsis. Separate Markdown code spans do not form a pipeline. A real command alongside a placeholder remains eligible for a warning.
- SEC_TEST_DATA recognizes a single-quoted object argument on the continuation line of an assertion, expectation or verdict call. It does not downgrade a trailing shell command. Inside test and fixture functions, selected single-quoted output or assertion arguments and escaped backtick examples assigned as data can also qualify. The syntax check keeps warnings for pipelines and interpreter arguments. Actual risky commands and eval calls in functions such as `self_test()` and `test_case()` retain warning severity with a context note. Review how a helper later uses its inputs.

Split recursive removal flags and `--recursive` are also recognized.

## Host subsets

See the [current profile contracts](distribution-review.md#host-contract-snapshot-of-2026-12-26) for additional fields and profiles.

Reviewed [Claude Code Skills](https://code.claude.com/docs/en/skills) and [OpenAI Skills](https://developers.openai.com/codex/skills) on 2026-12-25. The latter redirects to the build-skills guide. Profiles extend the strict base.

- CLAUDE_FIELD rejects invalid supported field types. CLAUDE_EXTENSION reports recognized host features. Supported fields are disable-model-invocation, user-invocable, argument-hint, model, agent, context (fork), hooks and tool list or comma extensions. Hook checks cover event lists, nested hooks, type and required command text for command hooks. No event semantics, permissions or execution are inferred.
- CODEX_MANIFEST checks the optional YAML mapping, text interface values, icon_small and icon_large paths relative to the skill, policy.allow_implicit_invocation boolean and dependencies.tools with text type and value. No tool availability checks.

## Shell checks in beta.8

- SEC_TRAP_QUOTING warns when a double-quoted trap expands a cleanup variable during registration. An apostrophe in the expanded path can break the command when Bash parses it again. Delay expansion until cleanup and quote the variable there.
- SEC_LOCK_RECLAIM warns about deleting a lock after a failed acquisition or a bounded retry loop. A timeout alone does not establish that the owner exited. A recognized owner or stale-lock guard can leave a generic removal warning.
- SEC_TEMP_CLEANUP follows simple temporary directory assignments and aliases. Reassignments and branches invalidate that inference.
- SEC_COMMAND_EXAMPLE recognizes literal examples in quoted standalone `cat` here-documents and explicitly marked destructive Git examples. Piping the here-document to a shell changes the risk. These checks use syntax and cannot prove runtime safety.

## Dependencies

[Cargo.toml](../Cargo.toml) lists the runtime dependencies. Cargo.lock pins versions and checksums. The scanner uses cap-std for bounded reads, globset for exclusions, pulldown-cmark for Markdown, serde_yaml and yaml-rust2 for YAML and source positions, tree-sitter-bash for shell syntax and sha2 for fingerprints. Review [third-party notices](../THIRD_PARTY_NOTICES) and run compatibility tests when updating dependencies. Packaging has an independent [manifest](../xtask/Cargo.toml).

The separate [updater](../updater/README.md) uses ureq with rustls for HTTPS,
semver for version comparison, sha2 for release checksums, zip, flate2 and tar
for archives, tempfile for staging and self-replace on Windows. Only
`skill-checker update [--check]` invokes it. Scan flags and JSON reports are unchanged.
