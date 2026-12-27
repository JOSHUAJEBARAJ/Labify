package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	token := os.Getenv("SPRITES_TOKEN")
	if token == "" {
		return fmt.Errorf("SPRITES_TOKEN is required")
	}

	ctx := context.Background()
	manager := sandbox.NewManager(token)
	evaluator := lab.NewEvaluator(manager)

	name := fmt.Sprintf(
		"labify-lab-%d",
		time.Now().UnixNano(),
	)

	if err := manager.Create(ctx, name); err != nil {
		return err
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer cancel()

		if err := manager.Delete(cleanupCtx, name); err != nil {
			log.Println("Cleanup failed:", err)
		}
	}()

	if err := manager.BlockInternet(ctx, name); err != nil {
		return err
	}

	if err := manager.CreateWorkspace(ctx, name); err != nil {
		return err
	}

	if err := manager.WriteFile(
		ctx,
		name,
		"answer.txt",
		"pending",
	); err != nil {
		return err
	}

	exercise := lab.Exercise{
		ID:    "ex1",
		Title: "Update the answer file",
		Validation: lab.Validation{
			Command: []string{
				"cat",
				"answer.txt",
			},
			ExpectedOutput: "completed",
		},
	}

	// Test 1: Incorrect solution.
	result, err := evaluator.Evaluate(ctx, name, exercise)
	if err != nil {
		return err
	}

	fmt.Printf("Attempt 1: %+v\n", result)

	if result.Passed {
		return fmt.Errorf("incorrect solution unexpectedly passed")
	}

	// Simulate the learner updating the file.
	_, err = manager.Exec(
		ctx,
		name,
		"sed",
		"-i",
		"s/pending/completed/",
		sandbox.WorkspaceDir+"/answer.txt",
	)
	if err != nil {
		return err
	}

	// Test 2: Correct solution.
	result, err = evaluator.Evaluate(ctx, name, exercise)
	if err != nil {
		return err
	}

	fmt.Printf("Attempt 2: %+v\n", result)

	if !result.Passed {
		return fmt.Errorf("correct solution unexpectedly failed")
	}

	return nil
}
