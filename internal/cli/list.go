package cli

import (
	"fmt"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/spf13/cobra"
)

func newListCmd(a *app) *cobra.Command {
	var available bool

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List icons in the current set",
		Long:    "List icons configured in templucide.json, or all upstream icons with --available.",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := config.Load(a.configPath)
			if err != nil {
				return err
			}

			names := m.Icons
			if available {
				names, err = a.client.ListNames(cmd.Context(), m.Lucide)
				if err != nil {
					return err
				}
			}

			out := cmd.OutOrStdout()
			for _, name := range names {
				_, _ = fmt.Fprintln(out, name)
			}
			_, _ = fmt.Fprintf(out, "Total: %d\n", len(names))
			return nil
		},
	}

	cmd.Flags().BoolVar(&available, "available", false, "List all icons available in the pinned Lucide version")
	return cmd
}
