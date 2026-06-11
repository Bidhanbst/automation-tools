package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Master     string
	Workers    []string
	SSHUser    string
	SSHKey     string
	K8sVersion string
}

func LoadEnv(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	env := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines & comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		env[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return env, nil
}

func LoadConfig(path string) (*Config, error) {
	env, err := LoadEnv(path)
	if err != nil {
		return nil, err
	}

	master := env["MASTER"]
	workersStr := env["WORKERS"]
	user := env["SSH_USER"]
	key := env["SSH_KEY"]
	k8s_version := env["K8S_VERSION"]

	// Validation
	if master == "" || workersStr == "" || user == "" || key == "" || k8s_version == "" {
		return nil, fmt.Errorf("missing required config values")
	}

	// Parse workers safely
	rawWorkers := strings.Split(workersStr, ",")
	var workers []string
	for _, w := range rawWorkers {
		w = strings.TrimSpace(w)
		if w != "" {
			workers = append(workers, w)
		}
	}

	cfg := &Config{
		Master:     master,
		Workers:    workers,
		SSHUser:    user,
		SSHKey:     key,
		K8sVersion: k8s_version,
	}

	return cfg, nil
}
