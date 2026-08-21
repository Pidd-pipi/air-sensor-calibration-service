package main

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct{ Port string }

func LoadConfig() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q", port)
	}
	return Config{Port: port}, nil
}
