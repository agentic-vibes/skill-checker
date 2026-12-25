# Beta 7 CLI verification

The installed Homebrew beta 6 and the locally built beta 7 scanned the same 83 skills in a Git checkout of [AI Olympus 4db640e](https://github.com/pekral/ai-olympus/tree/4db640e4f7afd666c1c70cc5598cd564c4014833). Each run completed. Counts below are errors, warnings and informational findings. The [pilot policy](pilot.yaml) suppresses one generated maintenance file in both versions.

| Input | Beta 6 | Beta 7 | Exit for both |
| --- | --- | --- | --- |
| No policy | 8 / 36 / 75 | 8 / 34 / 77 | 1 |
| Pilot, standard | 4 / 137 / 111 | 4 / 118 / 130 | 1 |
| Pilot, Codex | 4 / 137 / 111 | 4 / 118 / 130 | 1 |
| Pilot, Claude Code | 1 / 137 / 114 | 1 / 118 / 133 | 1 |
| Pilot, Claude Code with one path corrected in a copy | 0 / 137 / 114 | 0 / 118 / 133 | 0 |

Copy the pilot to `policy.yaml` at the checkout root and run each binary from there.

```sh
skill-checker --version
skill-checker check --format json skills
skill-checker check --config policy.yaml --profile standard --format json skills
skill-checker check --config policy.yaml --profile codex --format json skills
skill-checker check --config policy.yaml --profile claude-code --format json skills
```

For the last row, replace `scripts/post-inline-review.sh` with `<commands>/_shared/code-review-github/post-inline-review.sh` only on [line 16](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/skills/code-review-github/SKILL.md#L16) in a disposable copy. Repeat the Claude Code command. This isolates the finding. The upstream [installer test](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/tests/Installer/InlineReviewCommentsTest.php#L402) still expects the original text.

## What changed in the Claude Code run

- SEC_RISKY_COMMAND dropped from 112 to 92. Twelve named cleanup handlers moved to SEC_TEMP_CLEANUP (47 to 59). Seven quoted test inputs moved to SEC_TEST_DATA (2 to 9), including [an escaped example](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/commands/_shared/propose-prevention.sh#L829). All three self-test `eval` warnings remain.
- The twentieth removal retained warning severity as SEC_LOCK_RECLAIM. The [append loop](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/commands/_shared/audit-trail.sh#L109-L116) deletes the lock after more than 50 retries without checking whether the writer has finished. A delayed writer can still hold it. Run `skill-checker explain --config policy.yaml --profile claude-code 831f07a4 skills` with beta 7 for the verification procedure.

## Separate instruction graph experiment

Append the following block to a copy of the pilot for beta 7 only. Repeat the Claude Code scan with that policy.

```yaml
instruction-links:
  skills/process-code-review/SKILL.md:
    - commands/_shared/orchestration/process-code-review.inc
    - agents/leonardo.md
```

This produced 1 error, 118 warnings, 135 informational findings and 1 suppression. RESOURCE_ORPHAN fell from four to two. The [shared instructions](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/commands/_shared/orchestration/process-code-review.inc#L55) mention `delegated-entries.md` and the [agent](https://github.com/pekral/ai-olympus/blob/4db640e4f7afd666c1c70cc5598cd564c4014833/agents/leonardo.md#L158) mentions `resolve-reviewer-threads.md`. Four more dynamic references became visible. The remaining candidates are `ready-to-merge-signal.md` and `review-loop-scope.md`. Reachability alone cannot determine whether a document contains the intended instructions or can be deleted.

In the separate [100 pinned public skill scans](popular-skills.md), all exit codes and per-skill error counts matched beta 6. Both versions reported 235 errors, 196 warnings and 3,452 informational findings in total.
