package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var (
	CFG Cold
)

type Cold struct {
	DB     DatabaseConfig
	Server ServerConfig
}

type DatabaseConfig struct {
	Host      string `env:"DB_HOST"`
	Port      int    `env:"DB_PORT"`
	User      string `env:"DB_USER"`
	Password  string `env:"DB_PASSWORD"`
	Name      string `env:"DB_NAME"`
	SSLMode   string `envconfig:"DB_SSLMODE"`
	Migration bool   `env:"RUN_MIGRATIONS"`
}

type ServerConfig struct {
	Port string `env:"SERVER_PORT"`
	Mode string `env:"GIN_MODE"`
}

func Init() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	if err := envconfig.Process("", &CFG); err != nil {
		log.Fatal("error processing environment variables: ", err)
	}
}
