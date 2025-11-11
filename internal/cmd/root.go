package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/rafrdz/tzc/internal/logger"
	"github.com/spf13/cobra"
)

const (
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"
)

var validEnvs = []string{EnvDevelopment, EnvStaging, EnvProduction}
var debug = false
var env = EnvProduction

var rootCmd = &cobra.Command{
	Use:   "tzc",
	Short: "tzc is a cli tool for converting timezones",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		validEnv := false
		for _, v := range validEnvs {
			if env == v {
				validEnv = true
				break
			}
		}
		if !validEnv {
			return fmt.Errorf("invalid environment: %s (must be one of: %v)", env, validEnvs)
		}

		logger := logger.ConfigureLogger(debug)
		slog.SetDefault(logger)
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug logging")

	rootCmd.PersistentFlags().StringVarP(&env, "env", "e", EnvProduction, "Set the application environment (development, staging, production)")
	rootCmd.RegisterFlagCompletionFunc("env", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return validEnvs, cobra.ShellCompDirectiveDefault
	})
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: '%s'\n", err)
		os.Exit(1)
	}
}
