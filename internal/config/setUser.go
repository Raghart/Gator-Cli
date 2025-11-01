package config

import (
	"encoding/json"
	"fmt"
	"os"
)

func (c Config) SetUser(username string) error {
	c.Current_user_name = username
	c.Conexion_string = "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
	return writeUser(c)
}

func writeUser(cfg Config) error {
	filePath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("there was an error while trying to get the file path: %w", err)
	}
	updatedJson, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("there was an error while trying to encode the json: %w", err)
	}

	err = os.WriteFile(filePath, updatedJson, 0664)

	if err != nil {
		return fmt.Errorf("there was an error while trying to write the updated Json: %w", err)
	}

	return nil
}
