package service

import (
	"context"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/pagination"
)

func (s *Service) SearchClearanceJobs(ctx context.Context, query pagination.Query, ash_advisoryID string, status domain.ClearanceJobStatus) (pagination.Page[domain.ClearanceJob], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListClearanceJobs(ctx, query.Offset, query.Limit, ash_advisoryID, status)
	if err != nil {
		return pagination.Page[domain.ClearanceJob]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
