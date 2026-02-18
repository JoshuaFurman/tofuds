package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.1"

// Execute runs the root command.
func Execute() error {
	return NewRootCmd(os.Stdout, os.Stderr).Execute()
}

// NewRootCmd constructs the CLI root command.
func NewRootCmd(out io.Writer, errOut io.Writer) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "tofuds",
		Short:         "Inspect UDS package deployment state",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
	}

	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.AddCommand(newPackagesCmd())

	return rootCmd
}
