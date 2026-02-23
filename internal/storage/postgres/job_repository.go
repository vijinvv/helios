package postgres

import (
	"context"
	"database/sql"
	"helios/internal/job"
)

type JobRepository struct {
	provider *executorProvider
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{provider: &executorProvider{db: db}}
}

func (r *JobRepository) CreateJob(ctx context.Context, job *job.Job) error {
	query := `
		INSERT INTO jobs (
			uuid, 
			type, 
			payload,
			status
		) VALUES (
		 	$1, 
			$2, 
			$3, 
			$4
		)
	`
	_, err := r.provider.Executor(ctx).ExecContext(ctx, query,
		job.UUID,
		job.Type,
		job.Payload,
		job.Status,
	)

	return err
}

func (r *JobRepository) CreateOutbox(ctx context.Context, outbox *job.Outbox) error {
	query := `
		INSERT INTO outbox (
			uuid,
			aggregate_type,
			aggregate_id,
			event_type,
			status
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5 
		)
	`
	_, err := r.provider.Executor(ctx).ExecContext(ctx, query,
		outbox.UUID,
		outbox.AggregateType,
		outbox.AggregateID,
		outbox.EventType,
		outbox.Status,
	)

	return err
}
