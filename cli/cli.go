// Package cli is the house cobra skeleton: a root command with the standard
// posture (silence cobra's usage-on-error noise) and a version subcommand
// wired to buildinfo. Applications add their own serve/check/etc.
// subcommands to the returned root, and run it with ExecuteContext when
// they want a signal context honoured.
package cli

import (
	"github.com/spf13/cobra"

	"github.com/fd1x/go-cli-app/buildinfo"
)

// NewRoot returns the standard root: errors return to main exactly once, a
// failed subcommand does not dump usage, and a version subcommand is wired.
func NewRoot(name, short string) *cobra.Command {
	root := &cobra.Command{
		Use:           name,
		Short:         short,
		Version:       buildinfo.Summary(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newVersionCommand())
	return root
}

// newVersionCommand prints the buildinfo summary. Cobra's --version flag is
// also wired (via root.Version); this exists for the `app version` spelling.
func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version, commit, and build date",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Println(buildinfo.Summary())
		},
	}
}
