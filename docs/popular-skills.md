# CLI comparison on 100 popular GitHub skills

On 2026-12-25 we sorted the first 300 records from the [skills.sh All Time directory](https://skills.sh/) by reported installations. This measures adoption in that directory. GitHub stars measure whole repositories. We matched 100 distinct frontmatter names across 15 public repositories, preferring the top-level skills tree over plugin copies.

Nine names had no matching SKILL.md at the sampled revision. We continued down the list through rank 109. The skipped names were hyperframes-animation, hyperframes-core, hyperframes-creative, hyperframes-keyframes, hyperframes-audio, general-video and product-launch-video in heygen-com/hyperframes, plus setup-pre-commit and resolving-merge-conflicts in mattpocock/skills.

## Rust advisory checks after beta.9

We compared the released macOS ARM64 [beta.9](https://github.com/agentic-vibes/skill-checker/releases/tag/v0.1.0-beta.9) with the corrected release build on the 100 directories pinned below. We verified 5,614 files and their executable bits against the Git trees. Both binaries ran `check --mode skill --format json <directory>` with the standard profile and no configuration, then repeated the scan with `--fail-on warning`. All 400 scans completed. No suppressions were applied.

| Metric | beta.9 | Corrected |
| --- | ---: | ---: |
| Errors | 235 | 235 |
| Warnings | 814 | 440 |
| Informational findings | 3,851 | 3,848 |
| Skills failing by default | 51 | 51 |
| Skills failing on warnings | 81 | 77 |

All 61 previously labeled false positives disappeared (58 warnings and three informational findings). One additional package warning came from the same JavaScript help text. A separate group of 316 warnings described shorthand for a bundled runner. Recognizing the shorthand does not verify how the runner chooses versions. One previously masked `pip install` warning surfaced on the same line as a shorthand command. The 56 context-dependent warnings and the confirmed missing executable permission remained. Unclassified findings were not counted as true positives.

## Reproduce the original Go comparison

Build the [baseline](https://github.com/agentic-vibes/skill-checker/tree/62774399a8515ec0b716e563b64c7666f1c1b1ec) and [corrected checker](https://github.com/agentic-vibes/skill-checker/tree/f1b4ee0b638097f8ec969feb6d4806b79c76dbc8) with Go 1.27.5. Each skill link pins its directory and source revision. Run each binary once per directory with the standard profile and no configuration. For example, from the pinned vercel-labs/skills checkout run this command.

```sh
skill-checker check --mode skill --format json skills/find-skills
```

All reports had `complete: true`, one skill and zero suppressions. Both runs reported 3,648 informational findings. Exit 0 rose from 48 to 49 skills and exit 1 fell from 52 to 51. No skill code ran.

## Interpreting the changes

| Diagnostic | Before | After | Evidence |
| --- | ---: | ---: | --- |
| REF_MISSING | 41 | 11 | 30 explicit ./scripts paths resolve beside the referring guide when absent from the skill root. |
| REF_ESCAPE | 161 | 170 | Formatted labels now carry line numbers. Repeated links on separate lines can produce distinct findings. |
| SEC_DYNAMIC_COMMAND | 244 | 7 | Evaluation terminology, CLI subcommands and hyphenated names triggered the old pattern. Five shell eval substitutions and two inline substitutions still warrant review. |
| SPEC_METADATA | 11 | 11 | Seven Google skills now point at the invalid entry instead of a valid author field. |

## Evidence and limits

- [Azure Terraform guide](https://github.com/microsoft/azure-skills/blob/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-validate/references/recipes/terraform/README.md#L19-L42) links the [local script](https://github.com/microsoft/azure-skills/blob/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-validate/references/recipes/terraform/scripts/validate-terraform.sh) and invokes it three times. Static resolution proves the file exists. It cannot establish the working directory at runtime.
- [Google ADK metadata](https://github.com/google/agents-cli/blob/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-adk-code/SKILL.md#L9-L16) has a text author at line 10 and a nested map at line 13. The standard profile requires text values. The location moved from 10:3 to 13:3.
- [Hyperframes cloud guide](https://github.com/heygen-com/hyperframes/blob/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/hyperframes-cli/references/cloud.md#L126) uses a code span in a link label. Its diagnostic now reports line 126 instead of an unknown line.
- Of 170 REF_ESCAPE findings, 168 point at files tracked outside the skill directory, verified against the pinned Git trees. Two use the vscode:// scheme. None of those findings proves a missing file.
- The other 65 errors comprise 41 extra fields, 11 metadata type violations, two directory/name mismatches and 11 unresolved script paths. The evaluation heuristic remains approximate. A fall in warning counts alone cannot establish accuracy.

Counts describe rule matches. Single-skill scans deliberately isolate each directory. A link to a sibling skill can produce REF_ESCAPE even when the file exists in the full repository. Host extensions can fail the standard profile. Example commands and inferred working directories still need human review. See the [rule policies](rules.md) and [offline CLI regressions](../internal/cli/regression_test.go).

## Results by installation rank

| Rank | Skill at pinned revision | Repository | Installs | Errors before → after | Warnings before → after | Info after | Exit after |
| ---: | --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | [find-skills](https://github.com/vercel-labs/skills/tree/cf40f6eb937e8ec9212250622e95d59b276f6802/skills/find-skills) | vercel-labs/skills | 4,921,302 | 0 → 0 | 0 → 0 | 0 | 0 |
| 2 | [agent-browser](https://github.com/vercel-labs/agent-browser/tree/335ab46ba904ae5f899f7024edbcd93d2464e705/skills/agent-browser) | vercel-labs/agent-browser | 2,257,350 | 1 → 1 | 1 → 1 | 0 | 1 |
| 3 | [hyperframes-cli](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/hyperframes-cli) | heygen-com/hyperframes | 2,044,675 | 5 → 5 | 1 → 1 | 0 | 1 |
| 4 | [hyperframes](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/hyperframes) | heygen-com/hyperframes | 2,021,239 | 0 → 0 | 2 → 2 | 60 | 0 |
| 5 | [media-use](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/media-use) | heygen-com/hyperframes | 1,916,972 | 0 → 0 | 7 → 7 | 36 | 0 |
| 6 | [hyperframes-registry](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/hyperframes-registry) | heygen-com/hyperframes | 1,779,028 | 3 → 3 | 0 → 0 | 1 | 1 |
| 7 | [grill-me](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/grill-me) | mattpocock/skills | 1,767,325 | 1 → 1 | 0 → 0 | 0 | 1 |
| 8 | [grill-with-docs](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/grill-with-docs) | mattpocock/skills | 1,495,555 | 1 → 1 | 0 → 0 | 0 | 1 |
| 9 | [improve-codebase-architecture](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/improve-codebase-architecture) | mattpocock/skills | 1,417,058 | 1 → 1 | 0 → 0 | 0 | 1 |
| 10 | [tdd](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/tdd) | mattpocock/skills | 1,395,907 | 0 → 0 | 0 → 0 | 0 | 0 |
| 11 | [grilling](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/grilling) | mattpocock/skills | 1,333,628 | 0 → 0 | 0 → 0 | 0 | 0 |
| 12 | [frontend-design](https://github.com/anthropics/skills/tree/719bc4d770751e89b8937629f83a2f87bcdef070/skills/frontend-design) | anthropics/skills | 1,297,645 | 0 → 0 | 0 → 0 | 0 | 0 |
| 13 | [setup-matt-pocock-skills](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/setup-matt-pocock-skills) | mattpocock/skills | 1,290,521 | 1 → 1 | 0 → 0 | 0 | 1 |
| 14 | [handoff](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/handoff) | mattpocock/skills | 1,286,402 | 2 → 2 | 0 → 0 | 0 | 1 |
| 15 | [prototype](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/prototype) | mattpocock/skills | 1,226,095 | 0 → 0 | 1 → 1 | 0 | 0 |
| 16 | [triage](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/triage) | mattpocock/skills | 1,206,859 | 1 → 1 | 1 → 1 | 0 | 1 |
| 17 | [remotion-best-practices](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-best-practices) | remotion-dev/skills | 1,165,865 | 1 → 1 | 10 → 10 | 1 | 1 |
| 18 | [domain-modeling](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/domain-modeling) | mattpocock/skills | 1,153,032 | 0 → 0 | 0 → 0 | 0 | 0 |
| 19 | [codebase-design](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/codebase-design) | mattpocock/skills | 1,109,526 | 0 → 0 | 1 → 1 | 0 | 0 |
| 20 | [teach](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/teach) | mattpocock/skills | 1,085,709 | 2 → 2 | 1 → 1 | 1 | 1 |
| 21 | [diagnosing-bugs](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/diagnosing-bugs) | mattpocock/skills | 1,079,391 | 0 → 0 | 0 → 0 | 0 | 0 |
| 22 | [code-review](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/code-review) | mattpocock/skills | 1,047,370 | 0 → 0 | 0 → 0 | 0 | 0 |
| 23 | [web-design-guidelines](https://github.com/vercel-labs/agent-skills/tree/18e8440f8e9eebe072fe1617bf19af957e942a97/skills/web-design-guidelines) | vercel-labs/agent-skills | 1,021,532 | 0 → 0 | 0 → 0 | 0 | 0 |
| 24 | [vercel-react-best-practices](https://github.com/vercel-labs/agent-skills/tree/18e8440f8e9eebe072fe1617bf19af957e942a97/skills/react-best-practices) | vercel-labs/agent-skills | 1,019,199 | 1 → 1 | 0 → 0 | 0 | 1 |
| 26 | [implement](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/implement) | mattpocock/skills | 1,006,183 | 1 → 1 | 0 → 0 | 0 | 1 |
| 27 | [ask-matt](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/ask-matt) | mattpocock/skills | 977,770 | 1 → 1 | 0 → 0 | 0 | 1 |
| 28 | [to-spec](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/to-spec) | mattpocock/skills | 957,464 | 1 → 1 | 0 → 0 | 0 | 1 |
| 29 | [microsoft-foundry](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/microsoft-foundry) | microsoft/azure-skills | 953,968 | 22 → 4 | 140 → 23 | 0 | 1 |
| 30 | [to-tickets](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/to-tickets) | mattpocock/skills | 951,258 | 1 → 1 | 0 → 0 | 0 | 1 |
| 31 | [wayfinder](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/wayfinder) | mattpocock/skills | 946,700 | 1 → 1 | 0 → 0 | 0 | 1 |
| 32 | [research](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/research) | mattpocock/skills | 945,034 | 0 → 0 | 0 → 0 | 0 | 0 |
| 33 | [azure-diagnostics](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-diagnostics) | microsoft/azure-skills | 944,440 | 0 → 0 | 3 → 3 | 1 | 0 |
| 34 | [azure-prepare](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-prepare) | microsoft/azure-skills | 943,506 | 4 → 2 | 29 → 20 | 1 | 1 |
| 35 | [azure-ai](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-ai) | microsoft/azure-skills | 942,909 | 0 → 0 | 16 → 16 | 0 | 0 |
| 36 | [azure-deploy](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-deploy) | microsoft/azure-skills | 942,452 | 5 → 1 | 10 → 10 | 3 | 1 |
| 37 | [azure-validate](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-validate) | microsoft/azure-skills | 942,149 | 6 → 0 | 1 → 1 | 0 | 0 |
| 38 | [azure-storage](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-storage) | microsoft/azure-skills | 941,274 | 0 → 0 | 10 → 10 | 0 | 0 |
| 39 | [azure-compliance](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-compliance) | microsoft/azure-skills | 940,885 | 0 → 0 | 3 → 3 | 0 | 0 |
| 40 | [appinsights-instrumentation](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/appinsights-instrumentation) | microsoft/azure-skills | 940,620 | 0 → 0 | 5 → 5 | 0 | 0 |
| 41 | [azure-resource-lookup](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-resource-lookup) | microsoft/azure-skills | 940,587 | 0 → 0 | 0 → 0 | 0 | 0 |
| 42 | [entra-app-registration](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/entra-app-registration) | microsoft/azure-skills | 940,559 | 0 → 0 | 6 → 6 | 0 | 0 |
| 43 | [azure-resource-visualizer](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-resource-visualizer) | microsoft/azure-skills | 940,535 | 0 → 0 | 0 → 0 | 0 | 0 |
| 44 | [azure-kusto](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-kusto) | microsoft/azure-skills | 940,216 | 0 → 0 | 0 → 0 | 0 | 0 |
| 45 | [azure-aigateway](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-aigateway) | microsoft/azure-skills | 939,818 | 0 → 0 | 3 → 3 | 0 | 0 |
| 46 | [design-taste-frontend](https://github.com/leonxlnx/taste-skill/tree/bada7b70eb0c0f0d59ebfeac5c3022d54646b0eb/skills/taste-skill) | leonxlnx/taste-skill | 933,798 | 2 → 2 | 16 → 16 | 3388 | 1 |
| 48 | [azure-messaging](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-messaging) | microsoft/azure-skills | 931,474 | 0 → 0 | 0 → 0 | 0 | 0 |
| 50 | [azure-compute](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-compute) | microsoft/azure-skills | 896,310 | 0 → 0 | 1 → 1 | 1 | 0 |
| 51 | [azure-cloud-migrate](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-cloud-migrate) | microsoft/azure-skills | 889,070 | 0 → 0 | 1 → 1 | 0 | 0 |
| 52 | [azure-quotas](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-quotas) | microsoft/azure-skills | 844,854 | 0 → 0 | 0 → 0 | 0 | 0 |
| 53 | [azure-upgrade](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-upgrade) | microsoft/azure-skills | 837,992 | 0 → 0 | 3 → 3 | 0 | 0 |
| 54 | [azure-enterprise-infra-planner](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-enterprise-infra-planner) | microsoft/azure-skills | 814,653 | 0 → 0 | 0 → 0 | 0 | 0 |
| 55 | [azure-kubernetes](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-kubernetes) | microsoft/azure-skills | 809,026 | 0 → 0 | 3 → 3 | 0 | 0 |
| 56 | [remotion-to-hyperframes](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/remotion-to-hyperframes) | heygen-com/hyperframes | 798,292 | 0 → 0 | 0 → 0 | 64 | 0 |
| 57 | [wizard](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/wizard) | mattpocock/skills | 755,952 | 0 → 0 | 0 → 0 | 0 | 0 |
| 59 | [airunway-aks-setup](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/airunway-aks-setup) | microsoft/azure-skills | 734,151 | 1 → 1 | 0 → 0 | 0 | 1 |
| 60 | [entra-agent-id](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/entra-agent-id) | microsoft/azure-skills | 710,260 | 0 → 0 | 3 → 3 | 0 | 0 |
| 61 | [to-questionnaire](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/to-questionnaire) | mattpocock/skills | 704,811 | 1 → 1 | 0 → 0 | 0 | 1 |
| 62 | [writing-for-agents](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/writing-for-agents) | mattpocock/skills | 701,399 | 0 → 0 | 1 → 1 | 0 | 0 |
| 63 | [slideshow](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/slideshow) | heygen-com/hyperframes | 700,308 | 0 → 0 | 0 → 0 | 0 | 0 |
| 64 | [caveman](https://github.com/juliusbrussee/caveman/tree/95227c7c981aa64e97c2398cb3d704e2612fe4b7/skills/caveman) | juliusbrussee/caveman | 695,556 | 0 → 0 | 0 → 0 | 0 | 0 |
| 65 | [azure-reliability](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-reliability) | microsoft/azure-skills | 673,612 | 0 → 0 | 3 → 3 | 0 | 0 |
| 67 | [remotion-render](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-render) | remotion-dev/skills | 663,111 | 1 → 1 | 1 → 1 | 1 | 1 |
| 69 | [google-agents-cli-adk-code](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-adk-code) | google/agents-cli | 661,993 | 1 → 1 | 15 → 1 | 0 | 1 |
| 70 | [google-agents-cli-deploy](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-deploy) | google/agents-cli | 660,953 | 1 → 1 | 4 → 1 | 0 | 1 |
| 71 | [google-agents-cli-publish](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-publish) | google/agents-cli | 660,799 | 1 → 1 | 0 → 0 | 0 | 1 |
| 72 | [remotion-create](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-create) | remotion-dev/skills | 659,264 | 1 → 1 | 2 → 2 | 1 | 1 |
| 73 | [remotion-captions](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-captions) | remotion-dev/skills | 659,107 | 1 → 1 | 1 → 1 | 1 | 1 |
| 74 | [google-agents-cli-workflow](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-workflow) | google/agents-cli | 658,731 | 4 → 4 | 6 → 0 | 0 | 1 |
| 75 | [google-agents-cli-eval](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-eval) | google/agents-cli | 658,702 | 1 → 1 | 68 → 0 | 0 | 1 |
| 76 | [google-agents-cli-scaffold](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-scaffold) | google/agents-cli | 658,550 | 1 → 1 | 1 → 0 | 0 | 1 |
| 77 | [google-agents-cli-observability](https://github.com/google/agents-cli/tree/e03bee121cbfe5761964b3ddbdc1ac252f45b756/skills/google-agents-cli-observability) | google/agents-cli | 658,514 | 1 → 1 | 16 → 0 | 0 | 1 |
| 78 | [wait-what](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/productivity/wait-what) | mattpocock/skills | 653,859 | 1 → 1 | 0 → 0 | 0 | 1 |
| 79 | [git-guardrails-claude-code](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/misc/git-guardrails-claude-code) | mattpocock/skills | 649,310 | 0 → 0 | 2 → 2 | 0 | 0 |
| 80 | [remotion-markup](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-markup) | remotion-dev/skills | 649,281 | 1 → 1 | 5 → 5 | 1 | 1 |
| 81 | [remotion-interactivity](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-interactivity) | remotion-dev/skills | 638,745 | 1 → 1 | 0 → 0 | 1 | 1 |
| 82 | [remotion-docs](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-docs) | remotion-dev/skills | 637,778 | 1 → 1 | 0 → 0 | 1 | 1 |
| 83 | [remotion-saas](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-saas) | remotion-dev/skills | 635,045 | 1 → 1 | 0 → 0 | 1 | 1 |
| 84 | [writing-beats](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/in-progress/writing-beats) | mattpocock/skills | 630,299 | 1 → 1 | 0 → 0 | 0 | 1 |
| 85 | [writing-shape](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/in-progress/writing-shape) | mattpocock/skills | 630,080 | 1 → 1 | 0 → 0 | 0 | 1 |
| 86 | [writing-fragments](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/in-progress/writing-fragments) | mattpocock/skills | 628,885 | 1 → 1 | 0 → 0 | 0 | 1 |
| 87 | [remotion-upgrade](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-upgrade) | remotion-dev/skills | 627,328 | 1 → 1 | 0 → 0 | 1 | 1 |
| 88 | [scaffold-exercises](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/misc/scaffold-exercises) | mattpocock/skills | 627,326 | 0 → 0 | 0 → 0 | 0 | 0 |
| 89 | [remotion-multimedia](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-multimedia) | remotion-dev/skills | 625,756 | 1 → 1 | 0 → 0 | 1 | 1 |
| 90 | [migrate-to-shoehorn](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/misc/migrate-to-shoehorn) | mattpocock/skills | 622,894 | 0 → 0 | 2 → 2 | 0 | 0 |
| 91 | [remotion-maps](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-maps) | remotion-dev/skills | 620,862 | 1 → 1 | 2 → 2 | 1 | 1 |
| 93 | [remotion-studio](https://github.com/remotion-dev/skills/tree/2d814248b8204fd4ee081ec67a8d334f020a3b88/skills/remotion-studio) | remotion-dev/skills | 618,000 | 1 → 1 | 0 → 0 | 1 | 1 |
| 94 | [figma](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/figma) | heygen-com/hyperframes | 608,094 | 0 → 0 | 0 → 0 | 3 | 0 |
| 95 | [loop-me](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/in-progress/loop-me) | mattpocock/skills | 589,194 | 2 → 2 | 0 → 0 | 0 | 1 |
| 96 | [claude-handoff](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/in-progress/claude-handoff) | mattpocock/skills | 570,205 | 2 → 2 | 0 → 0 | 0 | 1 |
| 97 | [emil-design-eng](https://github.com/emilkowalski/skills/tree/82d613b20ae1ef6e8c1951232d8f8edabf784f95/skills/emil-design-eng) | emilkowalski/skills | 562,692 | 0 → 0 | 2 → 2 | 0 | 0 |
| 100 | [reverse-any-video](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/reverse-any-video) | heygen-com/hyperframes | 537,679 | 0 → 0 | 0 → 0 | 0 | 0 |
| 101 | [ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill/tree/320c80e692ff2a57f8a6ad53d3b300f57d0acc38/.claude/skills/ui-ux-pro-max) | nextlevelbuilder/ui-ux-pro-max-skill | 534,002 | 0 → 0 | 0 → 0 | 45 | 0 |
| 102 | [style-sampling](https://github.com/heygen-com/hyperframes/tree/c81470f7045049569f61d91c9dcdef2c8e69bb25/skills/style-sampling) | heygen-com/hyperframes | 531,581 | 0 → 0 | 0 → 0 | 0 | 0 |
| 103 | [lark-doc](https://github.com/larksuite/cli/tree/c1a2a8afdbabd612be2294feb862a0f8277203f4/skills/lark-doc) | larksuite/cli | 531,537 | 21 → 23 | 3 → 3 | 0 | 1 |
| 104 | [supabase-postgres-best-practices](https://github.com/supabase/agent-skills/tree/c9be0e931b7930f7d02126d04774d904c381e7d7/skills/supabase-postgres-best-practices) | supabase/agent-skills | 531,034 | 0 → 0 | 0 → 0 | 31 | 0 |
| 105 | [azure-app-onboard](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-app-onboard) | microsoft/azure-skills | 528,382 | 0 → 0 | 9 → 9 | 0 | 0 |
| 106 | [lark-base](https://github.com/larksuite/cli/tree/c1a2a8afdbabd612be2294feb862a0f8277203f4/skills/lark-base) | larksuite/cli | 528,209 | 15 → 15 | 3 → 3 | 0 | 1 |
| 107 | [azure-app-onboard-prereq](https://github.com/microsoft/azure-skills/tree/0d4ddd407ee765b60b432b58b725ee0a7094e19e/skills/azure-app-onboard-prereq) | microsoft/azure-skills | 528,171 | 0 → 0 | 5 → 2 | 0 | 0 |
| 108 | [lark-shared](https://github.com/larksuite/cli/tree/c1a2a8afdbabd612be2294feb862a0f8277203f4/skills/lark-shared) | larksuite/cli | 527,938 | 2 → 2 | 0 → 0 | 1 | 1 |
| 109 | [lark-drive](https://github.com/larksuite/cli/tree/c1a2a8afdbabd612be2294feb862a0f8277203f4/skills/lark-drive) | larksuite/cli | 525,185 | 123 → 130 | 3 → 3 | 0 | 1 |
| | **Total** | | | **256 → 235** | **432 → 195** | **3,648** | |

## Labeled package runner benchmark

We reviewed ten pinned SKILL.md entry points from the table above for one binary question. Does the document instruct a reader to run an unversioned package through a supported package manager? Each file contributes one prediction based on the presence of QUALITY_SCRIPT_PIN. The historical table above has no ground truth and contributes no accuracy counts.

| Source build | True positives | False positives | False negatives | True negatives | Precision | Recall |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 036ef49145b355fc782c9b2f53ed9dda26564104 | 1 | 0 | 1 | 8 | 100% | 50% |
| Issue 3 changes | 2 | 0 | 0 | 8 | 100% | 100% |

Rank 1 uses bare npx and was missed by beta.8. Rank 2 installs an unversioned npm package. Ranks 3–6 define npx as shorthand for a local Node wrapper on line 6. We labeled these negative along with ranks 7, 10, 12 and 14, which lack a matching install or runner instruction. The first implementation flagged all four shorthands. We added a regression and refined the rule on this sample. The 50 percentage point gain in recall and unchanged precision describe a small development set with only two positives. They do not predict performance on new catalogs or other rules.

To reproduce, build the baseline commit and current tree separately with `cargo build --locked --release`. From each linked tree above, place the raw SKILL.md bytes in a directory under the decimal rank without an extension. The [label file](../tests/public-labels.json) pins ranks, names, expected presence and SHA-256. Run from the current repository root.

```sh
python3 scripts/benchmark-review.py /path/to/numbered-files /path/to/beta8/skill-checker target/release/skill-checker
```

The Python standard-library harness verifies bytes, stages each entry point alone in a temporary directory and runs each checker offline. It rejects incomplete scans. It ignores unrelated diagnostics such as missing resources in the isolated copies. Precision is TP/(TP+FP) and recall is TP/(TP+FN). The [synthetic CLI pairs](../tests/review.jsonl) separately test positions, severity, exit codes and negative cases.
