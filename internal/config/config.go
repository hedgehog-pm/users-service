package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL       string `env:"DATABASE_URL" env-required:"true"`
	RedisURL          string `env:"REDIS_URL" env-required:"true"`
	Address           string `env:"HTTP_ADDR" env-default:"127.0.0.1:8081"`
	Origin            string `env:"PUBLIC_ORIGIN" env-required:"true"`
	SessionTTLSeconds int64  `env:"SESSION_TTL_SECONDS" env-default:"2592000"`
}

func LoadEnvFiles() error {
	for _, path := range []string{".env.override", ".env"} {
		if err := godotenv.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("cannot load %s", path)
		}
	}

	return nil
}

func Load() (Config, error) {
	if err := LoadEnvFiles(); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}

	if err := validation.ValidateStruct(
		&cfg,
		validation.Field(&cfg.Address, validation.Required),
		validation.Field(&cfg.Origin, validation.Required),
		validation.Field(&cfg.DatabaseURL, validation.Required),
		validation.Field(&cfg.RedisURL, validation.Required),
		validation.Field(
			&cfg.SessionTTLSeconds,
			validation.Required,
			validation.Min(int64(1)),
			validation.Max(int64(math.MaxInt64/time.Second)),
		),
	); err != nil {
		return Config{}, fmt.Errorf("validate configuration: %w", err)
	}

	return cfg, nil
}
