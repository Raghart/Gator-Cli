package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	var configFile Config
	jsonDir, err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("error while getting the filePath: %w", err)
	}

	file, err := os.Open(jsonDir)
	if err != nil {
		return Config{}, fmt.Errorf("there was an error while trying to open the Json file: %w", err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)

	if err := decoder.Decode(&configFile); err != nil {
		return Config{}, fmt.Errorf("there was an error while trying to decode the file: %w", err)
	}

	return configFile, nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf("there was an error while trying to get the homeDir: %w", err)
	}
	gatorFilePath := filepath.Join(homeDir, configFileName)
	return gatorFilePath, nil
}
