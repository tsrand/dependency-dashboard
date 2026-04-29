package rest

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ts-alexandr/dependency-dashboard/models"
)

type DepsDevVersionKey struct {
	System  string `json:"system"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type DepsDevProjectKey struct {
	ID string `json:"id"`
}

type DepsDevRelatedProject struct {
	ProjectKey DepsDevProjectKey `json:"projectKey"`
}

type DepsDevNode struct {
	VersionKey DepsDevVersionKey `json:"versionKey"`
}

type DepsDevScorecard struct {
	OverallScore float32 `json:"overallScore"`
	Date         string  `json:"date"`
}

type DepsDevVersionResponse struct {
	VersionKey      DepsDevVersionKey       `json:"versionKey"`
	RelatedProjects []DepsDevRelatedProject `json:"relatedProjects"`
}

type DepsDevProjectResponse struct {
	Scorecard DepsDevScorecard `json:"scorecard"`
}

type DepsDevDependenciesResponse struct {
	VersionKey DepsDevVersionKey `json:"versionKey"`
	Nodes      []DepsDevNode     `json:"nodes"`
}

func (d *DepsDevVersionKey) toModel() models.Version {
	if d == nil {
		return models.Version{}
	}

	return models.Version{
		Name:    d.Name,
		Version: d.Version,
		System:  d.System,
	}
}

func (d *DepsDevVersionKey) String() string {
	return fmt.Sprintf("%s:%s@%s", d.System, d.Name, d.Version)
}

func parseVersionResponse(resp *http.Response) (DepsDevVersionResponse, error) {
	if resp.StatusCode == http.StatusNotFound {
		return DepsDevVersionResponse{}, fmt.Errorf("package version not found")
	}

	if resp.StatusCode != http.StatusOK {
		return DepsDevVersionResponse{}, fmt.Errorf("version request failed with status: %d", resp.StatusCode)
	}

	var versionData DepsDevVersionResponse
	if err := json.NewDecoder(resp.Body).Decode(&versionData); err != nil {
		return DepsDevVersionResponse{}, fmt.Errorf("failed to decode version response: %w", err)
	}

	return versionData, nil
}

func parseProjectResponse(resp *http.Response) (DepsDevProjectResponse, error) {
	if resp.StatusCode == http.StatusNotFound {
		return DepsDevProjectResponse{}, fmt.Errorf("project not found")
	}

	if resp.StatusCode != http.StatusOK {
		return DepsDevProjectResponse{}, fmt.Errorf("get project failed with status: %d", resp.StatusCode)
	}

	var projectData DepsDevProjectResponse
	if err := json.NewDecoder(resp.Body).Decode(&projectData); err != nil {
		return DepsDevProjectResponse{}, fmt.Errorf("failed to decode project response: %w", err)
	}

	return projectData, nil
}

func parseDependenciesResponse(resp *http.Response) (DepsDevDependenciesResponse, error) {
	if resp.StatusCode == http.StatusNotFound {
		return DepsDevDependenciesResponse{}, fmt.Errorf("project not found")
	}

	if resp.StatusCode != http.StatusOK {
		return DepsDevDependenciesResponse{}, fmt.Errorf("get project failed with status: %d", resp.StatusCode)
	}

	var dependencyData DepsDevDependenciesResponse
	if err := json.NewDecoder(resp.Body).Decode(&dependencyData); err != nil {
		return DepsDevDependenciesResponse{}, fmt.Errorf("failed to decode project response: %w", err)
	}

	return dependencyData, nil
}

func extractProjectKeyID(versionData DepsDevVersionResponse) string {
	var extID string
	for _, proj := range versionData.RelatedProjects {
		if proj.ProjectKey.ID != "" {
			extID = proj.ProjectKey.ID
			break
		}
	}
	return extID
}
