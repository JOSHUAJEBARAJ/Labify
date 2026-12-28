package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
)

func (s *Server) handleValidateExercise(
	w http.ResponseWriter,
	r *http.Request,
) {

	exerciseID := r.PathValue("exerciseID")

	ctx := r.Context()

	s.validationMu.Lock()
	defer s.validationMu.Unlock()

	snapshot, ok := s.loadOwnedSession(w, r)
	if !ok {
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

		result, err := s.evaluator.Evaluate(
			ctx,
			session.SpriteName,
			exercise,
		)

		if err != nil {
			log.Printf("[API] Evaluation failed: %v", err)

			http.Error(w, "Evaluation failed",
				http.StatusInternalServerError)
			return
		}

		if err := session.RecordResult(result); err != nil {
			http.Error(w, "Failed to record result",
				http.StatusInternalServerError)
			return
		}

		if err := s.store.SaveSession(ctx, session); err != nil {
			http.Error(w, "Failed to save progress",
				http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]any{
			"result":   result,
			"progress": session.GetProgress(),
		})

		return
	}

	http.Error(w, "Exercise not found", http.StatusNotFound)
}
