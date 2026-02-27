package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func (c *Config) SetUser(userName string) error {
	c.CurrentUser = userName
	return c.write()
}

func (c *Config) write() error {
	configFile, err := getConfigFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	err = os.WriteFile(configFile, data, 0o644)
	if err != nil {
		return fmt.Errorf("writing file: %w", err)
	}
	return nil
}

func Read() (*Config, error) {
	configFile, err := getConfigFilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	var cfg Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("unpacking config: %w", err)
	}

	return &cfg, nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("retrieving home directory: %w", err)
	}

	configFilePath := filepath.Join(homeDir, ".gatorconfig.json")
	return configFilePath, nil
}
