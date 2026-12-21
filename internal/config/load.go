package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load() (*Config, error) {
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "./config.yaml"
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config.Load: read %s: %w", path, err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("config.Load: parse yaml: %w", err)
	}

	applyDefaults(cfg)
	if err := applyEnv(cfg); err != nil {
		return nil, fmt.Errorf("config.Load: env: %w", err)
	}
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("config.Load: validate: %w", err)
	}
	return cfg, nil
}
