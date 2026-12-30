package lab

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
)

type validationRunner interface {
	RunValidation(context.Context, string, []string) (*sandbox.CommandResult, error)
}

type Evaluator struct {
	manager validationRunner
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

func NewEvaluator(manager validationRunner) *Evaluator {
	return &Evaluator{
		manager: manager,
	}
}

func (e *Evaluator) Evaluate(
	ctx context.Context,
	spriteName string,
	exercise Exercise,
) (*EvaluationResult, error) {
	// Older sessions predate per-challenge submissions.
	if exercise.AnswerFile != "" {
		file, err := e.manager.RunValidation(ctx, spriteName, []string{
			"test", "-f", exercise.AnswerFile, "-a", "-s", exercise.AnswerFile,
		})
		if err != nil {
			return nil, err
		}
		if file.ExitCode != 0 {
			return &EvaluationResult{
				ExerciseID: exercise.ID,
				Message:    fmt.Sprintf("Save your work in %s before checking your answer.", exercise.AnswerFile),
				ExitCode:   file.ExitCode,
			}, nil
		}
	}
	return e.runCheck(ctx, spriteName, exercise)
}

// Run the checkers before opening the terminal, without the submission
// guard or progress tracking. A checker must not solve its own challenge.
func (e *Evaluator) checkStarter(ctx context.Context, name string, exercises []Exercise) error {
	for _, exercise := range exercises {
		result, err := e.runCheck(ctx, name, exercise)
		if err != nil {
			return fmt.Errorf("preflight %s: %w", exercise.ID, err)
		}
		if result.Passed {
			return fmt.Errorf("%w %s: passed before submission", ErrInvalidChallenge, exercise.ID)
		}
	}

	// A checker might create a later submission, e.g. by compiling a binary.
	entries, err := e.manager.RunValidation(ctx, name, []string{"ls", "-1A"})
	if err != nil {
		return fmt.Errorf("inspect starter workspace: %w", err)
	}
	if entries.ExitCode != 0 {
		return fmt.Errorf("could not list starter files")
	}
	files := strings.Split(entries.Stdout, "\n")
	for _, exercise := range exercises {
		if slices.Contains(files, exercise.AnswerFile) {
			return fmt.Errorf("%w %s: checker created %s", ErrInvalidChallenge, exercise.ID, exercise.AnswerFile)
		}
	}
	return nil
}

func (e *Evaluator) runCheck(ctx context.Context, spriteName string, exercise Exercise) (*EvaluationResult, error) {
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

	result.Passed = actual == expected && strings.TrimSpace(expected) != ""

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
