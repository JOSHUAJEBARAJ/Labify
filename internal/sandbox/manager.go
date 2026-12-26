package sandbox

import (
	"context"
	"fmt"
	"strings"
	"time"

	sprites "github.com/superfly/sprites-go/v2"
)

type Manager struct {
	client *sprites.Client
}

func NewManager(token string) *Manager {
	return &Manager{
		client: sprites.NewClient(
			sprites.WithToken(token),
		),
	}
}

func (m *Manager) Create(
	ctx context.Context,
	name string,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name: %s", name)
	}

	_, err := m.client.Sprites.Create(
		ctx,
		sprites.SpriteCreateParams{
			Name: name,
			Config: sprites.SpriteConfigParams{
				MaxCPUs:       sprites.Some(int64(2)),
				MaxRAMGb:      sprites.Some(float64(2)),
				IdleTimeoutMs: sprites.Some(int64(60000)),
			},
		},
	)

	if err != nil {
		return fmt.Errorf("create Sprite: %w", err)
	}

	return nil
}

func (m *Manager) Exec(
	ctx context.Context,
	name string,
	command string,
	args ...string,
) (string, error) {
	return m.ExecWithTimeout(
		ctx,
		name,
		60*time.Second,
		command,
		args...,
	)
}

func (m *Manager) ExecWithTimeout(
	ctx context.Context,
	name string,
	timeout time.Duration,
	command string,
	args ...string,
) (string, error) {
	if !strings.HasPrefix(name, "labify-lab-") {
		return "", fmt.Errorf(
			"invalid learning Sprite name: %s", name,
		)
	}

	cmd := m.client.Sprites.Exec.Command(
		name,
		command,
		args...,
	)

	output, err := cmd.CombinedOutput(ctx, timeout)
	if err != nil {
		return string(output), fmt.Errorf(
			"execute command: %w", err,
		)
	}

	return string(output), nil
}

func (m *Manager) Delete(
	ctx context.Context,
	name string,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name: %s", name)
	}

	if err := m.client.Sprites.Delete(ctx, name); err != nil {
		return fmt.Errorf("delete Sprite: %w", err)
	}

	return nil
}
