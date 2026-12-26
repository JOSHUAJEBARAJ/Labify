package sandbox

import (
	"context"
	"fmt"
	"path"
	"strings"

	sprites "github.com/superfly/sprites-go/v2"
)

const WorkspaceDir = "/home/sprite/labify-workspace"

func (m *Manager) CreateWorkspace(
	ctx context.Context,
	name string,
) error {
	_, err := m.Exec(
		ctx,
		name,
		"mkdir",
		"-p",
		"--",
		WorkspaceDir,
	)

	return err
}

func (m *Manager) WriteFile(
	ctx context.Context,
	name string,
	relativePath string,
	content string,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name")
	}

	if relativePath == "" ||
		relativePath == "." ||
		path.IsAbs(relativePath) ||
		path.Clean(relativePath) != relativePath ||
		relativePath == ".." ||
		strings.HasPrefix(relativePath, "../") ||
		strings.ContainsAny(relativePath, "\\\x00\r\n") {
		return fmt.Errorf("invalid file path: %s", relativePath)
	}

	fullPath := path.Join(WorkspaceDir, relativePath)

	_, err := m.Exec(
		ctx,
		name,
		"mkdir",
		"-p",
		"--",
		path.Dir(fullPath),
	)
	if err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	_, err = m.client.Sprites.Files.Write(
		ctx,
		name,
		sprites.FileWriteParams{
			Path: fullPath,
			Mode: sprites.Some("0644"),
		},
		strings.NewReader(content),
	)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	_, err = m.Exec(
		ctx,
		name,
		"sudo",
		"-n",
		"chown",
		"--",
		"sprite:sprite",
		fullPath,
	)
	if err != nil {
		return fmt.Errorf("change file ownership: %w", err)
	}

	return nil
}
