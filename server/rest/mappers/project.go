package mappers

import (
	"fmt"

	"github.com/ts-alexandr/dependency-dashboard/models"
	"github.com/ts-alexandr/dependency-dashboard/models/filter"
	"github.com/ts-alexandr/dependency-dashboard/rest"
)

func ToProjectsREST(projects []*models.Project, count int64) rest.Projects {
	return rest.Projects{
		Count: &count,
		Data:  ToProjectSliceREST(projects),
	}
}

func ToProjectSliceREST(projects []*models.Project) *[]rest.Project {
	result := make([]rest.Project, 0, len(projects))
	for _, d := range projects {
		result = append(result, ToProjectREST(d))
	}

	return &result
}

func ToProjectREST(project *models.Project) rest.Project {
	var lastUpdated, lastSync *int64

	if !project.LastUpdatedAt.IsZero() {
		lastUpdated = Ptr(project.LastUpdatedAt.Unix())
	}

	if !project.LastSyncAt.IsZero() {
		lastSync = Ptr(project.LastSyncAt.Unix())
	}

	return rest.Project{
		ID:                &project.ID,
		Name:              &project.Name,
		Score:             &project.OpenSSFScore,
		Version:           &project.Version,
		System:            &project.System,
		DependenciesCount: &project.DependenciesCount,
		LastUpdatedAt:     lastUpdated,
		LastSyncAt:        lastSync,
	}
}

func ToProjectFilter(request rest.FindProjectsRequestObject) *filter.Project {
	return &filter.Project{
		Name:       request.Params.Name,
		MinScore:   request.Params.MinScore,
		Pagination: ToPagination(request.Params.From, request.Params.Size, request.Params.Sort),
	}
}

func ToProjectCreate(request rest.AddProjectRequestObject) (models.Version, error) {
	if request.Body == nil {
		return models.Version{}, fmt.Errorf("empty body not allowed: %w", ErrEmptyBody)
	}

	if request.Body.Name == "" || request.Body.Version == "" {
		return models.Version{}, fmt.Errorf("name and version are required")
	}

	return models.Version{
		System:  string(request.Body.System),
		Name:    request.Body.Name,
		Version: request.Body.Version,
	}, nil
}

func ToProjectUpdate(request rest.UpdateProjectRequestObject) (*models.Project, error) {
	if request.Body == nil {
		return nil, fmt.Errorf("empty body not allowed: %w", ErrEmptyBody)
	}

	if request.Body.Name == "" || request.Body.Version == "" {
		return nil, fmt.Errorf("name and version are required")
	}

	return &models.Project{
		ID:      request.Id,
		System:  string(request.Body.System),
		Name:    request.Body.Name,
		Version: request.Body.Version,
	}, nil
}
