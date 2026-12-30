package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DataDir     string
	QPAppKey    string
	QPAppSecret string
	QPAuthBase  string
	QPAPIBase   string
	// Address of the thermostat container, empty without one
	ThermostatURL string
}

func LoadConfig() *Config {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:          "9090",
		DataDir:       env("DATA_DIR", "./data"),
		QPAppKey:      os.Getenv("QP_APP_KEY"),
		QPAppSecret:   os.Getenv("QP_APP_SECRET"),
		QPAuthBase:    env("QP_AUTH_API_BASE", "https://oauth.cleargrass.com/oauth2"),
		QPAPIBase:     env("QP_API_BASE", "https://apis.cleargrass.com/v1/apis"),
		ThermostatURL: os.Getenv("THERMOSTAT_URL"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
