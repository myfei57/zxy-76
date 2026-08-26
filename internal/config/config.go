package config

import (
	"os"
	"strconv"
)

type Config struct {
	Listen      string
	DataDir     string
	StaticDir   string
	DrySections int
	MaxHistory  int
}

func Default() Config {
	return Config{
		Listen:      "127.0.0.1:8890",
		DataDir:     "data",
		StaticDir:   "web",
		DrySections: 8,
		MaxHistory:  200,
	}
}

func FromEnv() (Config, error) {
	cfg := Default()
	if value := os.Getenv("PAPERMILL_LISTEN"); value != "" {
		cfg.Listen = value
	}
	if value := os.Getenv("PAPERMILL_DATA"); value != "" {
		cfg.DataDir = value
	}
	if value := os.Getenv("PAPERMILL_WEB"); value != "" {
		cfg.StaticDir = value
	}
	if value := os.Getenv("PAPERMILL_DRY_SECTIONS"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return Config{}, err
		}
		cfg.DrySections = parsed
	}
	if value := os.Getenv("PAPERMILL_HISTORY"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return Config{}, err
		}
		cfg.MaxHistory = parsed
	}
	return cfg, nil
}
