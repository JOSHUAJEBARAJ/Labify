package main

import (
	"log"
	"net/http"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/api"
)

func main() {

	server := api.NewServer()

	httpServer := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           server.Handler(), // returns the router
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("[LABIFY] Server listening on 127.0.0.1:8080")

	log.Fatal(httpServer.ListenAndServe())
}
