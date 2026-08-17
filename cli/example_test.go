package cli_test

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/fd1x/go-cli-app/cli"
)

func ExampleNewRoot() {
	// The house root: version subcommand wired to buildinfo, errors
	// returned to main exactly once, no usage dump on a failed subcommand.
	root := cli.NewRoot("myapp", "Does the thing")
	root.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Run the server",
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	})

	fmt.Println(root.Use)
	fmt.Println(root.SilenceUsage && root.SilenceErrors)
	// Output:
	// myapp
	// true
}
