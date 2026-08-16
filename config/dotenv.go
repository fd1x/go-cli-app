package config

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// DefaultEnvFile is optional: a container setting real variables needs none.
const DefaultEnvFile = ".env"

// maxEnvFileSize bounds the whole file before parsing: the implicit path is
// untrusted, and a planted giant or endless special file must not hang.
const maxEnvFileSize = 10 << 20

// envKey is checked, not assumed: a name that does not match is a
// file:line error from LoadEnvFile, never a silent skip.
var envKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// forbiddenEnv are dynamic-loader injection vectors: a planted .env in an
// untrusted working directory must not lead to code execution in children.
var forbiddenEnv = map[string]bool{
	"DYLD_FRAMEWORK_PATH":   true,
	"DYLD_INSERT_LIBRARIES": true,
	"DYLD_LIBRARY_PATH":     true,
	"LD_AUDIT":              true,
	"LD_LIBRARY_PATH":       true,
	"LD_PRELOAD":            true,
}

// LoadEnvFile fills environment gaps from <PREFIX>_ENV_FILE or ./.env,
// never overriding set variables; ./.env applies only <PREFIX>_* names.
func LoadEnvFile(prefix string) (string, error) {
	envFileVar := prefix + "_ENV_FILE"
	path := os.Getenv(envFileVar)

	explicit := path != ""
	if !explicit {
		path = DefaultEnvFile
	}

	// #nosec G304,G703 -- operator-supplied path: same trust as the environment.
	f, err := os.Open(path)
	if err != nil {
		// Only an absent default file is silence-worthy. A file that exists
		// but cannot be read (permissions, a directory named .env) is an
		// operational misconfiguration and must surface even when implicit.
		if !explicit && os.IsNotExist(err) {
			return "", nil
		}
		if explicit {
			return "", fmt.Errorf("reading %s (from %s): %w", path, envFileVar, err)
		}
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	defer f.Close() //nolint:errcheck // read-only descriptor

	raw, err := io.ReadAll(io.LimitReader(f, maxEnvFileSize+1))
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	if len(raw) > maxEnvFileSize {
		return "", fmt.Errorf("%s exceeds the %d byte limit for a dotenv file", path, maxEnvFileSize)
	}

	if err := applyEnv(path, raw, prefix, explicit); err != nil {
		return "", err
	}

	return path, nil
}

// applyEnv parses dotenv content and sets what is not already set; from an
// implicit file, names outside the prefix namespace are skipped.
func applyEnv(path string, raw []byte, prefix string, explicit bool) error {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	// The default token cap (~64K) is smaller than legitimate single-line
	// values such as inlined key material; allow lines up to 1 MiB.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for line := 1; scanner.Scan(); line++ {
		key, value, err := parseEnvLine(scanner.Text())
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, line, err)
		}

		if key == "" {
			continue
		}

		if forbiddenEnv[key] {
			return fmt.Errorf("%s:%d: %s may not be set from a dotenv file", path, line, key)
		}

		// A working directory is ambient trust: a planted file must not
		// reach child-process injection variables (NODE_OPTIONS and kin),
		// so the implicit file is confined to the app's own namespace.
		if !explicit && !strings.HasPrefix(key, prefix+"_") {
			continue
		}

		if _, set := os.LookupEnv(key); set {
			continue
		}

		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("%s:%d: setting %s: %w", path, line, key, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	return nil
}

// parseEnvLine does no expansion: that is how a secret with $ gets mangled.
func parseEnvLine(line string) (string, string, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", nil
	}

	// Tolerated so the same file can be sourced by a shell.
	trimmed = strings.TrimPrefix(trimmed, "export ")

	// Neither error echoes line content: a mis-pasted multi-line secret
	// must not leak fragments of itself into a logged startup error.
	key, value, found := strings.Cut(trimmed, "=")
	if !found {
		return "", "", fmt.Errorf("expected KEY=VALUE (no '=' found)")
	}

	key = strings.TrimSpace(key)
	if !envKey.MatchString(key) {
		return "", "", fmt.Errorf("invalid variable name")
	}

	return key, unquote(strings.TrimSpace(value)), nil
}

// unquote strips one matching pair of surrounding quotes.
func unquote(value string) string {
	if len(value) < 2 {
		return value
	}

	quote := value[0]
	if (quote == '"' || quote == '\'') && value[len(value)-1] == quote {
		return value[1 : len(value)-1]
	}

	return value
}
