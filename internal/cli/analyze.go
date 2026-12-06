package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/romboooo/depcatcher/internal/config"
	"github.com/romboooo/depcatcher/internal/elfscan"
	"github.com/romboooo/depcatcher/internal/model"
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
				unit, err := readSource(config.Sources[i].Path)
				if err != nil {
					return err
				}

				if unit.Name != "" {
					fmt.Printf("name: %s\n", unit.Name)
				} else {
					fmt.Printf("source: %s\n", unit.SourcePath)
				}
				if unit.Version != "" {
					fmt.Printf("version: %s\n", unit.Version)
				}

				fmt.Println("requirements:")
				for _, req := range unit.Requirements {
					if req.VersionConstraint == "" {
						fmt.Printf("  %s\n", req.Name)
					} else {
						fmt.Printf("  %s@%s\n", req.Name, req.VersionConstraint)
					}
				}
			}

			return nil
		},
	}
}

func readSource(path string) (model.Unit, error) {
	if filepath.Base(path) == "package.json" {
		unit, err := packagejson.Read(path)
		if err != nil {
			return model.Unit{}, fmt.Errorf("read package.json source %q: %w", path, err)
		}
		return unit, nil
	}

	result, err := elfscan.Inspect(path)
	if err != nil {
		return model.Unit{}, fmt.Errorf("inspect ELF source %q: %w", path, err)
	}
	return result.Unit, nil
}
