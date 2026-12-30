package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                  string
	IbadahEnabledByDefault bool
}

func Load() Config {
	enabled, _ := strconv.ParseBool(os.Getenv("IBADAH_ENABLED"))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{Port: port, IbadahEnabledByDefault: enabled}
}
