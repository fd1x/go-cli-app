package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fd1x/go-cli-app/buildinfo"
)

func TestNewRoot_VersionSubcommand(t *testing.T) {
	root := NewRoot("myapp", "does things")

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"version"})

	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), buildinfo.Summary())
}

func TestNewRoot_VersionFlag(t *testing.T) {
	root := NewRoot("myapp", "does things")

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"--version"})

	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), buildinfo.Summary())
}

func TestNewRoot_ErrorDoesNotDumpUsage(t *testing.T) {
	root := NewRoot("myapp", "does things")
	root.AddCommand(&cobra.Command{
		Use:  "boom",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return errors.New("kaput")
		},
	})

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"boom"})

	err := root.Execute()
	require.Error(t, err)
	// The error goes to main exactly once; usage noise stays out of it.
	assert.NotContains(t, out.String(), "Usage:")
	assert.NotContains(t, out.String(), "kaput")
}
