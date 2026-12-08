package cmd

import "github.com/spf13/cobra"

var useCmd = &cobra.Command{
	Use:   "use",
	Short: "Deprecated: just run `awssso`",
	RunE:  runDeprecated,
}
