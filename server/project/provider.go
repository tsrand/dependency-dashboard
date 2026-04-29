package project

import (
	"context"
	"fmt"

	"github.com/ts-alexandr/dependency-dashboard/depsdev"
	"github.com/ts-alexandr/dependency-dashboard/models"
	"github.com/ts-alexandr/dependency-dashboard/models/filter"
)

// Prov project provider.
type Prov struct {
	repo   *Repo
	client depsdev.Client
}

// NewProvider initialize project provider.
func NewProvider(depsDevClient depsdev.Client, repo *Repo) *Prov {
	return &Prov{
		client: depsDevClient,
		repo:   repo,
	}
}

// Find projects in local DB.
func (p *Prov) Find(ctx context.Context, f *filter.Project) ([]*models.Project, int64, error) {
	projects, count, err := p.repo.Find(ctx, f)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find projects in local db: %w", err)
	}

	return projects, count, nil
}

// Add new project in local DB.
func (p *Prov) Add(ctx context.Context, inVersion models.Version) (*models.Project, error) {
	proj, err := p.client.Get(ctx, inVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to find project in external system: %w", err)
	}

	deps, err := p.client.GetDependencies(ctx, inVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to find project in external system: %w", err)
	}

	proj.DependenciesCount = uint(len(deps))

	err = p.repo.Add(ctx, proj)
	if err != nil {
		return nil, fmt.Errorf("failed to create new project in local db: %w", err)
	}

	p.repo.UpdateDependencies(ctx, deps, proj.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to update project dependencies: %w", err)
	}

	return proj, nil
}

func (p *Prov) Get(ctx context.Context, id uint) (*models.Project, error) {
	proj, err := p.repo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete project by id: %w", err)
	}

	return proj, nil
}

// Delete delete project.
func (p *Prov) Delete(ctx context.Context, id uint) error {
	err := p.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	return nil
}

func (p *Prov) Update(ctx context.Context, inProject *models.Project) error {
	if err := p.Delete(ctx, inProject.ID); err != nil {
		return fmt.Errorf("failed to delete project by id: %w", err)
	}

	version := models.Version{
		Name:    inProject.Name,
		Version: inProject.Version,
		System:  inProject.System,
	}

	if _, err := p.Add(ctx, version); err != nil {
		return fmt.Errorf("failed to delete project by id: %w", err)
	}

	return nil
}

func (p *Prov) Sync(ctx context.Context, id uint) (*models.Project, error) {
	proj, err := p.repo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find project by id: %w", err)
	}

	depScore, err := p.client.GetScore(ctx, proj.ExternalID)
	if err != nil {
		return nil, fmt.Errorf("failed to find project in external system: %w", err)
	}

	version := models.Version{
		Name:    proj.Name,
		Version: proj.Version,
		System:  proj.System,
	}

	deps, err := p.client.GetDependencies(ctx, version)
	if err != nil {
		return nil, fmt.Errorf("failed to find project in external system: %w", err)
	}

	proj.OpenSSFScore = depScore.OpenSSFScore
	proj.LastSyncAt = depScore.LastSyncAt
	proj.LastUpdatedAt = depScore.LastUpdatedAt
	proj.DependenciesCount = uint(len(deps))

	err = p.repo.Update(ctx, proj)
	if err != nil {
		return nil, fmt.Errorf("failed to update project in local db: %w", err)
	}

	p.repo.UpdateDependencies(ctx, deps, proj.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to update project dependencies: %w", err)
	}

	return proj, nil
}
