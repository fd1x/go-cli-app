// Package config is the house viper bootstrap: environment-first
// configuration with a per-application prefix, loud failures that name the
// variable the operator must set, and an optional dotenv file for local
// development that fills gaps without overriding the platform.
//
// Three rules travel with it:
//
//   - Defaults are for protocol-level and operational settings only. No
//     default may encode an organization, repository, hostname, or other
//     deployment-specific value; ForbiddenDefaults exists so a test can
//     enforce that.
//   - Missing required settings fail loudly, naming the environment variable
//     the operator typed — never the internal viper key.
//   - No _FILE indirection for secrets. Secret managers inject into the
//     environment; a file path is a second resolution path with a precedence
//     rule and nobody served.
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config wraps a viper instance with the environment prefix it was wired
// for, so lookups and error messages can speak the operator's language.
type Config struct {
	*viper.Viper

	prefix string
}

// New returns a Config wired to the house conventions: SetEnvPrefix,
// dot-to-underscore key mapping, AutomaticEnv, then the defaults callback.
func New(prefix string, defaults func(v *viper.Viper)) *Config {
	v := viper.New()
	v.SetEnvPrefix(prefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if defaults != nil {
		defaults(v)
	}
	return &Config{Viper: v, prefix: prefix}
}

// Prefix returns the environment prefix this Config was wired for.
func (c *Config) Prefix() string { return c.prefix }

// EnvName returns the variable an operator must set for key — "server.port"
// under prefix MYAPP is MYAPP_SERVER_PORT. Error messages must use this.
func (c *Config) EnvName(key string) string {
	return c.prefix + "_" + strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
}

// RequireString reads key and fails loudly when it is unset or blank,
// naming the environment variable in the error.
func (c *Config) RequireString(key string) (string, error) {
	val := strings.TrimSpace(c.GetString(key))
	if val == "" {
		return "", fmt.Errorf("%s is required", c.EnvName(key))
	}
	return val, nil
}

// ForbiddenDefaults applies defaults to a fresh unwired viper and reports
// every value containing a forbidden substring; empty entries are skipped.
func ForbiddenDefaults(defaults func(v *viper.Viper), forbidden []string) []string {
	v := viper.New()
	if defaults != nil {
		defaults(v)
	}

	var violations []string
	for _, key := range v.AllKeys() {
		rendered := strings.ToLower(fmt.Sprintf("%v", v.Get(key)))
		for _, f := range forbidden {
			if f != "" && strings.Contains(rendered, strings.ToLower(f)) {
				violations = append(violations, fmt.Sprintf("%s contains %q", key, f))
			}
		}
	}
	return violations
}
