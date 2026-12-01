package usecase

import (
	"errors"
	"net"
	"net/url"
	"time"
)

type Config struct {
	DatabaseURL, Address, Origin, JWTSecret, Issuer, Audience string
	AccessTTL, RefreshTTL                                     time.Duration
}

func LoadConfig(getenv func(string) string) (Config, error) {
	config := Config{DatabaseURL: getenv("DATABASE_URL"), Address: getenv("HTTP_ADDR"), Origin: getenv("PUBLIC_ORIGIN"), JWTSecret: getenv("JWT_SECRET"), Issuer: getenv("JWT_ISSUER"), Audience: getenv("JWT_AUDIENCE")}
	if config.Address == "" {
		config.Address = "127.0.0.1:8081"
	}

	if config.Issuer == "" {
		config.Issuer = "hedgehog-users"
	}

	if config.Audience == "" {
		config.Audience = "hedgehog-pm"
	}

	if err := validateOrigin(config.Origin); err != nil {
		return Config{}, err
	}

	if config.DatabaseURL == "" || len(config.JWTSecret) < 32 {
		return Config{}, errors.New("DATABASE_URL and JWT_SECRET (at least 32 bytes) are required")
	}

	accessTTL, err := configDuration(getenv("ACCESS_TTL"), 15*time.Minute, time.Second, time.Hour)
	if err != nil {
		return Config{}, err
	}

	config.AccessTTL = accessTTL
	config.RefreshTTL, err = configDuration(getenv("REFRESH_TTL"), 30*24*time.Hour, time.Minute, 90*24*time.Hour)

	return config, err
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

func configDuration(raw string, fallback, minimum, maximum time.Duration) (time.Duration, error) {
	if raw == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, errors.New("token TTL is invalid or out of range")
	}

	return value, nil
}
