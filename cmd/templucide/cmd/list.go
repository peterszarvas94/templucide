package cmd

import (
	"fmt"
	"sort"

	lucidegen "github.com/peterszarvas94/templucide"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List current icons",
	Long:  "List all icon names currently in the registry.",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		outputDir, _ := cmd.Flags().GetString("output")

		current, err := lucidegen.ReadRegistryIconNames(outputDir)
		if err != nil {
			exitErr("failed to read current registry: %v", err)
		}

		sort.Strings(current)
		for _, name := range current {
			fmt.Println(name)
		}
		fmt.Printf("Total: %d\n", len(current))
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
