package config

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/your-username/health-check-monitoring-service/config/types"
)

type Config struct {
	Server   types.Server   `json:"server"`
	Services types.Services `json:"services"`
	Notifies types.Notifies  `json:"notifies"`
}

func LoadConfig(configFile string) (*Config, error) {
	if configFile == "" {
		return nil, errors.New("config file path is empty")
	}

	if _, err := os.Stat(configFile); err != nil {
		return nil, err
	}

	data, err := ioutil.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func GetConfigPath() (string, error) {
	currDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return filepath.Join(currDir, ".env"), nil
}