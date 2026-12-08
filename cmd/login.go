package cmd

import "github.com/spf13/cobra"

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Deprecated: just run `awssso`",
	RunE:  runDeprecated,
}
