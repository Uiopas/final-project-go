package config

import "os"

type Config struct {
	Port     string
	DBFile   string
	Password string
	WebDir   string
}

func Load() Config {
	cfg := Config{
		Port:     getEnv("TODO_PORT", "7540"),
		DBFile:   getEnv("TODO_DBFILE", "scheduler.db"),
		Password: os.Getenv("TODO_PASSWORD"),
		WebDir:   "./web",
	}

	return cfg
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
