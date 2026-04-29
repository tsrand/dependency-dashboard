package mappers

import (
	"errors"
	"fmt"

	"github.com/ts-alexandr/dependency-dashboard/models"
	"github.com/ts-alexandr/dependency-dashboard/models/filter"
	"github.com/ts-alexandr/dependency-dashboard/rest"
)

var ErrEmptyBody = errors.New("empty body")

func ToDependenciesREST(dependencies []*models.Dependency, count int64) rest.Dependencies {
	return rest.Dependencies{
		Count: &count,
		Data:  ToDependencySliceREST(dependencies),
	}
}

func ToDependencySliceREST(dependencies []*models.Dependency) *[]rest.Dependency {
	result := make([]rest.Dependency, 0, len(dependencies))
	for _, d := range dependencies {
		result = append(result, ToDependencyREST(d))
	}

	return &result
}

func ToDependencyREST(dependency *models.Dependency) rest.Dependency {
	var lastUpdated *int64

	if !dependency.LastUpdatedAt.IsZero() {
		lastUpdated = Ptr(dependency.LastUpdatedAt.Unix())
	}

	return rest.Dependency{
		ID:            &dependency.ID,
		Name:          &dependency.Name,
		Score:         &dependency.OpenSSFScore,
		Version:       &dependency.Version,
		LastUpdatedAt: lastUpdated,
	}
}

func ToDependencyFilter(request rest.FindDependenciesRequestObject) (*filter.Dependency, error) {
	if request.Id == 0 {
		return nil, fmt.Errorf("empty project id: %w", errors.ErrUnsupported)
	}

	return &filter.Dependency{
		ProjectID:  request.Id,
		Name:       request.Params.Name,
		MinScore:   request.Params.MinScore,
		Pagination: ToPagination(request.Params.From, request.Params.Size, request.Params.Sort),
	}, nil
}

func ToPagination(restFrom *rest.From, restSize *rest.Size, restSort *rest.Sort) filter.Pagination {
	var from, size uint64
	var sort string
	if restFrom != nil {
		from = *restFrom
	}

	if restSize != nil {
		size = *restSize
	}

	if restSort != nil {
		sort = *restSort
	}

	return filter.Pagination{
		From: from,
		Size: size,
		Sort: sort,
	}
}

func Ptr[T any](v T) *T {
	return &v
}
