package lab

import (
	"context"
	"strings"

	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
)

type Evaluator struct {
	manager *sandbox.Manager
}

type EvaluationResult struct {
	ExerciseID     string `json:"exercise_id"`
	Passed         bool   `json:"passed"`
	ActualOutput   string `json:"actual_output"`
	ExpectedOutput string `json:"expected_output"`
	Stderr         string `json:"stderr"`
	ExitCode       int    `json:"exit_code"`
	Message        string `json:"message"`
}

func NewEvaluator(manager *sandbox.Manager) *Evaluator {
	return &Evaluator{
		manager: manager,
	}
}

func (e *Evaluator) Evaluate(
	ctx context.Context,
	spriteName string,
	exercise Exercise,
) (*EvaluationResult, error) {
	if err := validateCommand(
		exercise.Validation.Command,
	); err != nil {
		return nil, err
	}

	output, err := e.manager.RunValidation(
		ctx,
		spriteName,
		exercise.Validation.Command,
	)
	if err != nil {
		return nil, err
	}

	actual := normalizeOutput(output.Stdout)

	expected := normalizeOutput(
		exercise.Validation.ExpectedOutput,
	)

	result := &EvaluationResult{
		ExerciseID:     exercise.ID,
		ActualOutput:   actual,
		ExpectedOutput: expected,
		Stderr:         output.Stderr,
		ExitCode:       output.ExitCode,
	}

	if output.ExitCode != 0 {
		result.Message = "Validation command failed"
		return result, nil
	}

	result.Passed = actual == expected

	if result.Passed {
		result.Message = "Exercise completed successfully!"
	} else {
		result.Message = "Your output does not match the expected result"
	}

	return result, nil
}

func normalizeOutput(output string) string {
	output = strings.ReplaceAll(output, "\r\n", "\n")

	return strings.TrimRight(output, "\n")
}
