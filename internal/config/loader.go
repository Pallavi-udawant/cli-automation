package config

import (
	"os"

	"go-automation-platform/internal/models"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Commands []models.Command `yaml:"commands"`
}
type APIConfig struct {
	Tests []models.APITest `yaml:"tests"`
}

func LoadAPITests(file string) ([]models.APITest, error) {

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var cfg APIConfig

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return cfg.Tests, nil
}

func LoadCommands(file string) ([]models.Command, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return cfg.Commands, nil
}
