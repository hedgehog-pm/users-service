package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string        `env:"DATABASE_URL" env-required:"true"`
	Address     string        `env:"HTTP_ADDR" env-default:"127.0.0.1:8081"`
	Origin      string        `env:"PUBLIC_ORIGIN" env-required:"true"`
	JWTSecret   string        `env:"JWT_SECRET" env-required:"true"`
	Issuer      string        `env:"JWT_ISSUER" env-default:"hedgehog-users"`
	Audience    string        `env:"JWT_AUDIENCE" env-default:"hedgehog-pm"`
	AccessTTL   time.Duration `env:"ACCESS_TTL" env-default:"15m"`
	RefreshTTL  time.Duration `env:"REFRESH_TTL" env-default:"720h"`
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

	if err := validateOrigin(cfg.Origin); err != nil {
		return Config{}, err
	}

	if cfg.Address == "" {
		return Config{}, errors.New("HTTP_ADDR must contain a listen address")
	}

	if cfg.DatabaseURL == "" || len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("DATABASE_URL and JWT_SECRET (at least 32 bytes) are required")
	}

	if cfg.AccessTTL < time.Second || cfg.AccessTTL > time.Hour || cfg.RefreshTTL < time.Minute || cfg.RefreshTTL > 90*24*time.Hour {
		return Config{}, errors.New("token TTL out of range")
	}

	return cfg, nil
}

func validateOrigin(raw string) error {
	origin, err := url.Parse(raw)
	if err != nil || origin.Host == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return errors.New("PUBLIC_ORIGIN must be an origin without a path")
	}

	localHTTP := origin.Scheme == "http" && (origin.Hostname() == "localhost" || net.ParseIP(origin.Hostname()).IsLoopback())
	if origin.Scheme != "https" && !localHTTP {
		return errors.New("PUBLIC_ORIGIN requires HTTPS except on localhost or a loopback address")
	}

	return nil
}
