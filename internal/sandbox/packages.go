package sandbox

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"time"
)

var packagePattern = regexp.MustCompile(
	`^[a-z0-9][a-z0-9+.-]*$`,
)

func (m *Manager) InstallPackages(
	ctx context.Context,
	name string,
	packages []string,
) error {
	if len(packages) == 0 {
		return nil
	}

	for _, pkg := range packages {
		if !packagePattern.MatchString(pkg) {
			return fmt.Errorf("invalid package name: %s", pkg)
		}
	}

	log.Println("[SANDBOX] Updating package index")

	output, err := m.ExecWithTimeout(
		ctx,
		name,
		3*time.Minute,
		"sudo",
		"-n",
		"apt-get",
		"update",
	)
	if err != nil {
		return fmt.Errorf(
			"apt update: %w\n%s", err, output,
		)
	}

	log.Println("[SANDBOX] Installing packages:", packages)

	args := []string{
		"-n",
		"env",
		"DEBIAN_FRONTEND=noninteractive",
		"apt-get",
		"install",
		"-y",
		"--no-install-recommends",
		"--",
	}

	args = append(args, packages...)

	output, err = m.ExecWithTimeout(
		ctx,
		name,
		5*time.Minute,
		"sudo",
		args...,
	)
	if err != nil {
		return fmt.Errorf(
			"install packages: %w\n%s", err, output,
		)
	}

	log.Println("[SANDBOX] Packages installed successfully")

	return nil
}
