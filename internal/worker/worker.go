package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ollama-proxy/internal/domain"
)

// ErrNoQueuedJobs tells Run that the queue is empty and polling can resume later.
var ErrNoQueuedJobs = errors.New("no queued jobs")

const (
	pollInterval = time.Second
	storeTimeout = 5 * time.Second
)

type jobStore interface {
	FailInterrupted(ctx context.Context, reason string) error
	ClaimNext(ctx context.Context) (domain.Job, error)
	Finish(ctx context.Context, job domain.Job) error
}

func Run(ctx context.Context, store jobStore) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	recoveryCtx, cancel := context.WithTimeout(ctx, storeTimeout)
	err := store.FailInterrupted(recoveryCtx, "interrupted by server restart")
	cancel()
	if err != nil {
		return fmt.Errorf("recover interrupted jobs: %w", err)
	}

	for ctx.Err() == nil {
		claimCtx, cancel := context.WithTimeout(ctx, storeTimeout)
		job, err := store.ClaimNext(claimCtx)
		cancel()
		if errors.Is(err, ErrNoQueuedJobs) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pollInterval):
				continue
			}
		}
		if err != nil {
			return fmt.Errorf("claim queued job: %w", err)
		}

		job.Response, err = generate(job.Model, job.Prompt)
		job.Status, job.Error = "completed", ""
		if err != nil {
			job.Status, job.Response, job.Error = "failed", "", err.Error()
		}
		if err := saveOutcome(ctx, store, job); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func saveOutcome(ctx context.Context, store jobStore, job domain.Job) error {
	const attempts = 3
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
		err = store.Finish(writeCtx, job)
		cancel()
		if err == nil {
			return nil
		}
		if attempt+1 < attempts {
			time.Sleep(pollInterval)
		}
	}
	return fmt.Errorf("save outcome of job %s: %w", job.ID, err)
}
