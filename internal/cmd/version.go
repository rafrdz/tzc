package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var version = "0.0.1" // TODO: Set the version

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of tzc",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("tzc %s\n", version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
