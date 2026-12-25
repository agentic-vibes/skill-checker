# CLI comparison on AI Olympus

Checked all 83 skills in a disposable full checkout of [AI Olympus f1313267](https://github.com/pekral/ai-olympus/tree/f131326744492e498bb5dd303cc26987d8b4451f). The source repository and its build remain unchanged. The two beta versions ran with the [original policy](https://github.com/agentic-vibes/skill-checker/blob/b1c99bfe4f81043d77510fd8e05583f12f0e13c7/docs/pilot.yaml) first. The [expanded policy](https://github.com/agentic-vibes/skill-checker/blob/4df48ef32852de62d493a3f9378bd944e58ea663/docs/pilot.yaml) also resolves `skills/`, `<skills>/` and `<commands>/`. This expands the set of checked files, including shared shell scripts.

| CLI and policy | Exit | Errors | Warnings | Info | Suppressed |
| --- | ---: | ---: | ---: | ---: | ---: |
| skill-check 1.2.0, security scan disabled | 0 | 0 | 6 | 0 | 0 |
| Beta 1, original standard | 1 | 4 | 1632 | 152 | 1 |
| Beta 2, original standard | 1 | 4 | 117 | 100 | 1 |
| Beta 2, expanded standard | 1 | 4 | 259 | 74 | 1 |
| Beta 2, expanded codex | 1 | 4 | 259 | 74 | 1 |
| Beta 2, expanded claude-code | 1 | 1 | 259 | 77 | 1 |

All beta runs completed. Two expanded standard runs produced byte-identical JSON. GitHub annotations agreed with the JSON summary.

## Which findings need action?

- [code-review-github line 16](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/skills/code-review-github/SKILL.md#L16) points to `scripts/post-inline-review.sh`. The file lives at [commands/_shared/code-review-github/post-inline-review.sh](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/commands/_shared/code-review-github/post-inline-review.sh). Replacing just this reference with `<commands>/_shared/code-review-github/post-inline-review.sh` in a second disposable checkout reduced the Claude Code errors from one to zero. The exit code became 0 at the default threshold and 1 at the warning threshold. The consumer also has a [test that expects the original wording](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/tests/Installer/InlineReviewCommentsTest.php#L402). Review both together before changing that repository.
- Three `disable-model-invocation` fields are portability issues in standard and Codex. They are valid under Claude Code. The original validator warned about all three.
- The [export policy](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/.gitattributes) excludes `assets/social-preview.png`. Two missing-image errors in the archive disappeared in the full checkout. Use the full tree for repository findings and an archive only when testing packaged contents.
- The pilot records one justified exception. [package.py](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/skills/repository-maintenance/scripts/package.py#L128-L129) generates `maintenance.json` beside the installed guide.

## Interpreting the expanded report

- One group contains 73 mutually reachable documents. A separate traversal of literal file references reproduced the size and the two-way link between [API guidance](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/rules/api/general.md#L81) and [backend security](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/rules/security/backend.md#L54). Beta 1 emitted 1107 cycle warnings, including 351 edges back to skill entry points despite the disabled follow policy. Beta 2 reports each group once. Depth warnings identify 80 skills with at least one resource more than three links away. These are possible reading paths, not measured runtime loads.
- Of 162 risky-command warnings, 156 concern recursive deletion, five concern download pipelines and one concerns a hard reset. These include cleanup, examples and explicit warnings against risky actions. The four dynamic-command signals comprise three eval calls in self-tests and one documented security example. The syntax warrants review but does not establish an incident.
- One script hint points to an unversioned global Playwright install. Bare npx invocations alone cannot establish that the dependency is unpinned.
- All 83 body estimates matched an independent count of Unicode characters divided by four and rounded up. Eleven met the advisory threshold. The prior whitespace-based checker flagged three of those. Neither method measures actual model usage.
- The 74 information items include 41 dynamic paths and 33 potential orphans. Of those 33 filenames, 23 appear in another file of their owning skill, including shell imports. Check references before removing any file.

## Reproduction

In a disposable full checkout, place the selected policy at its root as `skill-checker.yaml` and use the corresponding executable on PATH.

```sh
skill-check check skills --no-security-scan --format github
skill-checker check --config skill-checker.yaml --format json skills
skill-checker check --config skill-checker.yaml --profile claude-code --format json skills
skill-checker check --config skill-checker.yaml --profile codex --format json skills
```
