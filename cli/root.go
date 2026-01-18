package cli

import (
	"github.com/spf13/cobra"
)

// RootCmd is the base command for psc CLI.
var RootCmd = &cobra.Command{
	Use:   "psc",
	Short: "PSC Code Tool",
	Long:  "psc is a Product Service Code tool to search from available PSC codes.",
}
