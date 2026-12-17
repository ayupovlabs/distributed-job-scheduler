package jobs

import (
	"context"
	"fmt"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(
	ctx context.Context,
	req CreateJobRequest,
) (*Job, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validate create job request: %w", err)
	}

	job := &Job{
		Payload: req.Payload,
	}

	if err := s.repo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	return job, nil
}
