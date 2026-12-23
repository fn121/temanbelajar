package learning

import "context"

type Store interface {
	GetMastery(ctx context.Context, studentID string, kcID KCID) (MasteryState, error)
	SaveAttemptAndMastery(ctx context.Context, att Attempt, state MasteryState) error
}