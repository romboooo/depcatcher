package cli

import (
	"fmt"
	"os"

	"github.com/romboooo/depcatcher/internal/config"
	"github.com/romboooo/depcatcher/internal/packagejson"
	"github.com/spf13/cobra"
)

func newAnalyzeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "analyze <config>",
		Short: "извлечение требований из config-файла",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			cmd.SilenceUsage = true
			if _, err := os.Stat(path); err != nil {
				return fmt.Errorf("cannot access %q: %w", path, err)
			}

			config, err := config.Read(path)
			if err != nil {
				return err
			}

			for i := range config.Sources {
				unit, err := packagejson.Read(config.Sources[i].Path)
				if err != nil {
					return err
				}

				fmt.Printf("name: %s\n", unit.Name)
				if unit.Version != "" {
					fmt.Printf("version: %s\n", unit.Version)
				}

				fmt.Println("requirements:")
				for _, req := range unit.Requirements {
					fmt.Printf("  %s@%s\n", req.Name, req.VersionConstraint)
				}
			}

			return nil
		},
	}
}
