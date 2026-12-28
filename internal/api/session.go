package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
)

func (s *Server) loadOwnedSession(
	w http.ResponseWriter,
	r *http.Request,
) (*lab.SessionSnapshot, bool) {

	username := authenticatedUser(r.Context())

	if username == "" {
		http.Error(w, "Unauthorized",
			http.StatusUnauthorized)
		return nil, false
	}

	sessionID := r.PathValue("id")

	snapshot, err := s.store.LoadSession(
		r.Context(),
		sessionID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Session not found",
			http.StatusNotFound)
		return nil, false
	}

	if err != nil {
		log.Printf("[API] Load session: %v", err)

		http.Error(w, "Failed to load session",
			http.StatusInternalServerError)
		return nil, false
	}

	if snapshot.Owner != username {
		http.Error(w, "Session not found",
			http.StatusNotFound)
		return nil, false
	}

	return snapshot, true
}
