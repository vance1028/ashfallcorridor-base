package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type FlightWindowJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type FlightWindowExecutor interface {
	Execute(context.Context, FlightWindowJob) error
}

type FlightWindowProcessor struct {
	executor FlightWindowExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewFlightWindowProcessor(executor FlightWindowExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *FlightWindowProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &FlightWindowProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *FlightWindowProcessor) Process(ctx context.Context, job FlightWindowJob) error {
	if job.ID == "" {
		return fmt.Errorf("flight_window job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("flight_window executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("flight_window job failed", "flight_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("flight_window job completed", "flight_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
