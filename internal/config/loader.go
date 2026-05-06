package config

import (
	"os"

	"gopkg.in/yaml.v3"
	"go-automation-platform/internal/models"
)

type Config struct {
	Commands []models.Command `yaml:"commands"`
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