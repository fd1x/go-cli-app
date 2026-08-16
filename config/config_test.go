package config

import (
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_ReadsPrefixedEnv(t *testing.T) {
	t.Setenv("TESTAPP_SERVER_PORT", "8443")

	c := New("TESTAPP", func(v *viper.Viper) {
		v.SetDefault("server.port", 4000)
	})

	assert.Equal(t, 8443, c.GetInt("server.port"))
	assert.Equal(t, "TESTAPP", c.Prefix())
}

func TestNew_DefaultsApply(t *testing.T) {
	c := New("TESTAPP", func(v *viper.Viper) {
		v.SetDefault("refresh.interval", 3*time.Minute)
	})

	assert.Equal(t, 3*time.Minute, c.GetDuration("refresh.interval"))
}

func TestEnvName(t *testing.T) {
	c := New("MYAPP", nil)

	assert.Equal(t, "MYAPP_SERVER_PORT", c.EnvName("server.port"))
	assert.Equal(t, "MYAPP_TOKEN", c.EnvName("token"))
}

func TestRequireString_MissingNamesEnvVar(t *testing.T) {
	c := New("TESTAPP", nil)

	_, err := c.RequireString("github.token")
	require.Error(t, err)
	// The error must speak the operator's language: the env var, not the key.
	assert.Contains(t, err.Error(), "TESTAPP_GITHUB_TOKEN")
	assert.NotContains(t, err.Error(), "github.token")
}

func TestRequireString_BlankIsMissing(t *testing.T) {
	t.Setenv("TESTAPP_GITHUB_TOKEN", "   ")

	c := New("TESTAPP", nil)

	_, err := c.RequireString("github.token")
	require.Error(t, err)
}

func TestRequireString_Present(t *testing.T) {
	t.Setenv("TESTAPP_GITHUB_TOKEN", "tok-123")

	c := New("TESTAPP", nil)

	val, err := c.RequireString("github.token")
	require.NoError(t, err)
	assert.Equal(t, "tok-123", val)
}

func TestForbiddenDefaults(t *testing.T) {
	defaults := func(v *viper.Viper) {
		v.SetDefault("api.url", "https://api.example.com")
		v.SetDefault("org.name", "AcmeCorp")
		v.SetDefault("listen_addr", ":8080")
	}

	violations := ForbiddenDefaults(defaults, []string{"acmecorp", ""})
	require.Len(t, violations, 1)
	assert.Contains(t, violations[0], "org.name")

	assert.Empty(t, ForbiddenDefaults(defaults, []string{"othercorp"}))
	assert.Empty(t, ForbiddenDefaults(nil, []string{"acmecorp"}))
}

func TestForbiddenDefaults_IgnoresEnvironment(t *testing.T) {
	// Ambient environment must neither invent a violation (an env var
	// containing a forbidden string) nor mask one (an env override hiding
	// a bad default). The check runs on an unwired viper, so env never
	// enters the verdict.
	t.Setenv("TESTAPP_ORG_NAME", "acmecorp-from-env")

	clean := func(v *viper.Viper) {
		v.SetDefault("org.name", "configurable")
	}
	assert.Empty(t, ForbiddenDefaults(clean, []string{"acmecorp"}))

	dirty := func(v *viper.Viper) {
		v.SetDefault("org.name", "AcmeCorp")
	}
	t.Setenv("TESTAPP_ORG_NAME", "clean-override")
	assert.Len(t, ForbiddenDefaults(dirty, []string{"acmecorp"}), 1)
}
