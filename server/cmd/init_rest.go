package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
	"github.com/ts-alexandr/dependency-dashboard/rest"
	"github.com/ts-alexandr/dependency-dashboard/rest/handlers"

	echomiddleware "github.com/labstack/echo/v4/middleware"
)

// initREST initializes and configures the OpenAPI server, sets up routes and handlers, and starts the Echo server.
func initREST(ctx context.Context, port uint64, prov *Providers) error {
	// Routers
	// ServerImpl combines implementations of the OpenAPI specification into a single interface.
	type ServerImpl struct {
		*handlers.ProjectHandler
		*handlers.DependencyHandler
	}

	// Verify interface compliance in compile time.
	var _ rest.StrictServerInterface = (*ServerImpl)(nil)

	projectHand := handlers.NewProjectHandler(prov.Project)
	dependencyHand := handlers.NewDependencyHandler(prov.Dependency)

	oapiServer := ServerImpl{
		DependencyHandler: dependencyHand,
		ProjectHandler:    projectHand,
	}

	// Add instances of REST API handlers, which satisfy the generated server interface
	swagger, err := rest.GetSwagger()
	if err != nil {
		return fmt.Errorf("unable to initialize API: %w", err)
	}

	// Set up a basic Echo router
	echoSrv := echo.New()

	// Log all requests
	echoSrv.Use(echomiddleware.RequestLogger())

	corsCfg := echomiddleware.CORSConfig{
		AllowHeaders:     []string{"Authorization", "Content-Type", "Accept", "Origin", "X-Requested-With"},
		AllowMethods:     []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE, echo.OPTIONS},
		ExposeHeaders:    []string{"Authorization", "Content-Type"},
		MaxAge:           86400,
		AllowOrigins:     []string{"*"},
		AllowCredentials: false,
	}

	echoSrv.Use(echomiddleware.CORSWithConfig(corsCfg))

	// Instead of setting swagger.Servers to nil, set it to the base path similar to router
	// https://github.com/deepmap/oapi-codegen/issues/806
	swagger.Servers = []*openapi3.Server{{URL: "/api/v1", Description: "Needed to match path"}}
	// Add authorization middleware to verify OAuth scopes.
	// Cannot add it to the echo middlewares, because it executes middleware before oapi-codegen handler wrapper sets the OAuth scopes, which are required for the middleware operation.
	strictServer := rest.NewStrictHandler(oapiServer, nil)

	// We now register our services above as the handler for the interface.
	rest.RegisterHandlersWithBaseURL(echoSrv, strictServer, "/api/v1")

	slog.Info("echo server listening", "port", port)

	// Gracefully stop echo server
	go func(ctx context.Context, server *echo.Echo) {
		<-ctx.Done()

		err = server.Shutdown(ctx)
		if err != nil {
			slog.With("error", err).Error("echo server failed to stop gracefully")
		} else {
			slog.Info("echo server gracefully stopped")
		}
	}(ctx, echoSrv)

	// And we serve HTTP until the world ends.
	go func() {
		echoSrv.Logger.Error(echoSrv.Start(fmt.Sprintf("0.0.0.0:%d", port)))
	}()

	return nil
}
