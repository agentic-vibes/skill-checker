# Beta verification

See [beta.8 verification](beta8-results.md) for the current Rust test commands and comparison with Go. The records below describe earlier revisions.

## Beta 7 CLI verification

See the [beta 6 and beta 7 comparison](beta7-results.md) for the repeated CLI runs and the separate shared instruction policy.

## Beta 6 CLI verification

See the [beta 5 and beta 6 comparison](beta6-results.md) for all 83 AI Olympus skills, the isolated path correction and a second run on 100 pinned public skills.

## Beta 4 CLI verification

Tested the Darwin arm64 archive on a disposable checkout of [AI Olympus 4db640e](https://github.com/pekral/ai-olympus/tree/4db640e4f7afd666c1c70cc5598cd564c4014833). Copy [pilot.yaml](pilot.yaml) to that checkout as policy.yaml and run from its root.

```sh
skill-checker check --config policy.yaml --profile claude-code skills
skill-checker explain --config policy.yaml --profile claude-code 79d50f08 skills
skill-checker check --config policy.yaml --profile claude-code --verbose skills
```

The initial scan covered 83 skills and returned 1 error, 151 warnings, 106 informational findings and 1 suppression. Short and full fingerprints produced the same explanation as the verbose report. It identified the local reference at skills/code-review-github/SKILL.md line 16, the matching helper under commands/_shared/code-review-github and the assertion at tests/Installer/InlineReviewCommentsTest.php line 402.

Replacing the reference in both files with `<commands>/_shared/code-review-github/post-inline-review.sh` in the disposable copy reduced errors to zero. The other counts were unchanged, the scan returned 0 and the previous fingerprint returned 2. This was a static CLI check. The consumer's PHP tests were not run.

Using tiktoken 0.12.0 with `o200k_base`, stdout took 5,417 tokens in compact mode, 9,293 in text mode, 37,734 in full JSON, 55,356 in verbose mode and 210 for the single explanation. Prefer compact output followed by targeted explanations.

## Earlier development build output comparison

Using the [same seven catalog revisions and profiles](beta3-results.md), the development CLI checked 228 skills. For each catalog, expanding the compact groups reproduced the full JSON findings including multiplicity, rule, severity, status, message, suggestion, path, line, column and suppression reason. All 1,200 findings were accounted for. The compact format omits fingerprints and detailed metrics.

An external measurement using tiktoken 0.12.0 with `o200k_base` counted 26,869 tokens for the compact reports, 42,591 for text and 155,625 for full JSON. AI Olympus used 3,738, 9,293 and 37,758 respectively. Counts include stdout only. The tokenizer is a measurement tool and adds no CLI dependency. Savings depend on repetition and the tokenizer.

## Beta 3 CLI comparison

See [seven pinned catalogs](beta3-results.md) for before-and-after results, offline checks and known limitations.

## Beta 2 pilot — 2026-12-25

See [the full checkout comparison](pilot-results.md) for updated measurements and corrections. The remaining sections record the original beta 1 tests.

## Reproduction and scope

The initial remote revision a4a810575d991982b2434df53105aa9e434a823b contained only LICENSE. The command was absent. The beta adds check, rules list, rules explain, --help and --version. No fix command is available.

On macOS arm64 with Go 1.27.5, gofmt, go mod verify, go vet, Staticcheck v0.8.2, ShellCheck, go test ./... and go test -race ./... succeeded. The rule matrix exercises every registered ID and checks clean fixtures. Internal statement coverage was 91.9% using the commands below.

```sh
go test -coverpkg=./internal/... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go test ./internal/parser -fuzz=FuzzDocument -fuzztime=6s -parallel=3
go test ./internal/checker -fuzz=FuzzPath -fuzztime=6s -parallel=3
go test ./internal/checker -bench=BenchmarkCatalog -benchtime=3x -benchmem
```

Bounded fuzz runs passed with 148947 parser executions and 12523 path executions. BenchmarkCatalog generated 1000 small independent skill directories with the same description, exercising duplicate detection. Apple M4 Pro, three iterations, 110491875 ns/op and 35928901 B/op. The timed loop excludes fixture creation. Large connected resource graphs have different costs.

Two dry builds produced identical manifests for all six platforms. SHA-256 verification passed for all archives. The extracted macOS arm64 binary reported 0.1.0-beta.1. The installer harness accepted the correct local archive and rejected corruption and a floating version. The generated cask passed Ruby syntax validation. No public downloads, hosted release, signing, notarization or tap installation were attempted.

## Reference comparison

Run `python scripts/parity.py /path/to/skill-checker` in a development environment containing skills-ref from the pinned [source tree](https://github.com/agentskills/agentskills/tree/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref). The actual run used Python 3.13.11 and strictyaml 1.7.3. All eight expected pairs matched.

| Case | skills-ref | Beta standard |
| --- | --- | --- |
| Canonical, NFKC fullwidth letter, quoted numeric metadata | Accept | Accept |
| Uppercase mismatch, unknown field | Reject | Reject |
| Lowercase filename, numeric metadata | Accept | Reject |
| Quoted description containing three consecutive hyphens | Reject | Accept |

## Nonblocking pilot

Compared both tools on an archive of [AI Olympus 7c8b539](https://github.com/pekral/ai-olympus/tree/7c8b539299c7c22f502d125e244748090ddf9823). The working tree and Composer scripts were unchanged. Copy the [original pilot policy](https://github.com/agentic-vibes/skill-checker/blob/b1c99bfe4f81043d77510fd8e05583f12f0e13c7/docs/pilot.yaml) to the root of the disposable snapshot as skill-checker.yaml. Run these commands there with both executables on PATH.

```sh
skill-check check skills --no-security-scan --format github
skill-checker check --config skill-checker.yaml --format json skills
skill-checker check --config skill-checker.yaml --profile claude-code --format json skills
```

| Tool | Exit | Errors | Warnings | Info | Suppressed |
| --- | ---: | ---: | ---: | ---: | ---: |
| skill-check 1.2.0 | 0 | 0 | 6 | 0 | 0 |
| Beta standard, 83 skills | 1 | 6 | 1633 | 152 | 1 |
| Beta claude-code, 83 skills | 1 | 3 | 1633 | 155 | 1 |

All six prior signals were accounted for. The three unknown disable-model-invocation fields become errors under strict policy and portability information under Claude Code. The previous whitespace-based body warnings on code-review, interactive-testing and pr-summary also appear among eleven estimated token warnings. Eight extra estimates reflect the different measurement method.

- code-review-github/SKILL.md line 16 mentions scripts/post-inline-review.sh. That skill-relative path is missing. The script exists under commands/_shared/code-review-github/.
- x-brand-writing/references/usage.md lines 97 and 131 reference assets/social-preview.png. The file is tracked at this revision but excluded from git archive by .gitattributes. These two errors apply only to the exported package.
- repository-maintenance/templates/maintenance-agent.md line 3 refers to maintenance.json. The consumer's scripts/package.py generates it alongside the installed guide. The pilot records one justified suppression.
- The pilot resolves @rules/ and @skills/ from the config root. Linked skill entries are checked for existence and scanned independently. The graph still produces 1108 cycle warnings and 116 depth warnings. Many links occur in multiple instruction contexts. These counts do not represent unique defects. Additional warnings comprise 374 dynamic command signals, 20 risky command signals, four script hints and the eleven token estimates. The previous command disabled security scanning. Review command examples manually.
- The 152 standard information items include 123 potential orphans and 29 dynamic references. Language imports, prose references and generated paths can explain some results. Keep this pilot nonblocking. Propose a separate errors-only CI step after reviewing genuine errors. Composer migration and auto-fix remain separate work.

The archive binary also scanned an unrelated local collection of 33 skills without project configuration. It completed with 13 errors, 26 warnings and four information items. The built-CLI tests run two synthetic consumers with different alias prefixes and local policies.

For offline verification, macOS sandbox-exec denied network access and file writes. The process had an empty HOME, an unavailable PATH and no inherited environment. Version and both rule commands exited 0. Two complete standard pilot scans exited 1 with identical 599154-byte JSON, SHA-256 `b13fecf4a2956045b7515e75ac9e6e1e4eb942595158d786cb3c5d219a8a8115`. The digest describes this snapshot and policy only.
