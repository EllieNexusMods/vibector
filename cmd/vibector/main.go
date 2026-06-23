package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "vibector",
	Short: "Measure authoring patterns and AI-assistance indicators in git repositories",
	Long: `Vibector analyzes git repositories to measure authoring patterns and surface
AI-assistance indicators per author, by examining commit size, velocity, cadence,
and comment density. Indicators are neutral signals, not judgements.`,
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")
	rootCmd.AddCommand(analyzeCmd, configCmd)
}
