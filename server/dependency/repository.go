package dependency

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

func NewRepository(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// Find dependencies by filter.
func (r *Repo) Find(ctx context.Context, f *filter.Dependency) ([]*models.Dependency, int64, error) {
	var (
		dependencies []*models.Dependency
		count        int64
		err          error
	)

	tx := r.db.WithContext(ctx)

	tx = tx.Where(models.ColDependencyProjectID, f.ProjectID)

	if f.Name != nil && *f.Name != "" {
		tx = tx.Where(models.ColDependencyName+" LIKE ?", "%"+*f.Name+"%")
	}

	if f.MinScore != nil && *f.MinScore != 0 {
		tx = tx.Where(models.ColDependencyName+" >= ?", *f.MinScore)
	}

	// Count first, without limit and offset
	err = tx.Model(models.Dependency{}).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	// Find with pagination applied
	tx = applyPagination(tx, f.Pagination)
	tx = applySort(tx, f.Pagination.Sort)

	err = tx.Find(&dependencies).Error
	if err != nil {
		return nil, count, fmt.Errorf("unable to find articles: %w", err)
	}

	return dependencies, count, nil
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
		name = models.ColDependencyName
	case models.SortFieldScore:
		name = models.ColDependencyOpenSSFScore
	default:
		name = models.ColDependencyID
	}

	tx = tx.Order(name + " " + sortType)

	return tx
}
