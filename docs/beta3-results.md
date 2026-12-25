# Beta 3 CLI comparison

Both binaries scanned the same full working trees on macOS arm64. Beta 2 used [4df48ef](https://github.com/agentic-vibes/skill-checker/tree/4df48ef32852de62d493a3f9378bd944e58ea663). Beta 3 ran from its Darwin arm64 archive. A second beta 3 scan with network access and file writes denied, an empty environment apart from unusable PATH and HOME, produced byte-identical JSON for each catalog. All reports had `complete: true`. No target project code ran.

| Repository and revision | Skills | Errors 2 → 3 | Warnings 2 → 3 | Info 2 → 3 | Beta 3 exit |
| --- | ---: | ---: | ---: | ---: | ---: |
| [pekral/ai-olympus](https://github.com/pekral/ai-olympus/tree/f131326744492e498bb5dd303cc26987d8b4451f) | 83 | 1 → 1 | 259 → 151 | 77 → 106 | 1 |
| [anthropics/skills](https://github.com/anthropics/skills/tree/719bc4d770751e89b8937629f83a2f87bcdef070) | 19 | 3 → 2 | 44 → 44 | 172 → 172 | 1 |
| [openai/skills](https://github.com/openai/skills/tree/49f948faa9258a0c61caceaf225e179651397431) | 44 | 15 → 15 | 49 → 48 | 428 → 427 | 1 |
| [obra/superpowers](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) | 15 | 11 → 11 | 1 → 1 | 9 → 9 | 1 |
| [vercel-labs/agent-skills](https://github.com/vercel-labs/agent-skills/tree/18e8440f8e9eebe072fe1617bf19af957e942a97) | 9 | 4 → 4 | 5 → 5 | 54 → 54 | 1 |
| [cloudflare/skills](https://github.com/cloudflare/skills/tree/632f781b4a1f889050af7dbf70e83375135ba1ad) | 25 | 0 → 0 | 39 → 39 | 25 → 25 | 0 |
| [getsentry/skills](https://github.com/getsentry/skills/tree/6bc9c0e69772c3511c424a063e78f396566927dd) | 33 | 7 → 7 | 35 → 35 | 37 → 37 | 1 |
| Total | 228 | 41 → 40 | 432 → 323 | 802 → 830 | |

## Reproduce

From each checkout root, run `skill-checker check --format json skills` with the default standard profile. For AI Olympus only, copy [the pilot](pilot.yaml) from the respective checker revision into that checkout as `policy.yaml` and run `skill-checker check --config policy.yaml --profile claude-code --format json skills`. Both policies suppress one generated maintenance.json reference. The beta 3 policy adds its fingerprint. Exit 1 means the catalog reached the error threshold. Exit 2 would indicate an incomplete scan or invalid invocation.

## Interpreting the results

- AI Olympus still points to a missing local script at [line 16](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/skills/code-review-github/SKILL.md#L16). The [actual helper](https://github.com/pekral/ai-olympus/blob/f131326744492e498bb5dd303cc26987d8b4451f/commands/_shared/code-review-github/post-inline-review.sh) lives under commands. See [issue 964](https://github.com/pekral/ai-olympus/issues/964).
- Eight depth warnings cover 80 affected skills. Per-skill depth data remains in JSON. Recognition of local imports reduced orphan reports from 33 to 14. It also exposed three additional recursive removal warnings in the Bugsnag helper. The checker classified 39 cleanup traps as informational.
- The [Anthropic recommendation template](https://github.com/anthropics/skills/blob/719bc4d770751e89b8937629f83a2f87bcdef070/skills/academy-guide/SKILL.md#L82) uses a literal URL placeholder. Beta 3 reports it as unverified. A separate two-link CLI fixture confirmed that suppressing one missing destination keeps the other active and returns exit 1. Beta 2 suppressed both and returned 0.
- Counts measure rule matches. Examples such as [illustrative script invocations](https://github.com/obra/superpowers/blob/522986dabe61efd8bee711a6ffe30df679cf6195/skills/writing-skills/SKILL.md#L161) can still look like missing dependencies. Site-relative links can trigger REF_ESCAPE. Profile-specific fields may fail the standard profile. Review context before treating a match as a defect.
