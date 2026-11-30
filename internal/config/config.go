package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
	LogLevel    string
}

func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required!!")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("env is required!!")
	}

	dbUrl := os.Getenv(("DATABASE_URL"))
	if dbUrl == "" {
		panic("DATABASE_URL is required")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
		if env == "development" {
			logLevel = "debug"
		}
	}

	return Config{
		port,
		env,
		dbUrl,
		logLevel,
	}
}
