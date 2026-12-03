package logging_test

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/fd1x/go-cli-app/logging"
)

func ExampleNew() {
	// Structured JSON to stdout. main installs it as the
	// process default; packages then log with the top-level slog functions
	// and take no logger parameter.
	logger, err := logging.New(logging.Options{Level: "info"})
	if err != nil {
		panic(err)
	}
	prev := slog.Default()
	defer slog.SetDefault(prev)
	slog.SetDefault(logger)
}

func ExampleOptions_ContextAttrs() {
	// ContextAttrs enriches every record from the request context — the
	// canonical use is trace correlation — without this package taking a
	// tracing dependency.
	logger, err := logging.New(logging.Options{
		ContextAttrs: func(ctx context.Context) []slog.Attr {
			if id, ok := ctx.Value(requestIDKey).(string); ok {
				return []slog.Attr{slog.String("request_id", id)}
			}
			return nil
		},
	})
	if err != nil {
		panic(err)
	}
	ctx := context.WithValue(context.Background(), requestIDKey, "r-123")
	logger.InfoContext(ctx, "handled")
}

type ctxKey int

const requestIDKey ctxKey = iota

func ExampleParseLevel() {
	level, err := logging.ParseLevel("WARN")
	fmt.Println(level, err)

	// A typo fails at startup instead of silently logging at info.
	_, err = logging.ParseLevel("verbose")
	fmt.Println(err)
	// Output:
	// WARN <nil>
	// unknown log level "verbose" (want debug, info, warn, or error)
}
