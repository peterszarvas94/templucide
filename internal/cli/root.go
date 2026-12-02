package cli

import (
	"context"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/peterszarvas94/templucide/internal/gen"
	"github.com/peterszarvas94/templucide/internal/lucide"
	"github.com/spf13/cobra"
)

// Version can be overridden at build time via -ldflags.
var Version = ""

type app struct {
	client     *lucide.Client
	configPath string
}

// Execute runs the templucide CLI.
func Execute() error {
	return NewRootCmd().Execute()
}

// NewRootCmd constructs the templucide CLI command tree with the default Lucide client.
func NewRootCmd() *cobra.Command {
	return NewRootCmdWithClient(lucide.NewClient())
}

// NewRootCmdWithClient constructs the CLI using a custom Lucide client (useful in tests).
func NewRootCmdWithClient(client *lucide.Client) *cobra.Command {
	a := &app{client: client}

	rootCmd := &cobra.Command{
		Use:   "templucide",
		Short: "Generate Templ components from Lucide icons",
		Long: `templucide manages a pinned Lucide icon set via templucide.json
and generates type-safe Templ components.`,
		Version:      resolveVersion(),
		SilenceUsage: true,
	}

	rootCmd.PersistentFlags().StringVarP(&a.configPath, "config", "c", config.DefaultPath, "Path to templucide.json")

	rootCmd.AddCommand(
		newInitCmd(a),
		newAddCmd(a),
		newRemoveCmd(a),
		newListCmd(a),
		newSyncCmd(a),
		newUpdateCmd(a),
		newMigrateCmd(a),
		newVersionCmd(),
	)

	return rootCmd
}

func (a *app) resolveOutputDir(output string) string {
	if filepath.IsAbs(output) {
		return output
	}
	base := filepath.Dir(a.configPath)
	if base == "." || base == "" {
		return output
	}
	return filepath.Join(base, output)
}

func (a *app) syncManifest(ctx context.Context, m *config.Manifest) (int, error) {
	icons, err := a.client.Fetch(ctx, m.Lucide, m.Icons)
	if err != nil {
		return 0, err
	}

	_, err = gen.Write(gen.Options{
		OutputDir:       a.resolveOutputDir(m.Output),
		PackageName:     m.Package,
		LucideVersion:   m.Lucide,
		IncludeRegistry: m.Registry,
	}, icons)
	if err != nil {
		return 0, err
	}
	return len(icons), nil
}

func resolveVersion() string {
	if v := strings.TrimSpace(Version); v != "" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		v := strings.TrimSpace(info.Main.Version)
		if v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
