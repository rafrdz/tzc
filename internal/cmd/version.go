package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of tzc",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("tzc version %s\n", Version)
	},
}
