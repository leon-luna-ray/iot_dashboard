package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port    string
	DataDir string
	// Address of the MQTT broker, empty to run without sensors
	MQTTURL string
}

func LoadConfig() *Config {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:    "9090",
		DataDir: env("DATA_DIR", "./data"),
		MQTTURL: os.Getenv("MQTT_URL"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
