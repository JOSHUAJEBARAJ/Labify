package sandbox

import (
	"context"
	"fmt"
	"io"
	"strings"

	sprites "github.com/superfly/sprites-go/v2"
)

func (m *Manager) OpenTerminal(
	ctx context.Context,
	name string,
	input io.Reader,
	output io.Writer,
	rows int,
	cols int,
) error {
	cmd, err := m.TerminalCommand(name, rows, cols)
	if err != nil {
		return err
	}
	cmd.Stdin = input
	cmd.Stdout = output
	cmd.Stderr = output

	if err := cmd.RunStreaming(ctx); err != nil {
		return fmt.Errorf("terminal session: %w", err)
	}

	return nil
}

func (m *Manager) TerminalCommand(name string, rows, cols int) (*sprites.Cmd, error) {
	if !strings.HasPrefix(name, "labify-lab-") {
		return nil, fmt.Errorf("invalid learning Sprite name")
	}

	cmd := m.client.Sprites.Exec.Command(
		name,
		"bash",
		"-i",
	)

	cmd.Dir = WorkspaceDir
	cmd.TTY = true
	cmd.Rows = rows
	cmd.Cols = cols

	return cmd, nil
}
