package grpc

import (
	"context"
	"crypto/x509"
	"fmt"
	"log/slog"
	"time"

	depsdev "deps.dev/api/v3"
	grpcpool "github.com/processout/grpc-go-pool"
	"github.com/ts-alexandr/dependency-dashboard/config"
	"github.com/ts-alexandr/dependency-dashboard/models"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

type DepsDevGRPCClient struct {
	pool *grpcpool.Pool
}

// NewClient new grpc deps.dev client
func NewClient(address string) (*DepsDevGRPCClient, error) {
	factory := func() (*grpc.ClientConn, error) {
		cp, err := x509.SystemCertPool()
		if err != nil {
			return nil, fmt.Errorf("failed to get system cert pool: %w", err)
		}

		kacp := keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             time.Second,
			PermitWithoutStream: true,
		}

		creds := credentials.NewClientTLSFromCert(cp, "")

		return grpc.Dial(address, grpc.WithKeepaliveParams(kacp), grpc.WithTransportCredentials(creds), grpc.WithDisableServiceConfig())
	}

	pool, err := grpcpool.New(factory, 1, config.GRPCPoolCapacity, time.Second)
	if err != nil {
		return nil, err
	}

	return &DepsDevGRPCClient{pool: pool}, nil
}

func (c *DepsDevGRPCClient) Get(ctx context.Context, name, version, system string) (*models.Project, error) {
	ctx, cancel, conn, client, err := c.getConnection(ctx)
	if err != nil {
		return nil, fmt.Errorf("error get grpc client: %w", err)
	}

	defer closeConnection(conn)
	defer cancel()

	req, err := toQueryRequest(system, name, version)
	if err != nil {
		return nil, err
	}

	queryResp, err := client.Query(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("error calling GetPackage: %w", err)
	}

	extID := extractProjectKeyID(queryResp)

	projectReq := &depsdev.GetProjectRequest{
		ProjectKey: &depsdev.ProjectKey{Id: extID},
	}

	resp, err := client.GetProject(ctx, projectReq)
	if err != nil {
		return nil, fmt.Errorf("error calling GetPackage: %w", err)
	}

	return &models.Project{
		ExternalID:    extID,
		Name:          resp.GetScorecard().GetRepository().GetName(),
		Version:       resp.GetScorecard().GetScorecard().GetVersion(),
		OpenSSFScore:  resp.GetScorecard().GetOverallScore(),
		LastUpdatedAt: resp.GetScorecard().GetDate().AsTime(),
		LastSyncAt:    time.Now(),
	}, nil
}

func (c *DepsDevGRPCClient) GetScore(ctx context.Context, externalID string) (*models.ProjectScore, error) {
	ctx, cancel, conn, client, err := c.getConnection(ctx)
	if err != nil {
		return nil, fmt.Errorf("error get grpc client: %w", err)
	}

	defer closeConnection(conn)
	defer cancel()

	projectReq := &depsdev.GetProjectRequest{
		ProjectKey: &depsdev.ProjectKey{Id: externalID},
	}

	resp, err := client.GetProject(ctx, projectReq)
	if err != nil {
		return nil, fmt.Errorf("error calling GetPackage: %w", err)
	}

	return &models.ProjectScore{
		ExternalID:    externalID,
		OpenSSFScore:  resp.GetScorecard().GetOverallScore(),
		LastUpdatedAt: resp.GetScorecard().GetDate().AsTime(),
		LastSyncAt:    time.Now(),
	}, nil
}

func (c *DepsDevGRPCClient) getConnection(ctx context.Context) (context.Context, context.CancelFunc, *grpcpool.ClientConn, depsdev.InsightsClient, error) { //nolint:lll
	ctx, cancel := context.WithTimeout(ctx, config.DefaultGRPCTimeout)
	ctx = metadata.NewOutgoingContext(ctx, nil)

	conn, err := c.pool.Get(ctx)
	if err != nil {
		return ctx, cancel, conn, nil, err
	}

	return ctx, cancel, conn, depsdev.NewInsightsClient(conn.ClientConn), nil
}

func closeConnection(conn *grpcpool.ClientConn) {
	if err := conn.Close(); err != nil {
		slog.With("error", err).Error("failed to close grpc client connection")
	}
}
