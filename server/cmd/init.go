package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/ts-alexandr/dependency-dashboard/config"
	"github.com/ts-alexandr/dependency-dashboard/dependency"
	"github.com/ts-alexandr/dependency-dashboard/depsdev"
	"github.com/ts-alexandr/dependency-dashboard/project"
)

// Providers contains providers for cross-referencing during service initialization.
type Providers struct {
	Config     *config.Config
	Dependency *dependency.Prov
	Project    *project.Prov
}

func initialize(ctx context.Context) error {
	var confFile string

	flag.StringVar(&confFile, "config", "./etc/config.yml", "Configuration file location")
	flag.Parse()

	// Load configuration and setup logging
	cfg, err := config.New(confFile)
	if err != nil {
		return fmt.Errorf("failed to initialize config: %w", err)
	}

	// Create app providers
	prov, err := createProviders(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to initialize providers: %w", err)
	}

	// Create and start rest service
	if err := initREST(ctx, cfg.REST.Port, prov); err != nil {
		return fmt.Errorf("failed to initialize rest service: %w", err)
	}

	return nil
}

func createProviders(ctx context.Context, config *config.Config) (*Providers, error) {
	var err error

	gormdb, err := gormConnection(config.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to init db connection: %w", err)
	}

	depsDevClient, err := depsdev.NewRestClient(config.DepsDev.HostREST)
	if err != nil {
		return nil, fmt.Errorf("failed to init deps dev client: %w", err)
	}

	dependencyRepository := dependency.NewRepository(gormdb)
	projectRepository := project.NewRepository(gormdb)

	projectProv := project.NewProvider(depsDevClient, projectRepository)
	dependencyProv := dependency.NewProvider(dependencyRepository)

	return &Providers{
		Config:     config,
		Dependency: dependencyProv,
		Project:    projectProv,
	}, nil
}
