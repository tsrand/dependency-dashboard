package project

import (
	"context"
	"fmt"
	"strings"

	"github.com/ts-alexandr/dependency-dashboard/models"
	"github.com/ts-alexandr/dependency-dashboard/models/filter"
	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

// NewProvider initialize bid provider.
func NewRepository(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// Find projects by filter.
func (r *Repo) Find(ctx context.Context, f *filter.Project) ([]*models.Project, int64, error) {
	var (
		projects []*models.Project
		count    int64
		err      error
	)

	tx := r.db.WithContext(ctx)

	if f.Name != nil {
		tx = tx.Where(models.ColProjectName+" LIKE ?", "%"+*f.Name+"%")
	}

	if f.MinScore != nil {
		tx = tx.Where(models.ColProjectName+" >= ?", *f.MinScore)
	}

	// Count first, without limit and offset
	err = tx.Model(models.Project{}).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	// Find with pagination applied
	tx = applyPagination(tx, f.Pagination)
	tx = applySort(tx, f.Pagination.Sort)

	err = tx.Find(&projects).Error
	if err != nil {
		return nil, count, fmt.Errorf("unable to find articles: %w", err)
	}

	return projects, count, nil
}

func (r *Repo) Get(ctx context.Context, id uint) (*models.Project, error) {
	tx := r.db.WithContext(ctx)

	var project models.Project

	err := tx.Where(models.ColProjectID, id).Take(&project).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	return &project, nil
}

func (r *Repo) Add(ctx context.Context, project *models.Project) error {
	tx := r.db.WithContext(ctx)

	return tx.Create(project).Error
}

func (r *Repo) Update(ctx context.Context, project *models.Project) error {
	tx := r.db.WithContext(ctx)

	return tx.Save(project).Error
}

func (r *Repo) UpdateDependencies(ctx context.Context, deps []*models.Dependency, projectID uint) error {
	tx := r.db.WithContext(ctx)

	if err := tx.Table(models.TableDependency).Where(models.ColDependencyProjectID, projectID).Delete(nil).Error; err != nil {
		return fmt.Errorf("failed to delete project dependencies: %w", err)
	}

	for _, d := range deps {
		d.ProjectID = projectID
	}

	return tx.Save(deps).Error
}

func (r *Repo) Delete(ctx context.Context, id uint) error {
	tx := r.db.WithContext(ctx)

	if err := tx.Delete(&models.Project{ID: id}).Error; err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	if err := tx.Table(models.TableDependency).Where(models.ColDependencyProjectID, id).Delete(nil).Error; err != nil {
		return fmt.Errorf("failed to delete project dependencies: %w", err)
	}

	return nil
}

func applyPagination(tx *gorm.DB, pagination filter.Pagination) *gorm.DB {
	tx = tx.Offset(int(pagination.From))

	if pagination.Size != 0 {
		tx = tx.Limit(int(pagination.Size))
	}

	return tx
}

func applySort(tx *gorm.DB, sort string) *gorm.DB {
	split := strings.Split(sort, ":")
	if len(split) != 2 || strings.TrimSpace(split[0]) == "" ||
		(strings.ToLower(split[1]) != models.SortFieldTypeASC && strings.ToLower(split[1]) != models.SortFieldTypeDESC) {

		return tx
	}

	name, sortType := split[0], split[1]

	switch name {
	case models.SortFieldName:
		name = models.ColProjectName
	case models.SortFieldScore:
		name = models.ColProjectOpenSSFScore
	default:
		name = models.ColProjectID
	}

	tx = tx.Order(name + " " + sortType)

	return tx
}
