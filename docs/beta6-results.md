# Beta 6 CLI comparison on AI Olympus

The Homebrew build of v0.1.0-beta.5 and a local build of v0.1.0-beta.6 checked the same [AI Olympus revision](https://github.com/pekral/ai-olympus/tree/4db640e4f7afd666c1c70cc5598cd564c4014833) on macOS ARM64. Every scan completed with 83 skills. No target code ran.

| Input | Errors 5 → 6 | Warnings 5 → 6 | Info 5 → 6 | Suppressed in each | Exit in each |
| --- | ---: | ---: | ---: | ---: | ---: |
| Default, no policy | 8 → 8 | 38 → 36 | 76 → 75 | 0 | 1 |
| Standard with policy | 4 → 4 | 151 → 137 | 103 → 111 | 1 | 1 |
| Codex with policy | 4 → 4 | 151 → 137 | 103 → 111 | 1 | 1 |
| Claude Code with policy | 1 → 1 | 151 → 137 | 106 → 114 | 1 | 1 |
| Claude Code with policy and corrected path | 0 → 0 | 151 → 137 | 106 → 114 | 1 | 0 |

## Reproduce

Build the candidate from this repository with `go build -o skill-checker ./cmd/skill-checker`. Copy the [pilot policy](pilot.yaml) to `policy.yaml` at the root of a disposable full AI Olympus checkout. Run these commands from that root with each binary on PATH.

```sh
skill-checker check --format json skills
skill-checker check --config policy.yaml --profile standard --format json skills
skill-checker check --config policy.yaml --profile codex --format json skills
skill-checker check --config policy.yaml --profile claude-code --format json skills
```

For the final row only, replace `scripts/post-inline-review.sh` with `<commands>/_shared/code-review-github/post-inline-review.sh` on [line 16](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/skills/code-review-github/SKILL.md#L16) and repeat the last command. The source change is isolated to the copy. The [installer assertion](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/tests/Installer/InlineReviewCommentsTest.php#L402) still expects the original text. The pilot suppresses one generated maintenance.json in both versions.

## Changes with the Claude Code profile

- RESOURCE_ORPHAN fell from 14 to 4. Seven additional resources were reached through scripts, including [a PHP helper](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/skills/code-review-jira/scripts/upsert-comment.sh#L484) and [a jq module](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/skills/code-review-jira/scripts/jira_comment_api.py#L55). Three more came from Markdown hints. The four remaining files under process-code-review need review. In particular, [an orchestration file](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/commands/_shared/orchestration/process-code-review.inc#L55) mentions delegated-entries.md outside the scanned graph.
- SEC_RISKY_COMMAND fell from 126 to 112. SEC_TEMP_CLEANUP rose from 39 to 47. Seven warnings were reclassified and one additional trap was found in a newly reachable fixture. Two [quoted test inputs](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/commands/_shared/run-validation.sh#L497-L513) became SEC_TEST_DATA. Four documentation lines became SEC_COMMAND_EXAMPLE. A fifth pipeline warning joined unrelated inline code spans and disappeared.
- SEC_DYNAMIC_COMMAND fell from four to three. A [documentation line](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/rules/security/frontend.md#L44) previously matched both security rules. The three self-test eval calls still warn.
- REF_EXTERNAL records three existing references to two shared files. Without a policy those same references still produce REF_ESCAPE. New reachable documents raised REF_DEPTH groups from eight to nine and REF_DYNAMIC from 50 to 51. The deeper paths still affect 80 skills.

As a second check, both versions completed the [100 pinned single-skill scans](popular-skills.md). All exit codes and error counts matched. Total warnings changed from 195 to 196 and informational findings from 3,648 to 3,452. Counts reflect static reachability and heuristic classifications. They do not measure runtime safety.
