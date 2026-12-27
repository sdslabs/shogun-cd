package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	APIKey   string     `yaml:"api_key,omitempty"`
	Email    string     `yaml:"email,omitempty"`
	Server   string     `yaml:"server"`
	Webhooks []HookInfo `yaml:"webhooks,omitempty"`
}

type HookInfo struct {
	Slug   string `yaml:"slug"`
	Secret string `yaml:"secret"`
}

func GetPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Could not find home directory: %w", err)
	}
	return filepath.Join(home, ".config", "shogun", "config.yaml"), nil
}

func Save(cfg *Config) error {
	path, err := GetPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("Could not create config directory: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("Could not encode config: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("Could not write config file: %w", err)
	}
	return nil
}

func Load() (*Config, error) {
	path, err := GetPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			return &Config{}, nil
		default:
			return nil, fmt.Errorf("could not read config file: %w", err)
		}
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("could not parse config file %s: %w", path, err)
	}
	return &cfg, nil
}
