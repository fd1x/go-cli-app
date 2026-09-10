# go-cli-app

The bootstrap every FD1x Go binary starts from: one way to build a root
command, read configuration, log, and report a version. Consumers wire these
four packages in `main` and keep their own code free of cobra boilerplate,
global viper state, and second loggers.

## Packages

- **`cli`** — the house cobra skeleton. `cli.NewRoot(name, short)` returns a
  root with errors returned to `main` exactly once, no usage dump on a failed
  subcommand, and a `version` subcommand wired to `buildinfo`.
- **`config`** — the house viper bootstrap. `config.New(prefix, defaults)`
  wires the env prefix, dot-to-underscore key mapping, and `AutomaticEnv`;
  `RequireString` fails loudly naming the exact variable an operator must
  set; `LoadEnvFile` fills gaps from an optional dotenv file without
  overriding the platform. Defaults never encode deployment-specific values
  — `ForbiddenDefaults` lets a test enforce that.
- **`logging`** — the house slog bootstrap: structured JSON to stdout, with
  a `ContextAttrs` hook so applications can enrich every record from the
  request context (trace correlation) without this package taking a tracing
  dependency.
- **`buildinfo`** — build metadata injected at link time. Stamp
  `Version`, `Commit`, and `Date` via `-ldflags`; unstamped builds report
  `dev`, and `CacheToken` gives static assets a cache-busting token that is
  stable per release and fresh per dev restart.

## Usage

```go
var cfg = config.New("MYAPP", func(v *viper.Viper) {
    v.SetDefault("server.port", 4743)
})

func main() {
    logger, err := logging.New(logging.Options{Level: cfg.GetString("log.level")})
    if err != nil {
        log.Fatal(err)
    }
    slog.SetDefault(logger)

    root := cli.NewRoot("myapp", "Does the thing")
    root.AddCommand(serveCommand())
    // NewRoot silences cobra's own error printing, so main reports once.
    if err := root.ExecuteContext(context.Background()); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

Every setting is reachable as `MYAPP_<KEY>` in the environment; `server.port`
reads `MYAPP_SERVER_PORT`. Runnable examples live in the `cli`, `config`, and
`logging` packages' `example_test.go` files.

Stamping:

```sh
go build -ldflags "\
  -X github.com/fd1x/go-cli-app/buildinfo.Version=v20260101-1 \
  -X github.com/fd1x/go-cli-app/buildinfo.Commit=$(git rev-parse --short HEAD) \
  -X github.com/fd1x/go-cli-app/buildinfo.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
```

## Development

Taskfile only: `task test`, `task lint`, `task fuzz`, `task cover`. The lint
config is the fleet's shared `golangci.yml`; the fuzz corpus for the dotenv
parser replays on every `go test`.

## Consumers

Every FD1x Go binary.
The adoption pattern for new binaries is documented in
the meta repo's `GO-STANDARDS.md`.
