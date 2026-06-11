package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	RepoURL    string `yaml:"repoURL"`
	Branch     string `yaml:"branch"`
	ImageName  string `yaml:"imageName"`
	ImageTag   string `yaml:"imageTag"`
	Namespace  string `yaml:"namespace"`
	Deployment string `yaml:"deployment"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err

	}
	return &cfg, nil
}
