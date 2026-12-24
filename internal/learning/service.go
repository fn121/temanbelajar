package learning

import (
	"context"
	"crypto/rand"
	"encoding/binary"
)

const MasteryStreakGoal = 3

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

const maxSafeJSInt = 1<<53 - 1 // 9007199254740991
func nextCryptoSeed() (Seed, error) {
	var b [8]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		// Masking ke 53-bit agar aman untuk JSON / JavaScript Number
		v := int64(binary.LittleEndian.Uint64(b[:]) & maxSafeJSInt)
		if v > 0 {
			return Seed(v), nil
		}
	}
}

// Query: baca state siswa lalu generate soal baru dari seed kriptografis non-zero.
func (s *Service) NextQuestion(ctx context.Context, studentID string) (QuestionDTO, error) {
	if studentID == "" {
		return QuestionDTO{}, ErrEmptyStudentID
	}
	if _, err := s.store.GetMastery(ctx, studentID, PrimaryKC); err != nil {
		return QuestionDTO{}, err
	}
	seed, err := nextCryptoSeed()
	if err != nil {
		return QuestionDTO{}, err
	}
	q, err := GenerateQuestion("TPL_EXP_PROD_V1", seed)
	if err != nil {
		return QuestionDTO{}, err
	}
	return q.DTO, nil
}

// Command: re-generate dari seed, grade, update mastery, dan simpan attempt secara atomik.
func (s *Service) SubmitAnswer(
	ctx context.Context,
	studentID string,
	templateID TemplateID,
	seed Seed,
	selected string,
) (SubmitResult, error) {
	if studentID == "" {
		return SubmitResult{}, ErrEmptyStudentID
	}
	if selected == "" {
		return SubmitResult{}, ErrEmptySelection
	}

	q, err := GenerateQuestion(templateID, seed)
	if err != nil {
		return SubmitResult{}, err
	}

	state, err := s.store.GetMastery(ctx, studentID, q.DTO.KCID)
	if err != nil {
		return SubmitResult{}, err
	}

	isCorrect := selected == q.Answer
	state.StudentID = studentID
	state.KCID = q.DTO.KCID
	state.TotalAttempts++
	if isCorrect {
		state.Streak++
		if state.Streak >= MasteryStreakGoal {
			state.Mastered = true
		}
	} else {
		state.Streak = 0
	}

	att := Attempt{
		StudentID:  studentID,
		KCID:       q.DTO.KCID,
		TemplateID: templateID,
		Seed:       seed,
		Selected:   selected,
		IsCorrect:  isCorrect,
	}
	if err := s.store.SaveAttemptAndMastery(ctx, att, state); err != nil {
		return SubmitResult{}, err
	}

	return SubmitResult{
		IsCorrect:     isCorrect,
		CorrectAnswer: q.Answer,
		Steps:         q.Steps,
		Mastery:       state,
	}, nil
}