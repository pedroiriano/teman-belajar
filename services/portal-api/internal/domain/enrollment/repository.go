package enrollment

import "context"

type Repository interface {
	RecordManualOverride(ctx context.Context, id, reason, actor string) error
	Reserve(ctx context.Context, id, actor string) (string, error)
	FinishSync(ctx context.Context, id, attempt, actor string, success bool) error
	CountOccupiedByCohort(ctx context.Context, cohortID string) (int, error)
	Create(ctx context.Context, e *Enrollment) error
	GetByID(ctx context.Context, id string) (*Enrollment, error)
	GetByUserAndProgram(ctx context.Context, userSubject, programSlug string) (*Enrollment, error)
	UpdateStatus(ctx context.Context, id string, status Status, confirmedBy string, rejectionReason string) (*Enrollment, error)
	List(ctx context.Context, filter Filter) ([]Enrollment, int, Metrics, error)
	CountConfirmedByCohort(ctx context.Context, cohortID string) (int, error)
	IsUserEnrolledInProgram(ctx context.Context, userSubject, programSlug string) (bool, error)
}
