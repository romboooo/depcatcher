package config

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Sources []Source `yaml:"sources"`
}

type Source struct {
	Path string `yaml:"path"`
}

func Read(path string) (Config, error) {
	file, err := os.ReadFile(path)

	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := yaml.Load(file, &config, yaml.WithKnownFields()); err != nil {
		return Config{}, err
	}
	if len(config.Sources) == 0 {
		return Config{}, fmt.Errorf("config must contain at least one source")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return Config{}, err
	}

	dir := filepath.Dir(absPath)

	for i := range config.Sources {
		sourcePath := config.Sources[i].Path
		if sourcePath == "" {
			return Config{}, fmt.Errorf("source %d: path is required", i+1)
		}
		if !filepath.IsAbs(sourcePath) {
			config.Sources[i].Path = filepath.Join(dir, sourcePath)
		}
	}
	return config, nil
}
