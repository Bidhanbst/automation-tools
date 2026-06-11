package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	RepoURL        string `yaml:"repoURL"`
	Branch         string `yaml:"branch"`
	ImageName      string `yaml:"imageName"`
	ImageTag       string `yaml:"imageTag"`
	Namespace      string `yaml:"namespace"`
	DeploymentName string `yaml:"deploymentName"`
	IPAddress      string `yaml:"serverIP"`
	Hostname       string `yaml:"hostName"`
	Password       string `yaml:"password"`
	Username       string `yaml:"username"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
