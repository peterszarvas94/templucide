package cmd

import (
	"fmt"

	lucidegen "github.com/peterszarvas94/templucide"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <icons>",
	Short: "Add icon(s) to current set",
	Long:  "Add icon(s) to the current icon set and regenerate .templ files.",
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
			allNames, err := lucidegen.ListAvailableIconNames()
			if err != nil {
				exitErr("add --all failed: %v", err)
			}
			result, err := lucidegen.GenerateFromIconNames(lucidegen.Config{OutputDir: outputDir, PackageName: packageName}, allNames)
			if err != nil {
				exitErr("add --all failed: %v", err)
			}
			fmt.Printf("Added all icons. Before: %d, After: %d\n", before, result.IconsGenerated)
			return
		}

		if len(args) == 0 {
			exitErr("add requires <icons> or --all")
		}

		toAdd := parseIconsArg(args[0])
		for _, name := range toAdd {
			currentSet[name] = struct{}{}
		}

		finalNames := sortedSetKeys(currentSet)
		result, err := lucidegen.GenerateFromIconNames(lucidegen.Config{OutputDir: outputDir, PackageName: packageName}, finalNames)
		if err != nil {
			exitErr("add failed: %v", err)
		}

		addedCount := len(currentSet) - before
		fmt.Printf("Added %d icon(s). Before: %d, After: %d\n", addedCount, before, result.IconsGenerated)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().Bool("all", false, "Add all Lucide icons")
}
