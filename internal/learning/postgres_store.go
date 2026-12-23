package learning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetMastery(ctx context.Context, studentID string, kcID KCID) (MasteryState, error) {
	const q = `
		SELECT student_id, kc_id, streak, mastered, total_attempts
		FROM student_kc_states
		WHERE student_id = $1 AND kc_id = $2
	`
	var st MasteryState
	err := s.db.QueryRowContext(ctx, q, studentID, string(kcID)).Scan(
		&st.StudentID,
		&st.KCID,
		&st.Streak,
		&st.Mastered,
		&st.TotalAttempts,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return MasteryState{StudentID: studentID, KCID: kcID}, nil
	}
	if err != nil {
		return MasteryState{}, fmt.Errorf("get mastery: %w", err)
	}
	return st, nil
}

func (s *PostgresStore) SaveAttemptAndMastery(ctx context.Context, att Attempt, state MasteryState) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const insertAttempt = `
		INSERT INTO attempts (student_id, kc_id, template_id, seed, selected, is_correct)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.ExecContext(
		ctx,
		insertAttempt,
		att.StudentID,
		string(att.KCID),
		string(att.TemplateID),
		int64(att.Seed),
		att.Selected,
		att.IsCorrect,
	); err != nil {
		return fmt.Errorf("insert attempt: %w", err)
	}

	const upsertState = `
		INSERT INTO student_kc_states (student_id, kc_id, streak, mastered, total_attempts, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (student_id, kc_id) DO UPDATE SET
			streak = EXCLUDED.streak,
			mastered = EXCLUDED.mastered,
			total_attempts = EXCLUDED.total_attempts,
			updated_at = NOW()
	`
	if _, err := tx.ExecContext(
		ctx,
		upsertState,
		state.StudentID,
		string(state.KCID),
		state.Streak,
		state.Mastered,
		state.TotalAttempts,
	); err != nil {
		return fmt.Errorf("upsert mastery: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}