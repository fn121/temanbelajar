package learning

import "errors"

type KCID string
type TemplateID string
type Seed int64

const PrimaryKC KCID = "KC_EXP_PROD"

var (
	ErrInvalidSeed     = errors.New("seed must be non-zero")
	ErrUnknownTemplate = errors.New("unknown template")
	ErrEmptyStudentID  = errors.New("student id is required")
	ErrEmptySelection  = errors.New("selected answer is required")
)

type MasteryState struct {
	StudentID     string
	KCID          KCID
	Streak        int
	Mastered      bool
	TotalAttempts int
}

type Attempt struct {
	StudentID  string
	KCID       KCID
	TemplateID TemplateID
	Seed       Seed
	Selected   string
	IsCorrect  bool
}

type QuestionDTO struct {
	TemplateID TemplateID `json:"template_id"`
	KCID       KCID       `json:"kc_id"`
	Seed       Seed       `json:"seed"`
	Prompt     string     `json:"prompt"`
	Options    []string   `json:"options"`
}

type SubmitResult struct {
	IsCorrect     bool         `json:"is_correct"`
	CorrectAnswer string       `json:"correct_answer"`
	Steps         string       `json:"steps"`
	Mastery       MasteryState `json:"mastery"`
}