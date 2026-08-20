package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) CreateClearanceJobsBulk(ctx context.Context, inputs []ClearanceJobInput) ([]domain.ClearanceJob, error) {
	var clearance_jobs []domain.ClearanceJob
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateClearanceJob(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			clearance_jobs = append(clearance_jobs, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.ClearanceJob(nil), clearance_jobs...), nil
}

func ValidateBulkCapacity(inputs []ClearanceJobInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
