package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/peterszarvas94/templucide/internal/gen"
	"github.com/spf13/cobra"
)

func newMigrateCmd(a *app) *cobra.Command {
	var (
		packageName   string
		lucideVersion string
		registry      bool
		keepRegistry  bool
		force         bool
	)

	cmd := &cobra.Command{
		Use:   "migrate <dir>",
		Short: "Migrate a legacy registry.templ directory to templucide.json",
		Long: `Read icons from an existing legacy registry.templ, create templucide.json,
regenerate icons.templ, and remove obsolete registry files.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := args[0]

			if !force {
				if _, err := os.Stat(a.configPath); err == nil {
					return fmt.Errorf("%s already exists (use --force to overwrite)", a.configPath)
				}
			}

			legacy, err := gen.ReadLegacyRegistry(dir)
			if err != nil {
				return err
			}

			pkg := strings.TrimSpace(packageName)
			if pkg == "" {
				pkg = legacy.Package
			}

			ver := strings.TrimPrefix(strings.TrimSpace(lucideVersion), "v")
			if ver == "" {
				ver, err = a.client.LatestVersion(cmd.Context())
				if err != nil {
					return err
				}
			}

			output := dir
			if cfgDir := filepath.Dir(a.configPath); cfgDir != "." && cfgDir != "" && !filepath.IsAbs(dir) {
				if rel, err := filepath.Rel(cfgDir, dir); err == nil {
					output = rel
				}
			}

			m := &config.Manifest{
				Output:   output,
				Package:  pkg,
				Lucide:   ver,
				Registry: registry,
				Icons:    legacy.Icons,
			}
			m.Normalize()
			if err := m.Validate(); err != nil {
				return err
			}

			count, err := a.syncManifest(cmd.Context(), m)
			if err != nil {
				return fmt.Errorf("%w (hint: pass --lucide <version> to pin an older release)", err)
			}

			if err := config.Save(a.configPath, m); err != nil {
				return err
			}

			if !keepRegistry {
				for _, name := range []string{"registry.templ", "registry_templ.go"} {
					p := filepath.Join(a.resolveOutputDir(m.Output), name)
					if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
						return fmt.Errorf("remove obsolete %s: %w", p, err)
					}
				}
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Migrated %d icon(s) from %s to %s (lucide %s)\n",
				count, dir, a.configPath, m.Lucide)
			return nil
		},
	}

	cmd.Flags().StringVarP(&packageName, "package", "p", "", "Go package name (defaults to legacy registry package)")
	cmd.Flags().StringVar(&lucideVersion, "lucide", "", "Lucide release version (defaults to latest)")
	cmd.Flags().BoolVar(&registry, "registry", false, "Generate var ByName map in icons.templ")
	cmd.Flags().BoolVar(&keepRegistry, "keep-registry", false, "Do not delete legacy registry.templ files")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing config file")
	return cmd
}
