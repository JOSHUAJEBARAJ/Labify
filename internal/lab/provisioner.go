package lab

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
)

type Provisioner struct {
	manager *sandbox.Manager
}

func NewProvisioner(
	manager *sandbox.Manager,
) *Provisioner {
	return &Provisioner{
		manager: manager,
	}
}

func (p *Provisioner) Provision(
	ctx context.Context,
	spec *LabSpec,
) (string, error) {
	if spec == nil {
		return "", fmt.Errorf("lab specification is nil")
	}

	if err := spec.Validate(); err != nil {
		return "", fmt.Errorf("invalid lab spec: %w", err)
	}

	name := fmt.Sprintf(
		"labify-lab-%d",
		time.Now().UnixNano(),
	)

	log.Println("[PROVISIONER] Creating Sprite:", name)

	if err := p.manager.Create(ctx, name); err != nil {
		return "", err
	}

	success := false

	defer func() {
		if !success {
			log.Println("[PROVISIONER] Cleaning up failed lab")

			cleanupCtx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)
			defer cancel()

			if err := p.manager.Delete(
				cleanupCtx,
				name,
			); err != nil {
				log.Println("Cleanup failed:", err)
			}
		}
	}()

	if len(spec.Environment.Packages) > 0 {
		if err := p.manager.AllowPackageRepositories(
			ctx, name,
		); err != nil {
			return "", err
		}

		if err := p.manager.InstallPackages(
			ctx,
			name,
			spec.Environment.Packages,
		); err != nil {
			return "", err
		}
	}

	if err := p.manager.BlockInternet(
		ctx, name,
	); err != nil {
		return "", err
	}

	if err := p.manager.CreateWorkspace(
		ctx, name,
	); err != nil {
		return "", err
	}

	for _, file := range spec.Environment.Files {
		log.Println("[PROVISIONER] Writing:", file.Path)

		if err := p.manager.WriteFile(
			ctx,
			name,
			file.Path,
			file.Content,
		); err != nil {
			return "", err
		}
	}

	if err := NewEvaluator(p.manager).checkStarter(ctx, name, spec.Exercises); err != nil {
		return "", err
	}

	success = true

	log.Println("[PROVISIONER] Lab ready:", name)

	return name, nil
}
