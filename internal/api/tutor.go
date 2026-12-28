package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
)

type TutorRequest struct {
	Question string `json:"question"`
}

func (s *Server) handleAskTutor(
	w http.ResponseWriter,
	r *http.Request,
) {

	sessionID := r.PathValue("id")
	exerciseID := r.PathValue("exerciseID")

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	var req TutorRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Question) == "" ||
		len(req.Question) > 2000 {

		http.Error(w, "Invalid question", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	snapshot, err := s.store.LoadSession(ctx, sessionID)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to load session",
			http.StatusInternalServerError)
		return
	}

	session, err := lab.RestoreSession(snapshot)
	if err != nil {
		http.Error(w, "Failed to restore session",
			http.StatusInternalServerError)
		return
	}

	for _, exercise := range session.Spec.Exercises {

		if exercise.ID != exerciseID {
			continue
		}

		evaluation, _ := session.GetLatestEvaluation(exerciseID)

		answer, err := s.tutor.Ask(
			ctx,
			session.Spec,
			exercise,
			req.Question,
			evaluation,
		)

		if err != nil {
			log.Printf("[API] Tutor failed: %v", err)

			http.Error(w, "Tutor request failed",
				http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"answer": answer,
		})

		return
	}

	http.Error(w, "Exercise not found", http.StatusNotFound)
}

func (s *Server) handleGetHint(
	w http.ResponseWriter,
	r *http.Request,
) {

	sessionID := r.PathValue("id")
	exerciseID := r.PathValue("exerciseID")

	ctx := r.Context()

	snapshot, err := s.store.LoadSession(ctx, sessionID)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to load session",
			http.StatusInternalServerError)
		return
	}

	session, err := lab.RestoreSession(snapshot)
	if err != nil {
		http.Error(w, "Failed to restore session",
			http.StatusInternalServerError)
		return
	}

	for _, exercise := range session.Spec.Exercises {

		if exercise.ID != exerciseID {
			continue
		}

		hint, err := s.tutor.GetHint(
			ctx,
			session,
			exerciseID,
		)

		if err != nil {
			log.Printf("[API] Generate hint: %v", err)

			http.Error(w, "Failed to generate hint",
				http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"hint": hint,
		})

		return
	}

	http.Error(w, "Exercise not found", http.StatusNotFound)
}
