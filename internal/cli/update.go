package cli

import (
	"fmt"
	"strings"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/spf13/cobra"
)

func newUpdateCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "update [version]",
		Short: "Update pinned Lucide version and sync",
		Long:  "Update the pinned Lucide version in templucide.json (defaults to latest) and regenerate icons.templ.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := config.Load(a.configPath)
			if err != nil {
				return err
			}
			before := m.Lucide

			target := ""
			if len(args) == 1 {
				target = strings.TrimPrefix(strings.TrimSpace(args[0]), "v")
			} else {
				target, err = a.client.LatestVersion(cmd.Context())
				if err != nil {
					return err
				}
			}
			if target == "" {
				return fmt.Errorf("target lucide version is empty")
			}

			m.Lucide = target
			count, err := a.syncManifest(cmd.Context(), m)
			if err != nil {
				return err
			}
			if err := config.Save(a.configPath, m); err != nil {
				return err
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Updated lucide %s -> %s (%d icon(s))\n", before, m.Lucide, count)
			return nil
		},
	}
}
