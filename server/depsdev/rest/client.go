package rest

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ts-alexandr/dependency-dashboard/config"
	"github.com/ts-alexandr/dependency-dashboard/models"
)

type DepsDevRESTClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(path string) *DepsDevRESTClient {
	return &DepsDevRESTClient{
		baseURL: path,
		httpClient: &http.Client{
			Timeout: config.DefaultRESTTimeout,
		},
	}
}

func (c *DepsDevRESTClient) Get(ctx context.Context, v models.Version) (*models.Project, error) {
	versionURL := fmt.Sprintf("%s/systems/%s/packages/%s/versions/%s",
		c.baseURL,
		strings.ToLower(v.System),
		url.PathEscape(v.Name),
		url.PathEscape(v.Version),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("version request failed: %w", err)
	}
	defer resp.Body.Close()

	versionData, err := parseVersionResponse(resp)
	if err != nil {
		return nil, err
	}

	extID := extractProjectKeyID(versionData)

	score, err := c.GetScore(ctx, extID)
	if err != nil {
		return nil, fmt.Errorf("failed to get score by externalID: %w", err)
	}

	return &models.Project{
		Name:          v.Name,
		Version:       v.Version,
		System:        strings.ToLower(v.System),
		ExternalID:    score.ExternalID,
		OpenSSFScore:  score.OpenSSFScore,
		LastUpdatedAt: score.LastUpdatedAt,
		LastSyncAt:    score.LastSyncAt,
	}, nil
}

func (c *DepsDevRESTClient) GetScore(ctx context.Context, externalID string) (*models.ProjectScore, error) {
	if externalID == "" {
		return nil, fmt.Errorf("empty external id: not allowed")
	}

	projectURL := fmt.Sprintf("%s/projects/%s", c.baseURL, url.PathEscape(externalID))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, projectURL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("project request failed: %w", err)
	}
	defer resp.Body.Close()

	projectData, err := parseProjectResponse(resp)
	if err != nil {
		return nil, err
	}

	updatedAt, _ := time.Parse(time.RFC3339, projectData.Scorecard.Date)

	return &models.ProjectScore{
		ExternalID:    externalID,
		OpenSSFScore:  projectData.Scorecard.OverallScore,
		LastUpdatedAt: updatedAt,
		LastSyncAt:    time.Now(),
	}, nil
}

func (c *DepsDevRESTClient) GetDependencies(ctx context.Context, v models.Version) ([]*models.Dependency, error) {
	dependenciesURL := fmt.Sprintf("%s/systems/%s/packages/%s/versions/%s:dependencies",
		c.baseURL,
		strings.ToLower(v.System),
		url.PathEscape(v.Name),
		url.PathEscape(v.Version),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dependenciesURL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("version request failed: %w", err)
	}
	defer resp.Body.Close()

	dependenciesData, err := parseDependenciesResponse(resp)
	if err != nil {
		return nil, err
	}

	resChan := make(chan *models.Dependency, len(dependenciesData.Nodes))

	for _, v := range dependenciesData.Nodes {
		go func(node DepsDevNode) {
			proj, err := c.Get(ctx, node.VersionKey.toModel())
			if err != nil {
				slog.With("error", err).With("dep", node.VersionKey.String()).Error("failed to get dependency")
				resChan <- nil

				return
			}

			resChan <- proj.ToDependency()
		}(v)
	}

	result := make([]*models.Dependency, 0, len(dependenciesData.Nodes))
	for i := 0; i < len(dependenciesData.Nodes); i++ {
		if res := <-resChan; res != nil {
			result = append(result, res)
		}
	}

	return result, nil
}
