package cmd

import (
	"fmt"

	lucidegen "github.com/peterszarvas94/templucide"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <icons>",
	Short: "Remove icon(s) from current set",
	Long:  "Remove icon(s) from the current icon set and regenerate .templ files.",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		all, _ := cmd.Flags().GetBool("all")
		outputDir, _ := cmd.Flags().GetString("output")
		packageName, _ := cmd.Flags().GetString("package")

		current, err := lucidegen.ReadRegistryIconNames(outputDir)
		if err != nil {
			exitErr("failed to read current registry: %v", err)
		}

		currentSet := sliceToSet(current)
		before := len(currentSet)

		if all {
			result, err := lucidegen.GenerateFromIconNames(lucidegen.Config{OutputDir: outputDir, PackageName: packageName}, []string{})
			if err != nil {
				exitErr("remove --all failed: %v", err)
			}
			fmt.Printf("Removed all icons. Before: %d, After: %d\n", before, result.IconsGenerated)
			return
		}

		if len(args) == 0 {
			exitErr("remove requires <icons> or --all")
		}

		toRemove := parseIconsArg(args[0])
		removed := 0
		for _, name := range toRemove {
			if _, ok := currentSet[name]; ok {
				delete(currentSet, name)
				removed++
			}
		}

		finalNames := sortedSetKeys(currentSet)
		result, err := lucidegen.GenerateFromIconNames(lucidegen.Config{OutputDir: outputDir, PackageName: packageName}, finalNames)
		if err != nil {
			exitErr("remove failed: %v", err)
		}

		fmt.Printf("Removed %d icon(s). Before: %d, After: %d\n", removed, before, result.IconsGenerated)
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().Bool("all", false, "Remove all icons")
}
