package cli

import (
	"fmt"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/spf13/cobra"
)

func newSyncCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Regenerate icons.templ from templucide.json",
		Long:  "Regenerate icons.templ from the icon set and Lucide version in templucide.json.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := config.Load(a.configPath)
			if err != nil {
				return err
			}

			count, err := a.syncManifest(cmd.Context(), m)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Synced %d icon(s) (lucide %s)\n", count, m.Lucide)
			return nil
		},
	}
}
