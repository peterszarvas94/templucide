package cmd

import (
	"github.com/spf13/cobra"
)

var version = "2.0.3"

var rootCmd = &cobra.Command{
	Use:   "templucide",
	Short: "Generate Templ components from Lucide icon names",
	Long: `templucide generates .templ files from Lucide icon names.

It manages a local icon set: you add/remove icons and it regenerates
the templ component files and a registry file for type-safe access.`,
	SilenceUsage: true,
}

func Execute() {
	rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("output", "./icons", "Output folder")
	rootCmd.PersistentFlags().String("package", "icons", "Go package name")
}
