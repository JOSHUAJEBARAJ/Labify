package main

import (
	"log"

	"github.com/JOSHUAJEBARAJ/Labify/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Labify initialized")
	log.Println("LLM model:", cfg.LLMModel)
	log.Println("Port:", cfg.Port)

}
