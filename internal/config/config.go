package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	MongoDBURI      string
	MongoDBTimeout  time.Duration
	AppEnv          string
	HTTPPort        string
	MongoDBDatabase string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	LogLevel        string
	CORSOrigins     []string
}

func New(v *viper.Viper) (Config, error) {
	env := func(key, fallback string) string {
		if value := strings.TrimSpace(v.GetString(key)); value != "" {
			return value
		}
		return fallback
	}

	c := Config{
		AppEnv:          env("APP_ENV", "development"),
		HTTPPort:        env("HTTP_PORT", "8080"),
		MongoDBDatabase: env("MONGODB_DATABASE", "dog_api"),
		LogLevel:        strings.ToLower(env("LOG_LEVEL", "info")),
		CORSOrigins:     csv(env("CORS_ORIGINS", "http://localhost:4200")),
		MongoDBURI:      env("MONGODB_URI", "mongodb://localhost:27017"),
	}
	var err error
	if c.MongoDBTimeout, err = duration(v, "MONGODB_TIMEOUT", 2*time.Second); err != nil {
		return Config{}, err
	}
	if c.ReadTimeout, err = duration(v, "HTTP_READ_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if c.WriteTimeout, err = duration(v, "HTTP_WRITE_TIMEOUT", 15*time.Second); err != nil {
		return Config{}, err
	}
	if c.ShutdownTimeout, err = duration(v, "HTTP_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("invalid LOG_LEVEL %q", c.LogLevel)
	}
	return c, nil
}

func duration(v *viper.Viper, k string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(v.GetString(k))
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration: %q", k, raw)
	}
	return d, nil
}

func csv(raw string) []string {
	var out []string
	for _, v := range strings.Split(raw, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}