package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort int
	DB      DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("failed to load .env file")
	}

	appPort, err := parsePort("APP_PORT")
	if err != nil {
		return nil, err
	}

	dbPort, err := parsePort("POSTGRES_PORT")
	if err != nil {
		return nil, err
	}

	host, err := requiredEnv("POSTGRES_HOST")
	if err != nil {
		return nil, err
	}

	user, err := requiredEnv("POSTGRES_USER")
	if err != nil {
		return nil, err
	}

	password, err := requiredEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}

	name, err := requiredEnv("POSTGRES_DB")
	if err != nil {
		return nil, err
	}

	sslMode, err := requiredEnv("POSTGRES_SSLMODE")
	if err != nil {
		return nil, err
	}

	return &Config{
		AppPort: appPort,
		DB: DatabaseConfig{
			Host:     host,
			Port:     dbPort,
			User:     user,
			Password: password,
			Name:     name,
			SSLMode:  sslMode,
		},
	}, nil
}

func requiredEnv(key string) (string, error) {
	value, exists := os.LookupEnv(key)

	if !exists || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf(
			"required environment variable %s is missing or empty",
			key,
		)
	}

	return value, nil
}

func parsePort(key string) (int, error) {
	value, err := requiredEnv(key)
	if err != nil {
		return 0, err
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf(
			"%s must be a valid port between 1 and 65535",
			key,
		)
	}

	return port, nil
}
