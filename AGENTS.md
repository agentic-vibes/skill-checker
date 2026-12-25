# Working on Skill Checker

Reproduce the request at the CLI first. Keep cmd thin. internal/cli owns flags and exits,
config owns explicit local policy, discovery bounds reads, parser tracks source positions,
rules owns the registry and predicates, checker coordinates graphs, report renders model values.
Keep consumer names and policy out of runtime code.

Treat content as hostile data. No network, child processes, repository imports, writes,
automatic config discovery or secret-bearing diagnostics in the checker. Bound work,
fail incomplete scans with 2 and sort results. Document changes to flags, JSON, sources
and dependencies. Add positive and negative behavior tests per rule and run gofmt,
go vet ./..., go test -race ./... and the built CLI before handing off.

## Bug fixes

Every bug fix must include a regression test or another automated test that
demonstrates the defect and verifies the correction. Reproduce the failure
before the fix, run the test after the fix and keep it in the suite. For CLI
regressions, check the exact finding and exit code. Use small offline examples
such as the red and green pairs in testdata/regressions.

## v0.1 plan
1. Exercise version, rule discovery and strict frontmatter on a single skill.
2. Walk bounded catalogs, check local graphs, profiles and declarative policies.
3. Exercise reports, failure paths and two independent consumers offline.
4. Verify parity, benchmarks, CI and reproducible dry archives. Publishing is separate.
