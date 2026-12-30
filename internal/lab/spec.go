package lab

type LabSpec struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Difficulty  string      `json:"difficulty"`
	Objectives  []string    `json:"objectives"`
	Environment Environment `json:"environment"`
	Exercises   []Exercise  `json:"exercises"`
}

type Environment struct {
	Packages []string `json:"packages"`
	Files    []File   `json:"files"`
}

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type LabStep struct {
	Instruction string `json:"instruction"`
	Command     string `json:"command"`
	Observation string `json:"observation"`
}

type Exercise struct {
	ChallengeTitle string     `json:"challenge_title,omitempty"`
	LabSteps       []LabStep  `json:"lab_steps,omitempty"`
	AnswerFile     string     `json:"answer_file,omitempty"`
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Concept        string     `json:"concept"`
	Instructions   []string   `json:"instructions"`
	Hints          []string   `json:"hints"`
	Validation     Validation `json:"validation"`
}

type Validation struct {
	Command        []string `json:"command"`
	ExpectedOutput string   `json:"expected_output"`
}
