package dependency

import (
	"context"
	"fmt"

	"github.com/ts-alexandr/dependency-dashboard/models"
	"github.com/ts-alexandr/dependency-dashboard/models/filter"
)

// Prov dependency provider.
type Prov struct {
	repo *Repo
}

// NewProvider initialize dependency provider.
func NewProvider(repo *Repo) *Prov {
	return &Prov{
		repo: repo,
	}
}

// Find dependencies in local DB.
func (p *Prov) Find(ctx context.Context, f *filter.Dependency) ([]*models.Dependency, int64, error) {
	dependencies, count, err := p.repo.Find(ctx, f)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find dependencies in local db: %w", err)
	}

	return dependencies, count, nil
}
