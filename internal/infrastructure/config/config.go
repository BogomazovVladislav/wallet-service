package config

import "os"

type PostgresSQL struct {
	User     string
	Password string
	DB       string
	Host     string
	Port     string
}

type App struct {
	Host string
	Port string
}

type Config struct {
	PostgresConfig *PostgresSQL
	AppConfig      *App
}

func Load() *Config {
	return &Config{
		PostgresConfig: &PostgresSQL{
			User:     getEnv("POSTGRES_USER", ""),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			DB:       getEnv("POSTGRES_DB", ""),
			Host:     getEnv("POSTGRES_HOST", ""),
			Port:     getEnv("POSTGRES_PORT", ""),
		},
		AppConfig: &App{
			Host: getEnv("APP_HOST", ""),
			Port: getEnv("APP_PORT", ""),
		},
	}
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
