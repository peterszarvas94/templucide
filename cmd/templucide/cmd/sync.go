package cmd

import (
	"fmt"

	lucidegen "github.com/peterszarvas94/templucide"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Regenerate files from current icon set",
	Long:  "Regenerate .templ files from the current registry icon set.",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		outputDir, _ := cmd.Flags().GetString("output")
		packageName, _ := cmd.Flags().GetString("package")

		current, err := lucidegen.ReadRegistryIconNames(outputDir)
		if err != nil {
			exitErr("failed to read current registry: %v", err)
		}

		before := len(current)
		result, err := lucidegen.GenerateFromIconNames(lucidegen.Config{OutputDir: outputDir, PackageName: packageName}, current)
		if err != nil {
			exitErr("sync failed: %v", err)
		}

		fmt.Printf("Synced icons. Before: %d, After: %d\n", before, result.IconsGenerated)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
