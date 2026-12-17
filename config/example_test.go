package config_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"

	"github.com/fd1x/go-cli-app/config"
)

func ExampleNew() {
	// One Config per application, wired once in main. Every setting is
	// reachable as MYAPP_<KEY> in the environment; dots become underscores.
	// (Unset here so the verified output stays hermetic under any runner.)
	defer unsetEnv("MYAPP_SERVER_PORT")()
	cfg := config.New("MYAPP", func(v *viper.Viper) {
		v.SetDefault("server.port", 4743)
	})

	fmt.Println(cfg.GetInt("server.port"))
	fmt.Println(cfg.EnvName("server.port"))
	// Output:
	// 4743
	// MYAPP_SERVER_PORT
}

func ExampleConfig_RequireString() {
	defer unsetEnv("MYAPP_GITHUB_TOKEN")()
	cfg := config.New("MYAPP", nil)

	// The error names the variable the operator must set, never the
	// internal key.
	_, err := cfg.RequireString("github.token")
	fmt.Println(err)
	// Output:
	// MYAPP_GITHUB_TOKEN is required
}

func ExampleForbiddenDefaults() {
	// A test calls this against the application's defaults callback to
	// prove no default smuggles in a deployment-specific value.
	violations := config.ForbiddenDefaults(func(v *viper.Viper) {
		v.SetDefault("api.url", "https://api.example.com")
	}, []string{"example.com"})

	fmt.Println(violations)
	// Output:
	// [api.url contains "example.com"]
}

func ExampleLoadEnvFile() {
	dir, err := os.MkdirTemp("", "envfile")
	must(err)
	defer func() { must(os.RemoveAll(dir)) }()

	path := filepath.Join(dir, "local.env")
	must(os.WriteFile(path, []byte("MYAPP_LOG_LEVEL=debug\n"), 0o600))

	// MYAPP_ENV_FILE points at the file; without it, ./.env is tried and a
	// missing one is not an error. Variables already set always win.
	defer unsetEnv("MYAPP_LOG_LEVEL")()
	defer unsetEnv("MYAPP_ENV_FILE")()
	must(os.Setenv("MYAPP_ENV_FILE", path))

	_, err = config.LoadEnvFile("MYAPP")
	must(err)
	cfg := config.New("MYAPP", nil)
	fmt.Println(cfg.GetString("log.level"))
	// Output:
	// debug
}

func ExampleLoadYAMLFile() {
	dir, err := os.MkdirTemp("", "yamlfile")
	must(err)
	defer func() { must(os.RemoveAll(dir)) }()

	path := filepath.Join(dir, "config.yaml")
	must(os.WriteFile(path, []byte("orgs:\n  - one\n  - two\npull_interval: 15m\nhome: /elsewhere\n"), 0o600))

	// Each known key fills MYAPP_<KEY> unless that variable is already set;
	// a key outside the list is reported and left alone.
	defer unsetEnv("MYAPP_ORGS")()
	defer unsetEnv("MYAPP_PULL_INTERVAL")()
	res, err := config.LoadYAMLFile("MYAPP", path, []string{"orgs", "pull_interval"})
	must(err)

	cfg := config.New("MYAPP", nil)
	fmt.Println(cfg.GetStringSlice("orgs"), cfg.GetDuration("pull_interval"))
	fmt.Println(res.Set, res.Unknown)
	// Output:
	// [one two] 15m0s
	// [orgs pull_interval] [home]
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// unsetEnv clears key and returns a func that restores its previous state,
// so the examples neither see nor clobber the runner's environment.
func unsetEnv(key string) func() {
	prev, had := os.LookupEnv(key)
	must(os.Unsetenv(key))
	return func() {
		if had {
			must(os.Setenv(key, prev))
			return
		}
		must(os.Unsetenv(key))
	}
}
