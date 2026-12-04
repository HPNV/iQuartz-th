package config

import (
	"log"
	"time"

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
	Host      string `envconfig:"DB_HOST" default:"localhost"`
	Port      int    `envconfig:"DB_PORT" default:"5432"`
	User      string `envconfig:"DB_USER" required:"true"`
	Password  string `envconfig:"DB_PASSWORD" required:"true"`
	Name      string `envconfig:"DB_NAME" required:"true"`
	SSLMode   string `envconfig:"DB_SSLMODE" default:"disable"`
	Migration bool   `envconfig:"RUN_MIGRATIONS" default:"true"`
}

type ServerConfig struct {
	Port           string        `envconfig:"SERVER_PORT" default:"3000"`
	Mode           string        `envconfig:"GIN_MODE" default:"debug"`
	APIKey         string        `envconfig:"API_KEY" required:"true"`
	Origins        []string      `envconfig:"CORS_ORIGIN"`
	TrustedProxies []string      `envconfig:"TRUSTED_PROXIES"`
	RequestTimeout time.Duration `envconfig:"REQUEST_TIMEOUT" default:"15s"`
}

func Init() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	if err := envconfig.Process("", &CFG); err != nil {
		log.Fatal("error processing environment variables: ", err)
	}
}
