package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
	ConnStr         string `json:"conn_str"`
}

func config_path() (string, error) {
	homedir, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	return filepath.Join(homedir, ".gatorconfig.json"), nil
}

func Read() (*Config, error) {
	path, err := config_path()
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var conf Config
	err = json.Unmarshal(content, &conf)
	if err != nil {
		return nil, err
	}

	return &conf, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username

	json_data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	path, err := config_path()
	if err != nil {
		return err
	}

	err = os.WriteFile(path, json_data, 0644)
	if err != nil {
		return err
	}

	return nil
}
