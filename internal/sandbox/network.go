package sandbox

import (
	"context"
	"fmt"
	"strings"

	sprites "github.com/superfly/sprites-go/v2"
)

func (m *Manager) AllowPackageRepositories(
	ctx context.Context,
	name string,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name")
	}

	_, err := m.client.Sprites.NetworkPolicy.Set(
		ctx,
		name,
		sprites.NetworkPolicySetParams{
			Rules: []sprites.NetworkRuleParams{
				{
					Include: sprites.NetworkRuleIncludeOsPackages,
				},
			},
		},
	)

	if err != nil {
		return fmt.Errorf("set provisioning network policy: %w", err)
	}

	return nil
}

func (m *Manager) BlockInternet(
	ctx context.Context,
	name string,
) error {
	if !strings.HasPrefix(name, "labify-lab-") {
		return fmt.Errorf("invalid learning Sprite name")
	}

	_, err := m.client.Sprites.NetworkPolicy.Set(
		ctx,
		name,
		sprites.NetworkPolicySetParams{
			Rules: []sprites.NetworkRuleParams{
				{
					Domain: sprites.Some("*"),
					Action: sprites.NetworkRuleActionDeny,
				},
			},
		},
	)

	if err != nil {
		return fmt.Errorf("block internet: %w", err)
	}

	return nil
}
