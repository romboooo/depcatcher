package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/romboooo/depcatcher/internal/config"
	"github.com/romboooo/depcatcher/internal/graph"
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
				sourcePath := config.Sources[i].Path
				if filepath.Base(sourcePath) == "package.json" {
					unit, err := packagejson.Read(sourcePath)
					if err != nil {
						return fmt.Errorf("read package.json source %q: %w", sourcePath, err)
					}
					printUnit(unit)
					continue
				}

				dependencyGraph, err := graph.BuildELF(sourcePath)
				if err != nil {
					return fmt.Errorf("build ELF dependency graph from %q: %w", sourcePath, err)
				}
				printGraph(dependencyGraph)
			}

			return nil
		},
	}
}

func printGraph(dependencyGraph model.Graph) {
	ids := make([]model.UnitID, 0, len(dependencyGraph.Units))
	for id := range dependencyGraph.Units {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		printUnit(dependencyGraph.Units[id])
	}
}

func printUnit(unit model.Unit) {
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
		requirement := req.Name
		if req.VersionConstraint != "" {
			requirement += "@" + req.VersionConstraint
		}
		if req.ProviderID != "" {
			fmt.Printf("  %s -> %s\n", requirement, req.ProviderID)
		} else {
			fmt.Printf("  %s\n", requirement)
		}
	}
}
