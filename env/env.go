package env

import (
	"os"

	"github.com/joho/godotenv"
)

type EnvKey string

func (key EnvKey) GetValue() string {
	return os.Getenv(string(key))
}

const (
	Env     EnvKey = "ENV"
	APIHost EnvKey = "API_HOST"
	APIPort EnvKey = "API_PORT"

	DBUser     EnvKey = "DB_USER"
	DBPassword EnvKey = "DB_PASSWORD"
	DBHost     EnvKey = "DB_HOST"
	DBPort     EnvKey = "DB_PORT"
	DBName     EnvKey = "DB_NAME"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

func IsDevelopmentMode() bool {
	return Env.GetValue() == EnvDevelopment
}

func Load() error {
	return godotenv.Load(".env")
}
