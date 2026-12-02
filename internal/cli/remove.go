package cli

import (
	"fmt"
	"maps"
	"slices"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/spf13/cobra"
)

func newRemoveCmd(a *app) *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:     "remove <icons...>",
		Aliases: []string{"rm"},
		Short:   "Remove icon(s) from the set",
		Long:    "Remove one or more Lucide icons from templucide.json and regenerate icons.templ.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && len(args) > 0 {
				return fmt.Errorf("cannot specify both <icons> and --all")
			}
			if !all && len(args) == 0 {
				return fmt.Errorf("remove requires at least one icon name or --all")
			}

			m, err := config.Load(a.configPath)
			if err != nil {
				return err
			}
			before := len(m.Icons)

			if all {
				m.Icons = []string{}
				if _, err := a.syncManifest(cmd.Context(), m); err != nil {
					return err
				}
				if err := config.Save(a.configPath, m); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Removed all icons. Before: %d, After: 0\n", before)
				return nil
			}

			toRemove, err := parseIconArgs(args)
			if err != nil {
				return err
			}

			set := sliceToSet(m.Icons)
			removed := 0
			for _, name := range toRemove {
				if _, ok := set[name]; ok {
					delete(set, name)
					removed++
				}
			}
			m.Icons = slices.Sorted(maps.Keys(set))

			count, err := a.syncManifest(cmd.Context(), m)
			if err != nil {
				return err
			}
			if err := config.Save(a.configPath, m); err != nil {
				return err
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Removed %d icon(s). Before: %d, After: %d\n", removed, before, count)
			return nil
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "Remove all icons")
	return cmd
}
