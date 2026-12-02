package cli

import (
	"fmt"
	"maps"
	"slices"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/peterszarvas94/templucide/internal/gen"
	"github.com/spf13/cobra"
)

func newAddCmd(a *app) *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "add <icons...>",
		Short: "Add icon(s) to the set",
		Long:  "Add one or more Lucide icons to templucide.json and regenerate icons.templ.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && len(args) > 0 {
				return fmt.Errorf("cannot specify both <icons> and --all")
			}
			if !all && len(args) == 0 {
				return fmt.Errorf("add requires at least one icon name or --all")
			}

			m, err := config.Load(a.configPath)
			if err != nil {
				return err
			}
			before := len(m.Icons)

			if all {
				icons, err := a.client.FetchAll(cmd.Context(), m.Lucide)
				if err != nil {
					return err
				}
				names := make([]string, len(icons))
				for i, icon := range icons {
					names[i] = icon.Name
				}
				m.Icons = config.NormalizeIcons(names)

				_, err = gen.Write(gen.Options{
					OutputDir:       a.resolveOutputDir(m.Output),
					PackageName:     m.Package,
					LucideVersion:   m.Lucide,
					IncludeRegistry: m.Registry,
				}, icons)
				if err != nil {
					return err
				}
				if err := config.Save(a.configPath, m); err != nil {
					return err
				}

				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Added all icons. Before: %d, After: %d\n", before, len(m.Icons))
				return nil
			}

			toAdd, err := parseIconArgs(args)
			if err != nil {
				return err
			}

			set := sliceToSet(m.Icons)
			for _, name := range toAdd {
				set[name] = struct{}{}
			}
			m.Icons = slices.Sorted(maps.Keys(set))

			count, err := a.syncManifest(cmd.Context(), m)
			if err != nil {
				return err
			}
			if err := config.Save(a.configPath, m); err != nil {
				return err
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Added %d icon(s). Before: %d, After: %d\n", count-before, before, count)
			return nil
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "Add all icons from the pinned Lucide release")
	return cmd
}
