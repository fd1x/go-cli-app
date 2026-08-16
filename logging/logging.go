// Package logging is the house slog bootstrap: structured JSON to stdout at
// a configured level, with the container platform doing collection. It adds
// one extension point — ContextAttrs — so an application can enrich every
// record from the request context (the canonical use is trace correlation:
// injecting dd.trace_id and dd.span_id from an OpenTelemetry span) without
// this package taking a tracing dependency.
package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Options configures New. The zero value is a production-appropriate
// default: info-level JSON to stdout.
type Options struct {
	// Level is one of debug, info, warn, error (case-insensitive).
	// Empty means info.
	Level string

	// Format is "json" (default) or "text" — the latter for humans at a
	// terminal during development.
	Format string

	// Writer receives the JSON records. Nil means os.Stdout.
	Writer io.Writer

	// ContextAttrs, when non-nil, is called for every record with the
	// record's context; the attrs it returns are appended to the record.
	// Return nil when there is nothing to add. Keep it cheap — it runs on
	// every log call.
	//
	// Like any record attr, the injected attrs land inside whatever group
	// the logger has open: a logger derived via WithGroup("detail") nests
	// them under "detail". Correlation fields that must stay top-level
	// (dd.trace_id and friends) should therefore be logged through loggers
	// without open groups — which request loggers are.
	ContextAttrs func(ctx context.Context) []slog.Attr
}

// New returns a configured *slog.Logger. It never sets the process-global
// default logger; callers that want that call slog.SetDefault themselves.
func New(opts Options) (*slog.Logger, error) {
	level, err := ParseLevel(opts.Level)
	if err != nil {
		return nil, err
	}

	w := opts.Writer
	if w == nil {
		w = os.Stdout
	}

	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(opts.Format)) {
	case "", "json":
		handler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	case "text":
		handler = slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})
	default:
		return nil, fmt.Errorf("unknown log format %q (want json or text)", opts.Format)
	}
	if opts.ContextAttrs != nil {
		handler = &contextHandler{next: handler, attrs: opts.ContextAttrs}
	}

	return slog.New(handler), nil
}

// ParseLevel maps a config string to a slog.Level; empty means info, and an
// unrecognized value errors so a typo fails at startup.
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unknown log level %q (want debug, info, warn, or error)", s)
	}
}

// contextHandler appends application-supplied attrs derived from the
// record's context before delegating.
type contextHandler struct {
	next  slog.Handler
	attrs func(ctx context.Context) []slog.Attr
}

func (h *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if extra := h.attrs(ctx); len(extra) > 0 {
		r = r.Clone()
		r.AddAttrs(extra...)
	}
	return h.next.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{next: h.next.WithAttrs(attrs), attrs: h.attrs}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{next: h.next.WithGroup(name), attrs: h.attrs}
}
