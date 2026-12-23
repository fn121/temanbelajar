package learning_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/fn121/temanbelajar/internal/learning"
)

type safeMemStore struct {
	mu       sync.Mutex
	states   map[string]learning.MasteryState
	attempts []learning.Attempt
}

func newSafeMemStore() *safeMemStore {
	return &safeMemStore{states: make(map[string]learning.MasteryState)}
}

func (m *safeMemStore) GetMastery(_ context.Context, studentID string, kcID learning.KCID) (learning.MasteryState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[studentID+":"+string(kcID)]
	if !ok {
		return learning.MasteryState{StudentID: studentID, KCID: kcID}, nil
	}
	return st, nil
}

func (m *safeMemStore) SaveAttemptAndMastery(_ context.Context, att learning.Attempt, state learning.MasteryState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts = append(m.attempts, att)
	m.states[state.StudentID+":"+string(state.KCID)] = state
	return nil
}

func TestSubmitAnswer_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	svc := learning.NewService(newSafeMemStore())

	if _, err := svc.NextQuestion(ctx, ""); !errors.Is(err, learning.ErrEmptyStudentID) {
		t.Fatalf("expected ErrEmptyStudentID, got %v", err)
	}
	if _, err := svc.SubmitAnswer(ctx, "s1", "TPL_EXP_PROD_V1", 10, ""); !errors.Is(err, learning.ErrEmptySelection) {
		t.Fatalf("expected ErrEmptySelection, got %v", err)
	}
	if _, err := svc.SubmitAnswer(ctx, "s1", "TPL_EXP_PROD_V1", 0, "2^{4}"); !errors.Is(err, learning.ErrInvalidSeed) {
		t.Fatalf("expected ErrInvalidSeed, got %v", err)
	}
	if _, err := svc.SubmitAnswer(ctx, "s1", "TPL_UNKNOWN", 10, "2^{4}"); !errors.Is(err, learning.ErrUnknownTemplate) {
		t.Fatalf("expected ErrUnknownTemplate, got %v", err)
	}
}

func TestEndToEnd_WrongResetsStreakThenThreeRightMasters(t *testing.T) {
	ctx := context.Background()
	store := newSafeMemStore()
	svc := learning.NewService(store)

	// 1 attempt salah -> streak tetap 0
	qWrong, err := svc.NextQuestion(ctx, "student-1")
	if err != nil {
		t.Fatalf("next question: %v", err)
	}
	resWrong, err := svc.SubmitAnswer(ctx, "student-1", qWrong.TemplateID, qWrong.Seed, "WRONG_OPT")
	if err != nil {
		t.Fatalf("submit wrong: %v", err)
	}
	if resWrong.IsCorrect || resWrong.Mastery.Streak != 0 || resWrong.Mastery.Mastered {
		t.Fatalf("unexpected result on wrong answer: %+v", resWrong)
	}

	// 3 attempt benar berurutan -> mastered=true
	for step := 1; step <= 3; step++ {
		q, err := svc.NextQuestion(ctx, "student-1")
		if err != nil {
			t.Fatalf("step %d next question: %v", step, err)
		}
		generated, err := learning.GenerateQuestion(q.TemplateID, q.Seed)
		if err != nil {
			t.Fatalf("step %d generate: %v", step, err)
		}

		res, err := svc.SubmitAnswer(ctx, "student-1", q.TemplateID, q.Seed, generated.Answer)
		if err != nil {
			t.Fatalf("step %d submit: %v", step, err)
		}
		if !res.IsCorrect {
			t.Fatalf("step %d expected IsCorrect=true", step)
		}
		if res.Mastery.Streak != step {
			t.Fatalf("step %d expected streak=%d, got %d", step, step, res.Mastery.Streak)
		}
		wantMastered := step == 3
		if res.Mastery.Mastered != wantMastered {
			t.Fatalf("step %d expected mastered=%v, got %v", step, wantMastered, res.Mastery.Mastered)
		}
	}

	if len(store.attempts) != 4 {
		t.Fatalf("expected 4 persisted attempts, got %d", len(store.attempts))
	}
}