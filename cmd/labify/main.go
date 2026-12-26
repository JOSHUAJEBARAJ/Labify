package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/JOSHUAJEBARAJ/Labify/internal/config"
	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	"github.com/JOSHUAJEBARAJ/Labify/internal/llm"
	"github.com/JOSHUAJEBARAJ/Labify/internal/scraper"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	// check the lenght

	if len(os.Args) != 2 {
		log.Fatal("Usage: labify <article-url>")
	}

	url := os.Args[1]
	scraperClient := scraper.NewClient(cfg.FirecrawlURL)

	llmClient := llm.NewClient(
		cfg.OpenRouterURL,
		cfg.LLMModel,
	)

	generator := lab.NewGenerator(
		scraperClient,
		llmClient,
	)

	log.Println("Generating lab from:", url)

	spec, err := generator.Generate(
		context.Background(),
		url,
	)
	if err != nil {
		log.Fatal(err)
	}

	output, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(output))

}
