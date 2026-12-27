package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	sprites "github.com/superfly/sprites-go/v2"
)

type CommandResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

func (m *Manager) RunValidation(
	ctx context.Context,
	name string,
	command []string,
) (*CommandResult, error) {
	if !strings.HasPrefix(name, "labify-lab-") {
		return nil, fmt.Errorf("invalid learning Sprite name")
	}

	if len(command) == 0 {
		return nil, fmt.Errorf("empty validation command")
	}

	cmd := m.client.Sprites.Exec.Command(
		name,
		command[0],
		command[1:]...,
	)

	cmd.Dir = WorkspaceDir

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run(ctx, 30*time.Second)

	result := &CommandResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		var exitErr *sprites.ExitError

		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
			return result, nil
		}

		return nil, fmt.Errorf("validation execution: %w", err)
	}

	return result, nil
}
