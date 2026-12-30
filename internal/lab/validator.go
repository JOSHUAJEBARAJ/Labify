package lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// ErrInvalidChallenge marks a generated task that cannot be graded fairly.
var ErrInvalidChallenge = errors.New("invalid challenge")
var commandNames = regexp.MustCompile(`[a-zA-Z0-9_.-]+`)
var answerName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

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

		if strings.EqualFold(path.Ext(file.Path), ".json") {
			var document json.RawMessage
			if err := json.Unmarshal([]byte(file.Content), &document); err != nil {
				return fmt.Errorf("invalid JSON in starter file %q: %w", file.Path, err)
			}
		}

		files[file.Path] = true
		// Reserve starter directories as well as files at the workspace root.
		root, _, _ := strings.Cut(file.Path, "/")
		files[root] = true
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
			len(exercise.Instructions) == 0 || strings.TrimSpace(exercise.Instructions[0]) == "" {
			return fmt.Errorf(
				"%w %s: title and goal are required", ErrInvalidChallenge, exercise.ID,
			)
		}

		if strings.TrimSpace(exercise.Concept) == "" || strings.TrimSpace(exercise.ChallengeTitle) == "" {
			return fmt.Errorf("%w %s: concept and challenge title required", ErrInvalidChallenge, exercise.ID)
		}
		if len(exercise.LabSteps) < 1 || len(exercise.LabSteps) > 3 {
			return fmt.Errorf("%w %s: provide 1 to 3 guided steps", ErrInvalidChallenge, exercise.ID)
		}
		for _, step := range exercise.LabSteps {
			if strings.TrimSpace(step.Instruction) == "" || strings.TrimSpace(step.Observation) == "" ||
				strings.TrimSpace(step.Command) == "" || strings.ContainsAny(step.Command, "\x00\r\n") {
				return fmt.Errorf("%w %s: each lab step needs an instruction, one command and an observation", ErrInvalidChallenge, exercise.ID)
			}
		}

		if err := validateCommand(exercise.Validation.Command); err != nil {
			return fmt.Errorf("%w %s: %w", ErrInvalidChallenge, exercise.ID, err)
		}

		answer := exercise.AnswerFile
		if !answerName.MatchString(answer) || files[answer] {
			return fmt.Errorf("%w %s: use a unique new answer_file at the workspace root", ErrInvalidChallenge, exercise.ID)
		}
		files[answer] = true
		args := exercise.Validation.Command[1:]
		sqliteRead := exercise.Validation.Command[0] == "sqlite3" && slices.Contains(args, ".read "+answer)
		if !slices.Contains(args, answer) && !sqliteRead {
			return fmt.Errorf("%w %s: checker must consume %s", ErrInvalidChallenge, exercise.ID, answer)
		}
		if strings.TrimSpace(exercise.Validation.ExpectedOutput) == "" {
			return fmt.Errorf("%w %s: expected_output must be non-empty", ErrInvalidChallenge, exercise.ID)
		}
		if len(exercise.Hints) != 2 || strings.TrimSpace(exercise.Hints[0]) == "" || strings.TrimSpace(exercise.Hints[1]) == "" {
			return fmt.Errorf("%w %s: provide two hints", ErrInvalidChallenge, exercise.ID)
		}
	}

	// Guided practice must never write a submission for any challenge.
	for _, exercise := range s.Exercises {
		for _, step := range exercise.LabSteps {
			tokens := commandNames.FindAllString(step.Command, -1)
			for _, challenge := range s.Exercises {
				if slices.Contains(tokens, challenge.AnswerFile) {
					return fmt.Errorf("%w %s: keep lab commands separate from %s", ErrInvalidChallenge, exercise.ID, challenge.AnswerFile)
				}
			}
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
