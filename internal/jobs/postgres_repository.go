package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) Create(ctx context.Context, job *Job) error {
	query := `
		INSERT INTO jobs (payload)
		VALUES ($1)
		RETURNING id, payload, status, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		job.Payload,
	).Scan(
		&job.ID,
		&job.Payload,
		&job.Status,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*Job, error) {
	query := `
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	var job Job

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&job.ID,
		&job.Payload,
		&job.Status,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJobNotFound
		}

		return nil, fmt.Errorf("get job: %w", err)
	}

	return &job, nil
}

func (r *PostgresRepository) List(
	ctx context.Context,
	limit, offset int,
) ([]Job, error) {
	query := `
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]Job, 0)

	for rows.Next() {
		var job Job

		if err := rows.Scan(
			&job.ID,
			&job.Payload,
			&job.Status,
			&job.CreatedAt,
			&job.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, nil
}

func (r *PostgresRepository) Cancel(ctx context.Context, id string) error {
	query := `
		UPDATE jobs
		SET
			status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
			AND status = 'pending'
		RETURNING id
	`

	var jobID string

	err := r.db.QueryRowContext(ctx, query, id).Scan(&jobID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrJobNotFound
	}

	if err != nil {
		return fmt.Errorf("cancel job: %w", err)
	}

	return nil
}
