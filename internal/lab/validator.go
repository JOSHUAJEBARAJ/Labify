package lab

import (
	"fmt"
	"path"
	"strings"
)

var allowedPackages = map[string]bool{
	"golang-go":      true,
	"python3":        true,
	"python3-venv":   true,
	"nodejs":         true,
	"npm":            true,
	"redis-server":   true,
	"redis-tools":    true,
	"sqlite3":        true,
	"iproute2":       true,
	"iputils-ping":   true,
	"curl":           true,
	"tcpdump":        true,
	"netcat-openbsd": true,
	"jq":             true,
	"gcc":            true,
	"make":           true,
	"git":            true,
}

func (s *LabSpec) Validate() error {
	if strings.TrimSpace(s.Title) == "" {
		return fmt.Errorf("lab title is required")
	}

	if len(s.Exercises) != 3 {
		return fmt.Errorf("expected exactly 3 exercises")
	}

	for _, pkg := range s.Environment.Packages {
		if !allowedPackages[pkg] {
			return fmt.Errorf("unsupported package: %s", pkg)
		}
	}

	files := make(map[string]bool)

	for _, file := range s.Environment.Files {
		if !validPath(file.Path) {
			return fmt.Errorf("invalid file path: %s", file.Path)
		}

		if files[file.Path] {
			return fmt.Errorf("duplicate file: %s", file.Path)
		}

		files[file.Path] = true
	}

	ids := make(map[string]bool)

	for _, exercise := range s.Exercises {
		if strings.TrimSpace(exercise.ID) == "" {
			return fmt.Errorf("exercise ID is required")
		}

		if ids[exercise.ID] {
			return fmt.Errorf(
				"duplicate exercise ID: %s", exercise.ID,
			)
		}

		ids[exercise.ID] = true

		if strings.TrimSpace(exercise.Title) == "" ||
			len(exercise.Instructions) == 0 {
			return fmt.Errorf(
				"incomplete exercise: %s", exercise.ID,
			)
		}

		if err := validateCommand(
			exercise.Validation.Command,
		); err != nil {
			return fmt.Errorf(
				"exercise %s: %w", exercise.ID, err,
			)
		}
	}

	return nil
}

func validPath(p string) bool {
	if p == "" || p == "." || path.IsAbs(p) {
		return false
	}

	if strings.ContainsAny(p, "\\\x00\r\n") {
		return false
	}

	if path.Clean(p) != p {
		return false
	}

	return p != ".." &&
		!strings.HasPrefix(p, "../")
}

func validateCommand(command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("validation command is empty")
	}

	executable := command[0]

	if strings.TrimSpace(executable) == "" {
		return fmt.Errorf("executable is missing")
	}

	if strings.ContainsAny(executable, "/\\ \t\r\n") ||
		strings.HasPrefix(executable, "-") {
		return fmt.Errorf("invalid executable name: %q", executable)
	}

	if len(command) > 64 {
		return fmt.Errorf("too many command arguments")
	}

	for _, arg := range command {
		if strings.ContainsRune(arg, '\x00') {
			return fmt.Errorf("invalid command argument")
		}
	}

	switch executable {
	case "sh", "bash", "zsh", "sudo", "env":
		return fmt.Errorf(
			"unsupported validation executable: %s",
			executable,
		)
	}

	return nil
}
