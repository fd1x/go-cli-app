package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ctxKey int

const requestIDKey ctxKey = iota

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in      string
		want    slog.Level
		wantErr bool
	}{
		{"", slog.LevelInfo, false},
		{"info", slog.LevelInfo, false},
		{"INFO", slog.LevelInfo, false},
		{"debug", slog.LevelDebug, false},
		{"warn", slog.LevelWarn, false},
		{"warning", slog.LevelWarn, false},
		{"error", slog.LevelError, false},
		{" error ", slog.LevelError, false},
		{"verbose", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseLevel(tt.in)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNew_UnknownLevelFailsLoudly(t *testing.T) {
	_, err := New(Options{Level: "loud"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "loud")
}

func TestNew_EmitsJSON(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(Options{Level: "debug", Writer: &buf})
	require.NoError(t, err)

	log.Debug("hello", "answer", 42)

	var rec map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &rec))
	assert.Equal(t, "hello", rec["msg"])
	assert.InEpsilon(t, 42.0, rec["answer"], 0.001)
}

func TestNew_LevelFilters(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(Options{Level: "warn", Writer: &buf})
	require.NoError(t, err)

	log.Info("dropped")
	assert.Empty(t, buf.String())

	log.Warn("kept")
	assert.Contains(t, buf.String(), "kept")
}

func TestNew_ContextAttrs(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(Options{
		Writer: &buf,
		ContextAttrs: func(ctx context.Context) []slog.Attr {
			if id, ok := ctx.Value(requestIDKey).(string); ok {
				return []slog.Attr{slog.String("request_id", id)}
			}
			return nil
		},
	})
	require.NoError(t, err)

	ctx := context.WithValue(context.Background(), requestIDKey, "req-123")
	log.InfoContext(ctx, "with id")
	log.Info("without id")

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	require.Len(t, lines, 2)

	var first, second map[string]any
	require.NoError(t, json.Unmarshal(lines[0], &first))
	require.NoError(t, json.Unmarshal(lines[1], &second))

	assert.Equal(t, "req-123", first["request_id"])
	assert.NotContains(t, second, "request_id")
}

// Context attrs behave like record attrs: a logger with an open group nests
// them inside it. This pins that documented behavior.
func TestNew_ContextAttrsSurvivesWithAttrsAndGroups(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(Options{
		Writer: &buf,
		ContextAttrs: func(ctx context.Context) []slog.Attr {
			if id, ok := ctx.Value(requestIDKey).(string); ok {
				return []slog.Attr{slog.String("request_id", id)}
			}
			return nil
		},
	})
	require.NoError(t, err)

	ctx := context.WithValue(context.Background(), requestIDKey, "req-456")
	log.With("component", "api").WithGroup("detail").InfoContext(ctx, "derived", "k", "v")

	var rec map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &rec))
	assert.Equal(t, "api", rec["component"])
	detail, ok := rec["detail"].(map[string]any)
	require.True(t, ok, "expected attrs nested under the open group")
	assert.Equal(t, "req-456", detail["request_id"])
}

func TestNew_TextFormat(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(Options{Format: "text", Writer: &buf})
	require.NoError(t, err)

	log.Info("hello", "k", "v")
	assert.Contains(t, buf.String(), "msg=hello")
	assert.Contains(t, buf.String(), "k=v")
}

func TestNew_UnknownFormatFails(t *testing.T) {
	_, err := New(Options{Format: "yaml"})
	require.Error(t, err)
}
