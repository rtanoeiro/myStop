package config

import "os"

// Config holds static basic configuration for the server
type Config struct {
	Port        string
	DatabaseURL string
	apiKey      string
	devID       string
}

func New(port, databaseURL string) *Config {
	return &Config{Port: port, DatabaseURL: databaseURL, apiKey: os.Getenv("API_KEY"), devID: os.Getenv("DEV_ID")}
}

func (config *Config) GetDevID() string {
	return config.devID
}

func (config *Config) GetApiKey() string {
	return config.apiKey
}
