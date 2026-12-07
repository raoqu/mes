package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	MySQL MySQLConfig `yaml:"mysql"`
}

type MySQLConfig struct {
	DSN string `yaml:"dsn"`
}

func LoadDefault() (*Config, error) {
	path, err := defaultConfigPath()
	if err != nil {
		return nil, err
	}

	return Load(path)
}

func Load(path string) (*Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config failed(%s): %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("parse config failed(%s): %w", path, err)
	}

	cfg.MySQL.DSN = strings.TrimSpace(cfg.MySQL.DSN)
	if cfg.MySQL.DSN == "" {
		return nil, fmt.Errorf("invalid config(%s): mysql.dsn is required", path)
	}

	return &cfg, nil
}

func defaultConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get user home failed: %w", err)
	}

	return filepath.Join(homeDir, ".mes", "config.yaml"), nil
}
