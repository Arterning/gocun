package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Storage  StorageConfig  `yaml:"storage"`
	Metadata MetadataConfig `yaml:"metadata"`
}

type ServerConfig struct {
	Address string `yaml:"address"`
	Port    int    `yaml:"port"`
}

type StorageConfig struct {
	Type    string `yaml:"type"` // filesystem
	DataDir string `yaml:"data_dir"`
}

type MetadataConfig struct {
	Type   string `yaml:"type"` // boltdb
	DBPath string `yaml:"db_path"`
}

func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Address: "0.0.0.0",
			Port:    9000,
		},
		Storage: StorageConfig{
			Type:    "filesystem",
			DataDir: "./data",
		},
		Metadata: MetadataConfig{
			Type:   "boltdb",
			DBPath: "./metadata.db",
		},
	}
}
