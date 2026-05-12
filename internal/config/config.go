package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	DBPath string
	Editor string
}

func Load() (*Config, error) {
	configHome, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(configHome, "diary")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Config{
		DBPath: filepath.Join(dir, "diary.db"),
		Editor: resolveEditor(),
	}, nil
}

func resolveEditor() string {
	if v := os.Getenv("VISUAL"); v != "" {
		return v
	}
	if v := os.Getenv("EDITOR"); v != "" {
		return v
	}
	return "vim"
}
