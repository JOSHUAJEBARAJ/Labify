package api

import (
	"encoding/json"
	"net/http"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
	"github.com/JOSHUAJEBARAJ/Labify/internal/store"
)

type Server struct {
	mux         *http.ServeMux
	generator   *lab.Generator
	provisioner *lab.Provisioner
	store       *store.Store
	manager     *sandbox.Manager
}

func NewServer(
	generator *lab.Generator,
	provisioner *lab.Provisioner,
	store *store.Store,
	manager *sandbox.Manager,
) *Server {

	s := &Server{
		mux:         http.NewServeMux(),
		generator:   generator,
		provisioner: provisioner,
		store:       store,
		manager:     manager,
	}

	s.registerRoutes()

	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleHealth(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
