# Reviewing a skill before distribution

The [beta.9 release](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.9) follows [beta.8](https://github.com/agentic-vibes/skill-checker/tree/036ef49145b355fc782c9b2f53ed9dda26564104). See the [installation guide](../README.md#installation) for binaries. To build from source, run `cargo build --locked --release`. Run `rules list --verbose --profile PROFILE` for current severities and remediation. The [standard rules](rules.md) still apply unless a profile explicitly changes a field.

## Content and unattended execution

These are local heuristics informed by the [authoring guide](https://agentskills.io/skill-creation/best-practices) and [script guidance](https://agentskills.io/skill-creation/using-scripts), reviewed 2026-12-26. They apply to all profiles. The scanner follows referenced resources and recognizes literal syntax. It cannot infer runtime behavior, dependency availability or arbitrary control flow.

| Finding | Evidence and action |
| --- | --- |
| QUALITY_SCAFFOLD | Replace standalone placeholders, empty numbered steps or TODO markers. Quoted examples, illustrative text fences and ordinary discussion of TODOs are excluded. |
| PORTABILITY_HOME, PORTABILITY_SEPARATOR | Replace literal user home paths and backslashes in resource paths with portable relative paths. |
| QUALITY_POINTER, QUALITY_NAVIGATION | Give a bare guide pointer a loading condition. Add a contents heading or section links to referenced Markdown over 100 lines. |
| QUALITY_VAGUE_NAME, QUALITY_DESCRIPTION_TRIGGER | Replace generic terms like helper or “does stuff” with an operation and a trigger. |
| QUALITY_SCRIPT_PIN | Pin a literal package in npm, pip, npx, uvx, bunx or a supported dlx command. A local lockfile can make a warning unnecessary. Only common options, tags and ranges are recognized. In Markdown an explicit “every npx … means node …/scripts/…” declaration can identify up to 16 local shorthands per document. No wrapper is verified by execution. |
| QUALITY_INTERACTIVE | Supply batch arguments or defaults for read prompts, git add -p, npm init, Python input/getpass, JavaScript prompt/question or PowerShell Read-Host. Simple positive terminal guards, including Bash -t 0 blocks and indented isatty/isTTY checks, suppress prompts. Nested branches, comments and multiline strings can mislead this check. |
| QUALITY_RUNTIME | Declare an interpreter used directly before a scripts/ path in compatibility or a requirements line. Detection uses English keywords and runtime names. |
| QUALITY_SHEBANG, QUALITY_EXECUTABLE | For direct ./scripts/ calls use a shebang pointing to an absolute interpreter and set an executable bit on Unix. Explicit interpreter calls need neither. Windows has no equivalent mode check. |

**Policy migration.** Existing QUALITY_SCRIPT_PIN overrides cover packages only. Copy the desired severity to QUALITY_INTERACTIVE for prompts. Run `check --format json` without stale exceptions and review the new IDs, paths, lines and fingerprints before adding suppressions. The v1 algorithm and check JSON schema remain unchanged. Rule changes, locations and cross-skill detail can change fingerprints. Package message wording alone does not. The 160 beta.8 compatibility snapshots retain their original inputs. Cases 11, 19, 62 and 85 update package wording, 35, 39 and 92 include related paths, 44 covers direct execution with separate Unix expectations, 70 covers separators and 125 covers bare npx.

## Safety review

SEC_SIDE_EFFECT uses imperative publishing, deployment, sending and push instructions. Supply an explicit approval step before the action or use a supported manual invocation setting. Dry runs, names alone and recognized examples do not establish an effect. SEC_BASH and SEC_BROAD_TOOLS flag unrestricted Bash and wildcard grants. Narrow commands and tools to what the workflow needs.

SEC_OVERRIDE identifies requests to disregard higher-priority instructions. SEC_TRANSFER pairs selected outbound commands with sensitive environment or file markers. SEC_OBFUSCATED looks for encoded execution and decode-to-shell pipelines. Review intent, data destination and readable source. These warnings establish neither intent nor a successful transfer. The new messages omit command contents. Recognized example blocks, prose prohibitions and shell test data reduce noise. Keep reports private because file names can contain business information. No repository imports, subprocesses, writes, network calls or model calls occur in the checker.

## Host contract snapshot of 2026-12-26

This is a fixed subset of the linked host documentation. SHA-256 pins below identify the reviewed rendered rows in order, with link labels retained, whitespace collapsed to one space, table columns separated by space-pipe-space, empty lines removed and LF after each row. The [fixture pairs](../tests/review.jsonl) and [CLI cases](../tests/review.rs) freeze these interpretations. No documentation is fetched at runtime.

- [Claude Code](https://code.claude.com/docs/en/skills), 2.1.335 baseline, frontmatter rows description through shell, `62259002b7d2f5c5a7ec857cc1fd6e22eef1268c79fca470214c9cf561e83611`. Use `claude-code`. CLAUDE_FIELD checks shell (bash or powershell), effort (low, medium, high, xhigh, max), known model aliases or Claude identifiers and existing extension types. Provider aliases and model availability vary. CLAUDE_RESERVED rejects synced and anthropic-skills outside plugins. CLAUDE_AGENT_CONTEXT asks for fork when selecting an agent. CLAUDE_FORK_TASK asks for a concrete task, CLAUDE_HINT for short balanced hints, CLAUDE_TOOL for known tool spellings and CLAUDE_STYLE for third-person routing text. These last four are English-language heuristics. Custom agents and tools cannot be enumerated offline.
- [Codex CLI](https://developers.openai.com/codex/skills/), 0.176.0 default catalog behavior, description section from version comparison through overflow behavior, `79198c676be2f6dc13f26b938cf83bec75b0ab70d9d877c83c0a8ce862521eed`. Use `codex`. CODEX_FRONTMATTER rejects unknown top-level fields under the checker's strict base policy. CODEX_IGNORED identifies unknown manifest keys. CODEX_MANIFEST handles malformed known fields. CODEX_AUXILIARY suggests pruning redundant root documentation. These policies cannot predict every loader's acceptance. CODEX_CATALOG estimates name and relative path characters against the 8,000-character fallback. The host can use 2% of known context instead. Absolute path lengths, optional descriptions and formatting can change actual cost.
- [GitHub Copilot CLI](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference), skill rows allowed-tools through disable-model-invocation, `4d4e1b132502ee791cdc40321d95f7d1e3cac64c13ccacdfc70c0b218feb9e6b`. Use `github-copilot` for string or list tool grants and boolean user-invocable and disable-model-invocation.
- [Cursor](https://cursor.com/docs/context/skills), rows name through color, `a15913cb905e7489e6ecafe8138171c666913ee0cb87b9327907696895d64930`. Use `cursor` for paths strings or lists, boolean disable-model-invocation, text icon and documented badge colors.
- [OpenCode V2](https://opencode.ai/docs/skills/), rows name through invocation precedence, `c0a4981a6992848f97a77b2731c509c1baf77e41f8ea0c498ac2b009953bef7d`. Use `opencode` for an omitted name, boolean disable-model-invocation and metadata.opencode/autoinvoke precedence. Explicit names retain portable constraints.
- [Antigravity](https://antigravity.google/docs/skills), rows name through disable-slash-command, `232b6a2a535cdfed1c28e0d4606d62ea759dc83e2ffe3a7cc2c7b4fdb9f50261`. Use `antigravity` for a folder-derived default name and boolean disable-slash-command. Hiding a slash command still permits automatic activation.

HOST_FIELD identifies a mistyped extension in those four additional profiles. Correct its type or value per the table above. [Kiro](https://kiro.dev/docs/skills/) and [Cline](https://docs.cline.bot/customization/skills) retain standard checks for the reviewed name, folder and description constraints. Discovery paths and loading behavior alone do not justify separate file profiles. Standalone agents, plugins, unrelated hooks, repository instructions and MCP configuration are outside this review.

## Catalog conflicts

CATALOG_NORMALIZED_NAME compares case-folded alphanumeric portions of normalized names. CATALOG_TRIGGER compares the first when, whenever or for clause of at least three words. CATALOG_SIMILAR_DESCRIPTION and CATALOG_SIMILAR_BODY compare sets of the first 128 alphanumeric words up to 64 bytes each using Jaccard similarity of at least 0.8. Minimum distinct counts are six and twelve respectively. Comparison uses the previous 32 skills in sorted traversal order and skips pairs with different explicit triggers. Each heuristic cites one matching path. This bounds work and can miss distant matches, paraphrases or other languages. Differentiate activation conditions and consolidate repeated instructions. Exact duplicates retain their existing severity.

## Dependency inventory

```sh
skill-checker graph --format json skills/
skill-checker graph --changed shared/guide.md skills/
skill-checker graph --format mermaid --profile codex skills/
skill-checker graph --format dot --config policy.yaml skills/
```

Use one root. Paths in graph JSON and --changed are relative to that directory, the parent of an input file or the explicit configuration directory. JSON is the default. Each skills entry lists direct, additional transitive, external and unresolved dependencies. External means outside the individual skill folder but inside the scan boundary. Bundle these resources or document the required project layout. Unresolved entries identify the referring file and line without echoing a rejected target. Check findings separately for causes. Edges are sorted source-target pairs including recognized imports. Shared lists resources with multiple consuming skills. Affected maps each file to the skills that reach it, including a changed skill itself. --changed emits only the corresponding JSON array. Duplicates groups reached text resources by SHA-256 after CRLF normalization. Binary contents and remote targets are never fetched for comparison.

DOT and Mermaid encode the resolved edges with numeric node IDs and sanitized labels. Existing limits apply, with a further 64 MiB conservative storage charge for graph records. Recognized secret patterns in graph paths fail closed. Graph returns 0 for a complete inventory and 2 for invalid arguments or incomplete scans. Use check for exit thresholds. Output goes to stdout.

## Estimated budgets

```yaml
version: 1
rules:
  QUALITY_METADATA_TOKENS: {max: 250}
  QUALITY_BODY_TOKENS: {max: 5000}
  QUALITY_REFERENCE_TOKENS: {max: 1500}
  QUALITY_RESOURCE_TOKENS: {max: 8000}
  QUALITY_CATALOG_TOKENS: {max: 4000}
```

Token warnings start at the configured value. Only body has a default token maximum. Metadata includes delimiters. Individual reference costs apply to reached text files. Resource costs sum unique reached files per skill. Following two routes to a guide costs once within a skill, and two skills using it each pay once. Actual repeated loads can cost more. Catalog metadata sums all skill headers across inputs. The aggregate warning appears at the first input crossing the threshold. In the codex profile CODEX_CATALOG.max overrides the separate character allowance and warns above it. All token estimates round each segment's Unicode character count up after division by four. Keep routing and essential steps in SKILL.md and move occasional detail to conditionally loaded references. Splitting a file without changing what is loaded does not save context.
