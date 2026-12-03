package buildinfo_test

import (
	"fmt"

	"github.com/fd1x/go-cli-app/buildinfo"
)

func ExampleSummary() {
	// A release build sets these with -ldflags -X; assigned here for the example.
	orig := []string{buildinfo.Version, buildinfo.Commit, buildinfo.Date}
	defer func() { buildinfo.Version, buildinfo.Commit, buildinfo.Date = orig[0], orig[1], orig[2] }()

	fmt.Println(buildinfo.Summary())

	buildinfo.Version = "v1.2.3"
	buildinfo.Commit = "abc1234"
	buildinfo.Date = "2026-08-15T12:00:00Z"
	fmt.Println(buildinfo.Summary())
	// Output:
	// dev
	// v1.2.3 (abc1234, 2026-08-15T12:00:00Z)
}
