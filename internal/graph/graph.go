package graph

import (
	"fmt"
	"path/filepath"

	"github.com/romboooo/depcatcher/internal/elfscan"
	"github.com/romboooo/depcatcher/internal/model"
	"github.com/romboooo/depcatcher/internal/resolver"
)

func BuildELF(rootPath string) (model.Graph, error) {
	rootID, err := unitID(rootPath)
	if err != nil {
		return model.Graph{}, err
	}

	graph := model.Graph{Units: make(map[model.UnitID]model.Unit)}
	queue := []string{rootPath}
	queued := map[model.UnitID]bool{rootID: true}
	expanded := make(map[model.UnitID]bool)

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]

		id, err := unitID(path)
		if err != nil {
			return model.Graph{}, err
		}
		delete(queued, id)
		if expanded[id] {
			continue
		}

		result, err := elfscan.Inspect(path)
		if err != nil {
			return model.Graph{}, err
		}

		unit := result.Unit
		unit.ID = id
		expanded[id] = true

		entries := result.RunPath
		if len(entries) == 0 {
			entries = result.RPath
		}
		searchPaths, err := resolver.ExpandPaths(path, entries)
		if err != nil {
			return model.Graph{}, err
		}
		searchPaths = append(searchPaths, "/usr/lib")

		for i := range unit.Requirements {
			libPath, err := resolver.FindLibrary(unit.Requirements[i].Name, searchPaths)
			if err != nil {
				return model.Graph{}, fmt.Errorf("find provider for %q from %q: %w", unit.Requirements[i].Name, path, err)
			}
			if libPath == "" {
				continue
			}

			providerID, err := unitID(libPath)
			if err != nil {
				return model.Graph{}, err
			}
			unit.Requirements[i].ProviderID = providerID

			if !expanded[providerID] && !queued[providerID] {
				queue = append(queue, libPath)
				queued[providerID] = true
			}
		}

		graph.Units[id] = unit
	}

	return graph, nil
}

func unitID(path string) (model.UnitID, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("make unit path absolute %q: %w", path, err)
	}

	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return "", fmt.Errorf("resolve unit path %q: %w", path, err)
	}

	return model.UnitID(filepath.Clean(realPath)), nil
}
