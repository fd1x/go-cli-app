# go-cli-app

[![Go Reference](https://pkg.go.dev/badge/github.com/fd1x/go-cli-app.svg)](https://pkg.go.dev/github.com/fd1x/go-cli-app)

A small bootstrap for Go command-line applications and services: one way to build a root command, read configuration from the environment, log with `log/slog`, and report a version. Wire the four packages in `main` and keep the rest of the program free of cobra boilerplate, global viper state and a second logger.

## Install

```sh
go get github.com/fd1x/go-cli-app@latest
```

Requires Go 1.27.4 or later.

## Packages

- **[`cli`](https://pkg.go.dev/github.com/fd1x/go-cli-app/cli)**: `cli.NewRoot(name, short)` returns a cobra root that returns errors to `main` exactly once,
  does not dump usage on a failed subcommand, and has a `version` subcommand wired to `buildinfo`. See [`cli/example_test.go`](cli/example_test.go).
- **[`config`](https://pkg.go.dev/github.com/fd1x/go-cli-app/config)**: `config.New(prefix, defaults)` wires a viper instance for environment-first lookup (`server.port` reads `MYAPP_SERVER_PORT`).
  `RequireString` fails naming the exact variable to set, `LoadEnvFile` fills gaps from an optional dotenv file without overriding the environment,
  and `ForbiddenDefaults` lets a test prove no default encodes a deployment-specific value. See [`config/example_test.go`](config/example_test.go).
- **[`logging`](https://pkg.go.dev/github.com/fd1x/go-cli-app/logging)**: `logging.New(opts)` returns a JSON (or text) `*slog.Logger`. The `ContextAttrs` hook enriches every record from the request context,
  such as trace correlation, without this package taking a tracing dependency. See [`logging/example_test.go`](logging/example_test.go).
- **[`buildinfo`](https://pkg.go.dev/github.com/fd1x/go-cli-app/buildinfo)**: `Version`, `Commit` and `Date`, stamped at link time. Unstamped builds report `dev`;
  `CacheToken` gives static assets a cache-busting token that is stable per release and fresh per dev restart. See [`buildinfo/example_test.go`](buildinfo/example_test.go).

The examples are `Example` test functions, so `go test` compiles them and checks their output.

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log/slog"
    "os"

    "github.com/spf13/cobra"
    "github.com/spf13/viper"

    "github.com/fd1x/go-cli-app/cli"
    "github.com/fd1x/go-cli-app/config"
    "github.com/fd1x/go-cli-app/logging"
)

func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func run() error {
    if _, err := config.LoadEnvFile("MYAPP"); err != nil {
        return err
    }
    cfg := config.New("MYAPP", func(v *viper.Viper) {
        v.SetDefault("server.port", 8080)
        v.SetDefault("log.level", "info")
    })

    logger, err := logging.New(logging.Options{Level: cfg.GetString("log.level")})
    if err != nil {
        return err
    }
    slog.SetDefault(logger)

    root := cli.NewRoot("myapp", "Does the thing")
    root.AddCommand(&cobra.Command{
        Use:   "serve",
        Short: "Run the server",
        RunE: func(cmd *cobra.Command, _ []string) error {
            slog.InfoContext(cmd.Context(), "listening", "port", cfg.GetInt("server.port"))
            return nil
        },
    })
    return root.ExecuteContext(context.Background())
}
```

Stamp the version at build time:

```sh
go build -ldflags "\
  -X github.com/fd1x/go-cli-app/buildinfo.Version=v1.2.3 \
  -X github.com/fd1x/go-cli-app/buildinfo.Commit=$(git rev-parse --short HEAD) \
  -X github.com/fd1x/go-cli-app/buildinfo.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
```

## Versioning

Releases are tagged with semantic versions. Until `v1.0.0`, a minor release may change the API; pin a version in `go.mod` and read the release notes before upgrading. The minimum Go version is the one in `go.mod` (currently Go 1.27.4).

## Contributing

Issues and pull requests are welcome. Run the checks through [Task](https://taskfile.dev):

```sh
task test   # tests with the race detector, including the examples
task lint   # gofmt, golangci-lint v2 (the config CI uses) and govulncheck
task fuzz   # every fuzz target for 30 seconds each (needs ../tooling)
```

Tests use [testify](https://github.com/stretchr/testify) (`require` for fatal checks, `assert` for soft ones). The fuzz corpus for the dotenv parser in `config/testdata` replays on every `go test`. [`AGENTS.md`](AGENTS.md) lists the conventions the code follows.

## Security

Please report vulnerabilities privately as described in [SECURITY.md](SECURITY.md), not in a public issue.

## Licence

Apache License 2.0. See [LICENSE](LICENSE).
