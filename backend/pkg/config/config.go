package config

import (
	"os"
	"strconv"
)

type Config struct {
	Host                   string
	Port                   string
	IbadahEnabledByDefault bool
}

func Load() Config {
	enabled, _ := strconv.ParseBool(os.Getenv("IBADAH_ENABLED"))
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{Host: host, Port: port, IbadahEnabledByDefault: enabled}
}
