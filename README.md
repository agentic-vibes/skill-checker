# Skill Checker

A read-only CLI for reviewing Agent Skills before sharing them or adding them to CI. It checks SKILL.md, local references and host metadata, estimates context cost and identifies instructions worth reviewing. One binary works across repositories. All analysis runs locally without a network connection, credentials, subprocesses or a model.

**v0.1.0-beta.1** is a source and dry-build preview. No published release, package registry or Homebrew tap is assumed. The beta never edits a skill. It cannot certify safety, activation or output quality.

## Try it

With Go 1.27.5 installed, build from the repository root.

```sh
go build -o skill-checker ./cmd/skill-checker
./skill-checker --version
./skill-checker check testdata/good
./skill-checker rules list --profile standard
./skill-checker rules explain SPEC_NAME
```

A prebuilt binary needs no language runtime. See [verified archive installation, GitHub Actions and updates](docs/distribution.md).

```sh
skill-checker check skills/
skill-checker check --mode skill skills/code-review
skill-checker check skills/code-review/SKILL.md .agents/skills
skill-checker check --profile claude-code --verbose .claude/skills
skill-checker check --profile codex --format json --fail-on warning skills/
skill-checker check --config skill-checker.yaml --format github skills/
```

Put flags before paths. Use `--` before filenames beginning with a dash. Each input is a separate scope. Discovery stops at the first skill in each subtree. Use `--mode skill` to require the file directly in the requested directory. A missing input, an empty scope or an exhausted scan budget fails the run.

| Exit | Meaning |
| --- | --- |
| 0 | Scan completed below the threshold |
| 1 | At least one unsuppressed error, or a warning with `--fail-on warning` |
| 2 | Invalid invocation, configuration or input, incomplete scan or internal error |

The default is `--fail-on error` with text output. JSON v1 on stdout contains `schemaVersion`, `toolVersion`, `profiles`, `complete`, optional `reason`, `summary`, `findings`, aggregate `metrics` and `skillMetrics`. Check the exit status first. Argument and configuration errors can produce only stderr. Every reported finding includes an ID, category, severity, relative path, message, suggestion, source and status. Unknown coordinates are omitted. GitHub output uses annotations. Text and GitHub support `--verbose`.

## Profiles

| Profile | Supported scope |
| --- | --- |
| `standard` | Six portable fields, exact filename, strict YAML policy, local references, catalog conflicts and advisory checks |
| `claude-code` | Also checks boolean invocation flags, text agent/model/argument hints, fork context, basic hook structure and tool lists. Signals host extensions and dynamic commands without executing them |
| `codex` | Also checks optional agents/openai.yaml interface values, relative icons, invocation policy and basic dependency declarations. Never contacts MCP servers |

The five categories separate format checks (`spec`), usability (`quality`), review signals (`security`), host and catalog behavior (`compatibility`) and local policy (`project`). See the [rule catalog and source revisions](docs/rules.md), [configuration and limits](docs/configuration.md) and [pilot and test evidence](docs/verification.md).

## Development

```sh
go mod verify
gofmt -l cmd internal scripts
go vet ./...
go test ./...
go test -race ./...
go run ./scripts
```

The last command builds unsigned archives and a SHA-256 manifest in dist/. Publishing is separate. See [AGENTS.md](AGENTS.md) for the architecture and [MIT license](LICENSE) for reuse.
