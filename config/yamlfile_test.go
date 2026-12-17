package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeYAML writes content to a settings file and clears the variables a test reads.
func writeYAML(t *testing.T, content string, names ...string) string {
	t.Helper()
	for _, name := range names {
		t.Setenv(name, "")
		require.NoError(t, os.Unsetenv(name))
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestLoadYAMLFile_FillsGapsOnly(t *testing.T) {
	path := writeYAML(t, "pull_interval: 15m\nretention: 24\nregion: from-file\n",
		"TESTAPP_PULL_INTERVAL", "TESTAPP_RETENTION", "TESTAPP_REGION")
	t.Setenv("TESTAPP_REGION", "from-platform")

	res, err := LoadYAMLFile("TESTAPP", path, nil)
	require.NoError(t, err)
	assert.Equal(t, path, res.Path)
	assert.Equal(t, []string{"pull_interval", "retention"}, res.Set, "a set variable is not the file's")
	assert.Empty(t, res.Unknown)
	assert.Equal(t, "15m", os.Getenv("TESTAPP_PULL_INTERVAL"))
	assert.Equal(t, "24", os.Getenv("TESTAPP_RETENTION"))
	assert.Equal(t, "from-platform", os.Getenv("TESTAPP_REGION"))
}

func TestLoadYAMLFile_ScalarsKeepTheirText(t *testing.T) {
	path := writeYAML(t, "version: 1.10\nenabled: yes\nquoted: \"a # b\"\n",
		"TESTAPP_VERSION", "TESTAPP_ENABLED", "TESTAPP_QUOTED")

	_, err := LoadYAMLFile("TESTAPP", path, nil)
	require.NoError(t, err)
	assert.Equal(t, "1.10", os.Getenv("TESTAPP_VERSION"), "never round-tripped through a float")
	assert.Equal(t, "yes", os.Getenv("TESTAPP_ENABLED"))
	assert.Equal(t, "a # b", os.Getenv("TESTAPP_QUOTED"))
}

func TestLoadYAMLFile_ListsJoinForGetStringSlice(t *testing.T) {
	path := writeYAML(t, "orgs:\n  - one\n  - two\ntags: [a, b]\nnone: []\n",
		"TESTAPP_ORGS", "TESTAPP_TAGS", "TESTAPP_NONE")

	_, err := LoadYAMLFile("TESTAPP", path, nil)
	require.NoError(t, err)
	assert.Equal(t, "one two", os.Getenv("TESTAPP_ORGS"))
	assert.Equal(t, "a b", os.Getenv("TESTAPP_TAGS"))
	value, set := os.LookupEnv("TESTAPP_NONE")
	assert.True(t, set)
	assert.Empty(t, value)

	cfg := New("TESTAPP", nil)
	assert.Equal(t, []string{"one", "two"}, cfg.GetStringSlice("orgs"))
}

func TestLoadYAMLFile_NullSetsNothing(t *testing.T) {
	path := writeYAML(t, "account:\nother: ~\n", "TESTAPP_ACCOUNT", "TESTAPP_OTHER")

	res, err := LoadYAMLFile("TESTAPP", path, nil)
	require.NoError(t, err)
	assert.Empty(t, res.Set)
	for _, name := range []string{"TESTAPP_ACCOUNT", "TESTAPP_OTHER"} {
		_, set := os.LookupEnv(name)
		assert.False(t, set, name)
	}
}

func TestLoadYAMLFile_UnknownKeysReportedNotSet(t *testing.T) {
	path := writeYAML(t, "home: /elsewhere\nport: 8080\ntoken: x\n",
		"TESTAPP_HOME", "TESTAPP_PORT", "TESTAPP_TOKEN")

	res, err := LoadYAMLFile("TESTAPP", path, []string{"port"})
	require.NoError(t, err)
	assert.Equal(t, []string{"port"}, res.Set)
	assert.Equal(t, []string{"home", "token"}, res.Unknown)
	for _, name := range []string{"TESTAPP_HOME", "TESTAPP_TOKEN"} {
		_, set := os.LookupEnv(name)
		assert.False(t, set, name)
	}
}

func TestLoadYAMLFile_EmptyFileSetsNothing(t *testing.T) {
	for name, content := range map[string]string{"empty": "", "comments": "# nothing yet\n", "null": "~\n"} {
		t.Run(name, func(t *testing.T) {
			res, err := LoadYAMLFile("TESTAPP", writeYAML(t, content), nil)
			require.NoError(t, err)
			assert.Empty(t, res.Set)
			assert.Empty(t, res.Unknown)
		})
	}
}

func TestLoadYAMLFile_MissingFileWrapsNotExist(t *testing.T) {
	_, err := LoadYAMLFile("TESTAPP", filepath.Join(t.TempDir(), "config.yaml"), nil)
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestLoadYAMLFile_NeedsAPrefix(t *testing.T) {
	_, err := LoadYAMLFile("", writeYAML(t, "path: /x\n"), nil)
	require.ErrorContains(t, err, "prefix")
}

func TestLoadYAMLFile_RejectsAndSetsNothing(t *testing.T) {
	cases := map[string]struct {
		content string
		want    string
	}{
		"nested map":       {"first: one\nserver:\n  port: 1\n", "line 2: server: expected a value or a list of values, not a mapping"},
		"list of maps":     {"first: one\norgs:\n  - name: a\n", "line 3: orgs: a list may hold only values"},
		"spaced list item": {"first: one\norgs: [\"a b\"]\n", "line 2: orgs: a list item may not be empty or hold whitespace"},
		"empty list item":  {"first: one\norgs: [\"\"]\n", "a list item may not be empty"},
		"duplicate key":    {"first: one\nfirst: two\n", "line 2: first is set twice"},
		"upper-case key":   {"first: one\nPATH: /x\n", "line 2: a setting key must be lower snake_case"},
		"dotted key":       {"first: one\nserver.port: 1\n", "lower snake_case"},
		"merge key":        {"base: &b x\nfirst: one\n<<: *b\n", "lower snake_case"},
		"alias":            {"base: &b x\nfirst: *b\n", "line 2: first: aliases are not supported"},
		"not a mapping":    {"- first\n", "line 1: expected a mapping of settings"},
		"two documents":    {"first: one\n---\nfirst: two\n", "more than one YAML document"},
		"invalid YAML":     {"first: [one\n", "not valid YAML"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeYAML(t, tc.content, "TESTAPP_FIRST", "TESTAPP_BASE")

			_, err := LoadYAMLFile("TESTAPP", path, nil)
			require.ErrorContains(t, err, tc.want)
			assert.Contains(t, err.Error(), path, "the error names the file")
			for _, n := range []string{"TESTAPP_FIRST", "TESTAPP_BASE"} {
				_, set := os.LookupEnv(n)
				assert.False(t, set, "a bad file sets nothing, not even %s before the bad key", n)
			}
		})
	}
}

func TestLoadYAMLFile_ErrorsNeverEchoAValue(t *testing.T) {
	path := writeYAML(t, "token: hunter2\nnested:\n  secret: hunter2\n", "TESTAPP_TOKEN")

	_, err := LoadYAMLFile("TESTAPP", path, nil)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "hunter2")
}

func TestLoadYAMLFile_OversizedFileRejected(t *testing.T) {
	path := writeYAML(t, "key: "+strings.Repeat("A", maxEnvFileSize)+"\n")

	_, err := LoadYAMLFile("TESTAPP", path, nil)
	require.ErrorContains(t, err, "byte limit")
}

func FuzzParseYAMLSettings(f *testing.F) {
	f.Add("orgs: [one, two]\n")
	f.Add("pull_interval: 15m\nretention: 24\n")
	f.Add("server:\n  port: 1\n")
	f.Add("a: &x 1\nb: *x\n")
	f.Add("- one\n")

	f.Fuzz(func(t *testing.T, content string) {
		entries, err := parseYAMLSettings([]byte(content))
		if err != nil {
			return
		}
		// Whatever parses must yield keys that make valid variable names.
		for _, e := range entries {
			if !yamlKey.MatchString(e.key) || !envKey.MatchString("P_"+strings.ToUpper(e.key)) {
				t.Fatalf("parseYAMLSettings(%q) returned invalid key %q", content, e.key)
			}
		}
	})
}

func TestLoadYAMLFile_RefusesANULBeforeSettingAnything(t *testing.T) {
	path := writeYAML(t, "region: eu\ntoken: \"a\\0b\"\n", "TESTAPP_REGION", "TESTAPP_TOKEN")

	_, err := LoadYAMLFile("TESTAPP", path, nil)
	require.ErrorContains(t, err, "token: a value may not hold a NUL byte")
	_, set := os.LookupEnv("TESTAPP_REGION")
	assert.False(t, set, "nothing is set when one value is refused")
}
