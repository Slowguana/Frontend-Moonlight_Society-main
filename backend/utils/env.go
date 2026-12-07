package utils

import (
	"errors"
	"os"

	_ "github.com/joho/godotenv/autoload"
	"github.com/rs/zerolog"
)

type Config struct {
	Mode        bool
	Logs        LogConfig
	DB          PostgresConfig
	Port        string
	GoogleCloud GoogleCloudConfig
	Firebase FirebaseConfig
}

type FirebaseConfig struct {
	Path string
	WebApiKey string
}

type GoogleCloudConfig struct {
	ProjectID string
}

type LogConfig struct {
	Level zerolog.Level
}

type PostgresConfig struct {
	Host     string
	Username string
	Password string
	DB       string
	Port     string
	SSLMode  string
}

func IsProduction() bool {
	env := os.Getenv("ENV")

	if env == "production" {
		return true
	}

	return false
}

func GetEnvLevel() (zerolog.Level, error) {
	level := os.Getenv("LOG_LEVEL")
	switch level {
	case "debug":
		return zerolog.DebugLevel, nil
	case "info":
		return zerolog.InfoLevel, nil
	case "warning":
		return zerolog.WarnLevel, nil
	case "error":
		return zerolog.ErrorLevel, nil
	}

	return zerolog.DebugLevel, errors.New("Log Level not found")
}

func LoadConfig() (*Config, error) {
	production := IsProduction()
	level, err := GetEnvLevel()
	if err != nil {
		return nil, err
	}

	firebaseWebApiKey, retrieved := os.LookupEnv("FIREBASE_WEB_API_KEY")
	if !retrieved {
		firebaseWebApiKey = "production"
	}

	cfg := &Config{
		Port: os.Getenv("PORT"),
		Mode: production,
		Logs: LogConfig{
			Level: level,
		},
		DB: PostgresConfig{
			Host:     os.Getenv("POSTGRES_HOST"),
			Username: os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DB:       os.Getenv("POSTGRES_DB"),
			Port:     os.Getenv("POSTGRES_PORT"),
			SSLMode:  os.Getenv("POSTGRES_SSLMODE"),
		},
		GoogleCloud: GoogleCloudConfig{
			ProjectID: os.Getenv("GCP_PROJECT_ID"),
		},
		Firebase: FirebaseConfig{
			Path: os.Getenv("FIREBASE_SERVICE_ACCOUNT_PATH"),
			WebApiKey: firebaseWebApiKey,
		},
	}

	return cfg, nil
}


