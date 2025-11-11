package cmd

import (
	"log/slog"
	"os"

	"github.com/rafrdz/tzc/internal/config"
	"github.com/rafrdz/tzc/internal/time"
	"github.com/spf13/cobra"
	yaml "gopkg.in/yaml.v3"
)

var configFile string

var displayCmd = &cobra.Command{
	Use:   "display",
	Short: "Display timezone information based on config file",
	Run: func(cmd *cobra.Command, args []string) {
		if configFile == "" {
			cmd.Printf("No config file provided. Use the -c/--config flag to specify the config file path.\n")
			return
		}

		yamlFile, err := os.ReadFile(configFile)
		if err != nil {
			slog.Error("Error loading config file", "configFile", configFile)
			return
		}

		var cfg config.Config
		err = yaml.Unmarshal(yamlFile, &cfg)
		if err != nil {
			slog.Error("Error parsing config file", "error", err)
			return
		}

		results, err := time.ConvertTime(cfg.UserTimezone, cfg.DisplayTimezones)
		if err != nil {
			slog.Error("Error converting timezones", "error", err)
			return
		}

		cmd.Printf("User Timezone:\n")
		cmd.Printf("  %s: %s\n\n", results.UserTimezone.Timezone, results.UserTimezone.Time)

		cmd.Printf("Display Timezones:\n")
		for _, tzInfo := range results.DisplayTimes {
			cmd.Printf("  %s: %s\n", tzInfo.Timezone, tzInfo.Time)
		}
	},
}

func init() {
	displayCmd.Flags().StringVarP(&configFile, "config", "c", "", "Path to configuration file")

	rootCmd.AddCommand(displayCmd)
}
