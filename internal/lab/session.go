package lab

import (
	"fmt"
	"maps"
	"sync"
	"time"
)

type ExerciseProgress struct {
	ExerciseID string `json:"exercise_id"`
	Completed  bool   `json:"completed"`
	Attempts   int    `json:"attempts"`
}

type Session struct {
	ID         string    `json:"id"`
	SpriteName string    `json:"sprite_name"`
	Spec       *LabSpec  `json:"spec"`
	CreatedAt  time.Time `json:"created_at"`

	// owner
	Owner string

	mu       sync.RWMutex
	progress map[string]ExerciseProgress
	// store the result
	evaluations map[string]EvaluationResult
}

func (s *Session) Snapshot() SessionSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return SessionSnapshot{
		ID:          s.ID,
		SpriteName:  s.SpriteName,
		Spec:        s.Spec,
		CreatedAt:   s.CreatedAt,
		Progress:    maps.Clone(s.progress),
		Evaluations: maps.Clone(s.evaluations),
		Owner:       s.Owner,
	}
}

type SessionSnapshot struct {
	ID          string                      `json:"id"`
	SpriteName  string                      `json:"sprite_name"`
	Spec        *LabSpec                    `json:"spec"`
	CreatedAt   time.Time                   `json:"created_at"`
	Progress    map[string]ExerciseProgress `json:"progress"`
	Owner       string                      `json:"owner"`
	Evaluations map[string]EvaluationResult `json:"evaluations"`
}

func NewSession(
	spriteName string,
	spec *LabSpec,
) *Session {
	session := &Session{
		ID:          spriteName,
		SpriteName:  spriteName,
		Spec:        spec,
		CreatedAt:   time.Now(),
		progress:    make(map[string]ExerciseProgress),
		evaluations: make(map[string]EvaluationResult),
	}

	for _, exercise := range spec.Exercises {
		session.progress[exercise.ID] = ExerciseProgress{
			ExerciseID: exercise.ID,
			Completed:  false,
			Attempts:   0,
		}
	}

	return session
}

func (s *Session) RecordResult(
	result *EvaluationResult,
) error {
	if result == nil {
		return fmt.Errorf("evaluation result is nil")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	progress, exists := s.progress[result.ExerciseID]
	if !exists {
		return fmt.Errorf(
			"exercise not found: %s",
			result.ExerciseID,
		)
	}

	progress.Attempts++

	if result.Passed {
		progress.Completed = true
	}

	s.progress[result.ExerciseID] = progress
	s.evaluations[result.ExerciseID] = *result

	return nil
}

type ProgressSummary struct {
	Total     int                `json:"total"`
	Completed int                `json:"completed"`
	Exercises []ExerciseProgress `json:"exercises"`
}

func (s *Session) GetProgress() ProgressSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := ProgressSummary{
		Total: len(s.Spec.Exercises),
	}

	for _, exercise := range s.Spec.Exercises {
		progress := s.progress[exercise.ID]

		summary.Exercises = append(
			summary.Exercises,
			progress,
		)

		if progress.Completed {
			summary.Completed++
		}
	}

	return summary
}

func (s *Session) GetLatestEvaluation(
	exerciseID string,
) (*EvaluationResult, bool) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	result, exists := s.evaluations[exerciseID]
	if !exists {
		return nil, false
	}

	return &result, true
}

func RestoreSession(snapshot *SessionSnapshot) (*Session, error) {

	if snapshot == nil {
		return nil, fmt.Errorf("snapshot is nil")
	}

	if snapshot.Spec == nil {
		return nil, fmt.Errorf("lab specification is missing")
	}

	session := NewSession(
		snapshot.SpriteName,
		snapshot.Spec,
	)
	session.Owner = snapshot.Owner
	session.ID = snapshot.ID
	session.CreatedAt = snapshot.CreatedAt

	for id, progress := range snapshot.Progress {
		if _, exists := session.progress[id]; !exists {
			return nil, fmt.Errorf("unknown exercise: %s", id)
		}

		session.progress[id] = progress
	}

	for id, evaluation := range snapshot.Evaluations {
		if _, exists := session.progress[id]; !exists {
			return nil, fmt.Errorf("unknown exercise: %s", id)
		}

		session.evaluations[id] = evaluation
	}

	return session, nil
}
