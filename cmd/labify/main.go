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
	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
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
	ctx := context.Background()
	llmClient := llm.NewClient(
		cfg.OpenRouterURL,
		cfg.LLMModel,
	)
	manager := sandbox.NewManager(cfg.SpritesToken)
	generator := lab.NewGenerator(
		scraperClient,
		llmClient,
	)
	provisioner := lab.NewProvisioner(manager)

	log.Println("Generating lab from:", url)

	spec, err := generator.Generate(
		context.Background(),
		url,
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("[LABIFY] Generated lab:", spec.Title)
	log.Println("[LABIFY] Provisioning environment")

	spriteName, err := provisioner.Provision(ctx, spec)
	if err != nil {
		log.Fatal(err)
	}

	result := struct {
		SpriteName string       `json:"sprite_name"`
		Lab        *lab.LabSpec `json:"lab"`
	}{
		SpriteName: spriteName,
		Lab:        spec,
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(output))

	log.Println("[LABIFY] Learning environment ready")
	log.Println("[LABIFY] Sprite:", spriteName)

}
