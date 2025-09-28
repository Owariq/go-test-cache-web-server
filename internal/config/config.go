package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	AdminToken     string `json:"admin_token"`
	DatabaseURL    string `json:"database_url"`
	Port           string `json:"port"`
	FilesDir       string `json:"files_dir"`
	SessionTimeout int    `json:"session_timeout"`
}

func Load() (*Config, error) {
	config := &Config{
		AdminToken:     "admin_secret_token_123",
		DatabaseURL:    "postgres://user:password@localhost/document_db?sslmode=disable",
		Port:           "8080",
		FilesDir:       "./files",
		SessionTimeout: 24,
	}

	if configFile := os.Getenv("CONFIG_FILE"); configFile != "" {
		if err := loadFromJSON(config, configFile); err != nil {
		}
	}

	if token := os.Getenv("ADMIN_TOKEN"); token != "" {
		config.AdminToken = token
	}
	if dbUrl := os.Getenv("DATABASE_URL"); dbUrl != "" {
		config.DatabaseURL = dbUrl
	}
	if port := os.Getenv("PORT"); port != "" {
		config.Port = port
	}
	if filesDir := os.Getenv("FILES_DIR"); filesDir != "" {
		config.FilesDir = filesDir
	}

	return config, nil
}

func loadFromJSON(config *Config, configFile string) error {
	file, err := os.Open(configFile)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(config)
}
