package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"os"
	"time"
)

type Config struct {
	HTTPAddr      string        `yaml:"http_addr" env-required:"true"`
	DatabaseURL   string        `yaml:"database_url" env-required:"true"`
	JWTSecret     string        `yaml:"jwt_secret" env-required:"true"`
	TokenTTL      time.Duration `yaml:"token_ttl" env-default:"2h"`
	SentryDSN     string        `yaml:"sentry_dsn"`
	MigrationsDir string        `yaml:"migrations_dir" env-required:"true"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH environment variable not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var config Config

	if err := cleanenv.ReadConfig(configPath, &config); err != nil {
		log.Fatalf("can not read config: %s", err)
	}

	return &config
}
