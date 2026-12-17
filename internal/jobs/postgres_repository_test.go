package jobs

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresRepositoryCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	now := time.Now()
	payload := []byte(`{"email":"user@example.com"}`)

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO jobs (payload)
		VALUES ($1)
		RETURNING id, payload, status, created_at, updated_at
	`)).
		WithArgs(payload).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"payload",
				"status",
				"created_at",
				"updated_at",
			}).AddRow(
				"550e8400-e29b-41d4-a716-446655440000",
				payload,
				"pending",
				now,
				now,
			),
		)

	job := &Job{
		Payload: payload,
	}

	err = repo.Create(context.Background(), job)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if job.ID == "" {
		t.Error("Create() did not populate job ID")
	}

	if job.Status != StatusPending {
		t.Errorf("Status = %v, want %v", job.Status, StatusPending)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryGetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	now := time.Now()
	id := "550e8400-e29b-41d4-a716-446655440000"
	payload := []byte(`{"email":"user@example.com"}`)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`)).
		WithArgs(id).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"payload",
				"status",
				"created_at",
				"updated_at",
			}).AddRow(id, payload, "pending", now, now),
		)

	job, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if job.ID != id {
		t.Errorf("ID = %v, want %v", job.ID, id)
	}

	if job.Status != StatusPending {
		t.Errorf("Status = %v, want %v", job.Status, StatusPending)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryGetByIDNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	id := "550e8400-e29b-41d4-a716-446655440000"

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`)).
		WithArgs(id).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"payload",
				"status",
				"created_at",
				"updated_at",
			}),
		)

	job, err := repo.GetByID(context.Background(), id)

	if job != nil {
		t.Errorf("GetByID() job = %v, want nil", job)
	}

	if !errors.Is(err, ErrJobNotFound) {
		t.Errorf("GetByID() error = %v, want ErrJobNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`)).
		WithArgs(10, 0).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"payload",
				"status",
				"created_at",
				"updated_at",
			}).
				AddRow(
					"550e8400-e29b-41d4-a716-446655440001",
					[]byte(`{"task":"first"}`),
					"pending",
					now,
					now,
				).
				AddRow(
					"550e8400-e29b-41d4-a716-446655440002",
					[]byte(`{"task":"second"}`),
					"completed",
					now,
					now,
				),
		)

	jobs, err := repo.List(context.Background(), 10, 0)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(jobs) != 2 {
		t.Fatalf("len(jobs) = %d, want 2", len(jobs))
	}

	if jobs[0].Status != StatusPending {
		t.Errorf("jobs[0].Status = %v, want pending", jobs[0].Status)
	}

	if jobs[1].Status != StatusCompleted {
		t.Errorf("jobs[1].Status = %v, want completed", jobs[1].Status)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryListEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, payload, status, created_at, updated_at
		FROM jobs
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`)).
		WithArgs(10, 0).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"payload",
				"status",
				"created_at",
				"updated_at",
			}),
		)

	jobs, err := repo.List(context.Background(), 10, 0)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if jobs == nil {
		t.Fatal("List() returned nil, want empty slice")
	}

	if len(jobs) != 0 {
		t.Errorf("len(jobs) = %d, want 0", len(jobs))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryCancel(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	id := "550e8400-e29b-41d4-a716-446655440000"

	mock.ExpectQuery(regexp.QuoteMeta(`
		UPDATE jobs
		SET
			status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
			AND status = 'pending'
		RETURNING id
	`)).
		WithArgs(id).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(id),
		)

	err = repo.Cancel(context.Background(), id)
	if err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresRepositoryCancelNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresRepository(db)

	id := "550e8400-e29b-41d4-a716-446655440000"

	mock.ExpectQuery(regexp.QuoteMeta(`
		UPDATE jobs
		SET
			status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
			AND status = 'pending'
		RETURNING id
	`)).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	err = repo.Cancel(context.Background(), id)

	if !errors.Is(err, ErrJobNotFound) {
		t.Errorf("Cancel() error = %v, want ErrJobNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
