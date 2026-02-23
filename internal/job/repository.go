package job

import (
	"context"
)

type Repository interface {
	CreateJob(ctx context.Context, job *Job) error
	CreateOutbox(ctx context.Context, outbox *Outbox) error
}
