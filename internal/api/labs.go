package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
)

const (
	maxLabsPerUser = 1
	maxTotalLabs   = 5
)

type CreateLabRequest struct {
	URL string `json:"url"`
}

func (s *Server) handleCreateLab(
	w http.ResponseWriter,
	r *http.Request,
) {

	username := authenticatedUser(r.Context())

	if username == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	var req CreateLabRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	parsed, err := url.Parse(req.URL)

	if err != nil || parsed.Hostname() == "" ||
		parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {

		http.Error(w, "Invalid article URL", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	// check the capacity
	if !s.provisionMu.TryLock() {
		http.Error(
			w,
			"Another lab is being provisioned. Please try again.",
			http.StatusTooManyRequests,
		)
		return
	}

	// Transfer the capacity lock to the worker only after admission succeeds.
	background := false
	defer func() {
		if !background {
			s.provisionMu.Unlock()
		}
	}()

	total, owned, err := s.store.CountSessions(
		ctx,
		username,
	)

	if err != nil {
		log.Printf("[API] Count sessions: %v", err)

		http.Error(w, "Failed to check resource limits",
			http.StatusInternalServerError)
		return
	}

	if owned >= maxLabsPerUser {
		http.Error(
			w,
			"You already have an active lab. End it before creating another.",
			http.StatusTooManyRequests,
		)
		return
	}

	if total >= maxTotalLabs {
		http.Error(
			w,
			"Lab capacity reached. Please try again later.",
			http.StatusTooManyRequests,
		)
		return
	}

	if r.Header.Get("Prefer") == "respond-async" {
		background = true
		s.creations.Store(username, creationStatus{Stage: "Reading the article and generating exercises…"})
		go func(articleURL string) {
			defer s.provisionMu.Unlock()
			_, err := s.createLab(context.Background(), username, articleURL, func(stage string) {
				s.creations.Store(username, creationStatus{Stage: stage})
			})
			if err != nil {
				log.Printf("[API] Create lab: %v", err)
				s.creations.Store(username, creationStatus{Error: creationMessage(err)})
				return
			}
			// Completed sessions are persisted and can be resumed after refresh.
			s.creations.Delete(username)
		}(req.URL)
		w.Header().Set("Location", "/api/lab-creation")
		w.WriteHeader(http.StatusAccepted)
		return
	}

	// Preserve the synchronous response for existing API clients.
	session, err := s.createLab(ctx, username, req.URL, func(string) {})
	if err != nil {
		log.Printf("[API] Create lab: %v", err)
		code := http.StatusInternalServerError
		if errors.Is(err, lab.ErrInvalidChallenge) {
			code = http.StatusUnprocessableEntity
		}
		http.Error(w, creationMessage(err), code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session.Snapshot())
}

type creationStatus struct {
	Stage string `json:"stage,omitempty"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func (s *Server) handleCreationStatus(w http.ResponseWriter, r *http.Request) {
	username := authenticatedUser(r.Context())
	if username == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if state, ok := s.creations.Load(username); ok {
		json.NewEncoder(w).Encode(state)
		return
	}
	sessions, err := s.store.ListSessions(r.Context())
	if err != nil {
		http.Error(w, "Failed to look up lab", http.StatusInternalServerError)
		return
	}
	for _, session := range sessions {
		if session.Owner == username {
			json.NewEncoder(w).Encode(creationStatus{ID: session.ID})
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func creationMessage(err error) string {
	switch {
	case errors.Is(err, lab.ErrInvalidChallenge):
		return "The generated exercises failed validation. Please generate a fresh lab."
	case errors.Is(err, context.DeadlineExceeded):
		return "Lab creation timed out. Please try again."
	default:
		return "Lab creation failed. Please try again."
	}
}

func (s *Server) createLab(parent context.Context, username, articleURL string, update func(string)) (*lab.Session, error) {
	ctx, cancel := context.WithTimeout(parent, 12*time.Minute)
	defer cancel()

	spec, err := s.generator.Generate(ctx, articleURL)
	if err != nil {
		return nil, fmt.Errorf("generate lab: %w", err)
	}

	update("Preparing the terminal and checking the exercises…")
	spriteName, err := s.provisioner.Provision(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("provision lab: %w", err)
	}

	saved := false

	defer func() {
		if saved {
			return
		}

		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer cleanupCancel()

		if err := s.manager.Delete(cleanupCtx, spriteName); err != nil {
			log.Printf("[API] Cleanup failed: %v", err)
		}
	}()

	// Create the session
	session := lab.NewSession(spriteName, spec)
	// add the owner name
	session.Owner = username
	// Persist the session
	if err := s.store.SaveSession(ctx, session); err != nil {
		return nil, fmt.Errorf("save session: %w", err)
	}
	saved = true
	return session, nil
}

func (s *Server) handleGetLab(
	w http.ResponseWriter,
	r *http.Request,
) {

	snapshot, ok := s.loadOwnedSession(w, r)
	if !ok {
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(snapshot)
}

// delete the labs
func (s *Server) handleDeleteLab(
	w http.ResponseWriter,
	r *http.Request,
) {

	s.validationMu.Lock()
	defer s.validationMu.Unlock()

	snapshot, ok := s.loadOwnedSession(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	// Delete the learning Sprite
	if err := s.manager.Delete(
		ctx,
		snapshot.SpriteName,
	); err != nil {

		log.Printf("[API] Delete Sprite: %v", err)

		http.Error(w, "Failed to delete learning Sprite",
			http.StatusInternalServerError)
		return
	}

	// Delete the session record
	if err := s.store.DeleteSession(
		ctx,
		snapshot.ID,
	); err != nil {

		log.Printf("[API] Delete session: %v", err)

		http.Error(w, "Failed to delete session",
			http.StatusInternalServerError)
		return
	}

	log.Printf("[API] Lab terminated: %s", snapshot.ID)

	w.WriteHeader(http.StatusNoContent)
}
