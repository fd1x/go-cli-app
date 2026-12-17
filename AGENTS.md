# AGENTS.md — go-cli-app

Bootstrap for Go command-line applications and services: root command, configuration, logging and build metadata. It must never import an HTTP router or server toolkit; those belong in the application.

## Table of Contents

1. [Build & Test](#build--test)
2. [Conventions](#conventions)
3. [Known problems](#known-problems)
4. [Versioning](#versioning)

## Build & Test

**Always use Taskfile commands. Never run bare `go test`, `go build`, `golangci-lint`, or any build/test/lint command directly.** `task test`, `task lint`, `task fuzz` (30s per target; Go replays saved crashers during a normal `go test`, so CI catches regressions without a fuzzing step).

The Taskfile includes shared task files from a sibling `../tooling` checkout when one exists and falls back to plain Go tooling when it does not:
`go test -race`, then `gofmt`, `golangci-lint` v2 with the public `golangci.yml` CI uses (fetched from `fd1x/.github`) and `govulncheck`, which must be installed. `task fuzz` needs `../tooling`. CI does not use the Taskfile.

## Conventions

- **Dependency budget is the point.** `buildinfo` and `logging` are stdlib-only; `config` adds viper and `go.yaml.in/yaml/v3`, which viper already pulls in; `cli` adds cobra. Nothing else enters without the same justification an application would need.
- **`log/slog` is the only logger.** The `ContextAttrs` hook exists so applications can inject trace correlation without this module taking a tracing dependency; do not add one here.
- **No default encodes a deployment.** Protocol constants and operational timeouts may default; organization names, hostnames, repositories, and product names may not. `config.ForbiddenDefaults` is how applications pin this in their own tests.
- **Errors name environment variables, not viper keys**; see `Config.EnvName`. An operator reads `MYAPP_GITHUB_TOKEN is required`, never `github.token is required`.
- **No `_FILE` indirection for secrets.** Secret managers inject into the environment; a second resolution path serves nobody.
- **This module is public.** Nothing naming a downstream application, organization, hostname or deployment goes in code, tests, fixtures, or docs.
- **Examples are tests.** Every package keeps runnable `Example` functions in `example_test.go`, with `// Output:` wherever the output is deterministic; the README links to them instead of copying them.

## Known problems

- `config.LoadEnvFile` fills gaps only: a value already set in the environment always wins over the dotenv file. Tests that need a clean slate must unset first (see `dotenv_test.go`).
- `config.LoadYAMLFile` checks the whole file before setting anything, unlike `LoadEnvFile`, which stops at a bad line with the lines before it set. A list becomes its items joined with spaces, which `GetStringSlice` splits on whitespace, so an item holding whitespace is refused.
  Values are read from the YAML node as written, never decoded, so `1.10` stays `1.10`. Errors name the key and line, never a value.
- `parseEnvLine` deliberately does **no** variable expansion: a secret containing `$` must survive byte-for-byte.
- `logging.New` never calls `slog.SetDefault`; applications opt in themselves.
- `buildinfo.CacheToken` is process-stable but restart-variable in dev builds; that is its job, so do not cache it differently.

## Versioning

Semver tags (`v0.x.y`), as `go get` requires; the tag workflow mints them on merge to `main`. Date-based tags do not apply to importable modules.
