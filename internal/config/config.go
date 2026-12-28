package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	FirecrawlURL  string
	OpenRouterURL string
	LLMModel      string
	Port          string
	SpritesToken  string
	DBPath        string
}

func Load() (*Config, error) {

	dbPath := os.Getenv("LABIFY_DB_PATH")

	if dbPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get home directory: %w", err)
		}

		dbPath = filepath.Join(home, "labify", "labify.db")
	}
	cfg := &Config{
		FirecrawlURL:  os.Getenv("FIRECRAWL_URL"),
		SpritesToken:  os.Getenv("SPRITES_TOKEN"),
		OpenRouterURL: os.Getenv("OPENROUTER_URL"),
		LLMModel:      getEnv("LLM_MODEL", "openrouter/free"),
		Port:          getEnv("PORT", "8080"),
		DBPath:        dbPath,
	}

	if cfg.FirecrawlURL == "" {
		return nil, fmt.Errorf("FIRECRAWL_URL is required")
	}

	if cfg.OpenRouterURL == "" {
		return nil, fmt.Errorf("OPENROUTER_URL is required")
	}
	if cfg.SpritesToken == "" {
		return nil, fmt.Errorf("SPRITES_TOKEN is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
