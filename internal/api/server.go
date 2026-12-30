package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
	"github.com/JOSHUAJEBARAJ/Labify/internal/store"
	"github.com/JOSHUAJEBARAJ/Labify/internal/tutor"
	"github.com/JOSHUAJEBARAJ/Labify/web"
)

type Server struct {
	mux          *http.ServeMux
	generator    *lab.Generator
	provisioner  *lab.Provisioner
	store        *store.Store
	manager      *sandbox.Manager
	evaluator    *lab.Evaluator
	validationMu sync.Mutex
	tutor        *tutor.Tutor
	provisionMu  sync.Mutex
	creations    sync.Map // authenticated username -> creationStatus
}

func NewServer(
	generator *lab.Generator,
	provisioner *lab.Provisioner,
	store *store.Store,
	manager *sandbox.Manager,
	evaluator *lab.Evaluator,
	tutorClient *tutor.Tutor,
) *Server {

	s := &Server{
		mux:         http.NewServeMux(),
		generator:   generator,
		provisioner: provisioner,
		store:       store,
		manager:     manager,
		evaluator:   evaluator,
		tutor:       tutorClient,
	}

	s.registerRoutes()

	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("POST /api/labs", s.handleCreateLab)
	s.mux.HandleFunc("GET /api/lab-creation", s.handleCreationStatus)
	s.mux.HandleFunc("GET /api/labs/{id}", s.handleGetLab)
	s.mux.HandleFunc(
		"POST /api/labs/{id}/exercises/{exerciseID}/validate",
		s.handleValidateExercise,
	)
	s.mux.HandleFunc(
		"POST /api/labs/{id}/exercises/{exerciseID}/tutor",
		s.handleAskTutor,
	)
	s.mux.HandleFunc(
		"POST /api/labs/{id}/exercises/{exerciseID}/hint",
		s.handleGetHint,
	)

	s.mux.HandleFunc(
		"GET /ws/echo",
		s.handleEcho,
	)

	s.mux.HandleFunc(
		"GET /api/labs/{id}/terminal",
		s.handleTerminal,
	)

	s.mux.Handle(
		"GET /",
		http.FileServer(http.FS(web.Assets)),
	)

	s.mux.HandleFunc(
		"DELETE /api/labs/{id}",
		s.handleDeleteLab,
	)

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
