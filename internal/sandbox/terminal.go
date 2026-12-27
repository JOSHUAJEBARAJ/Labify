package sandbox

import (
	"context"
	"fmt"
	"io"
	"strings"
)

func (m *Manager) OpenTerminal(
	ctx context.Context,
	name string,
	input io.Reader,
	output io.Writer,
	rows int,
	cols int,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name")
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

	cmd.Stdin = input
	cmd.Stdout = output
	cmd.Stderr = output

	if err := cmd.RunStreaming(ctx); err != nil {
		return fmt.Errorf("terminal session: %w", err)
	}

	return nil
}
