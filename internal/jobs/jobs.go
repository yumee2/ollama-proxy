package jobs

import (
	"context"
	"errors"
	"fmt"
	"ollama-proxy/internal/domain"
	"strings"
)

var (
	ModelIsRequired  = errors.New("model is required")
	PromptIsRequired = errors.New("prompt is required")
	UserIDIsRequired = errors.New("user ID is required")
)

type Store interface {
	StoreJob(ctx context.Context, prompt, model, userID string) (domain.Job, error)
}

type JobService struct {
	store Store
}

func NewService(store Store) *JobService {
	return &JobService{store: store}
}

func (s *JobService) CreateJob(ctx context.Context, model, prompt, userID string) (domain.Job, error) {
	model = strings.TrimSpace(model)
	userID = strings.TrimSpace(userID)
	if model == "" {
		return domain.Job{}, ModelIsRequired
	}
	if strings.TrimSpace(prompt) == "" {
		return domain.Job{}, PromptIsRequired
	}
	if userID == "" {
		return domain.Job{}, UserIDIsRequired
	}

	job, err := s.store.StoreJob(ctx, prompt, model, userID)
	if err != nil {
		return domain.Job{}, fmt.Errorf("create job: %w", err)
	}
	return job, nil
}
