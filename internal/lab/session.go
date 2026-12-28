package lab

import (
	"fmt"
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

	mu       sync.RWMutex
	progress map[string]ExerciseProgress
	// store the result
	evaluations map[string]EvaluationResult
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
