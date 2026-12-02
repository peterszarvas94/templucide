package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/spf13/cobra"
)

func newInitCmd(a *app) *cobra.Command {
	var (
		outputDir     string
		packageName   string
		lucideVersion string
		registry      bool
		force         bool
	)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create templucide.json",
		Long:  "Create a new templucide.json manifest pinned to a Lucide release.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !force {
				if _, err := os.Stat(a.configPath); err == nil {
					return fmt.Errorf("%s already exists (use --force to overwrite)", a.configPath)
				}
			}

			ver := strings.TrimPrefix(strings.TrimSpace(lucideVersion), "v")
			if ver == "" {
				var err error
				ver, err = a.client.LatestVersion(cmd.Context())
				if err != nil {
					return err
				}
			}

			m := &config.Manifest{
				Output:   outputDir,
				Package:  packageName,
				Lucide:   ver,
				Registry: registry,
				Icons:    []string{},
			}

			if err := config.Save(a.configPath, m); err != nil {
				return err
			}
			if _, err := a.syncManifest(cmd.Context(), m); err != nil {
				return err
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Initialized %s (output: %s, package: %s, lucide: %s)\n",
				a.configPath, m.Output, m.Package, m.Lucide)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "./icons", "Output directory for icons.templ")
	cmd.Flags().StringVarP(&packageName, "package", "p", "", "Go package name (defaults to output folder name)")
	cmd.Flags().StringVar(&lucideVersion, "lucide", "", "Lucide release version (defaults to latest)")
	cmd.Flags().BoolVar(&registry, "registry", false, "Also generate var ByName map")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing config file")
	return cmd
}
