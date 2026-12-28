package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/api"
	"github.com/JOSHUAJEBARAJ/Labify/internal/config"
	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	"github.com/JOSHUAJEBARAJ/Labify/internal/llm"
	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
	"github.com/JOSHUAJEBARAJ/Labify/internal/scraper"
	"github.com/JOSHUAJEBARAJ/Labify/internal/store"
	"github.com/JOSHUAJEBARAJ/Labify/internal/tutor"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	scraperClient := scraper.NewClient(cfg.FirecrawlURL)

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

	// path
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0700); err != nil {
		log.Fatal(err)
	}

	sessionStore, err := store.NewStore(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer sessionStore.Close()
	evaluator := lab.NewEvaluator(manager)

	tutorClient := tutor.NewTutor(llmClient)

	server := api.NewServer(
		generator,
		provisioner,
		sessionStore,
		manager,
		evaluator,
		tutorClient,
	)

	handler, err := api.WithAuth(
		server.Handler(),
		os.Getenv("LABIFY_USERS"),
	)

	if err != nil {
		log.Fatal(err)
	}

	// csrf protection

	csrf := http.NewCrossOriginProtection()

	// background job
	go server.RunCleanup(context.Background())

	httpServer := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           csrf.Handler(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("[LABIFY] Server listening on 127.0.0.1:8080")

	log.Fatal(httpServer.ListenAndServe())
}
