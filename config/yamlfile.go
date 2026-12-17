package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// yamlKey keeps every key a valid variable name once upper-cased under the prefix.
var yamlKey = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// YAMLFile is what LoadYAMLFile read and did, keys in file order.
type YAMLFile struct {
	Path string
	// Set are the keys whose <PREFIX>_<KEY> variable the file set.
	Set []string
	// Unknown are the keys not in the known list; nothing was set for them.
	Unknown []string
}

// LoadYAMLFile fills environment gaps from a YAML mapping of top-level setting keys
// (`pull_interval: 15m` sets PREFIX_PULL_INTERVAL), never overriding a set variable.
// A scalar is set as written; a list of scalars is joined with spaces, which
// Config.GetStringSlice splits again; a null value sets nothing. A key outside known
// (nil accepts every key) is reported in Unknown and not set. Nothing is set unless
// the whole file parses; a missing file is an error that wraps fs.ErrNotExist.
func LoadYAMLFile(prefix, path string, known []string) (YAMLFile, error) {
	res := YAMLFile{Path: path}
	if prefix == "" {
		return res, errors.New("a YAML settings file needs an environment prefix")
	}

	// #nosec G304 -- the application names the path: same trust as the environment.
	f, err := os.Open(path)
	if err != nil {
		return res, fmt.Errorf("reading %s: %w", path, err)
	}
	defer f.Close() //nolint:errcheck // read-only descriptor

	raw, err := io.ReadAll(io.LimitReader(f, maxEnvFileSize+1))
	if err != nil {
		return res, fmt.Errorf("reading %s: %w", path, err)
	}
	if len(raw) > maxEnvFileSize {
		return res, fmt.Errorf("%s exceeds the %d byte limit for a settings file", path, maxEnvFileSize)
	}

	entries, err := parseYAMLSettings(raw)
	if err != nil {
		return res, fmt.Errorf("%s: %w", path, err)
	}

	// The environment cannot hold a NUL; refused before anything is set, so the file stays all or nothing.
	for _, e := range entries {
		if strings.ContainsRune(e.value, 0) {
			return res, fmt.Errorf("%s: %s: a value may not hold a NUL byte", path, e.key)
		}
	}

	for _, e := range entries {
		if known != nil && !slices.Contains(known, e.key) {
			res.Unknown = append(res.Unknown, e.key)
			continue
		}
		if e.null {
			continue
		}
		name := prefix + "_" + strings.ToUpper(e.key)
		if _, set := os.LookupEnv(name); set {
			continue
		}
		if err := os.Setenv(name, e.value); err != nil {
			return res, fmt.Errorf("%s: setting %s: %w", path, name, err)
		}
		res.Set = append(res.Set, e.key)
	}
	return res, nil
}

type yamlEntry struct {
	key   string
	value string
	null  bool
}

// parseYAMLSettings reads one YAML document holding a mapping of setting keys to scalars or
// lists of scalars. Errors name the key and line, never a value: a value may be a secret.
func parseYAMLSettings(raw []byte) ([]yamlEntry, error) {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil
		}
		return nil, fmt.Errorf("not valid YAML: %w", err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("holds more than one YAML document")
	}

	if len(doc.Content) == 0 {
		return nil, nil
	}
	root := doc.Content[0]
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" {
		return nil, nil
	}
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: expected a mapping of settings", root.Line)
	}

	var entries []yamlEntry
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Kind != yaml.ScalarNode || !yamlKey.MatchString(k.Value) {
			return nil, fmt.Errorf("line %d: a setting key must be lower snake_case", k.Line)
		}
		key := k.Value
		if seen[key] {
			return nil, fmt.Errorf("line %d: %s is set twice", k.Line, key)
		}
		seen[key] = true

		e, err := yamlValue(key, k.Line, v)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func yamlValue(key string, line int, v *yaml.Node) (yamlEntry, error) {
	switch v.Kind {
	case yaml.ScalarNode:
		if v.Tag == "!!null" {
			return yamlEntry{key: key, null: true}, nil
		}
		return yamlEntry{key: key, value: v.Value}, nil
	case yaml.SequenceNode:
		items := make([]string, 0, len(v.Content))
		for _, item := range v.Content {
			if item.Kind != yaml.ScalarNode || item.Tag == "!!null" {
				return yamlEntry{}, fmt.Errorf("line %d: %s: a list may hold only values", item.Line, key)
			}
			// Joined with spaces and split on whitespace again, so whitespace inside an item
			// would split it in two.
			if item.Value == "" || strings.ContainsFunc(item.Value, unicode.IsSpace) {
				return yamlEntry{}, fmt.Errorf("line %d: %s: a list item may not be empty or hold whitespace", item.Line, key)
			}
			items = append(items, item.Value)
		}
		return yamlEntry{key: key, value: strings.Join(items, " ")}, nil
	case yaml.AliasNode:
		return yamlEntry{}, fmt.Errorf("line %d: %s: aliases are not supported", line, key)
	default:
		return yamlEntry{}, fmt.Errorf("line %d: %s: expected a value or a list of values, not a mapping", line, key)
	}
}
