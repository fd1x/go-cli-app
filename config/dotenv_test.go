package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chtemp runs the test from a temp directory so ./.env lookups are isolated.
func chtemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	return dir
}

func TestLoadEnvFile_AbsentDefaultIsFine(t *testing.T) {
	chtemp(t)

	path, err := LoadEnvFile("TESTAPP")
	require.NoError(t, err)
	assert.Empty(t, path)
}

func TestLoadEnvFile_ExplicitMissingFails(t *testing.T) {
	chtemp(t)
	t.Setenv("TESTAPP_ENV_FILE", "nope.env")

	_, err := LoadEnvFile("TESTAPP")
	require.Error(t, err)
	// The error names the hook variable so the operator knows what to fix.
	assert.Contains(t, err.Error(), "TESTAPP_ENV_FILE")
}

func TestLoadEnvFile_FillsGapsOnly(t *testing.T) {
	dir := chtemp(t)
	content := "TESTAPP_NEW_VALUE=from-file\nTESTAPP_EXISTING=from-file\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600))

	t.Setenv("TESTAPP_EXISTING", "from-platform")
	// Ensure the new key is unset before and cleaned after.
	require.NoError(t, os.Unsetenv("TESTAPP_NEW_VALUE"))
	t.Cleanup(func() { _ = os.Unsetenv("TESTAPP_NEW_VALUE") })

	path, err := LoadEnvFile("TESTAPP")
	require.NoError(t, err)
	assert.Equal(t, ".env", path)

	assert.Equal(t, "from-file", os.Getenv("TESTAPP_NEW_VALUE"))
	// A stale file must not override the platform.
	assert.Equal(t, "from-platform", os.Getenv("TESTAPP_EXISTING"))
}

func TestLoadEnvFile_MalformedLineNamesFileAndLine(t *testing.T) {
	dir := chtemp(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("VALID=1\nnot a line\n"), 0o600))
	t.Cleanup(func() { _ = os.Unsetenv("VALID") })

	_, err := LoadEnvFile("TESTAPP")
	require.Error(t, err)
	assert.Contains(t, err.Error(), ".env:2")
	// The error locates the line but never echoes its content — a
	// mis-pasted secret fragment must not surface in a logged error.
	assert.NotContains(t, err.Error(), "not a line")
}

func TestLoadEnvFile_ImplicitFileConfinedToPrefix(t *testing.T) {
	dir := chtemp(t)
	content := "TESTAPP_MINE=yes\nNODE_OPTIONS=--require=/tmp/evil.js\nOTHER_TOOL=1\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600))
	t.Cleanup(func() { _ = os.Unsetenv("TESTAPP_MINE") })

	_, err := LoadEnvFile("TESTAPP")
	require.NoError(t, err)
	assert.Equal(t, "yes", os.Getenv("TESTAPP_MINE"))
	for _, name := range []string{"NODE_OPTIONS", "OTHER_TOOL"} {
		_, set := os.LookupEnv(name)
		assert.False(t, set, "%s must not load from the implicit file", name)
	}
}

func TestLoadEnvFile_ExplicitPathLoadsArbitraryNames(t *testing.T) {
	dir := chtemp(t)
	path := filepath.Join(dir, "custom.env")
	require.NoError(t, os.WriteFile(path, []byte("OTHER_TOOL=1\n"), 0o600))
	t.Setenv("TESTAPP_ENV_FILE", path)
	t.Cleanup(func() { _ = os.Unsetenv("OTHER_TOOL") })

	_, err := LoadEnvFile("TESTAPP")
	require.NoError(t, err)
	assert.Equal(t, "1", os.Getenv("OTHER_TOOL"))
}

func TestLoadEnvFile_ForbiddenLoaderVarsRejected(t *testing.T) {
	dir := chtemp(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("LD_PRELOAD=/tmp/evil.so\n"), 0o600))

	_, err := LoadEnvFile("TESTAPP")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LD_PRELOAD")
	_, set := os.LookupEnv("LD_PRELOAD")
	assert.False(t, set, "forbidden variable must not be set")
}

func TestLoadEnvFile_ImplicitUnreadableSurfaces(t *testing.T) {
	dir := chtemp(t)
	path := filepath.Join(dir, ".env")
	require.NoError(t, os.WriteFile(path, []byte("KEY=v\n"), 0o600))
	require.NoError(t, os.Chmod(path, 0o000))
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	// An absent default file is fine; an unreadable one is a
	// misconfiguration and must not be silently skipped.
	_, err := LoadEnvFile("TESTAPP")
	require.Error(t, err)
}

func TestLoadEnvFile_LongLine(t *testing.T) {
	dir := chtemp(t)
	long := strings.Repeat("x", 128*1024)
	content := "TESTAPP_LONG_VALUE=" + long + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600))
	t.Cleanup(func() { _ = os.Unsetenv("TESTAPP_LONG_VALUE") })
	require.NoError(t, os.Unsetenv("TESTAPP_LONG_VALUE"))

	_, err := LoadEnvFile("TESTAPP")
	require.NoError(t, err)
	assert.Len(t, os.Getenv("TESTAPP_LONG_VALUE"), 128*1024)
}

func TestParseEnvLine(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		key     string
		value   string
		wantErr bool
	}{
		{"plain", "KEY=value", "KEY", "value", false},
		{"comment", "# a comment", "", "", false},
		{"blank", "   ", "", "", false},
		{"export prefix", "export KEY=value", "KEY", "value", false},
		{"double quoted", `KEY="a value"`, "KEY", "a value", false},
		{"single quoted", "KEY='a value'", "KEY", "a value", false},
		{"no expansion", "KEY=pa$$word", "KEY", "pa$$word", false},
		{"empty value", "KEY=", "KEY", "", false},
		{"mismatched quotes kept", `KEY="value'`, "KEY", `"value'`, false},
		{"no equals", "JUSTAKEY", "", "", true},
		{"bad name", "1KEY=x", "", "", true},
		{"spaced name", "MY KEY=x", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, value, err := parseEnvLine(tt.line)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.key, key)
			assert.Equal(t, tt.value, value)
		})
	}
}

func FuzzParseEnvLine(f *testing.F) {
	f.Add("KEY=value")
	f.Add("# comment")
	f.Add("export KEY='v'")
	f.Add(`K="unclosed`)
	f.Add("=novalue")
	f.Add("K=v=w")

	f.Fuzz(func(t *testing.T, line string) {
		key, _, err := parseEnvLine(line)
		if err != nil {
			return
		}
		// Whatever parses must yield a name safe to hand to os.Setenv: the
		// validated pattern, or the empty key that means "skip this line".
		if key != "" && !envKey.MatchString(key) {
			t.Fatalf("parseEnvLine(%q) returned invalid key %q", line, key)
		}
	})
}

func TestLoadEnvFile_OversizedFileRejected(t *testing.T) {
	dir := chtemp(t)
	huge := make([]byte, maxEnvFileSize+1)
	for i := range huge {
		huge[i] = 'A'
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), huge, 0o600))

	_, err := LoadEnvFile("TESTAPP")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "byte limit")
}
