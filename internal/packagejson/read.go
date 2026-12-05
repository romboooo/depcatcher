package packagejson

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"sort"

	"github.com/romboooo/depcatcher/internal/model"
)

type packageFile struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Dependencies map[string]string `json:"dependencies"`
}

func Read(path string) (model.Unit, error) {
	file, err := os.Open(path)
	if err != nil {
		return model.Unit{}, err
	}
	defer file.Close()

	var pkg packageFile
	if err := json.NewDecoder(file).Decode(&pkg); err != nil {
		return model.Unit{}, err
	}

	depNames := slices.Collect(maps.Keys(pkg.Dependencies))

	sort.Strings(depNames)

	unit := model.Unit{
		Name:       pkg.Name,
		Version:    pkg.Version,
		SourcePath: path,
	}

	for _, dep := range depNames {
		requirement := model.Requirement{
			Name:              dep,
			VersionConstraint: pkg.Dependencies[dep],
			Kind:              model.DeclaredPackage,
		}
		unit.Requirements = append(unit.Requirements, requirement)
	}

	return unit, nil
}
