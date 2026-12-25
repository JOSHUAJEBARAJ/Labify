package config

import (
	"fmt"
	"os"
)

type Config struct {
	FirecrawlURL  string
	OpenRouterURL string
	LLMModel      string
	Port          string
}

func Load() (*Config, error) {
	cfg := &Config{
		FirecrawlURL:  os.Getenv("FIRECRAWL_URL"),
		OpenRouterURL: os.Getenv("OPENROUTER_URL"),
		LLMModel:      getEnv("LLM_MODEL", "openrouter/free"),
		Port:          getEnv("PORT", "8080"),
	}

	if cfg.FirecrawlURL == "" {
		return nil, fmt.Errorf("FIRECRAWL_URL is required")
	}

	if cfg.OpenRouterURL == "" {
		return nil, fmt.Errorf("OPENROUTER_URL is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
