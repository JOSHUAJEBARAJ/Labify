package api

import (
	"context"
	"encoding/json"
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

	ctx, cancel := context.WithTimeout(
		r.Context(),
		12*time.Minute,
	)
	defer cancel()

	// check the capacity
	if !s.provisionMu.TryLock() {
		http.Error(
			w,
			"Another lab is being provisioned. Please try again.",
			http.StatusTooManyRequests,
		)
		return
	}

	defer s.provisionMu.Unlock()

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

	// Generate the lab specification
	spec, err := s.generator.Generate(ctx, req.URL)
	if err != nil {
		log.Printf("[API] Generate lab: %v", err)
		http.Error(w, "Lab generation failed",
			http.StatusInternalServerError)
		return
	}

	// Provision the learning Sprite
	spriteName, err := s.provisioner.Provision(ctx, spec)
	if err != nil {
		log.Printf("[API] Provision lab: %v", err)
		http.Error(w, "Lab provisioning failed",
			http.StatusInternalServerError)
		return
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
		log.Printf("[API] Save session: %v", err)
		http.Error(w, "Failed to save session",
			http.StatusInternalServerError)
		return
	}
	saved = true

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(session.Snapshot())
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
