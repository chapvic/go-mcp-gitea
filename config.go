package main

import (
	"go-mcp-gitea/internal/config"
)

type Config = config.Config

func LoadConfig(path string) (*Config, error) {
	return config.Load(path)
}

func DefaultConfig() *Config {
	return config.Default()
}
