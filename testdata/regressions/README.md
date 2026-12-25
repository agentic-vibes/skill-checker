# Offline red and green skill examples

Run `go test -count=1 -v ./internal/cli -run TestRedGreen`. To isolate one case, append its directory name to the test name, for example `-run TestRedGreen/code-review-github`.

These are small, original examples based on patterns in the [seven pinned catalogs](../../docs/beta3-results.md). Each pair uses the same skill directory and policy. The test copies each Markdown file to SKILL.md in a temporary catalog, supplies an inert shared helper where needed and calls the CLI with `--fail-on warning`. No external repository, network or script execution is required.

Red must return 1 with the expected rule, path, line and count. Green must return 0 with one checked skill and no findings or suppressions. Both formats must report a complete scan. The pairs model checker behavior under the standard profile. An illustrative path or host-specific field can be intentional.

| Directory | Source | Red condition | Green change |
| --- | --- | --- | --- |
| code-review-github | AI Olympus | Local post-inline-review.sh path | Link to the shared helper |
| api-guide | Anthropic | Multiline description over 1024 characters | Shorten the trigger |
| agents-sdk | Cloudflare | Inline unversioned package install | Pin a sample version |
| create-branch | Sentry | Host-only argument-hint | Use portable metadata |
| openai-docs | OpenAI | Site-relative link outside the scan root | Use a full web URL |
| writing-skills | Superpowers | Two missing script calls on one line | Explicitly describe the paths as examples |
| composition-patterns | Vercel | Name differs from the directory | Match the directory |
