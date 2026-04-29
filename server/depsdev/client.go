package depsdev

import (
	"context"

	"github.com/ts-alexandr/dependency-dashboard/depsdev/grpc"
	"github.com/ts-alexandr/dependency-dashboard/depsdev/rest"
	"github.com/ts-alexandr/dependency-dashboard/models"
)

// Client deps.dev client interface
type Client interface {
	Get(ctx context.Context, version models.Version) (*models.Project, error)
	GetScore(ctx context.Context, externalID string) (*models.ProjectScore, error)
	GetDependencies(ctx context.Context, version models.Version) ([]*models.Dependency, error)
}

// NewGrpcClient create new deps.dev grpc client.
func NewGrpcClient(path string) (*grpc.DepsDevGRPCClient, error) {
	return grpc.NewClient(path)
}

// NewGrpcClient create new deps.dev grpc client.
func NewRestClient(path string) (*rest.DepsDevRESTClient, error) {
	return rest.NewClient(path), nil
}
