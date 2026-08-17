package config_test

import (
	"fmt"
	"os"

	"github.com/spf13/viper"

	"github.com/fd1x/go-cli-app/config"
)

func ExampleNew() {
	// One Config per application, wired once in main. Every setting is
	// reachable as MYAPP_<KEY> in the environment; dots become underscores.
	// (Unset here so the verified output stays hermetic under any runner.)
	os.Unsetenv("MYAPP_SERVER_PORT")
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
	os.Unsetenv("MYAPP_GITHUB_TOKEN")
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
